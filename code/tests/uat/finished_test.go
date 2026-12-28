package uat

import (
	"strings"
	"testing"
)

// maxMoves is far more than a game of three needs, so that a game that never
// ends fails the test instead of hanging it.
const maxMoves = 3000

// group is the players of one game, each with their latest view.
type group struct {
	s       *scenario
	players []*player
	ids     map[float64]*player
	view    map[*player]map[string]any
}

// start seats the players, the first of whom starts the game.
func (s *scenario) start(players ...*player) *group {
	s.t.Helper()
	g := &group{s: s, players: players, ids: map[float64]*player{}, view: map[*player]map[string]any{}}
	for _, p := range players {
		g.ids[p.id()] = p
		p.want(204, "POST", "/api/game/join", nil)
	}
	players[0].want(204, "POST", "/api/game/start", nil)
	g.see(is("state", "playing"))
	return g
}

// see waits until every player has a view that satisfies ok. No view may hold
// another player's cards.
func (g *group) see(ok func(map[string]any) bool) {
	g.s.t.Helper()
	for _, p := range g.players {
		g.view[p] = p.until("the same table as the others", ok)
		wantOnlyOwnCards(g.s.t, g.view[p])
	}
}

// mover returns the player whose turn it is, with their view.
func (g *group) mover() (*player, map[string]any) {
	p := g.ids[g.view[g.players[0]]["turn"].(float64)]
	return p, g.view[p]
}

// move makes one sensible move for the player whose turn it is, and waits
// until everyone has seen it.
func (g *group) move() {
	g.s.t.Helper()
	p, v := g.mover()
	you := v["you"].(map[string]any)
	playable, _ := you["playable"].([]any)
	if you["canCallUno"] == true {
		g.act(p, map[string]any{"type": "call-uno"})
		v = g.view[p]
	}
	a := map[string]any{"version": v["version"]}
	switch {
	case v["waitingFor"] == "color":
		a["type"], a["color"] = "choose-color", "red"
	case v["waitingFor"] == "challenge":
		a["type"] = "accept"
	case len(playable) == 0:
		a["type"] = "draw"
	default:
		a["type"], a["card"] = "play", playable[0]
		if strings.HasPrefix(playable[0].(string), "wild") {
			a["color"] = "blue"
		}
	}
	g.act(p, a)
}

func (g *group) act(p *player, a map[string]any) {
	g.s.t.Helper()
	before := g.view[p]["version"].(float64)
	p.want(204, "POST", "/api/game/actions", a)
	g.see(func(v map[string]any) bool { return v["version"].(float64) > before })
}

func (g *group) playing() bool { return g.view[g.players[0]]["state"] == "playing" }

// playToTheEnd plays until someone wins.
func (g *group) playToTheEnd() {
	g.s.t.Helper()
	for range maxMoves {
		if !g.playing() {
			return
		}
		g.move()
	}
	g.s.t.Fatalf("nobody won within %d moves", maxMoves)
}

// REQ-002, REQ-003, REQ-005, REQ-006 and REQ-008: a whole game over HTTP, and
// everything that is recorded about it.
func TestGamePlayedToTheEndIsRecorded(t *testing.T) {
	s := newScenario(t)
	admin := s.admin()
	visitor := s.needEmptyTable()
	maya, arjun, sofia := s.signUp(admin, "Maya"), s.signUp(admin, "Arjun"), s.signUp(admin, "Sofia")
	var g *group

	s.step("every player sees each move without refreshing (REQ-002-AC1)", func() {
		g = s.start(maya, arjun, sofia)
		maya.want(204, "POST", "/api/game/theme", map[string]string{"theme": "retro-comic"})
		g.see(is("theme", "retro-comic"))
		for range 4 {
			g.move() // fails when a player does not get the new view
		}
	})
	s.step("a refresh keeps the cards, the table and the turn (REQ-008-AC1 to AC3)", func() {
		p, before := g.mover()
		p.close()
		p.open()
		after := p.until("the game after a refresh", is("state", "playing"))
		wantSameGame(s.t, before, after)
		g.view[p] = after
		// The others see the player go and come back, so their versions move on.
		for _, q := range g.players {
			if q != p {
				g.view[q] = q.until("the player back", func(v map[string]any) bool { return v["version"].(float64) >= after["version"].(float64) })
			}
		}
	})
	s.step("a move sent ten times at once counts once (DES-001)", func() {
		for g.view[maya]["waitingFor"] != "play" {
			g.move()
		}
		p, v := g.mover()
		hand := len(v["you"].(map[string]any)["hand"].([]any))
		codes := atOnce(10, func(int) (int, map[string]any) {
			return p.call("POST", "/api/game/actions", map[string]any{"type": "draw", "version": v["version"]})
		})
		if codes[""] != 1 {
			s.t.Fatalf("answers to ten draws at once: %v, want one to count", codes)
		}
		before := v["version"].(float64)
		g.see(func(v map[string]any) bool { return v["version"].(float64) > before })
		if n := len(g.view[p]["you"].(map[string]any)["hand"].([]any)); n != hand+1 {
			s.t.Fatalf("%d cards after drawing one, had %d", n, hand)
		}
	})
	var id, winnerID float64
	s.step("the last card ends the game, and everyone learns who won (REQ-002-AC5)", func() {
		g.playToTheEnd()
		for _, p := range g.players {
			e, _ := g.view[p]["ended"].(map[string]any)
			if e == nil || e["reason"] != "won" || g.ids[e["by"].(float64)] == nil {
				s.t.Fatalf("%s sees %v", p.name, g.view[p])
			}
			id, winnerID = g.view[p]["lastGame"].(float64), e["by"].(float64)
		}
	})
	winner := g.ids[winnerID]
	var results []any
	var detail map[string]any
	s.step("a visitor finds the game in the history, with its winner and theme (REQ-003-AC1, AC3, REQ-010-AC9)", func() {
		newest := visitor.want(200, "GET", "/api/games", nil)["games"].([]any)[0].(map[string]any)
		if newest["id"] != id || newest["winner"].(map[string]any)["name"] != winner.name || newest["players"] != 3.0 || newest["endedAt"] == nil {
			s.t.Fatalf("newest game: %v", newest)
		}
		detail = visitor.want(200, "GET", gamePath(id), nil)
		results = detail["results"].([]any)
		if len(results) != 3 || detail["theme"] != "retro-comic" {
			s.t.Fatalf("game: %v", detail)
		}
	})
	s.step("only the winner scores, and has no cards left (REQ-009-AC21)", func() {
		for _, r := range results {
			r := r.(map[string]any)
			won := r["player"].(map[string]any)["id"] == winnerID
			score, left := r["score"].(float64), r["cardsLeft"].(float64)
			if r["won"] != won || (left == 0) != won || !won && score != 0 {
				s.t.Errorf("result: %v", r)
			}
		}
	})
	s.step("the winner's times are recorded, and the others did not finish (REQ-006-AC1 to AC4)", func() {
		for _, r := range results {
			r := r.(map[string]any)
			uno, finish := r["unoMs"], r["finishMs"]
			if r["won"] != true {
				if finish != nil {
					s.t.Errorf("a player who did not win has a finishing time: %v", r)
				}
				continue
			}
			if uno == nil || finish == nil || uno.(float64) > finish.(float64) || finish != detail["playedMs"] {
				s.t.Errorf("the winner's times: UNO %v, finish %v, game %v", uno, finish, detail["playedMs"])
			}
		}
	})
	s.step("the ranking counts the game, with 0 wins for the others (REQ-005-AC1 to AC3)", func() {
		ranked := map[any]map[string]any{}
		last := -1.0
		for _, r := range visitor.want(200, "GET", "/api/ranking", nil)["players"].([]any) {
			r := r.(map[string]any)
			if won := r["won"].(float64); last >= 0 && won > last {
				s.t.Errorf("%v has more wins than the player above", r)
			}
			last = r["won"].(float64)
			ranked[r["id"]] = r
		}
		for pid := range g.ids {
			want := 0.0
			if pid == winnerID {
				want = 1
			}
			if r := ranked[pid]; r == nil || r["won"] != want || r["played"] != 1.0 {
				s.t.Errorf("player %v is ranked as %v, want %v wins in 1 game", pid, r, want)
			}
		}
	})
	s.step("a second game, from another device, counts for the same player (REQ-004-AC1, REQ-003-AC2)", func() {
		winner.close()
		phone := s.player(winner.name)
		phone.want(200, "POST", "/api/session", login(winner.name, password))
		phone.open()
		other := maya
		if winner == maya {
			other = arjun
		}
		s.start(phone, other).playToTheEnd()
		sum := visitor.want(200, "GET", phone.page(), nil)
		if sum["played"] != 2.0 || sum["won"].(float64) < 1 || len(sum["games"].([]any)) != 2 || sum["bestFinishMs"] == nil {
			s.t.Fatalf("summary after two games: %v", sum)
		}
	})
}
