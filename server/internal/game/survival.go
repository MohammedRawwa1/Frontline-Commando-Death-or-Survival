package game

import (
	"context"
	"errors"
	"math/rand/v2"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidLoadout = errors.New("invalid loadout")
	ErrNoActiveRun    = errors.New("no active survival run")
)

// LoadoutBonus mirrors Spec Ops class tradeoffs. Demolitions hits hardest,
// stealth trades raw power for consistency (see jitter split below).
var LoadoutBonus = map[string]int{
	"assault":     12,
	"stealth":     10,
	"demolitions": 14,
}

type SurvivalState struct {
	Active   bool
	Wave     int
	Loadout  string
	BestWave int
}

func SurvivalLoad(ctx context.Context, pool *pgxpool.Pool, playerID int64) (SurvivalState, error) {
	var s SurvivalState
	err := pool.QueryRow(ctx,
		`SELECT active, wave, loadout, best_wave FROM survival_runs WHERE player_id = $1`, playerID,
	).Scan(&s.Active, &s.Wave, &s.Loadout, &s.BestWave)
	if errors.Is(err, pgx.ErrNoRows) {
		return SurvivalState{Loadout: "assault"}, nil
	}
	return s, err
}

func SurvivalStart(ctx context.Context, pool *pgxpool.Pool, playerID int64, loadout string) (SurvivalState, error) {
	if _, ok := LoadoutBonus[loadout]; !ok {
		return SurvivalState{}, ErrInvalidLoadout
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO survival_runs (player_id, active, wave, loadout)
		VALUES ($1, TRUE, 0, $2)
		ON CONFLICT (player_id) DO UPDATE SET
			active = TRUE, wave = 0, loadout = EXCLUDED.loadout, updated_at = now()`,
		playerID, loadout)
	if err != nil {
		return SurvivalState{}, err
	}
	return SurvivalLoad(ctx, pool, playerID)
}

type WaveResult struct {
	Wave      int
	Survived  bool
	Threat    int
	Power     int
	XPAwarded int
	BestWave  int
}

// SurvivalWave resolves the next wave entirely server-side: the client
// cannot influence the rolls, only the loadout chosen before the run.
func SurvivalWave(ctx context.Context, pool *pgxpool.Pool, playerID int64, playerLevel int) (WaveResult, error) {
	s, err := SurvivalLoad(ctx, pool, playerID)
	if err != nil {
		return WaveResult{}, err
	}
	if !s.Active {
		return WaveResult{}, ErrNoActiveRun
	}

	wave := s.Wave + 1
	jitter := 25
	if s.Loadout == "stealth" {
		jitter = 15 // stealth: lower ceiling, fewer disasters
	}
	threat := 20 + wave*8 + rand.IntN(15)
	power := 34 + playerLevel*5 + LoadoutBonus[s.Loadout] + rand.IntN(jitter)
	res := WaveResult{Wave: wave, Threat: threat, Power: power, Survived: power >= threat}

	best := s.BestWave
	if res.Survived {
		res.XPAwarded = 25 + wave*10
		if res.XPAwarded > 150 {
			res.XPAwarded = 150
		}
		if wave > best {
			best = wave
		}
		_, err = pool.Exec(ctx,
			`UPDATE survival_runs SET wave = $2, best_wave = $3, updated_at = now() WHERE player_id = $1`,
			playerID, wave, best)
	} else {
		if completed := wave - 1; completed > best {
			best = completed
		}
		_, err = pool.Exec(ctx,
			`UPDATE survival_runs SET active = FALSE, best_wave = $2, updated_at = now() WHERE player_id = $1`,
			playerID, best)
	}
	if err != nil {
		return WaveResult{}, err
	}
	res.BestWave = best
	return res, nil
}
