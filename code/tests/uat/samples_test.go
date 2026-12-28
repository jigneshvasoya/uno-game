package uat

import (
	"strings"
	"testing"
)

// REQ-014-AC1, AC3, AC4, on a stack started with SAMPLE_USERS=true. Leaving
// them out and deleting them (AC2, AC5) are in the unit and store tests.
func TestSampleUsersAcceptance(t *testing.T) {
	base := baseURL(t)
	admin := newAdmin(t, base)
	users := admin.want(200, "GET", "/api/admin/users?search=Sample", nil)["users"].([]any)
	if len(users) == 0 {
		t.Skip("the stack has no sample users: set SAMPLE_USERS=true")
	}
	states := map[string]int{}
	for _, u := range users {
		u := u.(map[string]any)
		if !strings.HasPrefix(u["name"].(string), "Sample ") {
			t.Errorf("name %v", u["name"])
		}
		states[u["state"].(string)]++
	}
	if states["accepted"] != 3 || states["waiting"] != 3 {
		t.Errorf("sample users by state: %v, want 3 accepted and 3 waiting", states)
	}
	visitor := newPlayer(t, base, "Sample Asha")
	visitor.wantCode(401, "wrong_password", "POST", "/api/session", login("Sample Asha", "sample asha 42"))
}
