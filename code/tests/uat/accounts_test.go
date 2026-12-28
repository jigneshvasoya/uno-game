package uat

import (
	"net/url"
	"strings"
	"testing"
)

// REQ-004: passwords, through the HTTP API. PINs from before (AC9) are left
// to the server and store tests, because the API can no longer make one.
func TestPlayersManageTheirPasswords(t *testing.T) {
	s := newScenario(t)
	admin := s.admin()
	maya := s.player(unique("Maya"))
	phone := s.player(maya.name)
	const changed = "a longer harbor 7"

	s.step("signing in with an unused name does not create a player (REQ-004-AC5)", func() {
		maya.wantCode(404, "unknown_name", "POST", "/api/session", login(maya.name, password))
		maya.wantCode(404, "unknown_name", "POST", "/api/session", login(maya.name, password))
	})
	for _, weak := range []struct{ what, password string }{
		{"a password of 5 characters", "short"},
		{"a well-known password", "password123"},
		{"the player's own name as password", maya.name},
		{"a PIN", "135790"},
	} {
		s.step(weak.what+" is refused at sign-up (REQ-004-AC7, AC11)", func() {
			maya.wantCode(400, "weak_password", "POST", "/api/players", login(maya.name, weak.password))
		})
	}
	s.step("nobody signs up as the server computer (REQ-004-AC14)", func() {
		maya.wantCode(400, "invalid_name", "POST", "/api/players", login("server COMPUTER", password))
	})
	s.step("a name can be taken only once, in capitals or not", func() {
		maya.want(201, "POST", "/api/players", login(maya.name, password))
		admin.want(204, "POST", maya.user("accept"), nil)
		s.player("other").wantCode(409, "name_taken", "POST", "/api/players", login(strings.ToUpper(maya.name), password))
	})
	s.step("a name that mixes alphabets or has no letter is refused (REQ-004-AC15)", func() {
		s.player("other").wantCode(400, "invalid_name", "POST", "/api/players", login("M\u0430"+maya.name[2:], password)) // a Cyrillic a
		s.player("other").wantCode(400, "invalid_name", "POST", "/api/players", login("...", password))
	})
	s.step("a name that looks like an existing player's is refused (REQ-004-AC16)", func() {
		s.player("other").wantCode(409, "name_too_similar", "POST", "/api/players", login("Ma-"+maya.name[2:]+".", password))
	})
	s.step("a wrong password is refused (REQ-004-AC2)", func() {
		phone.wantCode(401, "wrong_password", "POST", "/api/session", login(maya.name, wrongPassword))
	})
	s.step("the same name and password sign in on another device (REQ-004-AC4)", func() {
		if out := phone.want(200, "POST", "/api/session", login(maya.name, password)); out["name"] != maya.name || out["state"] != "accepted" {
			s.t.Fatalf("on another device: %v", out)
		}
	})
	s.step("changing the password needs the current one (REQ-004-AC8)", func() {
		maya.wantCode(401, "wrong_password", "PUT", "/api/session/password", map[string]string{"current": wrongPassword, "new": changed})
	})
	s.step("a changed password signs out the other devices only (REQ-004-AC8)", func() {
		site, _ := url.Parse(s.base)
		copied := s.player(maya.name)
		copied.c.Jar.SetCookies(site, maya.c.Jar.Cookies(site))
		copied.want(200, "GET", "/api/session", nil)
		defer copied.wantCode(401, "no_session", "GET", "/api/session", nil)
		maya.want(204, "PUT", "/api/session/password", map[string]string{"current": password, "new": changed})
		maya.want(200, "GET", "/api/session", nil)
		phone.wantCode(401, "no_session", "GET", "/api/session", nil)
	})
	var temporary string
	s.step("an admin's reset signs the player out and ends the old password (REQ-012-AC9)", func() {
		maya.open()
		maya.next("the account", maya.accounts)
		temporary = admin.want(200, "POST", maya.user("reset-password"), nil)["password"].(string)
		maya.ended()
		maya.wantCode(401, "wrong_password", "POST", "/api/session", login(maya.name, changed))
	})
	s.step("a temporary password only lets the player choose a new one (REQ-004-AC6, AC10)", func() {
		if out := maya.want(200, "POST", "/api/session", login(maya.name, temporary)); out["mustChoosePassword"] != true {
			s.t.Fatalf("with a temporary password: %v", out)
		}
		maya.wantCode(403, "must_choose_password", "POST", "/api/game/join", nil)
		maya.want(204, "PUT", "/api/session/password", map[string]string{"current": temporary, "new": password})
		if out := maya.want(200, "GET", "/api/session", nil); out["mustChoosePassword"] != false {
			s.t.Fatalf("after choosing: %v", out)
		}
	})
	s.step("five wrong passwords lock the name, even for the right one (REQ-004-AC3)", func() {
		for range 5 {
			phone.wantCode(401, "wrong_password", "POST", "/api/session", login(maya.name, wrongPassword))
		}
		phone.wantCode(429, "too_many_attempts", "POST", "/api/session", login(maya.name, password))
	})
}

// REQ-011: sign-up approval, through the HTTP API. Existing players (AC6)
// are left to the store's migration test.
func TestNewPlayersWaitForAnAdmin(t *testing.T) {
	s := newScenario(t)
	admin := s.admin()
	priya, visitor := s.player(unique("Priya")), s.player("visitor")

	s.step("a new player is told to wait (REQ-011-AC1)", func() {
		if out := priya.want(201, "POST", "/api/players", login(priya.name, password)); out["state"] != "waiting" {
			s.t.Fatalf("new account: %v", out)
		}
	})
	s.step("a waiting player cannot join or act in a game (REQ-011-AC2)", func() {
		for _, r := range []string{"join", "leave", "start", "pause", "resume", "end", "actions", "theme"} {
			priya.wantCode(403, "not_accepted", "POST", "/api/game/"+r, nil)
		}
	})
	s.step("signing in again does not end the wait (REQ-011-AC3)", func() {
		priya.want(204, "DELETE", "/api/session", nil)
		if out := priya.want(200, "POST", "/api/session", login(priya.name, password)); out["state"] != "waiting" {
			s.t.Fatalf("signed in again: %v", out)
		}
	})
	page := priya.page()
	s.step("nobody can look up a waiting player (REQ-011-AC7)", func() {
		visitor.wantCode(404, "not_found", "GET", page, nil)
	})
	s.step("an accepted player can play without signing in again (REQ-011-AC4)", func() {
		priya.open()
		if a := priya.next("the account", priya.accounts); a["state"] != "waiting" {
			s.t.Fatalf("account event: %v", a)
		}
		admin.want(204, "POST", priya.user("accept"), nil)
		priya.ended()
		priya.open()
		if a := priya.next("the account", priya.accounts); a["state"] != "accepted" {
			s.t.Fatalf("account event after accepting: %v", a)
		}
		visitor.want(200, "GET", page, nil)
	})
	s.step("a declined sign-up is deleted and its name is free again (REQ-011-AC5)", func() {
		ben := s.player(unique("Ben"))
		ben.want(201, "POST", "/api/players", login(ben.name, password))
		admin.want(204, "POST", ben.user("decline"), nil)
		ben.wantCode(401, "no_session", "GET", "/api/session", nil)
		ben.wantCode(404, "unknown_name", "POST", "/api/session", login(ben.name, password))
		ben.want(201, "POST", "/api/players", login(ben.name, password))
		admin.want(204, "POST", ben.user("decline"), nil)
	})
}
