package game

import (
	"fmt"
	"slices"
)

// ActionType names an action. The names match the type field of
// POST /api/game/actions in DES-001.
type ActionType string

const (
	ActionPlay        ActionType = "play"
	ActionDraw        ActionType = "draw"
	ActionPass        ActionType = "pass"
	ActionChallenge   ActionType = "challenge"
	ActionAccept      ActionType = "accept"
	ActionChooseColor ActionType = "choose-color"
	ActionCallUno     ActionType = "call-uno"
	ActionCatch       ActionType = "catch"
)

// Action is one player's move.
type Action struct {
	Type ActionType `json:"type"`
	// Player is the acting seat.
	Player int `json:"player"`
	// Card is the card to play.
	Card Card `json:"card,omitempty"`
	// Color is the color chosen for a wild card or a starting Wild.
	Color Color `json:"color,omitempty"`
	// Target is the seat to catch.
	Target int `json:"target,omitempty"`
}

// Apply returns the state after action a. It never changes s: on error it
// returns s unchanged, so a refused move leaves the game as it was. rnd is
// used only when the discard pile must be reshuffled.
func Apply(s State, a Action, rnd Rand) (State, error) {
	if a.Player < 0 || a.Player >= len(s.Players) {
		return s, fmt.Errorf("%w: no seat %d", ErrInvalidAction, a.Player)
	}
	if s.Phase == PhaseFinished {
		return s, ErrGameOver
	}
	n := s.Clone()
	n.Revealed = nil
	var err error
	switch a.Type {
	case ActionPlay:
		err = n.play(a, rnd)
	case ActionDraw:
		err = n.draw(a, rnd)
	case ActionPass:
		err = n.pass(a)
	case ActionChallenge:
		err = n.challenge(a, rnd)
	case ActionAccept:
		err = n.accept(a, rnd)
	case ActionChooseColor:
		err = n.chooseColor(a)
	case ActionCallUno:
		err = n.callUno(a)
	case ActionCatch:
		err = n.catch(a, rnd)
	default:
		err = fmt.Errorf("%w: unknown type %q", ErrInvalidAction, a.Type)
	}
	if err != nil {
		return s, err
	}
	return n, nil
}

// startTurn checks that it is p's turn, in one of the given phases. Acting on
// one's turn closes the window to catch a player who missed calling UNO
// (REQ-009-AC13): a turn starts when the player draws or plays.
func (s *State) startTurn(p int, phases ...Phase) error {
	if p != s.Turn {
		return ErrNotYourTurn
	}
	for _, ph := range phases {
		if s.Phase == ph {
			s.Catchable = NoPlayer
			return nil
		}
	}
	switch s.Phase {
	case PhaseDrawn:
		return illegal("play the card you drew, or pass")
	case PhaseChallenge:
		if s.Settings.NoWildCancel {
			return illegal("challenge or accept the Wild Draw 4 first")
		}
		return illegal("challenge, accept or cancel the Wild Draw 4 first")
	case PhaseColor:
		return illegal("choose the color first")
	default:
		return illegal("you can do that only after drawing a playable card")
	}
}

// endTurn passes play to the next seat.
func (s *State) endTurn(from, steps int) {
	s.Turn = s.next(from, steps)
	s.Phase = PhasePlay
	s.Drawn = ""
}

func (s *State) play(a Action, rnd Rand) error {
	if err := s.startTurn(a.Player, PhasePlay, PhaseDrawn, PhaseChallenge); err != nil {
		return err
	}
	c := a.Card
	if !c.Valid() {
		return fmt.Errorf("%w: unknown card %q", ErrInvalidAction, c)
	}
	if s.Phase == PhaseChallenge && s.Settings.NoWildCancel {
		return illegal("challenge or accept the Wild Draw 4 first") // REQ-013-AC8
	}
	if s.Phase == PhaseChallenge && c != Wild {
		return illegal("only a Wild can cancel a Wild Draw 4; otherwise challenge or accept it")
	}
	if s.Phase == PhaseDrawn && c != s.Drawn {
		return illegal("you may play only the card you drew")
	}
	hand := s.Players[a.Player].Hand
	at := -1
	for i, h := range hand {
		if h == c {
			at = i
			break
		}
	}
	if at < 0 {
		return illegal("you do not hold that card")
	}
	if !s.Matches(c) {
		return illegal("that card does not match the color, number or symbol")
	}
	if c.IsWild() {
		if !a.Color.Valid() {
			return illegal("choose a color for the wild card")
		}
	} else if a.Color != "" {
		return fmt.Errorf("%w: only wild cards take a color", ErrInvalidAction)
	}

	previous := s.Color
	cancelled := s.Pending
	s.Pending = nil
	pl := &s.Players[a.Player]
	pl.Hand = append(hand[:at:at], hand[at+1:]...)
	s.Discard = append(s.Discard, c)
	s.Drawn = ""
	s.Phase = PhasePlay
	if c.IsWild() {
		s.Color = a.Color // REQ-009-AC7: may be the current color
	} else {
		s.Color = c.Color()
	}

	if cancelled != nil && cancelled.LastCard {
		// REQ-009-AC31: the Wild cancels a last-card Wild Draw 4 and leaves
		// the canceller's hand before scoring.
		s.finish(cancelled.Player)
		return nil
	}
	if len(pl.Hand) == 0 {
		// REQ-009-AC20: the next player still draws for a Draw 2 or Wild
		// Draw 4, and those cards count.
		nxt := s.next(a.Player, 1)
		switch c.Value() {
		case ValueDrawTwo:
			s.drawCards(nxt, 2, rnd)
		case ValueWildDrawFour:
			// REQ-009-AC31: a next player holding a Wild may cancel it.
			if !s.Settings.NoWildCancel && slices.Contains(s.Players[nxt].Hand, Wild) {
				s.Pending = &PendingDrawFour{Player: a.Player, PreviousColor: previous, LastCard: true}
				s.Catchable = NoPlayer
				s.endTurn(a.Player, 1)
				s.Phase = PhaseChallenge
				return nil
			}
			s.drawCards(nxt, 4, rnd)
		}
		s.finish(a.Player)
		return nil
	}
	if len(pl.Hand) == 1 && !pl.CalledUno {
		s.Catchable = a.Player
	}

	switch c.Value() {
	case ValueDrawTwo: // REQ-009-AC4
		s.drawCards(s.next(a.Player, 1), 2, rnd)
		s.endTurn(a.Player, 2)
	case ValueSkip: // REQ-009-AC6
		s.endTurn(a.Player, 2)
	case ValueReverse:
		if len(s.Players) == 2 { // REQ-009-AC12: acts as a Skip
			s.endTurn(a.Player, 2)
		} else { // REQ-009-AC5
			s.Direction = -s.Direction
			s.endTurn(a.Player, 1)
		}
	case ValueWildDrawFour: // REQ-009-AC8, AC28: always accepted, may be challenged
		s.Pending = &PendingDrawFour{Player: a.Player, PreviousColor: previous}
		s.endTurn(a.Player, 1)
		s.Phase = PhaseChallenge
	default:
		s.endTurn(a.Player, 1)
	}
	return nil
}

// draw: REQ-009-AC3. The player draws one card, whether or not they could
// have played, and may play only that card.
func (s *State) draw(a Action, rnd Rand) error {
	if err := s.startTurn(a.Player, PhasePlay); err != nil {
		return err
	}
	got := s.drawCards(a.Player, 1, rnd)
	if len(got) == 1 && s.Matches(got[0]) {
		s.Phase = PhaseDrawn
		s.Drawn = got[0]
		return nil
	}
	s.endTurn(a.Player, 1)
	return nil
}

func (s *State) pass(a Action) error {
	if err := s.startTurn(a.Player, PhaseDrawn); err != nil {
		return err
	}
	s.endTurn(a.Player, 1)
	return nil
}

// accept: REQ-009-AC8. The player draws 4 and misses their turn.
func (s *State) accept(a Action, rnd Rand) error {
	if err := s.startTurn(a.Player, PhaseChallenge); err != nil {
		return err
	}
	last := s.Pending.LastCard
	by := s.Pending.Player
	s.Pending = nil
	s.drawCards(a.Player, 4, rnd)
	if last {
		s.finish(by) // REQ-009-AC20, AC31
		return nil
	}
	s.endTurn(a.Player, 1)
	return nil
}

// challenge: REQ-009-AC9, AC10, AC11, AC25.
func (s *State) challenge(a Action, rnd Rand) error {
	if err := s.startTurn(a.Player, PhaseChallenge); err != nil {
		return err
	}
	if s.Pending.LastCard {
		return illegal("a Wild Draw 4 played as a last card cannot be challenged")
	}
	by := s.Pending.Player
	s.Revealed = &Reveal{To: a.Player, Of: by, Hand: cloneCards(s.Players[by].Hand)}
	guilty := holds(s.Players[by].Hand, s.Pending.PreviousColor)
	s.Pending = nil
	if guilty {
		s.drawCards(by, 4, rnd)
		if s.Settings.AfterChallenge == AfterChallengeChallengerPlays {
			s.endTurn(a.Player, 0)
		} else {
			s.endTurn(a.Player, 1)
		}
		return nil
	}
	s.drawCards(a.Player, 6, rnd)
	s.endTurn(a.Player, 1)
	return nil
}

// chooseColor: REQ-009-AC22. The first player picks the color for a starting
// Wild, then takes their turn.
func (s *State) chooseColor(a Action) error {
	if err := s.startTurn(a.Player, PhaseColor); err != nil {
		return err
	}
	if !a.Color.Valid() {
		return illegal("choose red, yellow, green or blue")
	}
	s.Color = a.Color
	s.Phase = PhasePlay
	return nil
}

// callUno: REQ-009-AC14.
func (s *State) callUno(a Action) error {
	if !s.CanCallUno(a.Player) {
		return illegal("you can call UNO only before playing your second-to-last card, or when you have one card and have not called")
	}
	s.Players[a.Player].CalledUno = true
	if s.Catchable == a.Player {
		s.Catchable = NoPlayer
	}
	return nil
}

// catch: REQ-009-AC13. The caught player draws 4.
func (s *State) catch(a Action, rnd Rand) error {
	if a.Target < 0 || a.Target >= len(s.Players) {
		return fmt.Errorf("%w: no seat %d", ErrInvalidAction, a.Target)
	}
	if a.Target == a.Player || a.Target != s.Catchable {
		return illegal("that player cannot be caught")
	}
	s.drawCards(a.Target, 4, rnd)
	s.Catchable = NoPlayer
	return nil
}

// finish ends the game and scores it (REQ-009-AC21).
func (s *State) finish(winner int) {
	s.Phase = PhaseFinished
	s.Winner = winner
	s.Catchable = NoPlayer
	s.Pending = nil
	s.Scores = make([]int, len(s.Players))
	for i, p := range s.Players {
		if i == winner {
			continue
		}
		for _, c := range p.Hand {
			s.Scores[winner] += c.Points()
		}
	}
}
