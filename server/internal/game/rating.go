package game

import (
	"context"
	"math"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Glicko-2 Constants ────────────────────────────────────────────────

const (
	DefaultRating     = 1500.0
	DefaultRD         = 350.0
	DefaultVolatility = 0.06
	RatingScale       = 173.7178 // Glicko-2 scale factor
	ConvergenceTol    = 0.000001
)

// ─── Rating Data ───────────────────────────────────────────────────────

type PlayerRating struct {
	PlayerID   int64   `json:"player_id"`
	Rating     float64 `json:"rating"`
	RD         float64 `json:"rd"`
	Volatility float64 `json:"volatility"`
	Matches    int     `json:"matches_played"`
	Wins       int     `json:"wins"`
	Losses     int     `json:"losses"`
	Draws      int     `json:"draws"`
	KDRatio    float64 `json:"kill_death_ratio"`
	WinStreak  int     `json:"win_streak"`
	BestRating float64 `json:"best_rating"`
}

// ─── Load/Save ─────────────────────────────────────────────────────────

func LoadRating(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*PlayerRating, error) {
	r := &PlayerRating{PlayerID: playerID}
	err := pool.QueryRow(ctx, `
		SELECT rating, rd, volatility, matches_played, wins, losses, draws,
		       kill_death_ratio, win_streak, best_rating
		FROM player_ratings WHERE player_id = $1`, playerID).
		Scan(&r.Rating, &r.RD, &r.Volatility, &r.Matches, &r.Wins, &r.Losses,
			&r.Draws, &r.KDRatio, &r.WinStreak, &r.BestRating)
	if err != nil {
		// New player - return defaults
		return &PlayerRating{
			PlayerID:   playerID,
			Rating:     DefaultRating,
			RD:         DefaultRD,
			Volatility: DefaultVolatility,
		}, nil
	}
	return r, nil
}

func SaveRating(ctx context.Context, pool *pgxpool.Pool, r *PlayerRating) error {
	if r.Rating > r.BestRating {
		r.BestRating = r.Rating
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO player_ratings (player_id, rating, rd, volatility, matches_played, wins, losses, draws,
		                            kill_death_ratio, win_streak, best_rating, last_match_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, now(), now())
		ON CONFLICT (player_id) DO UPDATE SET
			rating = EXCLUDED.rating, rd = EXCLUDED.rd, volatility = EXCLUDED.volatility,
			matches_played = EXCLUDED.matches_played, wins = EXCLUDED.wins, losses = EXCLUDED.losses,
			draws = EXCLUDED.draws, kill_death_ratio = EXCLUDED.kill_death_ratio,
			win_streak = EXCLUDED.win_streak, best_rating = EXCLUDED.best_rating,
			last_match_at = now(), updated_at = now()`,
		r.PlayerID, r.Rating, r.RD, r.Volatility, r.Matches, r.Wins, r.Losses,
		r.Draws, r.KDRatio, r.WinStreak, r.BestRating)
	return err
}

// ─── Glicko-2 Calculation ──────────────────────────────────────────────

// Glicko2Result represents a match outcome from one player's perspective.
type Glicko2Result struct {
	OpponentRating float64
	OpponentRD     float64
	Score          float64 // 1.0 = win, 0.5 = draw, 0.0 = loss
}

// UpdateGlicko2 computes new rating, RD, and volatility for a player
// given a set of results in the current rating period.
func UpdateGlicko2(r *PlayerRating, results []Glicko2Result) {
	if len(results) == 0 {
		return
	}

	// Convert from Glicko to Glicko-2 scale
	mu := (r.Rating - DefaultRating) / RatingScale
	phi := r.RD / RatingScale
	phiSquared := phi * phi
	sigma := r.Volatility

	// Step 2: Compute v (estimated variance)
	v := 0.0
	for _, res := range results {
		oppMu := (res.OpponentRating - DefaultRating) / RatingScale
		oppPhi := res.OpponentRD / RatingScale
		oppPhi2 := oppPhi * oppPhi
		_ = phiSquared // used in step 4 via outer scope

		gPhi := 1.0 / math.Sqrt(1.0+3.0*oppPhi2/(math.Pi*math.Pi))
		eVal := 1.0 / (1.0 + math.Exp(-gPhi*(mu-oppMu)))
		v += gPhi * gPhi * eVal * (1 - eVal)
	}
	if v == 0 {
		return
	}
	v = 1.0 / v

	// Step 3: Compute delta
	delta := 0.0
	for _, res := range results {
		oppMu := (res.OpponentRating - DefaultRating) / RatingScale
		oppPhi := res.OpponentRD / RatingScale
		oppPhi2 := oppPhi * oppPhi

		gPhi := 1.0 / math.Sqrt(1.0+3.0*oppPhi2/(math.Pi*math.Pi))
		eVal := 1.0 / (1.0 + math.Exp(-gPhi*(mu-oppMu)))
		delta += gPhi * (res.Score - eVal)
	}
	delta *= v

	// Step 4: Update volatility using Illinois algorithm
	a := math.Log(sigma * sigma)
	phi2 := phi * phi
	delta2 := delta * delta

	// Define the function f(x)
	f := func(x float64) float64 {
		ex := math.Exp(x)
		d := phi2 + v + ex
		if d <= 0 {
			return 0
		}
		num := ex * (delta2 - phi2 - v - ex)
		den := 2.0 * d * d
		if den == 0 {
			return 0
		}
		return (x - a) / (sigma * sigma) - num/den
	}

	// Illinois algorithm for volatility
	var A, B float64
	if delta2 > phi2+v {
		A = a
		B = math.Log(delta2 - phi2 - v)
	} else {
		A = a
		k := 1.0
		for f(a-k*math.Sqrt(sigma*sigma)) < 0 {
			k++
		}
		B = a - k*math.Sqrt(sigma*sigma)
	}

	fA := f(A)
	fB := f(B)
	for math.Abs(B-A) > ConvergenceTol {
		C := A + (A-B)*fA/(fB-fA)
		fC := f(C)
		if fC*fB < 0 {
			A = B
			fA = fB
		} else {
			fA /= 2.0
		}
		B = C
		fB = fC
	}
	sigma = math.Exp(A / 2.0)

	// Step 5: Update rating deviation
	phiStar := math.Sqrt(phiSquared + sigma*sigma)

	// Step 6: Update rating and RD
	phiNew := 1.0 / math.Sqrt(1.0/phiStar/phiStar + 1.0/v)
	mu2 := mu + phiNew*delta

	// Convert back to Glicko scale
	r.Rating = DefaultRating + RatingScale*mu2
	r.RD = RatingScale * phiNew
	r.Volatility = sigma

	// Clamp values
	if r.Rating < 0 {
		r.Rating = 0
	}
	if r.Rating > 3000 {
		r.Rating = 3000
	}
	if r.RD < 30 {
		r.RD = 30
	}
	if r.RD > 500 {
		r.RD = 500
	}
	if r.Volatility < 0.01 {
		r.Volatility = 0.01
	}

	// Handle win streak
	r.Matches++
}

// ─── Convenience ───────────────────────────────────────────────────────

// RecordMatch updates ratings for two players after a PvP match.
func RecordMatch(ctx context.Context, pool *pgxpool.Pool, winnerID, loserID int64) error {
	wRating, err := LoadRating(ctx, pool, winnerID)
	if err != nil {
		return err
	}
	lRating, err := LoadRating(ctx, pool, loserID)
	if err != nil {
		return err
	}

	// Apply Glicko-2 update
	UpdateGlicko2(wRating, []Glicko2Result{{
		OpponentRating: lRating.Rating,
		OpponentRD:     lRating.RD,
		Score:          1.0,
	}})
	UpdateGlicko2(lRating, []Glicko2Result{{
		OpponentRating: wRating.Rating,
		OpponentRD:     wRating.RD,
		Score:          0.0,
	}})

	wRating.Wins++
	wRating.WinStreak++
	lRating.Losses++
	lRating.WinStreak = 0

	if err := SaveRating(ctx, pool, wRating); err != nil {
		return err
	}
	return SaveRating(ctx, pool, lRating)
}

// ─── Leaderboard ───────────────────────────────────────────────────────

type LeaderboardEntry struct {
	Rank     int     `json:"rank"`
	PlayerID int64   `json:"player_id"`
	Username string  `json:"username"`
	Rating   float64 `json:"rating"`
	Wins     int     `json:"wins"`
	Losses   int     `json:"losses"`
	WinRate  float64 `json:"win_rate"`
}

func GetLeaderboard(ctx context.Context, pool *pgxpool.Pool, limit int) ([]LeaderboardEntry, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	rows, err := pool.Query(ctx, `
		SELECT pr.player_id, p.username, pr.rating, pr.wins, pr.losses
		FROM player_ratings pr
		JOIN players p ON p.id = pr.player_id
		WHERE pr.matches_played > 0
		ORDER BY pr.rating DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []LeaderboardEntry
	rank := 1
	for rows.Next() {
		var e LeaderboardEntry
		if err := rows.Scan(&e.PlayerID, &e.Username, &e.Rating, &e.Wins, &e.Losses); err != nil {
			return nil, err
		}
		e.Rank = rank
		total := e.Wins + e.Losses
		if total > 0 {
			e.WinRate = float64(e.Wins) / float64(total) * 100
		}
		entries = append(entries, e)
		rank++
	}
	return entries, nil
}

// RecordLeaderboardSnapshot takes a periodic snapshot of top ratings.
func RecordLeaderboardSnapshot(ctx context.Context, pool *pgxpool.Pool) error {
	entries, err := GetLeaderboard(ctx, pool, 100)
	if err != nil {
		return err
	}
	for _, e := range entries {
		_, err = pool.Exec(ctx,
			`INSERT INTO leaderboard_history (player_id, rating, rank) VALUES ($1, $2, $3)`,
			e.PlayerID, e.Rating, e.Rank)
		if err != nil {
			return err
		}
	}
	return nil
}
