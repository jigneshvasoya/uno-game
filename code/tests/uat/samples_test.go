package uat

import (
	"fmt"
	"strings"
	"testing"
)

// REQ-014-AC1, AC3, AC4, on a stack started with SAMPLE_USERS=true. Leaving
// them out and deleting them (AC2, AC5) are in the unit and store tests.
func TestSampleUsersAreReadyToTry(t *testing.T) {
	s := newScenario(t)
	admin := s.admin()
	users := admin.want(200, "GET", "/api/admin/users?search=Sample", nil)["users"].([]any)
	if len(users) == 0 {
		t.Skip("the stack has no sample users: set SAMPLE_USERS=true")
	}
	s.step("there are three accepted and three waiting sample users (REQ-014-AC1, AC3)", func() {
		states := map[string]int{}
		for _, u := range users {
			u := u.(map[string]any)
			if !strings.HasPrefix(u["name"].(string), "Sample ") {
				s.t.Errorf("name %v", u["name"])
			}
			states[u["state"].(string)]++
		}
		if states["accepted"] != 3 || states["waiting"] != 3 {
			s.t.Errorf("sample users by state: %v, want 3 accepted and 3 waiting", states)
		}
	})
	s.step("only the real sample users are marked for the admin (REQ-014-AC6)", func() {
		stranger := s.player("Sample " + unique("X"))
		stranger.want(201, "POST", "/api/players", login(stranger.name, password))
		defer admin.want(204, "POST", stranger.user("decline"), nil)
		for _, u := range admin.want(200, "GET", "/api/admin/users?search=Sample", nil)["users"].([]any) {
			if u := u.(map[string]any); u["sample"] != (u["name"] != stranger.name) {
				s.t.Errorf("%v has the mark: %v", u["name"], u["sample"])
			}
		}
	})
	const name = "Sample Asha"
	visitor := s.player(name)
	s.step("nobody can guess their way into a sample user (REQ-014-AC4)", func() {
		visitor.wantCode(401, "wrong_password", "POST", "/api/session", login(name, "sample asha 42"))
	})
	var asha string
	for _, u := range users {
		if u := u.(map[string]any); u["name"] == name {
			asha = fmt.Sprintf("/api/admin/users/%.0f/", u["id"])
		}
	}
	s.step("an admin can block and unblock a sample user like any other (REQ-014-AC3)", func() {
		admin.want(204, "POST", asha+"block", nil)
		admin.want(204, "POST", asha+"unblock", nil)
	})
	s.step("after a reset, the temporary password signs in as the sample user (REQ-014-AC4)", func() {
		temporary := admin.want(200, "POST", asha+"reset-password", nil)["password"].(string)
		if out := visitor.want(200, "POST", "/api/session", login(name, temporary)); out["mustChoosePassword"] != true {
			s.t.Fatalf("signed in as %v", out)
		}
	})
}
