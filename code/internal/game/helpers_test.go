package game

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

func seeded(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, 1)) }

// table builds a game in progress: seat 0 to act, play going left, dealer
// at the last seat. draw lists the draw pile from the top.
func table(top Card, color Color, draw []Card, hands ...[]Card) State {
	s := State{
		Settings:  DefaultSettings(),
		Direction: 1,
		Phase:     PhasePlay,
		Catchable: NoPlayer,
		Winner:    NoPlayer,
		Dealer:    len(hands) - 1,
		Discard:   []Card{top},
		Color:     color,
		DrawPile:  cloneCards(draw),
	}
	for _, h := range hands {
		s.Players = append(s.Players, Player{Hand: cloneCards(h)})
	}
	return s
}

func cards(c ...Card) []Card { return c }

// many returns n copies of c, to pad a hand or pile.
func many(c Card, n int) []Card {
	out := make([]Card, n)
	for i := range out {
		out[i] = c
	}
	return out
}

func mustApply(t *testing.T, s State, a Action) State {
	t.Helper()
	n, err := Apply(s, a, seeded(7))
	if err != nil {
		t.Fatalf("Apply(%+v): %v", a, err)
	}
	return n
}

func mustFail(t *testing.T, s State, a Action, want error) {
	t.Helper()
	before := s.Clone()
	n, err := Apply(s, a, seeded(7))
	if !errors.Is(err, want) {
		t.Fatalf("Apply(%+v) error = %v, want %v", a, err, want)
	}
	if !equalState(n, before) || !equalState(s, before) {
		t.Fatalf("Apply(%+v) changed the game after refusing it", a)
	}
}

func equalState(a, b State) bool {
	if len(a.Players) != len(b.Players) {
		return false
	}
	for i := range a.Players {
		if !slices.Equal(a.Players[i].Hand, b.Players[i].Hand) || a.Players[i].CalledUno != b.Players[i].CalledUno {
			return false
		}
	}
	return a.Settings == b.Settings && a.Dealer == b.Dealer && a.Turn == b.Turn &&
		a.Direction == b.Direction && a.Phase == b.Phase && a.Color == b.Color &&
		a.Drawn == b.Drawn && a.Catchable == b.Catchable && a.Winner == b.Winner &&
		slices.Equal(a.DrawPile, b.DrawPile) && slices.Equal(a.Discard, b.Discard) &&
		slices.Equal(a.Scores, b.Scores) &&
		(a.Pending == nil) == (b.Pending == nil) && (a.Pending == nil || *a.Pending == *b.Pending) &&
		(a.Revealed == nil) == (b.Revealed == nil)
}

func play(p int, c Card) Action { return Action{Type: ActionPlay, Player: p, Card: c} }
func playWild(p int, c Card, k Color) Action {
	return Action{Type: ActionPlay, Player: p, Card: c, Color: k}
}
func act(t ActionType, p int) Action { return Action{Type: t, Player: p} }

func wantTurn(t *testing.T, s State, turn int, phase Phase) {
	t.Helper()
	if s.Turn != turn || s.Phase != phase {
		t.Fatalf("turn %d phase %q, want turn %d phase %q", s.Turn, s.Phase, turn, phase)
	}
}

func wantHand(t *testing.T, s State, p, n int) {
	t.Helper()
	if got := len(s.Players[p].Hand); got != n {
		t.Fatalf("seat %d holds %d cards, want %d", p, got, n)
	}
}
