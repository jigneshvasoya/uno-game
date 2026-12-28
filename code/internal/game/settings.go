package game

import "fmt"

// Settings hold the points that Mattel 42001pr leaves open (DES-001, "Rules
// kept as settings"). DefaultSettings returns the values the project owner
// chose in REQ-009.
type Settings struct {
	StartingWild             StartingWild             `json:"startingWild"`
	StartingDrawTwo          StartingDrawTwo          `json:"startingDrawTwo"`
	TwoPlayerStartingReverse TwoPlayerStartingReverse `json:"twoPlayerStartingReverse"`
	AfterChallenge           AfterChallenge           `json:"afterSuccessfulChallenge"`
	ShortDraw                ShortDraw                `json:"shortDraw"`
	Dealer                   DealerChoice             `json:"dealer"`
	// NoWildCancel turns off the house rule that a Wild cancels a Wild Draw 4
	// (REQ-013-AC8). Named for the exception, so that a game saved before the
	// setting existed keeps the house rule.
	NoWildCancel bool `json:"noWildCancel,omitempty"`
}

// StartingWild says what happens when a Wild is turned up to start.
type StartingWild string

const (
	// The first player chooses the color, then takes their turn (REQ-009-AC22).
	StartingWildFirstPlayerChooses StartingWild = "first-player-chooses"
	// The Wild goes back in the deck and another card is turned up.
	StartingWildReturnToDeck StartingWild = "return-to-deck"
)

// StartingDrawTwo says whether the first player misses their turn after
// drawing for a Draw 2 turned up to start.
type StartingDrawTwo string

const (
	// The first player draws 2 and misses their turn (REQ-009-AC23).
	StartingDrawTwoMissTurn StartingDrawTwo = "first-player-misses-turn"
	// The first player draws 2 and then plays.
	StartingDrawTwoThenPlay StartingDrawTwo = "first-player-plays"
)

// TwoPlayerStartingReverse says who starts when a Reverse is turned up in a
// two-player game.
type TwoPlayerStartingReverse string

const (
	// Treated as a Skip: the dealer starts (REQ-009-AC24).
	TwoPlayerReverseAsSkip TwoPlayerStartingReverse = "as-skip"
	// The player to the dealer's right, who is the other player, starts.
	TwoPlayerReverseOtherStarts TwoPlayerStartingReverse = "other-player-starts"
)

// AfterChallenge says what the challenger does after a successful Wild Draw 4
// challenge. The chosen color stays either way.
type AfterChallenge string

const (
	// The challenger takes a normal turn (REQ-009-AC25).
	AfterChallengeChallengerPlays AfterChallenge = "challenger-plays"
	// Play moves on past the challenger.
	AfterChallengeChallengerMissesTurn AfterChallenge = "challenger-misses-turn"
)

// ShortDraw says what happens when fewer cards are left than must be drawn.
type ShortDraw string

// The player draws what is available and play moves on (REQ-009-AC26). No
// other value is defined.
const ShortDrawAvailable ShortDraw = "draw-available"

// DealerChoice says how the dealer is chosen.
type DealerChoice string

// The dealer is picked at random (REQ-009-AC27). No other value is defined.
const DealerRandom DealerChoice = "random"

// DefaultSettings returns the settings approved in REQ-009.
func DefaultSettings() Settings {
	return Settings{
		StartingWild:             StartingWildFirstPlayerChooses,
		StartingDrawTwo:          StartingDrawTwoMissTurn,
		TwoPlayerStartingReverse: TwoPlayerReverseAsSkip,
		AfterChallenge:           AfterChallengeChallengerPlays,
		ShortDraw:                ShortDrawAvailable,
		Dealer:                   DealerRandom,
	}
}

// Validate reports the first setting with an unknown value.
func (s Settings) Validate() error {
	bad := func(name string, v any) error {
		return fmt.Errorf("%w: unknown %s %q", ErrInvalidSetup, name, v)
	}
	switch s.StartingWild {
	case StartingWildFirstPlayerChooses, StartingWildReturnToDeck:
	default:
		return bad("startingWild", s.StartingWild)
	}
	switch s.StartingDrawTwo {
	case StartingDrawTwoMissTurn, StartingDrawTwoThenPlay:
	default:
		return bad("startingDrawTwo", s.StartingDrawTwo)
	}
	switch s.TwoPlayerStartingReverse {
	case TwoPlayerReverseAsSkip, TwoPlayerReverseOtherStarts:
	default:
		return bad("twoPlayerStartingReverse", s.TwoPlayerStartingReverse)
	}
	switch s.AfterChallenge {
	case AfterChallengeChallengerPlays, AfterChallengeChallengerMissesTurn:
	default:
		return bad("afterSuccessfulChallenge", s.AfterChallenge)
	}
	if s.ShortDraw != ShortDrawAvailable {
		return bad("shortDraw", s.ShortDraw)
	}
	if s.Dealer != DealerRandom {
		return bad("dealer", s.Dealer)
	}
	return nil
}
