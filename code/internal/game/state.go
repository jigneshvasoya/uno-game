package game

import "fmt"

// NoPlayer marks an empty player field, such as Catchable or Winner.
const NoPlayer = -1

// MinPlayers and MaxPlayers bound the number of seats.
const (
	MinPlayers = 2
	MaxPlayers = 10
)

// Phase says what the game is waiting for. The names match the waitingFor
// field of the table view in DES-001.
type Phase string

const (
	// PhasePlay: the player whose turn it is plays or draws.
	PhasePlay Phase = "play"
	// PhaseDrawn: the player drew a playable card and plays it or passes.
	PhaseDrawn Phase = "drawn"
	// PhaseChallenge: the player must challenge or accept a Wild Draw 4.
	PhaseChallenge Phase = "challenge"
	// PhaseColor: the first player chooses the color for a starting Wild.
	PhaseColor Phase = "color"
	// PhaseFinished: someone played their last card.
	PhaseFinished Phase = "finished"
)

// State is one game, from the deal to the end of the round. Players are
// identified by seat: index 0 to len(Players)-1. The next seat (index + 1) is
// to a player's left. State is plain data, so it can be saved as JSON.
type State struct {
	Settings Settings `json:"settings"`
	Players  []Player `json:"players"`
	Dealer   int      `json:"dealer"`
	// Turn is the seat that must act next.
	Turn int `json:"turn"`
	// Direction is 1 when play goes left, -1 when it goes right.
	Direction int   `json:"direction"`
	Phase     Phase `json:"phase"`
	// DrawPile is face down; its first card is the top.
	DrawPile []Card `json:"drawPile"`
	// Discard is face up; its last card is the top.
	Discard []Card `json:"discard"`
	// Color is the color in play. It is empty only while a starting Wild
	// waits for its color.
	Color Color `json:"color"`
	// Drawn is the card drawn this turn, during PhaseDrawn.
	Drawn Card `json:"drawn,omitempty"`
	// Pending is the Wild Draw 4 waiting for an answer, during PhaseChallenge.
	Pending *PendingDrawFour `json:"pending,omitempty"`
	// Catchable is the seat that has one card, has not called UNO, and can
	// still be caught; or NoPlayer.
	Catchable int `json:"catchable"`
	// Revealed is the hand shown to a challenger. It lasts until the next
	// action.
	Revealed *Reveal `json:"revealed,omitempty"`
	// Winner is the seat that went out, or NoPlayer.
	Winner int `json:"winner"`
	// Scores has one entry per seat once the game is finished.
	Scores []int `json:"scores,omitempty"`
}

// Player is one seat's hand.
type Player struct {
	Hand []Card `json:"hand"`
	// CalledUno is set when the player calls UNO, and cleared when they
	// draw.
	CalledUno bool `json:"calledUno"`
}

// PendingDrawFour records a Wild Draw 4 that the next player has not yet
// answered.
type PendingDrawFour struct {
	Player        int   `json:"player"`
	PreviousColor Color `json:"previousColor"`
	// LastCard is set when the Wild Draw 4 was the player's last card. It
	// cannot be challenged, and the game ends once it is answered
	// (REQ-009-AC31).
	LastCard bool `json:"lastCard,omitempty"`
}

// Reveal is a hand shown to one player only (REQ-009-AC11).
type Reveal struct {
	To   int    `json:"to"`
	Of   int    `json:"of"`
	Hand []Card `json:"hand"`
}

// New deals a game for the given number of players: it picks the dealer at
// random, deals 7 cards each, turns up the first card and applies its effect.
func New(players int, settings Settings, rnd Rand) (State, error) {
	if players < MinPlayers || players > MaxPlayers {
		return State{}, fmt.Errorf("%w: %d players, need %d to %d", ErrInvalidSetup, players, MinPlayers, MaxPlayers)
	}
	if err := settings.Validate(); err != nil {
		return State{}, err
	}
	deck := NewDeck()
	Shuffle(deck, rnd)
	dealer := rnd.IntN(players) // REQ-009-AC27
	return deal(players, settings, deck, dealer, rnd), nil
}

// deal starts a game from a shuffled deck, whose first card is the top.
func deal(players int, settings Settings, deck []Card, dealer int, rnd Rand) State {
	s := State{
		Settings:  settings,
		Players:   make([]Player, players),
		Dealer:    dealer,
		Direction: 1,
		Phase:     PhasePlay,
		Catchable: NoPlayer,
		Winner:    NoPlayer,
		DrawPile:  deck,
	}

	// Deal one card at a time, starting to the dealer's left.
	for range 7 {
		for i := 1; i <= players; i++ {
			p := s.next(s.Dealer, i)
			s.Players[p].Hand = append(s.Players[p].Hand, s.DrawPile[0])
			s.DrawPile = s.DrawPile[1:]
		}
	}

	// Turn up the first card. A Wild Draw 4, and a Wild if the settings say
	// so, goes back into the deck and another is turned up.
	var top Card
	for {
		top = s.DrawPile[0]
		s.DrawPile = s.DrawPile[1:]
		if top == WildDrawFour || (top == Wild && settings.StartingWild == StartingWildReturnToDeck) {
			i := rnd.IntN(len(s.DrawPile) + 1)
			s.DrawPile = append(s.DrawPile[:i], append([]Card{top}, s.DrawPile[i:]...)...)
			continue
		}
		break
	}
	s.Discard = []Card{top}
	s.Color = top.Color()

	first := s.next(s.Dealer, 1)
	s.Turn = first
	switch top.Value() {
	case ValueDrawTwo:
		s.drawCards(first, 2, rnd)
		if settings.StartingDrawTwo == StartingDrawTwoMissTurn {
			s.Turn = s.next(s.Dealer, 2)
		}
	case ValueReverse:
		if players == 2 {
			if settings.TwoPlayerStartingReverse == TwoPlayerReverseAsSkip {
				s.Turn = s.Dealer
			}
		} else {
			s.Direction = -1
			s.Turn = s.next(s.Dealer, 1)
		}
	case ValueSkip:
		s.Turn = s.next(s.Dealer, 2)
	case ValueWild:
		s.Phase = PhaseColor
	}
	return s
}

// Clone returns a deep copy of s.
func (s State) Clone() State {
	c := s
	c.Players = make([]Player, len(s.Players))
	for i, p := range s.Players {
		c.Players[i] = Player{Hand: cloneCards(p.Hand), CalledUno: p.CalledUno}
	}
	c.DrawPile = cloneCards(s.DrawPile)
	c.Discard = cloneCards(s.Discard)
	if s.Pending != nil {
		p := *s.Pending
		c.Pending = &p
	}
	if s.Revealed != nil {
		r := *s.Revealed
		r.Hand = cloneCards(r.Hand)
		c.Revealed = &r
	}
	if s.Scores != nil {
		c.Scores = append([]int(nil), s.Scores...)
	}
	return c
}

func cloneCards(c []Card) []Card {
	if c == nil {
		return nil
	}
	return append([]Card(nil), c...)
}

// Top returns the top card of the discard pile.
func (s State) Top() Card {
	if len(s.Discard) == 0 {
		return ""
	}
	return s.Discard[len(s.Discard)-1]
}

// Matches reports whether c may be played on the discard pile: it is wild,
// or matches the color in play, or the number or symbol of the top card
// (REQ-009-AC2).
func (s State) Matches(c Card) bool {
	return c.IsWild() || c.Color() == s.Color || c.Value() == s.Top().Value()
}

// Playable returns the distinct cards seat p may play now, in hand order.
func (s State) Playable(p int) []Card {
	if p != s.Turn || p < 0 || p >= len(s.Players) {
		return nil
	}
	var out []Card
	switch s.Phase {
	case PhasePlay:
		seen := map[Card]bool{}
		for _, c := range s.Players[p].Hand {
			if !seen[c] && s.Matches(c) {
				seen[c] = true
				out = append(out, c)
			}
		}
	case PhaseDrawn:
		out = []Card{s.Drawn}
	case PhaseChallenge:
		// Only a plain Wild can answer a Wild Draw 4 (REQ-009-AC29, AC30),
		// unless that house rule is off (REQ-013-AC8).
		if s.Settings.NoWildCancel {
			return nil
		}
		for _, c := range s.Players[p].Hand {
			if c == Wild {
				return []Card{Wild}
			}
		}
	}
	return out
}

// CanCallUno reports whether seat p may call UNO now: before playing their
// second-to-last card on their turn, or with one card left if they have not
// called yet (REQ-009-AC14).
func (s State) CanCallUno(p int) bool {
	if s.Phase == PhaseFinished || p < 0 || p >= len(s.Players) {
		return false
	}
	pl := s.Players[p]
	if pl.CalledUno {
		return false
	}
	switch len(pl.Hand) {
	case 1:
		return true
	case 2:
		return p == s.Turn && (s.Phase == PhasePlay || s.Phase == PhaseDrawn)
	}
	return false
}

// HoldsColor reports whether seat p holds a card of the color in play, so a
// Wild Draw 4 they play could be challenged successfully.
func (s State) HoldsColor(p int) bool {
	if p < 0 || p >= len(s.Players) {
		return false
	}
	return holds(s.Players[p].Hand, s.Color)
}

func holds(hand []Card, k Color) bool {
	if k == "" {
		return false
	}
	for _, c := range hand {
		if c.Color() == k {
			return true
		}
	}
	return false
}

// CardCount returns the number of cards in every hand and pile. It is always
// DeckSize.
func (s State) CardCount() int {
	n := len(s.DrawPile) + len(s.Discard)
	for _, p := range s.Players {
		n += len(p.Hand)
	}
	return n
}

// next returns the seat steps places from seat from, in the direction of
// play.
func (s *State) next(from, steps int) int {
	n := len(s.Players)
	return ((from+steps*s.Direction)%n + n) % n
}

// drawCards moves up to k cards from the draw pile to seat p's hand,
// reshuffling the discard pile when the draw pile runs out (REQ-009-AC19).
// If too few cards are left it draws what is available (REQ-009-AC26).
func (s *State) drawCards(p, k int, rnd Rand) []Card {
	var got []Card
	for range k {
		if len(s.DrawPile) == 0 {
			s.reshuffle(rnd)
		}
		if len(s.DrawPile) == 0 {
			break
		}
		got = append(got, s.DrawPile[0])
		s.DrawPile = s.DrawPile[1:]
	}
	if len(got) > 0 {
		pl := &s.Players[p]
		pl.Hand = append(pl.Hand, got...)
		pl.CalledUno = false
		if s.Catchable == p {
			s.Catchable = NoPlayer
		}
	}
	return got
}

// reshuffle turns the discard pile, except its top card, into a new draw
// pile.
func (s *State) reshuffle(rnd Rand) {
	if len(s.Discard) <= 1 {
		return
	}
	top := s.Discard[len(s.Discard)-1]
	rest := cloneCards(s.Discard[:len(s.Discard)-1])
	Shuffle(rest, rnd)
	s.DrawPile = append(s.DrawPile, rest...)
	s.Discard = []Card{top}
}
