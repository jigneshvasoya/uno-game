package game

import (
	"encoding/json"
	"strings"
	"testing"
)

// REQ-013-AC8: with the house rule off, a Wild does not cancel a Wild Draw 4.
func TestWildCannotCancelAWildDraw4WhenTheRuleIsOff(t *testing.T) {
	s := table("red-7", Red, many("green-5", 8), cards(WildDrawFour, "red-1", "blue-1"), cards(Wild, "red-2", "red-3"), many("red-3", 3))
	s.Settings.NoWildCancel = true
	s = mustApply(t, s, playWild(0, WildDrawFour, Blue))
	wantTurn(t, s, 1, PhaseChallenge)
	if p := s.Playable(1); len(p) != 0 {
		t.Errorf("playable %v, want nothing", p)
	}
	mustFail(t, s, playWild(1, Wild, Red), ErrIllegalMove)
	accepted := mustApply(t, s, act(ActionAccept, 1))
	wantHand(t, accepted, 1, 7)
	mustApply(t, s, act(ActionChallenge, 1))

	// A last-card Wild Draw 4 wins at once, and the next player draws.
	s = table("red-7", Red, many("green-5", 8), cards(WildDrawFour), cards(Wild, "red-2"), cards("blue-3"))
	s.Settings.NoWildCancel = true
	s = mustApply(t, s, playWild(0, WildDrawFour, Red))
	if s.Phase != PhaseFinished || s.Winner != 0 {
		t.Fatalf("phase %q winner %d, want seat 0 to have won", s.Phase, s.Winner)
	}
	wantHand(t, s, 1, 6)
}

// DES-006: a game saved before the setting existed keeps the house rule.
func TestOlderSavedGameStillLetsAWildCancelAWildDraw4(t *testing.T) {
	data, _ := json.Marshal(DefaultSettings())
	if strings.Contains(string(data), "noWildCancel") {
		t.Fatalf("default settings now save the new field: %s", data)
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil || s.NoWildCancel {
		t.Fatalf("loaded %+v, %v", s, err)
	}
}
