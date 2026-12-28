package regression

import (
	"context"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
	"github.com/jigneshvasoya/uno-game/code/internal/game"
	"github.com/jigneshvasoya/uno-game/code/internal/table"
)

// privateHistory turns the public history off.
type privateHistory struct{}

func (privateHistory) On(id string) bool { return id != feature.PublicHistory }

// SEC-028 (REQ-013-AC11): while the public history was off, a visitor still
// got the names of everyone at the table.
func TestVisitorsDoNotGetNamesWhileTheHistoryIsPrivate(t *testing.T) {
	ctx := context.Background()
	tb, err := table.New(ctx, emptyTable{}, table.RealClock{}, rand.New(rand.NewPCG(1, 2)), game.DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	tb.UseFeatures(privateHistory{})
	if err := tb.Join(ctx, table.Player{ID: 1, Name: "Maya"}); err != nil {
		t.Fatal(err)
	}
	visitor := tb.Subscribe(0)
	defer tb.Unsubscribe(visitor)
	if view := string(<-visitor.C); strings.Contains(view, "Maya") || !strings.Contains(view, `"playerCount":1`) {
		t.Errorf("a visitor gets %s, want the number of players only", view)
	}
}
