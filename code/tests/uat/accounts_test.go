package uat

import (
	"context"
	"testing"
)

// REQ-004: passwords, through the HTTP API. PINs from before (AC9) are left
// to the server and store tests, because the API can no longer make one.
func TestPasswordsAcceptance(t *testing.T) {
	admin := newAdmin(t, baseURL(t))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	maya := newPlayer(t, admin.base, unique("Maya"))

	// REQ-004-AC7, AC11: short, common and own-name passwords are refused.
	for _, pw := range []string{"short", "password123", maya.name} {
		maya.wantCode(400, "weak_password", "POST", "/api/players", login(maya.name, pw))
	}
	maya.want(201, "POST", "/api/players", login(maya.name, password))
	admin.want(204, "POST", maya.user("accept"), nil)

	// REQ-004-AC1, AC4: another device signs in as the same player.
	phone := newPlayer(t, admin.base, maya.name)
	if out := phone.want(200, "POST", "/api/session", login(maya.name, password)); out["name"] != maya.name || out["state"] != "accepted" {
		t.Fatalf("on another device: %v", out)
	}

	// REQ-004-AC8: a changed password ends the other sessions.
	const changed = "a longer harbor 7"
	maya.wantCode(401, "wrong_password", "PUT", "/api/session/password", map[string]string{"current": wrongPassword, "new": changed})
	maya.want(204, "PUT", "/api/session/password", map[string]string{"current": password, "new": changed})
	maya.want(200, "GET", "/api/session", nil)
	phone.wantCode(401, "no_session", "GET", "/api/session", nil)

	// REQ-012-AC9, REQ-004-AC6, AC10: an admin's reset signs the player out
	// and gives a password that only lets them choose a new one.
	maya.open(ctx)
	maya.next("the account", maya.accounts)
	temporary := admin.want(200, "POST", maya.user("reset-password"), nil)["password"].(string)
	maya.ended()
	maya.wantCode(401, "wrong_password", "POST", "/api/session", login(maya.name, changed))
	if out := maya.want(200, "POST", "/api/session", login(maya.name, temporary)); out["mustChoosePassword"] != true {
		t.Fatalf("with a temporary password: %v", out)
	}
	maya.wantCode(403, "must_choose_password", "POST", "/api/game/join", nil)
	maya.want(204, "PUT", "/api/session/password", map[string]string{"current": temporary, "new": password})
	if out := maya.want(200, "GET", "/api/session", nil); out["mustChoosePassword"] != false {
		t.Fatalf("after choosing: %v", out)
	}

	// REQ-004-AC3: the fifth wrong password locks the name.
	phone.wantCode(401, "wrong_password", "POST", "/api/session", login(maya.name, wrongPassword))
	for range 3 {
		phone.want(401, "POST", "/api/session", login(maya.name, wrongPassword))
	}
	phone.want(401, "POST", "/api/session", login(maya.name, wrongPassword))
	phone.wantCode(429, "too_many_attempts", "POST", "/api/session", login(maya.name, password))
}

// REQ-011: sign-up approval, through the HTTP API. Existing players (AC6)
// are left to the store's migration test.
func TestApprovalAcceptance(t *testing.T) {
	admin := newAdmin(t, baseURL(t))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// REQ-011-AC1: anyone can sign up, and waits.
	priya := newPlayer(t, admin.base, unique("Priya"))
	if out := priya.want(201, "POST", "/api/players", login(priya.name, password)); out["state"] != "waiting" {
		t.Fatalf("new account: %v", out)
	}
	// REQ-011-AC2: a waiting player can watch and do nothing else.
	for _, r := range []string{"join", "leave", "start", "pause", "resume", "end", "actions", "theme"} {
		priya.wantCode(403, "not_accepted", "POST", "/api/game/"+r, nil)
	}
	// REQ-011-AC3: signing in again does not change that.
	priya.want(204, "DELETE", "/api/session", nil)
	if out := priya.want(200, "POST", "/api/session", login(priya.name, password)); out["state"] != "waiting" {
		t.Fatalf("signed in again: %v", out)
	}
	// REQ-011-AC7: their page is private.
	visitor := newPlayer(t, admin.base, "visitor")
	page := "/api/players/" + priya.user("")[len("/api/admin/users/"):]
	visitor.wantCode(404, "not_found", "GET", page[:len(page)-1], nil)

	// REQ-011-AC4: accepting reaches the open page.
	priya.open(ctx)
	if a := priya.next("the account", priya.accounts); a["state"] != "waiting" {
		t.Fatalf("account event: %v", a)
	}
	admin.want(204, "POST", priya.user("accept"), nil)
	priya.ended()
	priya.open(ctx)
	if a := priya.next("the account", priya.accounts); a["state"] != "accepted" {
		t.Fatalf("account event after accepting: %v", a)
	}
	visitor.want(200, "GET", page[:len(page)-1], nil)

	// REQ-011-AC5: declining removes the account and frees the name.
	ben := newPlayer(t, admin.base, unique("Ben"))
	ben.want(201, "POST", "/api/players", login(ben.name, password))
	admin.want(204, "POST", ben.user("decline"), nil)
	ben.wantCode(401, "no_session", "GET", "/api/session", nil)
	ben.wantCode(404, "unknown_name", "POST", "/api/session", login(ben.name, password))
	ben.want(201, "POST", "/api/players", login(ben.name, password))
	admin.want(204, "POST", ben.user("decline"), nil)
}
