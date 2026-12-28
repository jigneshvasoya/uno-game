# Game rules

Cards, deck, turns, rules and scoring for one round, per [REQ-009](../../../requirements/features/REQ-009-card-rules.md) and [DES-001](../../../design/architecture/DES-001-system-architecture.md). No HTTP, clock or storage code.

## Contents

| File | Contents |
|---|---|
| [`cards.go`](cards.go) | Card IDs from `deck.json`, the 108-card deck, points, shuffling |
| [`settings.go`](settings.go) | The open points of Mattel 42001pr, with the approved values as `DefaultSettings()` |
| [`state.go`](state.go) | `State`, dealing a new game (`New`), drawing and reshuffling, view helpers |
| [`actions.go`](actions.go) | `Apply`: one action in, new state or error out |
| [`errors.go`](errors.go) | Errors to match with `errors.Is` |

## Use

```go
s, err := game.New(4, game.DefaultSettings(), game.CryptoRand)
s, err = game.Apply(s, game.Action{Type: game.ActionPlay, Player: 0, Card: "red-7"}, game.CryptoRand)
```

- Players are seats `0` to `n-1`; the next seat is to the player's left. The caller maps seats to player IDs.
- `Apply` never changes the state it is given, so a refused move leaves the game as it was.
- `State` is plain data and survives a JSON round trip, so it can be saved as it is.
- Shuffling takes a `Rand`. Pass a seeded `math/rand/v2` source in tests and `CryptoRand` in production.
- `State` holds every hand and the draw pile. Build each player's view from it; never send it whole.
