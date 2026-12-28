package game

import (
	"errors"
	"fmt"
	"testing"
)

// stacked returns a deck that deals 7 number cards to each of n players and
// then turns up the given cards in order.
func stacked(n int, up ...Card) []Card {
	d := many("blue-1", 7*n)
	d = append(d, up...)
	return append(d, many("green-5", DeckSize-len(d))...)
}

// REQ-009-AC1: every player has 7 cards and the rest form the draw pile.
// REQ-009-AC27: the dealer is picked at random.
func TestNewGameDealsSevenCardsToEachPlayer(t *testing.T) {
	for n := MinPlayers; n <= MaxPlayers; n++ {
		s, err := New(n, DefaultSettings(), seeded(uint64(n)))
		if err != nil {
			t.Fatal(err)
		}
		for p := range s.Players {
			if len(s.Players[p].Hand) != 7 && !(s.Top().Value() == ValueDrawTwo && p == s.next(s.Dealer, 1)) {
				t.Errorf("%d players: seat %d has %d cards", n, p, len(s.Players[p].Hand))
			}
		}
		if s.CardCount() != DeckSize {
			t.Errorf("%d players: %d cards in play", n, s.CardCount())
		}
		if len(s.Discard) != 1 || s.Top() == WildDrawFour {
			t.Errorf("%d players: discard %v", n, s.Discard)
		}
	}
}

// REQ-009-AC27: the dealer comes from the random source.
func TestDealerIsPickedAtRandom(t *testing.T) {
	seen := map[int]bool{}
	for seed := range uint64(60) {
		s, err := New(4, DefaultSettings(), seeded(seed))
		if err != nil {
			t.Fatal(err)
		}
		seen[s.Dealer] = true
	}
	if len(seen) != 4 {
		t.Fatalf("dealers seen: %v, want all 4 seats", seen)
	}
	a, _ := New(5, DefaultSettings(), seeded(99))
	b, _ := New(5, DefaultSettings(), seeded(99))
	if !equalState(a, b) {
		t.Fatal("the same seed dealt different games")
	}
}

func TestGameNeedsTwoToTenPlayersAndKnownSettings(t *testing.T) {
	for _, n := range []int{-1, 0, 1, 11} {
		t.Run(fmt.Sprintf("%d players are refused", n), func(t *testing.T) {
			if _, err := New(n, DefaultSettings(), seeded(1)); !errors.Is(err, ErrInvalidSetup) {
				t.Errorf("err %v", err)
			}
		})
	}
	for setting, spoil := range map[string]func(*Settings){
		"starting Wild":                    func(s *Settings) { s.StartingWild = "x" },
		"starting Draw 2":                  func(s *Settings) { s.StartingDrawTwo = "" },
		"starting Reverse for two players": func(s *Settings) { s.TwoPlayerStartingReverse = "x" },
		"turn after a challenge":           func(s *Settings) { s.AfterChallenge = "x" },
		"too few cards to draw":            func(s *Settings) { s.ShortDraw = "x" },
		"dealer":                           func(s *Settings) { s.Dealer = "highest-card" },
	} {
		t.Run("an unknown setting is refused for: "+setting, func(t *testing.T) {
			st := DefaultSettings()
			spoil(&st)
			if _, err := New(4, st, seeded(1)); !errors.Is(err, ErrInvalidSetup) {
				t.Errorf("err %v", err)
			}
		})
	}
}

func TestPlayerLeftOfTheDealerStartsOnANumberCard(t *testing.T) {
	s := deal(4, DefaultSettings(), stacked(4, "red-7"), 1, seeded(1))
	wantTurn(t, s, 2, PhasePlay)
	if s.Color != Red || s.Direction != 1 {
		t.Fatalf("color %q direction %d", s.Color, s.Direction)
	}
}

// REQ-009-AC15: the first player draws 2.
// REQ-009-AC23: and then misses their turn.
func TestStartingDraw2MakesTheFirstPlayerDrawAndMissTheirTurn(t *testing.T) {
	s := deal(4, DefaultSettings(), stacked(4, "red-draw-2"), 1, seeded(1))
	wantHand(t, s, 2, 9)
	wantTurn(t, s, 3, PhasePlay)

	st := DefaultSettings()
	st.StartingDrawTwo = StartingDrawTwoThenPlay
	s = deal(4, st, stacked(4, "red-draw-2"), 1, seeded(1))
	wantHand(t, s, 2, 9)
	wantTurn(t, s, 2, PhasePlay)
}

// REQ-009-AC16: with three or more players, the player to the dealer's
// right starts and play goes to the right.
func TestStartingReverseSendsPlayToTheRight(t *testing.T) {
	s := deal(4, DefaultSettings(), stacked(4, "red-reverse"), 1, seeded(1))
	wantTurn(t, s, 0, PhasePlay)
	if s.Direction != -1 {
		t.Fatal("play should go right")
	}
	s = deal(3, DefaultSettings(), stacked(3, "red-reverse"), 0, seeded(1))
	wantTurn(t, s, 2, PhasePlay)
	s = mustApply(t, s, act(ActionDraw, 2)) // draws an unplayable green-5
	wantTurn(t, s, 1, PhasePlay)
}

// REQ-009-AC24: with two players, a starting Reverse acts as a Skip and the
// dealer takes the first turn.
func TestStartingReverseWithTwoPlayersLetsTheDealerGoFirst(t *testing.T) {
	s := deal(2, DefaultSettings(), stacked(2, "red-reverse"), 0, seeded(1))
	wantTurn(t, s, 0, PhasePlay)
	if s.Direction != 1 {
		t.Fatal("direction should not change")
	}
	st := DefaultSettings()
	st.TwoPlayerStartingReverse = TwoPlayerReverseOtherStarts
	s = deal(2, st, stacked(2, "red-reverse"), 0, seeded(1))
	wantTurn(t, s, 1, PhasePlay)
}

// REQ-009-AC17: the player to the dealer's left is skipped.
func TestStartingSkipPassesOverTheFirstPlayer(t *testing.T) {
	s := deal(4, DefaultSettings(), stacked(4, "red-skip"), 3, seeded(1))
	wantTurn(t, s, 1, PhasePlay)
	s = deal(2, DefaultSettings(), stacked(2, "red-skip"), 1, seeded(1))
	wantTurn(t, s, 1, PhasePlay)
}

// REQ-009-AC18: a Wild Draw 4 goes back into the deck and another card is
// turned up.
func TestStartingWildDraw4GoesBackIntoTheDeck(t *testing.T) {
	s := deal(3, DefaultSettings(), stacked(3, WildDrawFour, WildDrawFour, "yellow-4"), 0, seeded(1))
	if s.Top() != "yellow-4" || len(s.Discard) != 1 {
		t.Fatalf("discard %v, want [yellow-4]", s.Discard)
	}
	if s.CardCount() != DeckSize {
		t.Fatalf("%d cards in play", s.CardCount())
	}
	n := 0
	for _, c := range s.DrawPile {
		if c == WildDrawFour {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("%d Wild Draw 4s back in the draw pile, want 2", n)
	}
	wantTurn(t, s, 1, PhasePlay)
}

// REQ-009-AC22: the first player chooses the color and then takes their
// turn.
func TestStartingWildLetsTheFirstPlayerChooseTheColor(t *testing.T) {
	s := deal(3, DefaultSettings(), stacked(3, Wild), 0, seeded(1))
	wantTurn(t, s, 1, PhaseColor)
	if s.Color != "" {
		t.Fatalf("color %q before choosing", s.Color)
	}
	mustFail(t, s, act(ActionDraw, 1), ErrIllegalMove)
	mustFail(t, s, Action{Type: ActionChooseColor, Player: 2, Color: Blue}, ErrNotYourTurn)
	mustFail(t, s, Action{Type: ActionChooseColor, Player: 1, Color: "black"}, ErrIllegalMove)
	s = mustApply(t, s, Action{Type: ActionChooseColor, Player: 1, Color: Blue})
	wantTurn(t, s, 1, PhasePlay)
	if s.Color != Blue {
		t.Fatalf("color %q", s.Color)
	}
	s = mustApply(t, s, play(1, "blue-1"))
	wantTurn(t, s, 2, PhasePlay)
	mustFail(t, s, Action{Type: ActionChooseColor, Player: 2, Color: Red}, ErrIllegalMove)

	st := DefaultSettings()
	st.StartingWild = StartingWildReturnToDeck
	s = deal(3, st, stacked(3, Wild, "red-2"), 0, seeded(1))
	if s.Top() != "red-2" || s.Phase != PhasePlay {
		t.Fatalf("top %s phase %s", s.Top(), s.Phase)
	}
}
