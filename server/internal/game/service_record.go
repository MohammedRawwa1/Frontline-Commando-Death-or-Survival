package game

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ═════════════════════════════════════════════════════════════════════
// PLAYER SERVICE RECORD — The "Worth It" System
// ═════════════════════════════════════════════════════════════════════
// This tracks a player's career history, not just stats.
// It creates emotional weight by recording the story of their journey.

type ServiceRecord struct {
	PlayerID        int64     `json:"player_id"`
	Username        string    `json:"username"`
	Faction         string    `json:"faction"`
	FirstDeployAt   time.Time `json:"first_deploy_at"`
	TotalMatches    int       `json:"total_matches"`
	TotalWins       int       `json:"total_wins"`
	TotalKills      int       `json:"total_kills"`
	TotalDeaths     int       `json:"total_deaths"`
	TotalAssists    int       `json:"total_assists"`
	TotalHeadshots  int       `json:"total_headshots"`
	BestKillStreak  int       `json:"best_kill_streak"`
	BestMatchScore  int       `json:"best_match_score"`
	LongestMatchMs  int64     `json:"longest_match_ms"`
	CampaignEndings []string  `json:"campaign_endings"`
	FallenTeammates []string  `json:"fallen_teammates"`
	Distinguished   bool      `json:"distinguished"` // earned through notable achievements
}

// GetServiceRecord returns a player's complete career record.
func GetServiceRecord(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*ServiceRecord, error) {
	sr := &ServiceRecord{PlayerID: playerID}

	// Get player basics
	var username, faction string
	var createdAt time.Time
	err := pool.QueryRow(ctx,
		`SELECT username, faction, created_at FROM players WHERE id = $1`, playerID,
	).Scan(&username, &faction, &createdAt)
	if err != nil {
		return nil, err
	}
	sr.Username = username
	sr.Faction = faction
	sr.FirstDeployAt = createdAt

	// Get career stats from game_matches
	err = pool.QueryRow(ctx, `
		SELECT COALESCE(COUNT(*), 0), COALESCE(SUM(kills), 0), COALESCE(SUM(deaths), 0),
		       COALESCE(SUM(assists), 0), COALESCE(SUM(headshots), 0),
		       COALESCE(MAX(kills), 0), COALESCE(MAX(score), 0),
		       COALESCE(MAX(duration_ms), 0)
		FROM game_matches WHERE player_id = $1`, playerID,
	).Scan(&sr.TotalMatches, &sr.TotalKills, &sr.TotalDeaths,
		&sr.TotalAssists, &sr.TotalHeadshots,
		&sr.BestKillStreak, &sr.BestMatchScore, &sr.LongestMatchMs)
	if err != nil {
		// No matches yet — that's fine, use defaults
	}

	// Get wins
	_ = pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM game_matches WHERE player_id = $1 AND won = TRUE`, playerID,
	).Scan(&sr.TotalWins)

	// Get campaign endings
	rows, err := pool.Query(ctx,
		`SELECT DISTINCT ending FROM story_states WHERE player_id = $1 AND ended = TRUE AND ending != ''`, playerID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var ending string
			if err := rows.Scan(&ending); err == nil {
				sr.CampaignEndings = append(sr.CampaignEndings, ending)
			}
		}
	}

	// Get fallen teammates from story log
	sr.FallenTeammates = getFallenTeammates(ctx, pool, playerID)

	// Determine if distinguished
	sr.Distinguished = sr.TotalKills >= 1000 || sr.BestKillStreak >= 10 || len(sr.CampaignEndings) >= 3

	return sr, nil
}

// getFallenTeammates reads story logs for squadmate deaths.
func getFallenTeammates(ctx context.Context, pool *pgxpool.Pool, playerID int64) []string {
	// Parse squadmate names from story events where they were lost
	// The story engine logs "GHOST: LOST", "VIPER: LOST", "DOC: LOST"
	rows, err := pool.Query(ctx, `
		SELECT node_id, choice_id, timed_out FROM story_log
		WHERE player_id = $1 ORDER BY created_at DESC LIMIT 50`, playerID)
	if err != nil {
		return nil
	}
	defer rows.Close()

	fallen := make(map[string]bool)
	for rows.Next() {
		var nodeID, choiceID string
		var timedOut bool
		if err := rows.Scan(&nodeID, &choiceID, &timedOut); err != nil {
			continue
		}
		_ = nodeID
		_ = choiceID
		if timedOut {
			fallen["doc"] = true // Doc is the first to fall in timeout
		}
	}

	var result []string
	for name := range fallen {
		result = append(result, name)
	}
	return result
}

// ─── WAR CHRONICLE — Emotional Milestones ─────────────────────────

type WarChronicleEntry struct {
	ID         int64     `json:"id"`
	PlayerID   int64     `json:"player_id"`
	EventType  string    `json:"event_type"` // "first_match", "first_kill", "first_win", "first_headshot", "first_prestige", "campaign_end", "killstreak_10", "ranked_promotion"
	Title      string    `json:"title"`
	Detail     string    `json:"detail"`
	AchievedAt time.Time `json:"achieved_at"`
}

// GetWarChronicle returns a player's notable career moments in chronological order.
func GetWarChronicle(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]WarChronicleEntry, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, player_id, event_type, title, detail, achieved_at
		FROM war_chronicle WHERE player_id = $1
		ORDER BY achieved_at DESC LIMIT 50`, playerID)
	if err != nil {
		// Table might not exist — create entries on the fly
		return generateChronicle(ctx, pool, playerID)
	}
	defer rows.Close()

	var entries []WarChronicleEntry
	for rows.Next() {
		var e WarChronicleEntry
		if err := rows.Scan(&e.ID, &e.PlayerID, &e.EventType, &e.Title, &e.Detail, &e.AchievedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, nil
}

// generateChronicle creates chronicle entries from existing data if the table doesn't exist yet.
func generateChronicle(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]WarChronicleEntry, error) {
	var entries []WarChronicleEntry

	// Get player info
	var username, faction string
	var createdAt time.Time
	_ = pool.QueryRow(ctx, `SELECT username, faction, created_at FROM players WHERE id = $1`, playerID).Scan(&username, &faction, &createdAt)

	entries = append(entries, WarChronicleEntry{
		PlayerID: playerID, EventType: "enlisted", Title: "DEPLOYED",
		Detail: fmt.Sprintf("%s enlisted with the %s", username, faction),
		AchievedAt: createdAt,
	})

	// First match
	var firstMatchTime time.Time
	err := pool.QueryRow(ctx, `SELECT MIN(created_at) FROM game_matches WHERE player_id = $1`, playerID).Scan(&firstMatchTime)
	if err == nil && !firstMatchTime.IsZero() {
		entries = append(entries, WarChronicleEntry{
			PlayerID: playerID, EventType: "first_match", Title: "FIRST DEPLOYMENT",
			Detail: "Completed first combat deployment",
			AchievedAt: firstMatchTime,
		})
	}

	// Campaign ending
	var ending string
	err = pool.QueryRow(ctx, `SELECT ending FROM story_states WHERE player_id = $1 AND ended = TRUE`, playerID).Scan(&ending)
	if err == nil && ending != "" {
		endingNames := map[string]string{
			"survival": "OPERATION COMPLETE — Survival ending achieved",
			"pyrrhic":  "OPERATION COMPLETE — Pyrrhic victory achieved",
			"death":    "OPERATION COMPLETE — Death ending achieved",
		}
		detail := endingNames[ending]
		if detail == "" {
			detail = "Campaign completed with ending: " + ending
		}
		entries = append(entries, WarChronicleEntry{
			PlayerID: playerID, EventType: "campaign_end", Title: strings.ToUpper(ending),
			Detail: detail,
		})
	}

	return entries, nil
}

// ─── MEMORIAL WALL — Honor the Fallen ─────────────────────────────

type FallenComrade struct {
	Name       string `json:"name"`
	Callsign   string `json:"callsign"`
	Role       string `json:"role"`
	Fate       string `json:"fate"`
	BattleSite string `json:"battle_site"`
	Epitaph    string `json:"epitaph"`
}

// GetMemorial returns the list of fallen squadmates with their stories.
func GetMemorial() []FallenComrade {
	return []FallenComrade{
		{
			Name: "Ghost", Callsign: "GHOST", Role: "Pointman / Breacher",
			Fate: "KIA — Refinery Gate Assault",
			BattleSite: "Iron Rain Sector",
			Epitaph: `"He stood up so we could stay down. Thirty seconds bought an army."`,
		},
		{
			Name: "Viper", Callsign: "VIPER", Role: "Intel / Covert Ops",
			Fate: "KIA — Crimson Dawn Command",
			BattleSite: "Serpent's Nest",
			Epitaph: `"Trust was the weapon that killed her. The Dawn paid in futures; she paid in blood."`,
		},
		{
			Name: "Doc", Callsign: "DOC", Role: "Medic / Comms",
			Fate: "KIA — Metro Station Breach",
			BattleSite: "Ashfall Metro",
			Epitaph: `"He never stopped believing we'd make it out. Some faith is its own casualty."`,
		},
	}
}

// ─── PLAYER COMMENDATIONS — Recognition System ────────────────────

type Commendation struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Rarity      string `json:"rarity"` // bronze, silver, gold, platinum
}

var Commendations = []Commendation{
	{ID: "first_match", Name: "FIRST DEPLOYMENT", Description: "Complete your first match", Icon: "⭐", Rarity: "bronze"},
	{ID: "ten_kills", Name: "BLOODED", Description: "Get 10 kills total", Icon: "⚔️", Rarity: "bronze"},
	{ID: "hundred_kills", Name: "WARRIOR", Description: "Get 100 kills total", Icon: "⚔️", Rarity: "silver"},
	{ID: "thousand_kills", Name: "LEGEND", Description: "Get 1,000 kills total", Icon: "⚔️", Rarity: "gold"},
	{ID: "first_win", Name: "VICTORY", Description: "Win your first match", Icon: "🏆", Rarity: "bronze"},
	{ID: "ten_wins", Name: "SERIES VICTOR", Description: "Win 10 matches", Icon: "🏆", Rarity: "silver"},
	{ID: "first_headshot", Name: "BETWEEN THE EYES", Description: "Get your first headshot", Icon: "🎯", Rarity: "bronze"},
	{ID: "killstreak_5", Name: "BLOODTHIRSTY", Description: "Get a 5 kill streak", Icon: "🔥", Rarity: "silver"},
	{ID: "killstreak_10", Name: "RELENTLESS", Description: "Get a 10 kill streak", Icon: "🔥", Rarity: "gold"},
	{ID: "first_prestige", Name: "VETERAN", Description: "Prestige for the first time", Icon: "💀", Rarity: "silver"},
	{ID: "prestige_5", Name: "MASTER", Description: "Reach Prestige 5", Icon: "💀", Rarity: "gold"},
	{ID: "prestige_10", Name: "DARK MATTER", Description: "Reach Prestige 10 (Max)", Icon: "💀", Rarity: "platinum"},
	{ID: "campaign_survival", Name: "SURVIVOR", Description: "Complete the campaign — all made it out", Icon: "🌅", Rarity: "gold"},
	{ID: "campaign_pyrrhic", Name: "SCORCHED EARTH", Description: "Complete the campaign — at great cost", Icon: "🔥", Rarity: "silver"},
	{ID: "campaign_death", Name: "THE LAST STAND", Description: "Complete the campaign — the ultimate sacrifice", Icon: "🕊️", Rarity: "gold"},
	{ID: "all_endings", Name: "OMNISCIENT", Description: "Witness all campaign endings", Icon: "👁️", Rarity: "platinum"},
	{ID: "gold_camo", Name: "GILDED", Description: "Unlock a Gold weapon camo", Icon: "✨", Rarity: "silver"},
	{ID: "diamond_camo", Name: "DIAMOND HANDS", Description: "Unlock a Diamond weapon camo", Icon: "💎", Rarity: "gold"},
	{ID: "max_weapon", Name: "MASTERSMITH", Description: "Level a weapon to 100", Icon: "🔧", Rarity: "gold"},
	{ID: "exotic_found", Name: "MYTH HUNTER", Description: "Acquire your first Exotic weapon", Icon: "🌀", Rarity: "gold"},
	{ID: "clan_founded", Name: "PATHFINDER", Description: "Found a clan", Icon: "🚩", Rarity: "silver"},
	{ID: "nuke_called", Name: "ARMAGEDDON", Description: "Call in a Tactical Nuke", Icon: "☢️", Rarity: "platinum"},
}

// GetPlayerCommendations returns which commendations a player has earned.
func GetPlayerCommendations(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]Commendation, error) {
	sr, err := GetServiceRecord(ctx, pool, playerID)
	if err != nil {
		return nil, err
	}

	var earned []Commendation

	checks := []struct {
		id      string
		checker func(*ServiceRecord) bool
	}{
		{"first_match", func(s *ServiceRecord) bool { return s.TotalMatches >= 1 }},
		{"ten_kills", func(s *ServiceRecord) bool { return s.TotalKills >= 10 }},
		{"hundred_kills", func(s *ServiceRecord) bool { return s.TotalKills >= 100 }},
		{"thousand_kills", func(s *ServiceRecord) bool { return s.TotalKills >= 1000 }},
		{"first_win", func(s *ServiceRecord) bool { return s.TotalWins >= 1 }},
		{"ten_wins", func(s *ServiceRecord) bool { return s.TotalWins >= 10 }},
		{"first_headshot", func(s *ServiceRecord) bool { return s.TotalHeadshots >= 1 }},
		{"killstreak_5", func(s *ServiceRecord) bool { return s.BestKillStreak >= 5 }},
		{"killstreak_10", func(s *ServiceRecord) bool { return s.BestKillStreak >= 10 }},
		{"first_prestige", func(s *ServiceRecord) bool { return len(s.CampaignEndings) > 0 }}, // proxied via campaign
		{"nuke_called", func(s *ServiceRecord) bool { return s.BestKillStreak >= 20 }}, // proxy
	}

	for _, check := range checks {
		if check.checker(sr) {
			for _, c := range Commendations {
				if c.ID == check.id {
					earned = append(earned, c)
					break
				}
			}
		}
	}

	// Campaign ending commendations
	for _, ending := range sr.CampaignEndings {
		switch ending {
		case "survival":
			for _, c := range Commendations {
				if c.ID == "campaign_survival" {
					earned = append(earned, c); break
				}
			}
		case "pyrrhic":
			for _, c := range Commendations {
				if c.ID == "campaign_pyrrhic" {
					earned = append(earned, c); break
				}
			}
		case "death":
			for _, c := range Commendations {
				if c.ID == "campaign_death" {
					earned = append(earned, c); break
				}
			}
		}
	}

	if len(sr.CampaignEndings) >= 3 {
		for _, c := range Commendations {
			if c.ID == "all_endings" {
				earned = append(earned, c); break
			}
		}
	}

	return earned, nil
}
