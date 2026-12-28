package store

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jigneshvasoya/uno-game/code/internal/theme"
)

// SaveCurrent stores the game in progress (DES-001, Data). It is saved
// before players are told about a move.
func (s *Store) SaveCurrent(ctx context.Context, version int64, state []byte) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO current_game (id, version, state) VALUES (1, $1, $2)
		ON CONFLICT (id) DO UPDATE SET version = EXCLUDED.version, state = EXCLUDED.state`, version, state)
	return err
}

// LoadCurrent returns the saved game in progress, or ok false.
func (s *Store) LoadCurrent(ctx context.Context) (version int64, state []byte, ok bool, err error) {
	err = s.pool.QueryRow(ctx, `SELECT version, state FROM current_game WHERE id = 1`).Scan(&version, &state)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, false, nil
	}
	return version, state, err == nil, err
}

// ClearCurrent removes the game in progress, for a game that ends without a
// winner. Nothing is added to the history (REQ-003-AC5).
func (s *Store) ClearCurrent(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM current_game`)
	return err
}

// Result is one player's result in a finished game. UnoMs and FinishMs are
// nil when not reached (REQ-006-AC3).
type Result struct {
	PlayerID  int64
	Won       bool
	Score     int
	CardsLeft int
	UnoMs     *int64
	FinishMs  *int64
}

// FinishedGame is a game to add to the history.
type FinishedGame struct {
	StartedAt time.Time
	EndedAt   time.Time
	PlayedMs  int64
	Theme     string // the card theme at the end (REQ-010-AC14)
	Results   []Result
}

// FinishGame adds a finished game and its results, and clears the game in
// progress, in one transaction (DES-001, Data).
func (s *Store) FinishGame(ctx context.Context, g FinishedGame) (int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO games (started_at, ended_at, played_ms, theme) VALUES ($1, $2, $3, $4) RETURNING id`,
		g.StartedAt, g.EndedAt, g.PlayedMs, theme.OrDefault(g.Theme)).Scan(&id); err != nil {
		return 0, err
	}
	for _, r := range g.Results {
		if _, err := tx.Exec(ctx, `INSERT INTO results (game_id, player_id, won, score, cards_left, uno_ms, finish_ms)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, id, r.PlayerID, r.Won, r.Score, r.CardsLeft, r.UnoMs, r.FinishMs); err != nil {
			return 0, err
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM current_game`); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

// LastGameID returns the newest finished game, or 0.
func (s *Store) LastGameID(ctx context.Context) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `SELECT COALESCE(MAX(id), 0) FROM games`).Scan(&id)
	return id, err
}

// PlayerRef names a player.
type PlayerRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// GameSummary is one row of the history (DES-003, History shapes).
type GameSummary struct {
	ID       int64     `json:"id"`
	EndedAt  time.Time `json:"endedAt"`
	PlayedMs int64     `json:"playedMs"`
	Winner   PlayerRef `json:"winner"`
	Score    int       `json:"score"`
	Players  int       `json:"players"`
	Theme    string    `json:"theme"`
}

// Games lists finished games, newest first, older than before (0 for the
// newest). more says whether older games remain.
func (s *Store) Games(ctx context.Context, before int64, limit int) (games []GameSummary, more bool, err error) {
	if before <= 0 {
		before = 1<<63 - 1
	}
	rows, err := s.pool.Query(ctx, `SELECT g.id, g.ended_at, g.played_ms, p.id, p.name, w.score,
			(SELECT COUNT(*) FROM results r WHERE r.game_id = g.id), g.theme
		FROM games g
		JOIN results w ON w.game_id = g.id AND w.won
		JOIN players p ON p.id = w.player_id
		WHERE g.id < $1 ORDER BY g.id DESC LIMIT $2`, before, limit+1)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	games = []GameSummary{}
	for rows.Next() {
		var g GameSummary
		if err := rows.Scan(&g.ID, &g.EndedAt, &g.PlayedMs, &g.Winner.ID, &g.Winner.Name, &g.Score, &g.Players, &g.Theme); err != nil {
			return nil, false, err
		}
		g.Theme = theme.OrDefault(g.Theme) // REQ-010-AC12
		games = append(games, g)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	if len(games) > limit {
		return games[:limit], true, nil
	}
	return games, false, nil
}

// GameResult is one player's line in a finished game.
type GameResult struct {
	Player    PlayerRef `json:"player"`
	Won       bool      `json:"won"`
	Score     int       `json:"score"`
	CardsLeft int       `json:"cardsLeft"`
	UnoMs     *int64    `json:"unoMs"`
	FinishMs  *int64    `json:"finishMs"`
}

// GameDetail is a finished game with every result.
type GameDetail struct {
	ID        int64        `json:"id"`
	StartedAt time.Time    `json:"startedAt"`
	EndedAt   time.Time    `json:"endedAt"`
	PlayedMs  int64        `json:"playedMs"`
	Theme     string       `json:"theme"`
	Results   []GameResult `json:"results"`
}

// Game returns one finished game, winner first, then by cards left.
func (s *Store) Game(ctx context.Context, id int64) (GameDetail, error) {
	g := GameDetail{ID: id, Results: []GameResult{}}
	err := s.pool.QueryRow(ctx, `SELECT started_at, ended_at, played_ms, theme FROM games WHERE id = $1`, id).
		Scan(&g.StartedAt, &g.EndedAt, &g.PlayedMs, &g.Theme)
	g.Theme = theme.OrDefault(g.Theme) // REQ-010-AC12
	if errors.Is(err, pgx.ErrNoRows) {
		return GameDetail{}, ErrNotFound
	}
	if err != nil {
		return GameDetail{}, err
	}
	rows, err := s.pool.Query(ctx, `SELECT p.id, p.name, r.won, r.score, r.cards_left, r.uno_ms, r.finish_ms
		FROM results r JOIN players p ON p.id = r.player_id
		WHERE r.game_id = $1 ORDER BY r.won DESC, r.cards_left, lower(p.name)`, id)
	if err != nil {
		return GameDetail{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var r GameResult
		if err := rows.Scan(&r.Player.ID, &r.Player.Name, &r.Won, &r.Score, &r.CardsLeft, &r.UnoMs, &r.FinishMs); err != nil {
			return GameDetail{}, err
		}
		g.Results = append(g.Results, r)
	}
	return g, rows.Err()
}

// RankedPlayer is one line of the ranking.
type RankedPlayer struct {
	Rank   int    `json:"rank"`
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Won    int    `json:"won"`
	Played int    `json:"played"`
}

// Ranking lists every player with a finished game: most wins first, then the
// higher share of games won; players equal on both share a rank (REQ-005).
func (s *Store) Ranking(ctx context.Context) ([]RankedPlayer, error) {
	rows, err := s.pool.Query(ctx, `SELECT p.id, p.name, COUNT(*) FILTER (WHERE r.won), COUNT(*)
		FROM results r JOIN players p ON p.id = r.player_id GROUP BY p.id, p.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RankedPlayer{}
	for rows.Next() {
		var r RankedPlayer
		if err := rows.Scan(&r.ID, &r.Name, &r.Won, &r.Played); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return Rank(out), nil
}

// Rank orders players and sets their ranks (REQ-005-AC1, AC3, AC4). Shares
// are compared as cross products, so no rounding can make them differ.
func Rank(ps []RankedPlayer) []RankedPlayer {
	cmp := func(a, b RankedPlayer) int { // <0: a ranks higher
		if a.Won != b.Won {
			return b.Won - a.Won
		}
		return b.Won*a.Played - a.Won*b.Played
	}
	sort.SliceStable(ps, func(i, j int) bool {
		if c := cmp(ps[i], ps[j]); c != 0 {
			return c < 0
		}
		return lowerLess(ps[i].Name, ps[j].Name)
	})
	for i := range ps {
		if i > 0 && cmp(ps[i-1], ps[i]) == 0 {
			ps[i].Rank = ps[i-1].Rank
		} else {
			ps[i].Rank = i + 1
		}
	}
	return ps
}

func lowerLess(a, b string) bool {
	la, lb := []rune(a), []rune(b)
	for i := 0; i < len(la) && i < len(lb); i++ {
		x, y := lowerRune(la[i]), lowerRune(lb[i])
		if x != y {
			return x < y
		}
	}
	return len(la) < len(lb)
}

func lowerRune(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + 'a' - 'A'
	}
	return r
}

// PlayerGame is one game in a player's summary.
type PlayerGame struct {
	ID       int64     `json:"id"`
	EndedAt  time.Time `json:"endedAt"`
	Won      bool      `json:"won"`
	Score    int       `json:"score"`
	UnoMs    *int64    `json:"unoMs"`
	FinishMs *int64    `json:"finishMs"`
}

// PlayerSummary is a player's record (REQ-003-AC2).
type PlayerSummary struct {
	ID           int64        `json:"id"`
	Name         string       `json:"name"`
	Rank         *int         `json:"rank"`
	Played       int          `json:"played"`
	Won          int          `json:"won"`
	TotalScore   int          `json:"totalScore"`
	BestUnoMs    *int64       `json:"bestUnoMs"`
	BestFinishMs *int64       `json:"bestFinishMs"`
	Games        []PlayerGame `json:"games"`
}

// PlayerSummary returns a player's totals and games, newest first. A player
// who waits for an admin is not found, so their name stays private
// (REQ-011-AC7).
func (s *Store) PlayerSummary(ctx context.Context, id int64) (PlayerSummary, error) {
	p := PlayerSummary{ID: id, Games: []PlayerGame{}}
	err := s.pool.QueryRow(ctx, `SELECT p.name, COUNT(r.game_id), COUNT(*) FILTER (WHERE r.won),
			COALESCE(SUM(r.score), 0), MIN(r.uno_ms), MIN(r.finish_ms)
		FROM players p LEFT JOIN results r ON r.player_id = p.id
		WHERE p.id = $1 AND p.state <> 'waiting' GROUP BY p.id, p.name`, id).
		Scan(&p.Name, &p.Played, &p.Won, &p.TotalScore, &p.BestUnoMs, &p.BestFinishMs)
	if errors.Is(err, pgx.ErrNoRows) {
		return PlayerSummary{}, ErrNotFound
	}
	if err != nil {
		return PlayerSummary{}, err
	}
	rows, err := s.pool.Query(ctx, `SELECT g.id, g.ended_at, r.won, r.score, r.uno_ms, r.finish_ms
		FROM results r JOIN games g ON g.id = r.game_id
		WHERE r.player_id = $1 ORDER BY g.id DESC`, id)
	if err != nil {
		return PlayerSummary{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var g PlayerGame
		if err := rows.Scan(&g.ID, &g.EndedAt, &g.Won, &g.Score, &g.UnoMs, &g.FinishMs); err != nil {
			return PlayerSummary{}, err
		}
		p.Games = append(p.Games, g)
	}
	if err := rows.Err(); err != nil {
		return PlayerSummary{}, err
	}
	if p.Played > 0 {
		ranking, err := s.Ranking(ctx)
		if err != nil {
			return PlayerSummary{}, err
		}
		for _, r := range ranking {
			if r.ID == id {
				rank := r.Rank
				p.Rank = &rank
			}
		}
	}
	return p, nil
}
