package game

import (
	"encoding/json"
	"slices"
	"testing"
)

// REQ-009-AC2: a card that matches the color, number or symbol, or a Wild,
// is accepted.
// REQ-002-AC3: a card the rules do not allow is refused with a reason and
// the game does not change.
func TestOnlyMatchingCardsAndWildsCanBePlayed(t *testing.T) {
	hand := cards("red-2", "blue-7", "blue-skip", "green-3", Wild, WildDrawFour, "yellow-1")
	s := table("red-7", Red, many("green-5", 5), hand, many("red-1", 5), many("red-1", 5))
	for _, a := range []Action{
		play(0, "red-2"), play(0, "blue-7"), playWild(0, Wild, Green), playWild(0, WildDrawFour, Red),
	} {
		if _, err := Apply(s, a, seeded(1)); err != nil {
			t.Errorf("%s refused: %v", a.Card, err)
		}
	}
	mustFail(t, s, play(0, "green-3"), ErrIllegalMove)
	mustFail(t, s, play(0, "blue-skip"), ErrIllegalMove)
	mustFail(t, s, play(0, "yellow-9"), ErrIllegalMove) // not held

	_, err := Apply(s, play(0, "green-3"), seeded(1))
	if err == nil || err.Error() == ErrIllegalMove.Error() {
		t.Fatalf("refusal should carry a reason: %v", err)
	}

	// Symbol match on an action card.
	s = table("red-skip", Red, nil, cards("blue-skip", "blue-1"), many("red-1", 2))
	n := mustApply(t, s, play(0, "blue-skip"))
	if n.Color != Blue {
		t.Fatalf("color %q", n.Color)
	}
	if got := s.Playable(0); !slices.Equal(got, cards("blue-skip")) {
		t.Fatalf("playable %v", got)
	}
	if s.Playable(1) != nil {
		t.Fatal("seat 1 should have nothing playable off turn")
	}
}

func TestImpossibleMovesAreRefused(t *testing.T) {
	s := table("red-7", Red, nil, cards("red-2", Wild, "red-3"), many("red-1", 3))
	for _, tc := range []struct {
		name   string
		action Action
		want   error
	}{
		{"a card that does not exist", play(0, "purple-2"), ErrInvalidAction},
		{"a color with a card that is not a Wild", playWild(0, "red-2", Blue), ErrInvalidAction},
		{"a Wild without a color", play(0, Wild), ErrIllegalMove},
		{"a Wild with an unknown color", playWild(0, Wild, "black"), ErrIllegalMove},
		{"an unknown action", Action{Type: "shuffle", Player: 0}, ErrInvalidAction},
		{"a player who is not in the game", play(5, "red-2"), ErrInvalidAction},
		{"a negative player", play(-1, "red-2"), ErrInvalidAction},
		{"keeping a card before drawing one", act(ActionPass, 0), ErrIllegalMove},
		{"accepting when there is no Wild Draw 4", act(ActionAccept, 0), ErrIllegalMove},
		{"challenging when there is no Wild Draw 4", act(ActionChallenge, 0), ErrIllegalMove},
	} {
		t.Run(tc.name, func(t *testing.T) { mustFail(t, s, tc.action, tc.want) })
	}
}

// REQ-002-AC2: playing or drawing out of turn is refused and the game does
// not change.
func TestPlayersCannotMoveOutOfTurn(t *testing.T) {
	s := table("red-7", Red, many("green-5", 3), many("red-1", 3), many("red-2", 3), many("red-3", 3))
	mustFail(t, s, play(1, "red-2"), ErrNotYourTurn)
	mustFail(t, s, act(ActionDraw, 2), ErrNotYourTurn)
	mustFail(t, s, act(ActionPass, 1), ErrNotYourTurn)
}

// REQ-009-AC3: the player draws one card, whether or not they could have
// played, and may play only that card if it can be played.
func TestPlayerDrawsOneCardAndMayPlayOnlyThatCard(t *testing.T) {
	// Could have played, draws a playable card anyway.
	s := table("red-7", Red, cards("red-9", "green-1"), cards("red-2", "blue-4"), many("red-1", 3), many("red-1", 3))
	s = mustApply(t, s, act(ActionDraw, 0))
	wantHand(t, s, 0, 3)
	wantTurn(t, s, 0, PhaseDrawn)
	if !slices.Equal(s.Playable(0), cards("red-9")) {
		t.Fatalf("playable %v", s.Playable(0))
	}
	mustFail(t, s, play(0, "red-2"), ErrIllegalMove)
	mustFail(t, s, act(ActionDraw, 0), ErrIllegalMove)
	played := mustApply(t, s, play(0, "red-9"))
	wantTurn(t, played, 1, PhasePlay)
	passed := mustApply(t, s, act(ActionPass, 0))
	wantTurn(t, passed, 1, PhasePlay)
	wantHand(t, passed, 0, 3)

	// Draws a card that cannot be played: the turn ends.
	s = table("red-7", Red, cards("green-1"), cards("blue-4"), many("red-1", 3))
	s = mustApply(t, s, act(ActionDraw, 0))
	wantHand(t, s, 0, 2)
	wantTurn(t, s, 1, PhasePlay)
}

// REQ-009-AC4: the next player draws 2 and misses their turn.
func TestDraw2MakesTheNextPlayerDrawTwoAndMissTheirTurn(t *testing.T) {
	s := table("red-7", Red, many("green-5", 4), cards("red-draw-2", "blue-1", "blue-2"), many("red-1", 3), many("red-1", 3))
	s = mustApply(t, s, play(0, "red-draw-2"))
	wantHand(t, s, 1, 5)
	wantTurn(t, s, 2, PhasePlay)
}

// REQ-009-AC5: with three or more players, Reverse changes direction.
func TestReverseChangesTheDirectionOfPlay(t *testing.T) {
	s := table("red-7", Red, nil, cards("red-reverse", "blue-1"), many("red-1", 3), many("red-1", 3), many("red-1", 3))
	s.Turn = 1
	s.Players[1].Hand = cards("red-reverse", "blue-1")
	s = mustApply(t, s, play(1, "red-reverse"))
	if s.Direction != -1 {
		t.Fatal("direction did not change")
	}
	wantTurn(t, s, 0, PhasePlay)
	s.Players[0].Hand = cards("red-reverse", "blue-1", "blue-2")
	s = mustApply(t, s, play(0, "red-reverse"))
	wantTurn(t, s, 1, PhasePlay)
}

// REQ-009-AC6: the next player misses their turn.
func TestSkipMakesTheNextPlayerMissTheirTurn(t *testing.T) {
	s := table("red-7", Red, nil, cards("red-skip", "blue-1"), many("red-1", 3), many("red-1", 3))
	s.Turn, s.Players[2].Hand = 2, cards("red-skip", "blue-1")
	s = mustApply(t, s, play(2, "red-skip"))
	wantTurn(t, s, 1, PhasePlay)
}

// REQ-009-AC7: the player chooses the color, which may be the current one.
func TestWildLetsThePlayerChooseAnyColor(t *testing.T) {
	s := table("red-7", Red, nil, cards(Wild, "blue-1"), many("red-1", 3), many("red-1", 3))
	for _, k := range Colors {
		n := mustApply(t, s, playWild(0, Wild, k))
		if n.Color != k || n.Top() != Wild {
			t.Fatalf("color %q top %s", n.Color, n.Top())
		}
		wantTurn(t, n, 1, PhasePlay)
	}
}

// REQ-009-AC8: when accepted, the next player draws 4 and misses their turn.
// REQ-009-AC28: a player holding the color in play may still play it, and
// the next player can challenge.
func TestAcceptedWildDraw4MakesTheNextPlayerDrawFour(t *testing.T) {
	s := table("red-7", Red, many("green-5", 6), cards(WildDrawFour, "red-1", "blue-1"), many("red-1", 3), many("red-1", 3))
	if !s.HoldsColor(0) {
		t.Fatal("seat 0 holds red")
	}
	s = mustApply(t, s, playWild(0, WildDrawFour, Blue))
	wantTurn(t, s, 1, PhaseChallenge)
	if s.Color != Blue {
		t.Fatalf("color %q", s.Color)
	}
	mustFail(t, s, play(1, "red-1"), ErrIllegalMove)
	mustFail(t, s, act(ActionDraw, 1), ErrIllegalMove)
	mustFail(t, s, act(ActionAccept, 2), ErrNotYourTurn)
	s = mustApply(t, s, act(ActionAccept, 1))
	wantHand(t, s, 1, 7)
	wantTurn(t, s, 2, PhasePlay)
	if s.Pending != nil {
		t.Fatal("pending left over")
	}
}

// REQ-009-AC9: the player held a card of the color in play before it, so the
// player who played it draws 4.
// REQ-009-AC11: only the challenger is shown that player's hand.
// REQ-009-AC25: the chosen color stays and the challenger takes a normal
// turn.
func TestRightChallengeMakesTheOtherPlayerDrawFour(t *testing.T) {
	s := table("red-7", Red, many("green-5", 8), cards(WildDrawFour, "red-1", "blue-1"), many("red-1", 3), many("red-1", 3))
	s = mustApply(t, s, playWild(0, WildDrawFour, Blue))
	s = mustApply(t, s, act(ActionChallenge, 1))
	wantHand(t, s, 0, 6)
	wantHand(t, s, 1, 3)
	wantTurn(t, s, 1, PhasePlay)
	if s.Color != Blue {
		t.Fatalf("color %q, want blue to stay", s.Color)
	}
	if r := s.Revealed; r == nil || r.To != 1 || r.Of != 0 || !slices.Equal(r.Hand, cards("red-1", "blue-1")) {
		t.Fatalf("revealed %+v", s.Revealed)
	}
	// The reveal lasts until the next action.
	s = mustApply(t, s, act(ActionDraw, 1))
	if s.Revealed != nil {
		t.Fatal("reveal should end with the next action")
	}

	st := DefaultSettings()
	st.AfterChallenge = AfterChallengeChallengerMissesTurn
	s = table("red-7", Red, many("green-5", 8), cards(WildDrawFour, "red-1", "blue-1"), many("red-1", 3), many("red-1", 3))
	s.Settings = st
	s = mustApply(t, s, playWild(0, WildDrawFour, Blue))
	s = mustApply(t, s, act(ActionChallenge, 1))
	wantTurn(t, s, 2, PhasePlay)
}

// REQ-009-AC10: the player held no card of that color, so the challenger
// draws 6 and misses their turn.
// REQ-009-AC11: the challenger sees the hand.
func TestWrongChallengeMakesTheChallengerDrawSix(t *testing.T) {
	// A matching number in another color is fine.
	s := table("red-7", Red, many("green-5", 8), cards(WildDrawFour, "blue-7", "green-1"), many("red-1", 3), many("red-1", 3))
	if s.HoldsColor(0) {
		t.Fatal("seat 0 holds no red")
	}
	s = mustApply(t, s, playWild(0, WildDrawFour, Green))
	s = mustApply(t, s, act(ActionChallenge, 1))
	wantHand(t, s, 0, 2)
	wantHand(t, s, 1, 9)
	wantTurn(t, s, 2, PhasePlay)
	if r := s.Revealed; r == nil || r.To != 1 || r.Of != 0 {
		t.Fatalf("revealed %+v", s.Revealed)
	}
}

// REQ-009-AC12: with two players, Reverse, Skip, Draw 2 and an accepted Wild
// Draw 4 let the same player go again.
func TestActionCardsGiveAnotherTurnWithTwoPlayers(t *testing.T) {
	for name, c := range map[string]Card{
		"Reverse": "red-reverse", "Skip": "red-skip", "Draw 2": "red-draw-2", "accepted Wild Draw 4": WildDrawFour,
	} {
		t.Run(name, func(t *testing.T) {
			s := table("red-7", Red, many("green-5", 6), cards(c, "blue-1", "blue-2"), many("red-1", 3))
			a := play(0, c)
			if c.IsWild() {
				a.Color = Blue
			}
			s = mustApply(t, s, a)
			if c == WildDrawFour {
				s = mustApply(t, s, act(ActionAccept, 1))
			}
			wantTurn(t, s, 0, PhasePlay)
			if s.Direction != 1 {
				t.Fatal("direction changed with two players")
			}
		})
	}
}

// REQ-009-AC9, AC10, AC25: challenges in a game of two.
func TestChallengeWithTwoPlayersPassesTheTurnCorrectly(t *testing.T) {
	t.Run("a right challenge gives the challenger a normal turn", func(t *testing.T) {
		s := table("red-7", Red, many("green-5", 8), cards(WildDrawFour, "red-1", "blue-1"), many("red-1", 3))
		s = mustApply(t, s, playWild(0, WildDrawFour, Blue))
		s = mustApply(t, s, act(ActionChallenge, 1))
		wantHand(t, s, 0, 6)
		wantTurn(t, s, 1, PhasePlay)
	})
	t.Run("a wrong challenge gives the other player another turn", func(t *testing.T) {
		s := table("red-7", Red, many("green-5", 8), cards(WildDrawFour, "green-1", "blue-1"), many("red-1", 3))
		s = mustApply(t, s, playWild(0, WildDrawFour, Blue))
		s = mustApply(t, s, act(ActionChallenge, 1))
		wantHand(t, s, 1, 9)
		wantTurn(t, s, 0, PhasePlay)
	})
}

// REQ-009-AC13: a player with one card who has not called UNO draws 4 when
// caught before the next player draws or plays.
func TestPlayerWhoForgotUnoDrawsFourWhenCaught(t *testing.T) {
	s := table("red-7", Red, many("green-5", 8), cards("red-1", "blue-1"), many("red-2", 3), many("red-3", 3))
	s = mustApply(t, s, play(0, "red-1"))
	if s.Catchable != 0 {
		t.Fatalf("catchable %d", s.Catchable)
	}
	mustFail(t, s, Action{Type: ActionCatch, Player: 0, Target: 0}, ErrIllegalMove)
	mustFail(t, s, Action{Type: ActionCatch, Player: 2, Target: 1}, ErrIllegalMove)
	mustFail(t, s, Action{Type: ActionCatch, Player: 2, Target: 9}, ErrInvalidAction)
	caught := mustApply(t, s, Action{Type: ActionCatch, Player: 2, Target: 0})
	wantHand(t, caught, 0, 5)
	if caught.Catchable != NoPlayer {
		t.Fatal("still catchable")
	}
	wantTurn(t, caught, 1, PhasePlay) // the turn does not change

	// Once the next player plays, it is too late.
	late := mustApply(t, s, play(1, "red-2"))
	if late.Catchable != NoPlayer {
		t.Fatal("still catchable after the next player played")
	}
	mustFail(t, late, Action{Type: ActionCatch, Player: 2, Target: 0}, ErrIllegalMove)

	// REQ-009-AC32: after a Draw 2, the skipped player's draw does not close
	// the window; the following player's turn does.
	s = table("red-7", Red, many("green-5", 8), cards("red-draw-2", "blue-1"), many("red-2", 3), many("red-3", 3))
	s = mustApply(t, s, play(0, "red-draw-2"))
	if s.Catchable != 0 {
		t.Fatalf("catchable %d after Draw 2", s.Catchable)
	}
	s = mustApply(t, s, act(ActionDraw, 2))
	if s.Catchable != NoPlayer {
		t.Fatal("still catchable after seat 2 drew")
	}
}

// REQ-009-AC13: catching ends as soon as the next player draws, not only when
// they play.
func TestCatchingIsTooLateOnceTheNextPlayerDraws(t *testing.T) {
	s := table("red-7", Red, many("green-5", 8), cards("red-1", "blue-1"), many("red-2", 3), many("red-3", 3))
	s = mustApply(t, s, play(0, "red-1"))
	s = mustApply(t, s, act(ActionDraw, 1))
	mustFail(t, s, Action{Type: ActionCatch, Player: 2, Target: 0}, ErrIllegalMove)
	wantHand(t, s, 0, 1)
}

// REQ-009-AC14: a player who forgot to call can call before being caught.
func TestCallingUnoInTimeAvoidsThePenalty(t *testing.T) {
	// On time: before playing the second-to-last card.
	s := table("red-7", Red, many("green-5", 8), cards("red-1", "blue-1"), many("red-2", 3), many("red-3", 3))
	if !s.CanCallUno(0) || s.CanCallUno(1) {
		t.Fatal("only seat 0 may call")
	}
	mustFail(t, s, act(ActionCallUno, 1), ErrIllegalMove)
	s = mustApply(t, s, act(ActionCallUno, 0))
	mustFail(t, s, act(ActionCallUno, 0), ErrIllegalMove)
	s = mustApply(t, s, play(0, "red-1"))
	if s.Catchable != NoPlayer {
		t.Fatal("called in time, but catchable")
	}

	// Late, out of turn, before anyone catches them.
	s = table("red-7", Red, many("green-5", 8), cards("red-1", "blue-1"), many("red-2", 3), many("red-3", 3))
	s = mustApply(t, s, play(0, "red-1"))
	s = mustApply(t, s, act(ActionCallUno, 0))
	if s.Catchable != NoPlayer {
		t.Fatal("late call should end the risk")
	}
	mustFail(t, s, Action{Type: ActionCatch, Player: 1, Target: 0}, ErrIllegalMove)
	wantHand(t, s, 0, 1)

	// Drawing clears an earlier call.
	s = table("red-7", Red, many("green-5", 8), cards("blue-1", "blue-2"), many("red-2", 3))
	s = mustApply(t, s, act(ActionCallUno, 0))
	s = mustApply(t, s, act(ActionDraw, 0))
	if s.Players[0].CalledUno {
		t.Fatal("call should not survive a draw")
	}
}

// REQ-009-AC19: when the draw pile is empty, the discard pile except its top
// card is shuffled into a new draw pile.
func TestEmptyDrawPileIsRefilledFromTheDiscardPile(t *testing.T) {
	s := table("red-7", Red, nil, cards("blue-1", "blue-2"), many("red-2", 3))
	s.Discard = cards("green-1", "green-2", "yellow-3", "red-7")
	s = mustApply(t, s, act(ActionDraw, 0))
	wantHand(t, s, 0, 3)
	if !slices.Equal(s.Discard, cards("red-7")) || len(s.DrawPile) != 2 {
		t.Fatalf("discard %v draw %v", s.Discard, s.DrawPile)
	}
	all := append(cloneCards(s.DrawPile), s.Players[0].Hand[2])
	slices.Sort(all)
	if !slices.Equal(all, cards("green-1", "green-2", "yellow-3")) {
		t.Fatalf("reshuffled cards %v", all)
	}
}

// REQ-009-AC26: with too few cards left, the player draws what is available
// and play moves on.
func TestPlayerDrawsWhatIsLeftWhenCardsRunOut(t *testing.T) {
	s := table("red-7", Red, cards("blue-9"), cards(WildDrawFour, "blue-1", "blue-2"), many("red-2", 3), many("red-3", 3))
	s = mustApply(t, s, playWild(0, WildDrawFour, Blue))
	s = mustApply(t, s, act(ActionAccept, 1))
	wantHand(t, s, 1, 5) // blue-9, then red-7 from the reshuffle; the Wild Draw 4 stays on top
	wantTurn(t, s, 2, PhasePlay)

	// Nothing at all to draw: the turn moves on.
	s = table("red-7", Red, nil, cards("blue-1"), many("red-2", 3), many("red-3", 3))
	s = mustApply(t, s, act(ActionDraw, 0))
	wantHand(t, s, 0, 1)
	wantTurn(t, s, 1, PhasePlay)
}

// REQ-002-AC5, REQ-009-AC21: playing the last card ends the game; the
// winner scores the cards in the other hands and the others score 0.
func TestLastCardEndsTheGameAndTheWinnerScoresTheOtherHands(t *testing.T) {
	s := table("red-7", Red, many("green-5", 4),
		cards("red-1"),
		cards("red-9", "blue-skip", Wild), // 9 + 20 + 50
		cards("green-draw-2", "yellow-reverse", WildDrawFour, "blue-0")) // 20 + 20 + 50 + 0
	s = mustApply(t, s, play(0, "red-1"))
	if s.Phase != PhaseFinished || s.Winner != 0 {
		t.Fatalf("phase %s winner %d", s.Phase, s.Winner)
	}
	if !slices.Equal(s.Scores, []int{169, 0, 0}) {
		t.Fatalf("scores %v", s.Scores)
	}
	mustFail(t, s, act(ActionDraw, 1), ErrGameOver)
	mustFail(t, s, act(ActionCallUno, 1), ErrGameOver)
	if s.CanCallUno(0) {
		t.Fatal("no calls after the end")
	}
}

// REQ-009-AC20: a Draw 2 or Wild Draw 4 played as the last card makes the
// next player draw before scoring.
func TestDrawCardPlayedLastAddsToTheScore(t *testing.T) {
	s := table("red-7", Red, cards("blue-3", "green-4", "red-5", "yellow-6"), cards("red-draw-2"), cards("red-1"), cards("red-2"))
	s = mustApply(t, s, play(0, "red-draw-2"))
	wantHand(t, s, 1, 3)
	if !slices.Equal(s.Scores, []int{1 + 3 + 4 + 2, 0, 0}) {
		t.Fatalf("scores %v", s.Scores)
	}

	s = table("red-7", Red, cards("blue-3", "green-4", "red-5", "yellow-6"), cards(WildDrawFour), cards("red-1"), cards("red-2"))
	s = mustApply(t, s, playWild(0, WildDrawFour, Red))
	wantHand(t, s, 1, 5)
	if s.Phase != PhaseFinished || !slices.Equal(s.Scores, []int{1 + 3 + 4 + 5 + 6 + 2, 0, 0}) {
		t.Fatalf("phase %s scores %v", s.Phase, s.Scores)
	}
}

// Apply never changes the state it is given, even when it succeeds.
func TestMoveLeavesThePreviousStateUntouched(t *testing.T) {
	s := table("red-7", Red, many("green-5", 4), cards("red-draw-2", "red-1", "blue-1"), many("red-2", 3), many("red-3", 3))
	before := s.Clone()
	_ = mustApply(t, s, play(0, "red-draw-2"))
	if !equalState(s, before) {
		t.Fatal("input state changed")
	}
}

// The state survives a JSON round trip, so it can be saved.
func TestSavedGameLoadsBackTheSame(t *testing.T) {
	s := table("red-7", Red, many("green-5", 8), cards(WildDrawFour, "red-1", "blue-1"), many("red-1", 3), many("red-1", 3))
	s = mustApply(t, s, playWild(0, WildDrawFour, Blue))
	s = mustApply(t, s, act(ActionChallenge, 1))
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var back State
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if !equalState(s, back) || back.Revealed == nil || !slices.Equal(back.Revealed.Hand, s.Revealed.Hand) {
		t.Fatalf("round trip changed the state:\n%s", raw)
	}
}

// Random legal games never lose or invent cards, and always end or keep a
// valid turn.
func TestHundredsOfRandomGamesEndWithoutLosingACard(t *testing.T) {
	for seed := range uint64(300) {
		rnd := seeded(seed)
		n := 2 + int(seed%9)
		s, err := New(n, DefaultSettings(), rnd)
		if err != nil {
			t.Fatal(err)
		}
		for step := 0; s.Phase != PhaseFinished; step++ {
			if step > 5000 {
				t.Fatalf("seed %d: game did not end", seed)
			}
			a := randomAction(s, rnd.IntN)
			next, err := Apply(s, a, rnd)
			if err != nil {
				t.Fatalf("seed %d step %d: %+v refused: %v", seed, step, a, err)
			}
			s = next
			if s.CardCount() != DeckSize {
				t.Fatalf("seed %d step %d: %d cards", seed, step, s.CardCount())
			}
			if s.Turn < 0 || s.Turn >= n {
				t.Fatalf("seed %d: turn %d", seed, s.Turn)
			}
		}
		total := 0
		for i, p := range s.Players {
			if i != s.Winner {
				for _, c := range p.Hand {
					total += c.Points()
				}
			}
		}
		if s.Scores[s.Winner] != total || len(s.Players[s.Winner].Hand) != 0 {
			t.Fatalf("seed %d: winner %d scores %v", seed, s.Winner, s.Scores)
		}
	}
}

func randomAction(s State, intn func(int) int) Action {
	p := s.Turn
	if s.Catchable != NoPlayer && intn(2) == 0 {
		return Action{Type: ActionCatch, Player: (s.Catchable + 1) % len(s.Players), Target: s.Catchable}
	}
	if s.CanCallUno(p) && intn(2) == 0 {
		return act(ActionCallUno, p)
	}
	switch s.Phase {
	case PhaseColor:
		return Action{Type: ActionChooseColor, Player: p, Color: Colors[intn(4)]}
	case PhaseChallenge:
		if w := s.Playable(p); len(w) > 0 && intn(3) == 0 {
			return playWild(p, w[0], Colors[intn(4)])
		}
		if s.Pending.LastCard || intn(2) == 0 {
			return act(ActionAccept, p)
		}
		if intn(2) == 0 {
			return act(ActionChallenge, p)
		}
		return act(ActionAccept, p)
	case PhaseDrawn:
		if intn(3) == 0 {
			return act(ActionPass, p)
		}
	}
	options := s.Playable(p)
	if len(options) == 0 || (s.Phase == PhasePlay && intn(6) == 0) {
		return act(ActionDraw, p)
	}
	a := play(p, options[intn(len(options))])
	if a.Card.IsWild() {
		a.Color = Colors[intn(4)]
	}
	return a
}

// REQ-009-AC29: a Wild cancels a Wild Draw 4; nobody draws, the canceller
// chooses the color and play moves on from them.
func TestWildCancelsAWildDraw4(t *testing.T) {
	s := table("red-7", Red, many("green-5", 8), cards(WildDrawFour, "red-1", "blue-1"), cards(Wild, "red-2", "red-3"), many("red-3", 3))
	s = mustApply(t, s, playWild(0, WildDrawFour, Blue))
	if !slices.Equal(s.Playable(1), cards(Wild)) {
		t.Fatalf("playable %v, want only the Wild", s.Playable(1))
	}
	mustFail(t, s, playWild(2, Wild, Green), ErrNotYourTurn)
	s = mustApply(t, s, playWild(1, Wild, Yellow))
	wantHand(t, s, 0, 2)
	wantHand(t, s, 1, 2)
	wantTurn(t, s, 2, PhasePlay)
	if s.Color != Yellow || s.Top() != Wild || s.Pending != nil || len(s.DrawPile) != 8 {
		t.Fatalf("color %q top %s pending %v draw pile %d", s.Color, s.Top(), s.Pending, len(s.DrawPile))
	}

	// The canceller may keep the color, and going out with the Wild wins.
	s = table("red-7", Red, many("green-5", 8), cards(WildDrawFour, "blue-1"), cards(Wild), many("red-3", 3))
	s = mustApply(t, s, playWild(0, WildDrawFour, Blue))
	s = mustApply(t, s, playWild(1, Wild, Blue))
	if s.Phase != PhaseFinished || s.Winner != 1 || s.Scores[1] != 1+9 {
		t.Fatalf("phase %s winner %d scores %v", s.Phase, s.Winner, s.Scores)
	}

	// With two players, play comes back to the player of the Wild Draw 4.
	s = table("red-7", Red, many("green-5", 8), cards(WildDrawFour, "blue-1"), cards(Wild, "red-2"))
	s = mustApply(t, s, playWild(0, WildDrawFour, Blue))
	s = mustApply(t, s, playWild(1, Wild, Green))
	wantTurn(t, s, 0, PhasePlay)
}

// REQ-009-AC30: only a plain Wild can answer a Wild Draw 4.
func TestNoOtherCardCancelsAWildDraw4(t *testing.T) {
	s := table("red-7", Red, many("green-5", 8), cards(WildDrawFour, "red-1", "blue-1"), cards(WildDrawFour, "blue-2", "blue-3"), many("red-3", 3))
	s = mustApply(t, s, playWild(0, WildDrawFour, Blue))
	if s.Playable(1) != nil {
		t.Fatalf("playable %v, want none", s.Playable(1))
	}
	mustFail(t, s, playWild(1, WildDrawFour, Red), ErrIllegalMove)
	mustFail(t, s, play(1, "blue-2"), ErrIllegalMove)
	mustFail(t, s, playWild(1, Wild, Red), ErrIllegalMove) // not held
	_, err := Apply(s, play(1, "blue-2"), seeded(1))
	if err == nil || err.Error() == ErrIllegalMove.Error() {
		t.Fatalf("refusal should carry a reason: %v", err)
	}
}

// REQ-009-AC31: a Wild Draw 4 played as a last card can be cancelled with a
// Wild, or drawn, but not challenged.
func TestWildDraw4PlayedLastCanBeCancelledButNotChallenged(t *testing.T) {
	start := table("red-7", Red, many("green-5", 8), cards(WildDrawFour), cards(Wild, "red-2"), cards("blue-3"))
	s := mustApply(t, start, playWild(0, WildDrawFour, Red))
	wantTurn(t, s, 1, PhaseChallenge)
	if s.Winner != NoPlayer || !s.Pending.LastCard {
		t.Fatalf("winner %d pending %+v", s.Winner, s.Pending)
	}
	mustFail(t, s, act(ActionChallenge, 1), ErrIllegalMove)

	cancelled := mustApply(t, s, playWild(1, Wild, Green))
	wantHand(t, cancelled, 1, 1)
	if cancelled.Phase != PhaseFinished || cancelled.Winner != 0 || !slices.Equal(cancelled.Scores, []int{2 + 3, 0, 0}) {
		t.Fatalf("phase %s winner %d scores %v", cancelled.Phase, cancelled.Winner, cancelled.Scores)
	}

	drawn := mustApply(t, s, act(ActionAccept, 1))
	wantHand(t, drawn, 1, 6)
	if drawn.Phase != PhaseFinished || drawn.Winner != 0 || !slices.Equal(drawn.Scores, []int{50 + 2 + 4*5 + 3, 0, 0}) {
		t.Fatalf("phase %s winner %d scores %v", drawn.Phase, drawn.Winner, drawn.Scores)
	}
}
