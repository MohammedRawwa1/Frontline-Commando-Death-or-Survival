// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — CLAN WARS V2
// ═════════════════════════════════════════════════════════════════════
// Clan vs clan competitive mode with weekly seasons, fair matchmaking
// by clan level, tier-based rewards, and full war history tracking.
//
// Patterns from: Clash of Clans Clan Wars, COD Clan Wars, Brawl Stars
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Constants ──────────────────────────────────────────────────────────

const (
	MaxClanWarMembers   = 20 // max members that can participate in a single war
	WarSeasonDuration   = 7 * 24 * time.Hour
	WarMatchCooldown    = 24 * time.Hour    // cooldown between wars for a clan
	WarMatchTimeout     = 30 * time.Minute  // time to accept a war match
	MinClanLevelForWar  = 2                  // clans must be at least level 2 to war
	WarRatingKFactor    = 32                 // rating change factor for clan wars
	DefaultClanWarRating = 1500
)

// ─── Types ──────────────────────────────────────────────────────────────

type ClanWarStatus string

const (
	ClanWarPending    ClanWarStatus = "pending"
	ClanWarActive     ClanWarStatus = "active"
	ClanWarCompleted  ClanWarStatus = "completed"
	ClanWarCancelled  ClanWarStatus = "cancelled"
	ClanWarExpired    ClanWarStatus = "expired"
)

type WarSeasonState string

const (
	WarSeasonActive    WarSeasonState = "active"
	WarSeasonEnded     WarSeasonState = "ended"
)

type ClanWarV2 struct {
	ID              int64          `json:"id"`
	SeasonID        int64          `json:"season_id"`
	ClanAID         int64          `json:"clan_a_id"`
	ClanBID         int64          `json:"clan_b_id"`
	ClanAName       string         `json:"clan_a_name,omitempty"`
	ClanBName       string         `json:"clan_b_name,omitempty"`
	ClanATag        string         `json:"clan_a_tag,omitempty"`
	ClanBTag        string         `json:"clan_b_tag,omitempty"`
	Status          ClanWarStatus  `json:"status"`
	ScoreA          int            `json:"score_a"`
	ScoreB          int            `json:"score_b"`
	WarRatingA      int            `json:"war_rating_a,omitempty"`
	WarRatingB      int            `json:"war_rating_b,omitempty"`
	RatingDeltaA    int            `json:"rating_delta_a,omitempty"`
	RatingDeltaB    int            `json:"rating_delta_b,omitempty"`
	PreparedAt      time.Time      `json:"prepared_at"`
	StartedAt       *time.Time     `json:"started_at,omitempty"`
	EndedAt         *time.Time     `json:"ended_at,omitempty"`
}

type WarSeason struct {
	ID        int64          `json:"id"`
	SeasonNum int            `json:"season_num"`
	Name      string         `json:"name"`
	Status    WarSeasonState `json:"status"`
	StartsAt  time.Time      `json:"starts_at"`
	EndsAt    time.Time      `json:"ends_at"`
}

type ClanWarRating struct {
	ClanID       int64 `json:"clan_id"`
	Rating       int   `json:"rating"`
	Wins         int   `json:"wins"`
	Losses       int   `json:"losses"`
	Draws        int   `json:"draws"`
	CurrentStreak int  `json:"current_streak"` // positive = wins, negative = losses
	BestRating   int   `json:"best_rating"`
}

type ClanWarParticipant struct {
	PlayerID     int64  `json:"player_id"`
	Username     string `json:"username"`
	Role         string `json:"role"`
	Kills        int    `json:"kills"`
	Deaths       int    `json:"deaths"`
	Score        int    `json:"score"`
	Participated bool   `json:"participated"`
}

// ─── Predefined War Tier Names ──────────────────────────────────────────

var WarTierNames = map[int]string{
	1:  "Bronze III",  2:  "Bronze II",  3:  "Bronze I",
	4:  "Silver III",  5:  "Silver II",  6:  "Silver I",
	7:  "Gold III",    8:  "Gold II",    9:  "Gold I",
	10: "Platinum III", 11: "Platinum II", 12: "Platinum I",
	13: "Diamond III",  14: "Diamond II",  15: "Diamond I",
	16: "Master",       17: "Grandmaster", 18: "Legend",
}

var WarTierThresholds = []int{
	0, 1200, 1350, 1500, // Bronze
	1650, 1800, 1950,    // Silver
	2100, 2250, 2400,    // Gold
	2550, 2700, 2850,    // Platinum
	3000, 3150, 3300,    // Diamond
	3450, 3600,          // Master / Grandmaster
	99999,               // Legend
}

func GetWarTier(rating int) (int, string) {
	for i := len(WarTierThresholds) - 1; i >= 0; i-- {
		if rating >= WarTierThresholds[i] {
			tier := i + 1
			if tier > len(WarTierNames) {
				tier = len(WarTierNames)
			}
			if name, ok := WarTierNames[tier]; ok {
				return tier, name
			}
			return tier, "Unranked"
		}
	}
	return 1, "Bronze III"
}

// ─── War Season Management ──────────────────────────────────────────────

func GetOrCreateActiveWarSeason(ctx context.Context, pool *pgxpool.Pool) (*WarSeason, error) {
	season := &WarSeason{}
	err := pool.QueryRow(ctx, `
		SELECT id, season_num, name, status, starts_at, ends_at
		FROM clan_war_seasons
		WHERE status = 'active'
		ORDER BY season_num DESC
		LIMIT 1`).Scan(&season.ID, &season.SeasonNum, &season.Name,
		&season.Status, &season.StartsAt, &season.EndsAt)
	if err == nil {
		return season, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	// No active season — create one
	var maxNum int
	err = pool.QueryRow(ctx, `SELECT COALESCE(MAX(season_num), 0) FROM clan_war_seasons`).Scan(&maxNum)
	if err != nil {
		return nil, err
	}

	newNum := maxNum + 1
	now := time.Now().UTC()
	seasonEnd := now.Add(WarSeasonDuration)

	seasonNames := []string{
		"Operation Vanguard",
		"Shadow Strike",
		"Thunder Fall",
		"Iron Will",
		"Ghost Protocol",
		"Steel Dawn",
		"Night Ops",
		"Fury Road",
		"Silent Storm",
		"Final Stand",
	}
	name := seasonNames[(newNum-1)%len(seasonNames)]

	err = pool.QueryRow(ctx, `
		INSERT INTO clan_war_seasons (season_num, name, status, starts_at, ends_at)
		VALUES ($1, $2, 'active', $3, $4)
		RETURNING id, season_num, name, status, starts_at, ends_at`,
		newNum, name, now, seasonEnd).Scan(
		&season.ID, &season.SeasonNum, &season.Name,
		&season.Status, &season.StartsAt, &season.EndsAt)
	if err != nil {
		return nil, err
	}
	return season, nil
}

func EndWarSeason(ctx context.Context, pool *pgxpool.Pool, seasonID int64) error {
	_, err := pool.Exec(ctx, `
		UPDATE clan_war_seasons SET status = 'ended' WHERE id = $1`, seasonID)
	return err
}

// ─── Clan War Rating ────────────────────────────────────────────────────

func GetOrCreateClanWarRating(ctx context.Context, pool *pgxpool.Pool, clanID int64) (*ClanWarRating, error) {
	rating := &ClanWarRating{}
	err := pool.QueryRow(ctx, `
		SELECT clan_id, rating, wins, losses, draws, current_streak, best_rating
		FROM clan_war_ratings WHERE clan_id = $1`, clanID).Scan(
		&rating.ClanID, &rating.Rating, &rating.Wins, &rating.Losses,
		&rating.Draws, &rating.CurrentStreak, &rating.BestRating)
	if err == nil {
		return rating, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	// Create new rating entry
	_, err = pool.Exec(ctx, `
		INSERT INTO clan_war_ratings (clan_id, rating, best_rating)
		VALUES ($1, $2, $2) ON CONFLICT (clan_id) DO NOTHING`,
		clanID, DefaultClanWarRating)
	if err != nil {
		return nil, err
	}

	return &ClanWarRating{
		ClanID: clanID,
		Rating: DefaultClanWarRating,
		BestRating: DefaultClanWarRating,
	}, nil
}

// ─── War Matchmaking ────────────────────────────────────────────────────

// FindWarOpponent searches for a suitable war opponent for the given clan.
// Uses rating-based matchmaking (search range expands over time).
func FindWarOpponent(ctx context.Context, pool *pgxpool.Pool, clanID int64) (*Clan, error) {
	rating, err := GetOrCreateClanWarRating(ctx, pool, clanID)
	if err != nil {
		return nil, err
	}

	// Check cooldown: can't start a new war within 24h of the last one ending
	var lastWarEndedAt *time.Time
	err = pool.QueryRow(ctx, `
		SELECT ended_at FROM clan_wars_v2
		WHERE (clan_a_id = $1 OR clan_b_id = $1) AND status = 'completed'
		ORDER BY ended_at DESC LIMIT 1`, clanID).Scan(&lastWarEndedAt)
	if err == nil && lastWarEndedAt != nil {
		if time.Since(*lastWarEndedAt) < WarMatchCooldown {
			return nil, errors.New("clan is on cooldown; wait 24h between wars")
		}
	}

	// Search for opponent within rating range (±200), similar member count,
	// and at least MinClanLevelForWar
	opponent := &Clan{}
	err = pool.QueryRow(ctx, `
		SELECT c.id, c.name, c.tag, c.description, c.leader_id, c.level,
		       c.xp, c.member_count, c.banner_color, c.created_at
		FROM clans c
		JOIN clan_war_ratings wr ON wr.clan_id = c.id
		WHERE c.id != $1
		  AND c.member_count >= 3
		  AND c.level >= $3
		  AND wr.rating BETWEEN $4 - 200 AND $4 + 200
		  AND c.id NOT IN (
		      SELECT clan_a_id FROM clan_wars_v2
		      WHERE (clan_a_id = c.id OR clan_b_id = c.id)
		        AND status IN ('pending', 'active')
		  )
		  AND c.id NOT IN (
		      SELECT clan_b_id FROM clan_wars_v2
		      WHERE (clan_a_id = c.id OR clan_b_id = c.id)
		        AND status IN ('pending', 'active')
		  )
		ORDER BY ABS(wr.rating - $4) ASC, RANDOM()
		LIMIT 1`,
		clanID, rating.Rating, MinClanLevelForWar, rating.Rating).Scan(
		&opponent.ID, &opponent.Name, &opponent.Tag, &opponent.Description,
		&opponent.LeaderID, &opponent.Level, &opponent.XP,
		&opponent.MemberCount, &opponent.BannerColor, &opponent.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("no suitable opponents found; try again later")
		}
		return nil, err
	}
	return opponent, nil
}

// ─── War CRUD ───────────────────────────────────────────────────────────

// DeclareWarV2 creates a new clan war v2 between two clans.
func DeclareWarV2(ctx context.Context, pool *pgxpool.Pool, clanAID, clanBID int64) (*ClanWarV2, error) {
	// Validate both clans exist and are eligible
	clanA, err := GetClan(ctx, pool, clanAID)
	if err != nil {
		return nil, errors.New("clan A not found")
	}
	clanB, err := GetClan(ctx, pool, clanBID)
	if err != nil {
		return nil, errors.New("clan B not found")
	}
	if clanA.Level < MinClanLevelForWar || clanB.Level < MinClanLevelForWar {
		return nil, errors.New("both clans must be at least level 2 to war")
	}

	// Get or create active season
	season, err := GetOrCreateActiveWarSeason(ctx, pool)
	if err != nil {
		return nil, err
	}

	// Get ratings
	ratingA, err := GetOrCreateClanWarRating(ctx, pool, clanAID)
	if err != nil {
		return nil, err
	}
	ratingB, err := GetOrCreateClanWarRating(ctx, pool, clanBID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	war := &ClanWarV2{}
	err = pool.QueryRow(ctx, `
		INSERT INTO clan_wars_v2 (season_id, clan_a_id, clan_b_id, status,
		                          war_rating_a, war_rating_b, prepared_at)
		VALUES ($1, $2, $3, 'pending', $4, $5, $6)
		RETURNING id, season_id, clan_a_id, clan_b_id, status,
		          score_a, score_b, war_rating_a, war_rating_b, prepared_at`,
		season.ID, clanAID, clanBID, ratingA.Rating, ratingB.Rating, now).Scan(
		&war.ID, &war.SeasonID, &war.ClanAID, &war.ClanBID, &war.Status,
		&war.ScoreA, &war.ScoreB, &war.WarRatingA, &war.WarRatingB, &war.PreparedAt)
	if err != nil {
		return nil, err
	}
	war.ClanAName = clanA.Name
	war.ClanBName = clanB.Name
	war.ClanATag = clanA.Tag
	war.ClanBTag = clanB.Tag
	return war, nil
}

// AcceptWar marks a war as active (started).
func AcceptWar(ctx context.Context, pool *pgxpool.Pool, warID int64) (*ClanWarV2, error) {
	now := time.Now().UTC()
	war := &ClanWarV2{}
	err := pool.QueryRow(ctx, `
		UPDATE clan_wars_v2 SET status = 'active', started_at = $1
		WHERE id = $2 AND status = 'pending'
		RETURNING id, season_id, clan_a_id, clan_b_id, status,
		          score_a, score_b, war_rating_a, war_rating_b, prepared_at, started_at`,
		now, warID).Scan(
		&war.ID, &war.SeasonID, &war.ClanAID, &war.ClanBID, &war.Status,
		&war.ScoreA, &war.ScoreB, &war.WarRatingA, &war.WarRatingB,
		&war.PreparedAt, &war.StartedAt)
	if err != nil {
		return nil, err
	}
	return war, nil
}

// RecordWarScoreV2 records points for a clan in an active war.
func RecordWarScoreV2(ctx context.Context, pool *pgxpool.Pool, warID, clanID int64, points int) error {
	// Determine which column to update
	var clanACol bool
	err := pool.QueryRow(ctx, `
		SELECT clan_a_id = $2 FROM clan_wars_v2 WHERE id = $1 AND status = 'active'`,
		warID, clanID).Scan(&clanACol)
	if err != nil {
		return errors.New("war not found or not active")
	}

	if clanACol {
		_, err = pool.Exec(ctx, `UPDATE clan_wars_v2 SET score_a = score_a + $1 WHERE id = $2`, points, warID)
	} else {
		_, err = pool.Exec(ctx, `UPDATE clan_wars_v2 SET score_b = score_b + $1 WHERE id = $2`, points, warID)
	}
	return err
}

// CompleteWar ends a war and calculates rating changes.
func CompleteWar(ctx context.Context, pool *pgxpool.Pool, warID int64) (*ClanWarV2, error) {
	war := &ClanWarV2{}
	err := pool.QueryRow(ctx, `
		SELECT id, season_id, clan_a_id, clan_b_id, status,
		       score_a, score_b, war_rating_a, war_rating_b
		FROM clan_wars_v2 WHERE id = $1 AND status = 'active'`, warID).Scan(
		&war.ID, &war.SeasonID, &war.ClanAID, &war.ClanBID, &war.Status,
		&war.ScoreA, &war.ScoreB, &war.WarRatingA, &war.WarRatingB)
	if err != nil {
		return nil, errors.New("active war not found")
	}

	// Determine winner
	var winnerID int64
	var loserID int64
	var ratingDelta int
	var winnerRating, loserRating int

	if war.ScoreA > war.ScoreB {
		winnerID = war.ClanAID
		loserID = war.ClanBID
		winnerRating = war.WarRatingA
		loserRating = war.WarRatingB
		ratingDelta = calculateRatingDelta(winnerRating, loserRating, true)
		war.RatingDeltaA = ratingDelta
		war.RatingDeltaB = -ratingDelta
	} else if war.ScoreB > war.ScoreA {
		winnerID = war.ClanBID
		loserID = war.ClanAID
		winnerRating = war.WarRatingB
		loserRating = war.WarRatingA
		ratingDelta = calculateRatingDelta(winnerRating, loserRating, true)
		war.RatingDeltaB = ratingDelta
		war.RatingDeltaA = -ratingDelta
	} else {
		// Draw — small delta for both
		ratingDelta = WarRatingKFactor / 4
		war.RatingDeltaA = ratingDelta
		war.RatingDeltaB = ratingDelta
		winnerID = 0
	}

	now := time.Now().UTC()
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Update war status
	err = tx.QueryRow(ctx, `
		UPDATE clan_wars_v2 SET status = 'completed', ended_at = $1,
			rating_delta_a = $2, rating_delta_b = $3
		WHERE id = $4
		RETURNING id, season_id, clan_a_id, clan_b_id, status,
		          score_a, score_b, rating_delta_a, rating_delta_b, prepared_at, started_at, ended_at`,
		now, war.RatingDeltaA, war.RatingDeltaB, warID).Scan(
		&war.ID, &war.SeasonID, &war.ClanAID, &war.ClanBID, &war.Status,
		&war.ScoreA, &war.ScoreB, &war.RatingDeltaA, &war.RatingDeltaB,
		&war.PreparedAt, &war.StartedAt, &war.EndedAt)
	if err != nil {
		return nil, err
	}

	// Update ratings for both clans
	if winnerID != 0 {
		// Winner
		_, err = tx.Exec(ctx, `
			UPDATE clan_war_ratings SET
				rating = rating + $1,
				wins = wins + 1,
				current_streak = CASE WHEN current_streak >= 0 THEN current_streak + 1 ELSE 1 END,
				best_rating = GREATEST(best_rating, rating + $1)
			WHERE clan_id = $2`, ratingDelta, winnerID)
		if err != nil {
			return nil, err
		}

		// Loser
		_, err = tx.Exec(ctx, `
			UPDATE clan_war_ratings SET
				rating = GREATEST(0, rating - $1),
				losses = losses + 1,
				current_streak = CASE WHEN current_streak <= 0 THEN current_streak - 1 ELSE -1 END
			WHERE clan_id = $2`, ratingDelta, loserID)
		if err != nil {
			return nil, err
		}
	} else {
		// Draw
		_, err = tx.Exec(ctx, `
			UPDATE clan_war_ratings SET
				rating = rating + $1,
				draws = draws + 1
			WHERE clan_id IN ($2, $3)`,
			ratingDelta, war.ClanAID, war.ClanBID)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return war, nil
}

func calculateRatingDelta(myRating, opponentRating int, won bool) int {
	expected := 1.0 / (1.0 + math.Pow(10, float64(opponentRating-myRating)/400.0))
	score := 0.0
	if won {
		score = 1.0
	}
	return int(float64(WarRatingKFactor) * (score - expected))
}

// ─── War Queries ─────────────────────────────────────────────────────────

func GetActiveWarForClan(ctx context.Context, pool *pgxpool.Pool, clanID int64) (*ClanWarV2, error) {
	war := &ClanWarV2{}
	err := pool.QueryRow(ctx, `
		SELECT w.id, w.season_id, w.clan_a_id, w.clan_b_id, w.status,
		       w.score_a, w.score_b, w.war_rating_a, w.war_rating_b,
		       w.rating_delta_a, w.rating_delta_b, w.prepared_at, w.started_at, w.ended_at,
		       ca.name as clan_a_name, ca.tag as clan_a_tag,
		       cb.name as clan_b_name, cb.tag as clan_b_tag
		FROM clan_wars_v2 w
		JOIN clans ca ON ca.id = w.clan_a_id
		JOIN clans cb ON cb.id = w.clan_b_id
		WHERE (w.clan_a_id = $1 OR w.clan_b_id = $1)
		  AND w.status IN ('pending', 'active')
		ORDER BY w.prepared_at DESC
		LIMIT 1`, clanID).Scan(
		&war.ID, &war.SeasonID, &war.ClanAID, &war.ClanBID, &war.Status,
		&war.ScoreA, &war.ScoreB, &war.WarRatingA, &war.WarRatingB,
		&war.RatingDeltaA, &war.RatingDeltaB,
		&war.PreparedAt, &war.StartedAt, &war.EndedAt,
		&war.ClanAName, &war.ClanATag, &war.ClanBName, &war.ClanBTag)
	if err != nil {
		return nil, err
	}
	return war, nil
}

func GetWarHistory(ctx context.Context, pool *pgxpool.Pool, clanID int64, limit int) ([]ClanWarV2, error) {
	if limit < 1 || limit > 50 {
		limit = 20
	}
	rows, err := pool.Query(ctx, `
		SELECT w.id, w.season_id, w.clan_a_id, w.clan_b_id, w.status,
		       w.score_a, w.score_b, w.war_rating_a, w.war_rating_b,
		       w.rating_delta_a, w.rating_delta_b, w.prepared_at, w.started_at, w.ended_at,
		       ca.name, ca.tag, cb.name, cb.tag
		FROM clan_wars_v2 w
		JOIN clans ca ON ca.id = w.clan_a_id
		JOIN clans cb ON cb.id = w.clan_b_id
		WHERE (w.clan_a_id = $1 OR w.clan_b_id = $1)
		ORDER BY w.prepared_at DESC
		LIMIT $2`, clanID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var wars []ClanWarV2
	for rows.Next() {
		var w ClanWarV2
		if err := rows.Scan(&w.ID, &w.SeasonID, &w.ClanAID, &w.ClanBID, &w.Status,
			&w.ScoreA, &w.ScoreB, &w.WarRatingA, &w.WarRatingB,
			&w.RatingDeltaA, &w.RatingDeltaB,
			&w.PreparedAt, &w.StartedAt, &w.EndedAt,
			&w.ClanAName, &w.ClanATag, &w.ClanBName, &w.ClanBTag); err != nil {
			return nil, err
		}
		wars = append(wars, w)
	}
	return wars, nil
}

func GetWarLeaderboard(ctx context.Context, pool *pgxpool.Pool, limit int) ([]struct {
	ClanID       int64  `json:"clan_id"`
	ClanName     string `json:"clan_name"`
	ClanTag      string `json:"clan_tag"`
	Rating       int    `json:"rating"`
	Wins         int    `json:"wins"`
	Losses       int    `json:"losses"`
	CurrentStreak int   `json:"current_streak"`
	Tier         string `json:"tier"`
	Rank         int    `json:"rank"`
}, error) {
	if limit < 1 || limit > 200 {
		limit = 100
	}
	rows, err := pool.Query(ctx, `
		SELECT wr.clan_id, c.name, c.tag, wr.rating, wr.wins, wr.losses, wr.current_streak
		FROM clan_war_ratings wr
		JOIN clans c ON c.id = wr.clan_id
		WHERE wr.wins + wr.losses + wr.draws > 0
		ORDER BY wr.rating DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []struct {
		ClanID        int64  `json:"clan_id"`
		ClanName      string `json:"clan_name"`
		ClanTag       string `json:"clan_tag"`
		Rating        int    `json:"rating"`
		Wins          int    `json:"wins"`
		Losses        int    `json:"losses"`
		CurrentStreak int    `json:"current_streak"`
		Tier          string `json:"tier"`
		Rank          int    `json:"rank"`
	}
	rank := 1
	for rows.Next() {
		var e struct {
			ClanID        int64  `json:"clan_id"`
			ClanName      string `json:"clan_name"`
			ClanTag       string `json:"clan_tag"`
			Rating        int    `json:"rating"`
			Wins          int    `json:"wins"`
			Losses        int    `json:"losses"`
			CurrentStreak int    `json:"current_streak"`
			Tier          string `json:"tier"`
			Rank          int    `json:"rank"`
		}
		if err := rows.Scan(&e.ClanID, &e.ClanName, &e.ClanTag,
			&e.Rating, &e.Wins, &e.Losses, &e.CurrentStreak); err != nil {
			return nil, err
		}
		_, e.Tier = GetWarTier(e.Rating)
		e.Rank = rank
		entries = append(entries, e)
		rank++
	}
	return entries, nil
}

// ─── War Rewards ─────────────────────────────────────────────────────────

func CalculateWarRewards(war *ClanWarV2, participantKills int) Reward {
	rating := max(war.WarRatingA, war.WarRatingB)
	if rating == 0 {
		rating = 1500
	}

	// Base rewards scale with rating
	baseCoins := int64(500 + rating/10)
	baseXP := 500 + rating/5

	var diamonds int64

	if war.ScoreA != war.ScoreB {
		// Winner bonus
		baseCoins += int64(rating / 5)
		baseXP += rating / 3
		diamonds = int64(5 + rating/200)

		// Warrior tier crates: silver (<1800), gold (1800-2400), platinum (2400-3000), elite (3000+)
		var crateTier string
		if rating >= 3000 {
			crateTier = "warrior_elite"
		} else if rating >= 2400 {
			crateTier = "warrior_platinum"
		} else if rating >= 1800 {
			crateTier = "warrior_gold"
		} else {
			crateTier = "warrior_silver"
		}
		_ = crateTier // used for future crate reward distribution
	} else {
		// Draw: smaller rewards
		diamonds = int64(2 + rating/500)
	}

	// Performance bonus
	perfMult := 1.0 + float64(participantKills)*0.05
	if perfMult > 2.0 {
		perfMult = 2.0
	}

	return Reward{
		Coins:    int64(float64(baseCoins) * perfMult),
		Diamonds: int64(float64(diamonds) * perfMult),
		XP:       int(float64(baseXP) * perfMult),
	}
}

// ─── Clan War Seasons Auto-Check ────────────────────────────────────────

func CheckWarSeasonEnd(ctx context.Context, pool *pgxpool.Pool) ([]int64, error) {
	// Find seasons that have ended
	rows, err := pool.Query(ctx, `
		SELECT id FROM clan_war_seasons
		WHERE status = 'active' AND ends_at <= now()`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var endedSeasons []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		endedSeasons = append(endedSeasons, id)
	}

	for _, id := range endedSeasons {
		_ = EndWarSeason(ctx, pool, id)
	}

	return endedSeasons, nil
}

// ─── War Participant Tracking ───────────────────────────────────────────

func RecordWarParticipation(ctx context.Context, pool *pgxpool.Pool, warID, playerID int64, kills, deaths, score int) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO clan_war_participants (war_id, player_id, kills, deaths, score, participated)
		VALUES ($1, $2, $3, $4, $5, TRUE)
		ON CONFLICT (war_id, player_id) DO UPDATE SET
			kills = clan_war_participants.kills + $3,
			deaths = clan_war_participants.deaths + $4,
			score = clan_war_participants.score + $5`,
		warID, playerID, kills, deaths, score)
	return err
}

func GetWarParticipants(ctx context.Context, pool *pgxpool.Pool, warID int64) ([]ClanWarParticipant, error) {
	rows, err := pool.Query(ctx, `
		SELECT p.player_id, pl.username, cm.role,
		       COALESCE(p.kills, 0), COALESCE(p.deaths, 0),
		       COALESCE(p.score, 0), COALESCE(p.participated, FALSE)
		FROM clan_war_participants p
		JOIN players pl ON pl.id = p.player_id
		LEFT JOIN clan_members cm ON cm.player_id = p.player_id
		WHERE p.war_id = $1
		ORDER BY p.score DESC`, warID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var participants []ClanWarParticipant
	for rows.Next() {
		var p ClanWarParticipant
		if err := rows.Scan(&p.PlayerID, &p.Username, &p.Role,
			&p.Kills, &p.Deaths, &p.Score, &p.Participated); err != nil {
			return nil, err
		}
		participants = append(participants, p)
	}
	return participants, nil
}

// ─── Seed War Season Rewards ───────────────────────────────────────────

func GetWarSeasonReward(seasonID int64, finalRating int) string {
	_, tier := GetWarTier(finalRating)
	return tier
}
