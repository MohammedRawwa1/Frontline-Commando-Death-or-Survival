package game

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ═════════════════════════════════════════════════════════════════════
// RANKED SEASON TIERS — Bronze → Legend
// ═════════════════════════════════════════════════════════════════════

type SRTier string

const (
	TierUnranked    SRTier = "unranked"
	TierBronze      SRTier = "bronze"
	TierSilver      SRTier = "silver"
	TierGold        SRTier = "gold"
	TierPlatinum    SRTier = "platinum"
	TierDiamond     SRTier = "diamond"
	TierMasters     SRTier = "masters"
	TierGrandmaster SRTier = "grandmaster"
	TierLegend      SRTier = "legend"
)

// SRTierThresholds defines the SR boundaries for each tier.
// Division is 5 per tier (Bronze I-V, Silver I-V, etc.) except Masters+.
var SRTierThresholds = []struct {
	Tier       SRTier
	MinSR      int
	Divisions  int // 5 for Bronze→Diamond, 1 for Masters+
	DecayDaily int // SR lost per day of inactivity
	DecayDelay int // days of inactivity before decay starts
}{
	{TierBronze, 0, 5, 10, 14},
	{TierSilver, 1000, 5, 15, 10},
	{TierGold, 2000, 5, 20, 9},
	{TierPlatinum, 3000, 5, 25, 8},
	{TierDiamond, 3500, 5, 30, 7},
	{TierMasters, 4000, 1, 40, 5},
	{TierGrandmaster, 4500, 1, 50, 4},
	{TierLegend, 5000, 1, 75, 3},
}

// GetSRTier returns the tier and division for a given SR value.
func GetSRTier(sr int) (SRTier, int) {
	if sr <= 0 {
		return TierUnranked, 0
	}
	for i := len(SRTierThresholds) - 1; i >= 0; i-- {
		t := SRTierThresholds[i]
		if sr >= t.MinSR {
			if t.Divisions > 1 {
				srInTier := sr - t.MinSR
				tierRange := 1000 / t.Divisions // 200 SR per division
				div := (srInTier / tierRange) + 1
				if div > t.Divisions {
					div = t.Divisions
				}
				return t.Tier, div
			}
			return t.Tier, 1
		}
	}
	return TierBronze, 1
}

// GetTierLabel returns a human-readable string for display.
func GetTierLabel(tier SRTier, division int) string {
	if tier == TierUnranked {
		return "UNRANKED"
	}
	if division > 1 {
		return fmt.Sprintf("%s %s %d", tierEmoji(tier), strings.ToUpper(string(tier)), division)
	}
	return fmt.Sprintf("%s %s", tierEmoji(tier), strings.ToUpper(string(tier)))
}

func tierEmoji(tier SRTier) string {
	switch tier {
	case TierBronze:
		return "🥉"
	case TierSilver:
		return "🥈"
	case TierGold:
		return "🥇"
	case TierPlatinum:
		return "🏅"
	case TierDiamond:
		return "💎"
	case TierMasters:
		return "⭐"
	case TierGrandmaster:
		return "👑"
	case TierLegend:
		return "🔥"
	default:
		return "❓"
	}
}

// ═════════════════════════════════════════════════════════════════════
// SEASON STRUCTS
// ═════════════════════════════════════════════════════════════════════

type RankedSeason struct {
	ID                  int64     `json:"id"`
	Name                string    `json:"name"`
	SeasonNumber        int       `json:"season_number"`
	StartDate           time.Time `json:"start_date"`
	EndDate             time.Time `json:"end_date"`
	Active              bool      `json:"active"`
	PlacementMatchCount int       `json:"placement_match_count"`
	SoftResetSR         int       `json:"soft_reset_sr"`
	DecayEnabled        bool      `json:"decay_enabled"`
	DecayDelayDays      int       `json:"decay_delay_days"`
	DecayDailySR        int       `json:"decay_daily_sr"`
}

type PlayerRanked struct {
	PlayerID                 int64     `json:"player_id"`
	SeasonID                 int64     `json:"season_id"`
	SR                       int       `json:"sr"`
	PeakSR                   int       `json:"peak_sr"`
	Tier                     SRTier    `json:"tier"`
	Division                 int       `json:"division"`
	PlacementMatchesPlayed   int       `json:"placement_matches_played"`
	PlacementMatchesRequired int       `json:"placement_matches_required"`
	MatchesPlayed            int       `json:"matches_played"`
	Wins                     int       `json:"wins"`
	Losses                   int       `json:"losses"`
	Draws                    int       `json:"draws"`
	WinStreak                int       `json:"win_streak"`
	BestWinStreak            int       `json:"best_win_streak"`
	KDRatio                  float64   `json:"kd_ratio"`
	LastMatchAt              *time.Time `json:"last_match_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

type RankedMatchResult struct {
	MatchID       string `json:"match_id"`
	SRChange      int    `json:"sr_change"`
	SRBefore      int    `json:"sr_before"`
	SRAfter       int    `json:"sr_after"`
	TierBefore    SRTier `json:"tier_before"`
	TierAfter     SRTier `json:"tier_after"`
	DivisionBefore int   `json:"division_before"`
	DivisionAfter  int   `json:"division_after"`
	Result        string `json:"result"` // win, loss, draw
	Placement     bool   `json:"placement"`
	Promoted      bool   `json:"promoted"`
	Demoted       bool   `json:"demoted"`
	TierUp        bool   `json:"tier_up"`
	TierDown      bool   `json:"tier_down"`
}

type SeasonalReward struct {
	ID          int64  `json:"id"`
	SeasonID    int64  `json:"season_id"`
	Tier        SRTier `json:"tier"`
	Title       string `json:"title"`
	Icon        string `json:"icon"`
	Credits     int    `json:"credits"`
	CrateID     string `json:"crate_id"`
	XPBonus     int    `json:"xp_bonus"`
	Description string `json:"description"`
}

type RankedLeaderboardEntry struct {
	Rank       int     `json:"rank"`
	PlayerID   int64   `json:"player_id"`
	Username   string  `json:"username"`
	SR         int     `json:"sr"`
	Tier       SRTier  `json:"tier"`
	Division   int     `json:"division"`
	Wins       int     `json:"wins"`
	Losses     int     `json:"losses"`
	WinRate    float64 `json:"win_rate"`
	Matches    int     `json:"matches"`
	PeakSR     int     `json:"peak_sr"`
	WinStreak  int     `json:"win_streak"`
}

// ═════════════════════════════════════════════════════════════════════
// SEASON MANAGEMENT
// ═════════════════════════════════════════════════════════════════════

var (
	ErrNoActiveSeason      = errors.New("no active ranked season")
	ErrPlacementIncomplete = errors.New("placement matches not complete")
	ErrSeasonEnded         = errors.New("ranked season has ended")
	ErrNotEnrolled         = errors.New("player not enrolled in ranked season")
	ErrDecayNotApplicable  = errors.New("decay not applicable at this tier")
)

// GetActiveSeason returns the currently active ranked season.
func GetActiveSeason(ctx context.Context, pool *pgxpool.Pool) (*RankedSeason, error) {
	s := &RankedSeason{}
	err := pool.QueryRow(ctx, `
		SELECT id, name, season_number, start_date, end_date, active,
		       placement_match_count, soft_reset_sr, decay_enabled,
		       decay_delay_days, decay_daily_sr
		FROM ranked_seasons WHERE active = TRUE
		ORDER BY season_number DESC LIMIT 1`).
		Scan(&s.ID, &s.Name, &s.SeasonNumber, &s.StartDate, &s.EndDate,
			&s.Active, &s.PlacementMatchCount, &s.SoftResetSR,
			&s.DecayEnabled, &s.DecayDelayDays, &s.DecayDailySR)
	if err != nil {
		return nil, ErrNoActiveSeason
	}

	// Check if season has ended
	if time.Now().After(s.EndDate) {
		return nil, ErrSeasonEnded
	}
	return s, nil
}

// GetActiveSeasonUnsafe returns the season even if it's ended (for end-of-season processing).
func GetActiveSeasonUnsafe(ctx context.Context, pool *pgxpool.Pool) (*RankedSeason, error) {
	s := &RankedSeason{}
	err := pool.QueryRow(ctx, `
		SELECT id, name, season_number, start_date, end_date, active,
		       placement_match_count, soft_reset_sr, decay_enabled,
		       decay_delay_days, decay_daily_sr
		FROM ranked_seasons WHERE active = TRUE
		ORDER BY season_number DESC LIMIT 1`).
		Scan(&s.ID, &s.Name, &s.SeasonNumber, &s.StartDate, &s.EndDate,
			&s.Active, &s.PlacementMatchCount, &s.SoftResetSR,
			&s.DecayEnabled, &s.DecayDelayDays, &s.DecayDailySR)
	if err != nil {
		return nil, ErrNoActiveSeason
	}
	return s, nil
}

// ═════════════════════════════════════════════════════════════════════
// PLAYER RANKED STATE
// ═════════════════════════════════════════════════════════════════════

// GetPlayerRanked loads the player's ranked state for the current season.
// If none exists, enrolls them fresh.
func GetPlayerRanked(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*PlayerRanked, error) {
	season, err := GetActiveSeason(ctx, pool)
	if err != nil {
		return nil, err
	}

	pr := &PlayerRanked{}
	err = pool.QueryRow(ctx, `
		SELECT player_id, season_id, sr, peak_sr, tier, division,
		       placement_matches_played, placement_matches_required,
		       matches_played, wins, losses, draws, win_streak,
		       best_win_streak, kd_ratio, last_match_at, updated_at
		FROM player_ranked WHERE player_id = $1 AND season_id = $2`,
		playerID, season.ID).
		Scan(&pr.PlayerID, &pr.SeasonID, &pr.SR, &pr.PeakSR, &pr.Tier,
			&pr.Division, &pr.PlacementMatchesPlayed, &pr.PlacementMatchesRequired,
			&pr.MatchesPlayed, &pr.Wins, &pr.Losses, &pr.Draws,
			&pr.WinStreak, &pr.BestWinStreak, &pr.KDRatio,
			&pr.LastMatchAt, &pr.UpdatedAt)
	if err != nil {
		// New enrollment — create ranked record with placement SR
		pr = enrollPlayerRanked(ctx, pool, playerID, season)
	}
	return pr, nil
}

// enrollPlayerRanked creates a new ranked record for a player entering ranked.
func enrollPlayerRanked(ctx context.Context, pool *pgxpool.Pool, playerID int64, season *RankedSeason) *PlayerRanked {
	// Start at soft reset SR for placement
	startSR := season.SoftResetSR
	tier, div := GetSRTier(startSR)

	pr := &PlayerRanked{
		PlayerID:                 playerID,
		SeasonID:                 season.ID,
		SR:                       startSR,
		PeakSR:                   startSR,
		Tier:                     tier,
		Division:                 div,
		PlacementMatchesPlayed:   0,
		PlacementMatchesRequired: season.PlacementMatchCount,
		MatchesPlayed:            0,
		Wins:                     0,
		Losses:                   0,
		Draws:                    0,
		WinStreak:                0,
		BestWinStreak:            0,
	}

	_, _ = pool.Exec(ctx, `
		INSERT INTO player_ranked (player_id, season_id, sr, peak_sr, tier, division,
		                           placement_matches_played, placement_matches_required,
		                           matches_played, wins, losses, draws, win_streak,
		                           best_win_streak, kd_ratio, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, 0, $7, 0, 0, 0, 0, 0, 0, 0.0, now())
		ON CONFLICT (player_id, season_id) DO NOTHING`,
		pr.PlayerID, pr.SeasonID, pr.SR, pr.PeakSR, string(pr.Tier), pr.Division,
		pr.PlacementMatchesRequired)

	return pr
}

// SavePlayerRanked persists the player's ranked state.
func SavePlayerRanked(ctx context.Context, pool *pgxpool.Pool, pr *PlayerRanked) error {
	tier, div := GetSRTier(pr.SR)
	pr.Tier = tier
	pr.Division = div
	if pr.SR > pr.PeakSR {
		pr.PeakSR = pr.SR
	}

	_, err := pool.Exec(ctx, `
		UPDATE player_ranked SET
			sr = $2, peak_sr = $3, tier = $4, division = $5,
			placement_matches_played = $6, matches_played = $7,
			wins = $8, losses = $9, draws = $10,
			win_streak = $11, best_win_streak = $12,
			kd_ratio = $13, last_match_at = now(), updated_at = now()
		WHERE player_id = $1 AND season_id = $14`,
		pr.PlayerID, pr.SR, pr.PeakSR, string(pr.Tier), pr.Division,
		pr.PlacementMatchesPlayed, pr.MatchesPlayed,
		pr.Wins, pr.Losses, pr.Draws,
		pr.WinStreak, pr.BestWinStreak, pr.KDRatio, pr.SeasonID)
	return err
}

// ═════════════════════════════════════════════════════════════════════
// SR CALCULATION
// ═════════════════════════════════════════════════════════════════════

// CalculateSRChange computes SR gain/loss for a ranked match.
// Factors: opponent SR difference, win streak bonus, placement multiplier.
func CalculateSRChange(playerSR, opponentSR int, result string, winStreak int, isPlacement bool) int {
	// ELO-style expected score
	expected := 1.0 / (1.0 + math.Pow(10, float64(opponentSR-playerSR)/400.0))

	var actual float64
	switch result {
	case "win":
		actual = 1.0
	case "draw":
		actual = 0.5
	default:
		actual = 0.0
	}

	// K-factor: higher for placements, lower for high SR
	kFactor := 32
	if isPlacement {
		kFactor = 48 // Higher volatility during placements
	}
	if playerSR >= 4000 {
		kFactor = 24 // Masters+ has lower gains
	}
	if playerSR >= 5000 {
		kFactor = 16 // Legend has very low gains
	}

	change := int(math.Round(float64(kFactor) * (actual - expected)))

	// Win streak bonus: +1 SR per consecutive win (cap +5)
	if result == "win" && winStreak >= 2 {
		streakBonus := winStreak
		if streakBonus > 5 {
			streakBonus = 5
		}
		change += streakBonus
	}

	// Prevent negative SR
	if change < 0 && playerSR+change < 0 {
		change = -playerSR
	}

	return change
}

// ═════════════════════════════════════════════════════════════════════
// RECORD RANKED MATCH
// ═════════════════════════════════════════════════════════════════════

// RecordRankedMatch records the result of a ranked match for a player.
func RecordRankedMatch(ctx context.Context, pool *pgxpool.Pool, playerID int64,
	result string, kills, deaths, assists int, opponentSR int) (*RankedMatchResult, error) {

	pr, err := GetPlayerRanked(ctx, pool, playerID)
	if err != nil {
		return nil, err
	}

	isPlacement := pr.PlacementMatchesPlayed < pr.PlacementMatchesRequired

	// Calculate SR change
	srChange := CalculateSRChange(pr.SR, opponentSR, result, pr.WinStreak, isPlacement)

	// Build result
	matchResult := &RankedMatchResult{
		MatchID:        fmt.Sprintf("ranked-%d-%d", playerID, time.Now().UnixNano()),
		SRBefore:       pr.SR,
		SRAfter:        pr.SR + srChange,
		SRChange:       srChange,
		TierBefore:     pr.Tier,
		DivisionBefore: pr.Division,
		Result:         result,
		Placement:      isPlacement,
	}

	// Clamp SR
	if matchResult.SRAfter < 0 {
		matchResult.SRAfter = 0
	}
	if matchResult.SRAfter > 5500 {
		matchResult.SRAfter = 5500
	}

	// Update player stats
	pr.SR = matchResult.SRAfter
	pr.MatchesPlayed++

	switch result {
	case "win":
		pr.Wins++
		pr.WinStreak++
		if pr.WinStreak > pr.BestWinStreak {
			pr.BestWinStreak = pr.WinStreak
		}
	case "loss":
		pr.Losses++
		pr.WinStreak = 0
	case "draw":
		pr.Draws++
		pr.WinStreak = 0
	}

	if isPlacement {
		pr.PlacementMatchesPlayed++
	}

	// Update K/D
	if deaths > 0 {
		pr.KDRatio = float64(kills) / float64(deaths)
	} else {
		pr.KDRatio = float64(kills)
	}

	now := time.Now()
	pr.LastMatchAt = &now

	// Determine tier changes
	tierAfter, divAfter := GetSRTier(pr.SR)
	matchResult.TierAfter = tierAfter
	matchResult.DivisionAfter = divAfter
	matchResult.Promoted = divAfter < matchResult.DivisionBefore || (TierIndex(tierAfter) > TierIndex(matchResult.TierBefore))
	matchResult.Demoted = divAfter > matchResult.DivisionBefore || (TierIndex(tierAfter) < TierIndex(matchResult.TierBefore))
	matchResult.TierUp = TierIndex(tierAfter) > TierIndex(matchResult.TierBefore)
	matchResult.TierDown = TierIndex(tierAfter) < TierIndex(matchResult.TierBefore)

	// Save
	if err := SavePlayerRanked(ctx, pool, pr); err != nil {
		return nil, err
	}

	// Log to history
	_, err = pool.Exec(ctx, `
		INSERT INTO player_ranked_history
			(player_id, season_id, match_id, sr_change, sr_before, sr_after,
			 tier_before, tier_after, result, kills, deaths, assists, opponent_rating)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		playerID, pr.SeasonID, matchResult.MatchID, srChange,
		matchResult.SRBefore, matchResult.SRAfter,
		string(matchResult.TierBefore), string(matchResult.TierAfter),
		result, kills, deaths, assists, opponentSR)

	return matchResult, err
}

// ═════════════════════════════════════════════════════════════════════
// LEADERBOARD
// ═════════════════════════════════════════════════════════════════════

// GetRankedLeaderboard returns the top N players in the current season.
func GetRankedLeaderboard(ctx context.Context, pool *pgxpool.Pool, limit int) ([]RankedLeaderboardEntry, error) {
	season, err := GetActiveSeason(ctx, pool)
	if err != nil {
		return nil, err
	}

	if limit <= 0 || limit > 500 {
		limit = 100
	}

	rows, err := pool.Query(ctx, `
		SELECT pr.player_id, p.username, pr.sr, pr.tier, pr.division,
		       pr.wins, pr.losses, pr.matches_played, pr.peak_sr, pr.win_streak
		FROM player_ranked pr
		JOIN players p ON p.id = pr.player_id
		WHERE pr.season_id = $1 AND pr.matches_played > 0
		ORDER BY pr.sr DESC
		LIMIT $2`, season.ID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []RankedLeaderboardEntry
	rank := 1
	for rows.Next() {
		var e RankedLeaderboardEntry
		var tierStr string
		if err := rows.Scan(&e.PlayerID, &e.Username, &e.SR, &tierStr, &e.Division,
			&e.Wins, &e.Losses, &e.Matches, &e.PeakSR, &e.WinStreak); err != nil {
			return nil, err
		}
		e.Rank = rank
		e.Tier = SRTier(tierStr)
		total := e.Wins + e.Losses
		if total > 0 {
			e.WinRate = float64(e.Wins) / float64(total) * 100
		}
		entries = append(entries, e)
		rank++
	}
	return entries, nil
}

// GetRankedLeaderboardAroundPlayer returns the leaderboard with the player's
// rank highlighted, showing players around them.
func GetRankedLeaderboardAroundPlayer(ctx context.Context, pool *pgxpool.Pool, playerID int64, radius int) ([]RankedLeaderboardEntry, error) {
	season, err := GetActiveSeason(ctx, pool)
	if err != nil {
		return nil, err
	}

	// Get player's SR
	var playerSR int
	var playerRank int
	err = pool.QueryRow(ctx, `
		SELECT sr FROM player_ranked WHERE player_id = $1 AND season_id = $2 AND matches_played > 0`,
		playerID, season.ID).Scan(&playerSR)
	if err != nil {
		return nil, ErrNotEnrolled
	}

	// Get player's rank
	err = pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM player_ranked
		WHERE season_id = $1 AND matches_played > 0 AND sr > $2`,
		season.ID, playerSR).Scan(&playerRank)
	if err != nil {
		return nil, err
	}
	playerRank++ // rank is count of players above + 1

	if radius <= 0 {
		radius = 5
	}

	// Get players around this rank
	startRank := playerRank - radius
	if startRank < 1 {
		startRank = 1
	}
	offset := startRank - 1

	rows, err := pool.Query(ctx, `
		SELECT pr.player_id, p.username, pr.sr, pr.tier, pr.division,
		       pr.wins, pr.losses, pr.matches_played, pr.peak_sr, pr.win_streak
		FROM player_ranked pr
		JOIN players p ON p.id = pr.player_id
		WHERE pr.season_id = $1 AND pr.matches_played > 0
		ORDER BY pr.sr DESC
		OFFSET $2 LIMIT $3`, season.ID, offset, radius*2+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []RankedLeaderboardEntry
	rank := startRank
	for rows.Next() {
		var e RankedLeaderboardEntry
		var tierStr string
		if err := rows.Scan(&e.PlayerID, &e.Username, &e.SR, &tierStr, &e.Division,
			&e.Wins, &e.Losses, &e.Matches, &e.PeakSR, &e.WinStreak); err != nil {
			return nil, err
		}
		e.Rank = rank
		e.Tier = SRTier(tierStr)
		total := e.Wins + e.Losses
		if total > 0 {
			e.WinRate = float64(e.Wins) / float64(total) * 100
		}
		entries = append(entries, e)
		rank++
	}
	return entries, nil
}

// ═════════════════════════════════════════════════════════════════════
// SR DECAY
// ═════════════════════════════════════════════════════════════════════

// ApplySRDecay applies inactivity decay to all ranked players.
// Should be called daily via a cron job.
func ApplySRDecay(ctx context.Context, pool *pgxpool.Pool) error {
	season, err := GetActiveSeason(ctx, pool)
	if err != nil {
		return err
	}
	if !season.DecayEnabled {
		return nil
	}

	now := time.Now()
	decayCutoff := now.AddDate(0, 0, -season.DecayDelayDays)

	// Find players eligible for decay (inactive longer than decay delay)
	rows, err := pool.Query(ctx, `
		SELECT pr.player_id, pr.sr, pr.tier, pr.last_match_at
		FROM player_ranked pr
		WHERE pr.season_id = $1
		  AND (pr.last_match_at IS NULL OR pr.last_match_at < $2)
		  AND pr.sr >= 1000  -- Only Bronze+ decays
		  AND pr.matches_played > 0
		ORDER BY pr.sr DESC`,
		season.ID, decayCutoff)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var playerID int64
		var sr int
		var tierStr string
		var lastMatchAt *time.Time
		if err := rows.Scan(&playerID, &sr, &tierStr, &lastMatchAt); err != nil {
			continue
		}

		tier := SRTier(tierStr)

		// Calculate days inactive
		var daysInactive int
		if lastMatchAt != nil {
			daysInactive = int(now.Sub(*lastMatchAt).Hours() / 24)
		} else {
			daysInactive = season.DecayDelayDays + 1
		}

		// Find decay rate for this tier
		decayDaily := season.DecayDailySR
		for _, t := range SRTierThresholds {
			if t.Tier == tier {
				decayDaily = t.DecayDaily
				break
			}
		}

		// Apply decay for each inactive day beyond the delay
		decayDays := daysInactive - season.DecayDelayDays
		if decayDays <= 0 {
			continue
		}

		totalDecay := decayDaily * decayDays
		if totalDecay > sr-1000 {
			totalDecay = sr - 1000 // Don't decay below 1000 SR (Silver floor)
		}
		if totalDecay <= 0 {
			continue
		}

		newSR := sr - totalDecay
		tierAfter, divAfter := GetSRTier(newSR)

		_, _ = pool.Exec(ctx, `
			UPDATE player_ranked SET
				sr = $2, tier = $3, division = $4, updated_at = now(),
				decay_started_at = COALESCE(decay_started_at, now())
			WHERE player_id = $1 AND season_id = $5`,
			playerID, newSR, string(tierAfter), divAfter, season.ID)
	}

	return nil
}

// ═════════════════════════════════════════════════════════════════════
// END-OF-SEASON REWARDS
// ═════════════════════════════════════════════════════════════════════

// EndSeason processes the end of a ranked season: calculates final rankings,
// distributes rewards, and creates the next season if configured.
func EndSeason(ctx context.Context, pool *pgxpool.Pool, seasonID int64) error {
	// Mark season inactive
	_, err := pool.Exec(ctx, `UPDATE ranked_seasons SET active = FALSE WHERE id = $1`, seasonID)
	if err != nil {
		return err
	}

	// Get rewards for this season
	rewards, err := GetSeasonalRewardsForSeason(ctx, pool, seasonID)
	if err != nil {
		return err
	}

	rewardMap := make(map[SRTier]*SeasonalReward)
	for _, r := range rewards {
		rewardMap[r.Tier] = r
	}

	// Snapshot leaderboard
	_, _ = pool.Exec(ctx, `
		INSERT INTO leaderboard_snapshots (season_id, player_id, sr, rank)
		SELECT $1, pr.player_id, pr.sr,
		       ROW_NUMBER() OVER (ORDER BY pr.sr DESC)
		FROM player_ranked pr
		WHERE pr.season_id = $1 AND pr.matches_played > 0`, seasonID)

	// Distribute rewards based on peak tier
	rows, err := pool.Query(ctx, `
		SELECT player_id, peak_sr, tier, matches_played
		FROM player_ranked
		WHERE season_id = $1 AND matches_played > 0`, seasonID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var playerID int64
		var peakSR int
		var tierStr, matchesStr string
		_ = rows.Scan(&playerID, &peakSR, &tierStr, &matchesStr)

		// Find best reward tier
		peakTier := SRTier(tierStr)
		var bestReward *SeasonalReward
		for _, r := range rewards {
			if TierIndex(r.Tier) <= TierIndex(peakTier) {
				if bestReward == nil || TierIndex(r.Tier) > TierIndex(bestReward.Tier) {
					bestReward = r
				}
			}
		}

		if bestReward != nil {
			// Award credits
			_, _ = pool.Exec(ctx,
				`UPDATE player_credits SET balance = balance + $2 WHERE player_id = $1`,
				playerID, bestReward.Credits)

			// Award crate
			if bestReward.CrateID != "" {
				_, _ = pool.Exec(ctx, `
					INSERT INTO player_inventory (player_id, item_type, item_id, quantity)
					VALUES ($1, 'crate', $2, 1) ON CONFLICT (player_id, item_type, item_id)
					DO UPDATE SET quantity = player_inventory.quantity + 1`,
					playerID, bestReward.CrateID)
			}

			// Log the reward as a chronicle entry
			_, _ = pool.Exec(ctx, `
				INSERT INTO war_chronicle (player_id, event_type, title, detail)
				VALUES ($1, 'season_reward', $2, $3)`,
				playerID, bestReward.Title, bestReward.Description)
		}
	}

	return nil
}

// TierIndex returns a numeric index for sorting tiers.
func TierIndex(t SRTier) int {
	switch t {
	case TierBronze:
		return 1
	case TierSilver:
		return 2
	case TierGold:
		return 3
	case TierPlatinum:
		return 4
	case TierDiamond:
		return 5
	case TierMasters:
		return 6
	case TierGrandmaster:
		return 7
	case TierLegend:
		return 8
	default:
		return 0
	}
}

// ═════════════════════════════════════════════════════════════════════
// SEASONAL REWARDS
// ═════════════════════════════════════════════════════════════════════

// GetSeasonalRewards returns the reward track for all tiers.
func GetSeasonalRewards(ctx context.Context, pool *pgxpool.Pool) ([]*SeasonalReward, error) {
	season, err := GetActiveSeason(ctx, pool)
	if err != nil {
		return GetDefaultRewards(), nil
	}
	return GetSeasonalRewardsForSeason(ctx, pool, season.ID)
}

func GetSeasonalRewardsForSeason(ctx context.Context, pool *pgxpool.Pool, seasonID int64) ([]*SeasonalReward, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, season_id, tier, title, icon, credits, crate_id, xp_bonus, description
		FROM seasonal_rewards WHERE season_id = $1 ORDER BY
			CASE tier
				WHEN 'bronze' THEN 1 WHEN 'silver' THEN 2
				WHEN 'gold' THEN 3 WHEN 'platinum' THEN 4
				WHEN 'diamond' THEN 5 WHEN 'masters' THEN 6
				WHEN 'grandmaster' THEN 7 WHEN 'legend' THEN 8
			END`, seasonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rewards []*SeasonalReward
	for rows.Next() {
		r := &SeasonalReward{}
		if err := rows.Scan(&r.ID, &r.SeasonID, &r.Tier, &r.Title, &r.Icon,
			&r.Credits, &r.CrateID, &r.XPBonus, &r.Description); err != nil {
			return nil, err
		}
		rewards = append(rewards, r)
	}

	if len(rewards) == 0 {
		return GetDefaultRewards(), nil
	}
	return rewards, nil
}

func GetDefaultRewards() []*SeasonalReward {
	return []*SeasonalReward{
		{Tier: TierBronze, Title: "Bronze Veteran", Icon: "🥉", Credits: 5000, CrateID: "standard", Description: "Reached Bronze"},
		{Tier: TierSilver, Title: "Silver Soldier", Icon: "🥈", Credits: 10000, CrateID: "standard", Description: "Reached Silver"},
		{Tier: TierGold, Title: "Gold Warrior", Icon: "🥇", Credits: 20000, CrateID: "rare", Description: "Reached Gold"},
		{Tier: TierPlatinum, Title: "Platinum Elite", Icon: "🏅", Credits: 35000, CrateID: "rare", Description: "Reached Platinum"},
		{Tier: TierDiamond, Title: "Diamond Ace", Icon: "💎", Credits: 50000, CrateID: "epic", Description: "Reached Diamond"},
		{Tier: TierMasters, Title: "Master Tactician", Icon: "⭐", Credits: 75000, CrateID: "epic", Description: "Reached Masters"},
		{Tier: TierGrandmaster, Title: "Grandmaster", Icon: "👑", Credits: 100000, CrateID: "legendary", Description: "Reached Grandmaster"},
		{Tier: TierLegend, Title: "Legend", Icon: "🔥", Credits: 150000, CrateID: "legendary", Description: "Reached Legend (Top 500)"},
	}
}

// GetPlayerSeasonHistory returns the player's ranked history across all seasons.
type PlayerSeasonSummary struct {
	Season      *RankedSeason `json:"season"`
	PeakSR      int           `json:"peak_sr"`
	PeakTier    SRTier        `json:"peak_tier"`
	FinalSR     int           `json:"final_sr"`
	FinalTier   SRTier        `json:"final_tier"`
	Matches     int           `json:"matches"`
	Wins        int           `json:"wins"`
	Losses      int           `json:"losses"`
	WinRate     float64       `json:"win_rate"`
	BestStreak  int           `json:"best_streak"`
	RewardTitle string        `json:"reward_title"`
}

func GetPlayerSeasonHistory(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]PlayerSeasonSummary, error) {
	rows, err := pool.Query(ctx, `
		SELECT rs.id, rs.name, rs.season_number,
		       rs.start_date, rs.end_date,
		       pr2.peak_sr, pr2.tier, pr2.matches_played,
		       pr2.wins, pr2.losses, pr2.best_win_streak,
		       pr2.sr, pr2.tier
		FROM player_ranked pr2
		JOIN ranked_seasons rs ON rs.id = pr2.season_id
		WHERE pr2.player_id = $1
		ORDER BY rs.season_number DESC`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []PlayerSeasonSummary
	for rows.Next() {
		var s PlayerSeasonSummary
		var peakTierStr, finalTierStr string
		s.Season = &RankedSeason{}
		if err := rows.Scan(&s.Season.ID, &s.Season.Name, &s.Season.SeasonNumber,
			&s.Season.StartDate, &s.Season.EndDate,
			&s.PeakSR, &peakTierStr, &s.Matches,
			&s.Wins, &s.Losses, &s.BestStreak,
			&s.FinalSR, &finalTierStr); err != nil {
			return nil, err
		}
		s.PeakTier = SRTier(peakTierStr)
		s.FinalTier = SRTier(finalTierStr)
		if s.Matches > 0 {
			s.WinRate = float64(s.Wins) / float64(s.Matches) * 100
		}
		s.RewardTitle = fmt.Sprintf("Season %d %s", s.Season.SeasonNumber, strings.ToUpper(string(s.PeakTier)))
		summaries = append(summaries, s)
	}
	return summaries, nil
}

// ═════════════════════════════════════════════════════════════════════
// MATCHMAKING INTEGRATION
// ═════════════════════════════════════════════════════════════════════

// GetRankedMatchRange returns the valid SR range for matchmaking.
func GetRankedMatchRange(playerSR int) (int, int) {
	// Wider range at higher SR to prevent long queue times
	rangeWidth := 200
	if playerSR >= 4000 {
		rangeWidth = 400
	}
	if playerSR >= 5000 {
		rangeWidth = 800 // Legend: anyone in legend/masters
	}
	return playerSR - rangeWidth, playerSR + rangeWidth
}

// GetEstimatedSRChange shows a player what they'd gain/lose against a given opponent.
func GetEstimatedSRChange(playerSR, opponentSR int, isPlacement bool, winStreak int) (int, int) {
	winChange := CalculateSRChange(playerSR, opponentSR, "win", winStreak, isPlacement)
	lossChange := CalculateSRChange(playerSR, opponentSR, "loss", winStreak, isPlacement)
	if lossChange > 0 {
		lossChange = -lossChange
	}
	return winChange, lossChange
}

// ═════════════════════════════════════════════════════════════════════
// SEASON CREATION
// ═════════════════════════════════════════════════════════════════════

// CreateNextSeason creates the next season after the current one ends.
func CreateNextSeason(ctx context.Context, pool *pgxpool.Pool) (*RankedSeason, error) {
	// Get highest season number
	var maxNum int
	_ = pool.QueryRow(ctx, `SELECT COALESCE(MAX(season_number), 0) FROM ranked_seasons`).Scan(&maxNum)

	nextNum := maxNum + 1
	seasonNames := []string{
		"Season of the Wolf",
		"Season of the Serpent",
		"Season of the Phoenix",
		"Season of the Titan",
		"Season of the Ghost",
		"Season of the Reaper",
		"Season of the Storm",
		"Season of the Sentinel",
	}
	name := seasonNames[(nextNum-1)%len(seasonNames)]

	now := time.Now()
	startDate := now
	endDate := now.AddDate(0, 3, 0) // 90-day season

	season := &RankedSeason{}
	err := pool.QueryRow(ctx, `
		INSERT INTO ranked_seasons (name, season_number, start_date, end_date, active)
		VALUES ($1, $2, $3, $4, TRUE)
		RETURNING id, name, season_number, start_date, end_date, active,
		          placement_match_count, soft_reset_sr, decay_enabled,
		          decay_delay_days, decay_daily_sr`,
		name, nextNum, startDate, endDate).Scan(
		&season.ID, &season.Name, &season.SeasonNumber,
		&season.StartDate, &season.EndDate, &season.Active,
		&season.PlacementMatchCount, &season.SoftResetSR,
		&season.DecayEnabled, &season.DecayDelayDays, &season.DecayDailySR)
	if err != nil {
		return nil, err
	}

	// Insert default rewards for the new season
	for _, r := range GetDefaultRewards() {
		_, _ = pool.Exec(ctx, `
			INSERT INTO seasonal_rewards (season_id, tier, title, icon, credits, crate_id, xp_bonus, description)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			season.ID, string(r.Tier), r.Title, r.Icon, r.Credits, r.CrateID, r.XPBonus, r.Description)
	}

	return season, nil
}

// ═════════════════════════════════════════════════════════════════════
// RANKED MATCH HISTORY
// ═════════════════════════════════════════════════════════════════════

type RankedMatchHistoryEntry struct {
	ID             int64     `json:"id"`
	MatchID        string    `json:"match_id"`
	SRChange       int       `json:"sr_change"`
	SRBefore       int       `json:"sr_before"`
	SRAfter        int       `json:"sr_after"`
	TierBefore     string    `json:"tier_before"`
	TierAfter      string    `json:"tier_after"`
	Result         string    `json:"result"`
	Kills          int       `json:"kills"`
	Deaths         int       `json:"deaths"`
	Assists        int       `json:"assists"`
	OpponentRating int       `json:"opponent_rating"`
	CreatedAt      time.Time `json:"created_at"`
}

func GetRankedMatchHistory(ctx context.Context, pool *pgxpool.Pool, playerID int64, limit int) ([]RankedMatchHistoryEntry, error) {
	season, err := GetActiveSeason(ctx, pool)
	if err != nil {
		return nil, err
	}

	if limit <= 0 || limit > 100 {
		limit = 20
	}

	rows, err := pool.Query(ctx, `
		SELECT id, match_id, sr_change, sr_before, sr_after,
		       tier_before, tier_after, result, kills, deaths, assists,
		       opponent_rating, created_at
		FROM player_ranked_history
		WHERE player_id = $1 AND season_id = $2
		ORDER BY created_at DESC LIMIT $3`,
		playerID, season.ID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []RankedMatchHistoryEntry
	for rows.Next() {
		var h RankedMatchHistoryEntry
		if err := rows.Scan(&h.ID, &h.MatchID, &h.SRChange, &h.SRBefore, &h.SRAfter,
			&h.TierBefore, &h.TierAfter, &h.Result, &h.Kills, &h.Deaths, &h.Assists,
			&h.OpponentRating, &h.CreatedAt); err != nil {
			return nil, err
		}
		history = append(history, h)
	}
	return history, nil
}

// GetTopPlayersByTier returns the top players for each tier bracket.
func GetTopPlayersByTier(ctx context.Context, pool *pgxpool.Pool) (map[string][]RankedLeaderboardEntry, error) {
	season, err := GetActiveSeason(ctx, pool)
	if err != nil {
		return nil, err
	}

	result := make(map[string][]RankedLeaderboardEntry)
	tiers := []SRTier{TierBronze, TierSilver, TierGold, TierPlatinum, TierDiamond, TierMasters, TierGrandmaster, TierLegend}

	for _, tier := range tiers {
		rows, err := pool.Query(ctx, `
			SELECT pr.player_id, p.username, pr.sr, pr.tier, pr.division,
			       pr.wins, pr.losses, pr.matches_played, pr.peak_sr, pr.win_streak
			FROM player_ranked pr
			JOIN players p ON p.id = pr.player_id
			WHERE pr.season_id = $1 AND pr.tier = $2 AND pr.matches_played > 0
			ORDER BY pr.sr DESC LIMIT 10`,
			season.ID, string(tier))
		if err != nil {
			continue
		}
		var entries []RankedLeaderboardEntry
		rank := 1
		for rows.Next() {
			var e RankedLeaderboardEntry
			if err := rows.Scan(&e.PlayerID, &e.Username, &e.SR, &e.Tier, &e.Division,
				&e.Wins, &e.Losses, &e.Matches, &e.PeakSR, &e.WinStreak); err != nil {
				continue
			}
			e.Rank = rank
			total := e.Wins + e.Losses
			if total > 0 {
				e.WinRate = float64(e.Wins) / float64(total) * 100
			}
			entries = append(entries, e)
			rank++
		}
		rows.Close()
		result[string(tier)] = entries
	}

	return result, nil
}

// ═════════════════════════════════════════════════════════════════════
// RANKED UPDATE ON MATCH END
// ═════════════════════════════════════════════════════════════════════

// ProcessRankedMatchEnd is called when a PvP match ends in a ranked session.
// It applies SR changes to all participating players.
func ProcessRankedMatchEnd(ctx context.Context, pool *pgxpool.Pool, session *GameSession) error {
	session.mu.RLock()
	defer session.mu.RUnlock()

	// Find top player by score on each team
	teamScores := make(map[int]struct {
		playerID int64
		score    int
		kills    int
		deaths   int
		assists  int
	})

	for _, p := range session.Players {
		if p.PlayerID >= 1000000 {
			continue // skip bots
		}
		ts := teamScores[p.Team]
		if p.Score > ts.score {
			teamScores[p.Team] = struct {
				playerID int64
				score    int
				kills    int
				deaths   int
				assists  int
			}{p.PlayerID, p.Score, p.Kills, p.Deaths, p.Assists}
		}
	}

	// Determine winner team
	var winnerTeam int
	for team := range teamScores {
		winnerTeam = team
		break
	}
	if len(teamScores) > 1 {
		// Compare scores between teams
		var bestScore int
		for team, ts := range teamScores {
			if ts.score > bestScore {
				bestScore = ts.score
				winnerTeam = team
			}
		}
	}

	// Process each player
	for _, p := range session.Players {
		if p.PlayerID >= 1000000 {
			continue
		}
		result := "loss"
		if p.Team == winnerTeam {
			result = "win"
		}

		// Get opponent SR (use the top scorer on the other team)
		opponentSR := 1500
		for _, other := range session.Players {
			if other.PlayerID >= 1000000 {
				continue
			}
			if other.Team != p.Team {
				// Load their rating to get approximate SR
				pr, err := GetPlayerRanked(ctx, pool, other.PlayerID)
				if err == nil {
					opponentSR = pr.SR
				}
				break
			}
		}

		_, _ = RecordRankedMatch(ctx, pool, p.PlayerID, result, p.Kills, p.Deaths, p.Assists, opponentSR)
	}

	return nil
}

// ═════════════════════════════════════════════════════════════════════
// SEASON SCHEDULER
// ═════════════════════════════════════════════════════════════════════

// CheckSeasonEnd checks if the current season has ended and processes it.
func CheckSeasonEnd(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	season, err := GetActiveSeasonUnsafe(ctx, pool)
	if err != nil {
		return false, nil // No active season
	}

	if time.Now().Before(season.EndDate) {
		return false, nil // Season still active
	}

	// End the season
	if err := EndSeason(ctx, pool, season.ID); err != nil {
		return false, err
	}

	// Create next season
	if _, err := CreateNextSeason(ctx, pool); err != nil {
		return false, err
	}

	return true, nil // Season ended and new one created
}

// StartSRDecayScheduler starts a daily goroutine for SR decay.
func StartSRDecayScheduler(ctx context.Context, pool *pgxpool.Pool) {
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = ApplySRDecay(ctx, pool)
				_, _ = CheckSeasonEnd(ctx, pool)
			}
		}
	}()
}

// GetPlacementStatus returns a human-readable placement progress.
func GetPlacementStatus(pr *PlayerRanked) map[string]any {
	remaining := pr.PlacementMatchesRequired - pr.PlacementMatchesPlayed
	if remaining < 0 {
		remaining = 0
	}
	return map[string]any{
		"placement_matches_played":   pr.PlacementMatchesPlayed,
		"placement_matches_required": pr.PlacementMatchesRequired,
		"remaining":                  remaining,
		"complete":                   remaining <= 0,
		"progress_pct":               float64(pr.PlacementMatchesPlayed) / float64(pr.PlacementMatchesRequired) * 100,
	}
}

// GetEstimatedPlacementSR predicts where a player will land based on their performance.
func GetEstimatedPlacementSR(wins, losses int, avgKDRatio float64) int {
	total := wins + losses
	if total == 0 {
		return 1000
	}
	winRate := float64(wins) / float64(total)
	baseSR := 1000 + int(winRate*500)
	kdBonus := int(avgKDRatio * 50)
	return baseSR + kdBonus
}
