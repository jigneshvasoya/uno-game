package game

import (
	"errors"
	"fmt"
)

// Errors returned by New and Apply. Test them with errors.Is. An illegal move
// wraps ErrIllegalMove with a reason for the player (REQ-002-AC3).
var (
	ErrInvalidSetup  = errors.New("invalid setup")
	ErrInvalidAction = errors.New("invalid action")
	ErrNotYourTurn   = errors.New("not your turn")
	ErrIllegalMove   = errors.New("illegal move")
	ErrGameOver      = errors.New("game is over")
)

func illegal(reason string) error {
	return fmt.Errorf("%w: %s", ErrIllegalMove, reason)
}
