// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — ACHIEVEMENT SYSTEM
// ═════════════════════════════════════════════════════════════════════
// 50+ achievements across 5 categories with tiered badges (bronze→master),
// progress tracking, and reward unlocks.
//
// Patterns from: Xbox Achievements, PlayStation Trophies, Steam Badges,
// COD Challenges, PUBG Career Achievements
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Types ──────────────────────────────────────────────────────────────

type AchievementCategory string

const (
	AchCategoryCombat      AchievementCategory = "combat"
	AchCategoryProgression AchievementCategory = "progression"
	AchCategorySocial      AchievementCategory = "social"
	AchCategoryExploration AchievementCategory = "exploration"
	AchCategorySpecial     AchievementCategory = "special"
)

type AchievementTier string

const (
	AchBronze   AchievementTier = "bronze"
	AchSilver   AchievementTier = "silver"
	AchGold     AchievementTier = "gold"
	AchPlatinum AchievementTier = "platinum"
	AchMaster   AchievementTier = "master"
)

type Achievement struct {
	ID           string              `json:"id"`
	Name         string              `json:"name"`
	Description  string              `json:"description"`
	Category     AchievementCategory `json:"category"`
	Tier         AchievementTier     `json:"tier"`
	Icon         string              `json:"icon"`
	Hidden       bool                `json:"hidden,omitempty"`
	MaxProgress  int                 `json:"max_progress"`
	RewardCoins  int64               `json:"reward_coins,omitempty"`
	RewardDiamonds int64             `json:"reward_diamonds,omitempty"`
	RewardTitle  string              `json:"reward_title,omitempty"`
}

type PlayerAchievement struct {
	AchievementID string    `json:"achievement_id"`
	Progress      int       `json:"progress"`
	MaxProgress   int       `json:"max_progress"`
	Unlocked      bool      `json:"unlocked"`
	UnlockedAt    *time.Time `json:"unlocked_at,omitempty"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Category      string    `json:"category"`
	Tier          string    `json:"tier"`
	Icon          string    `json:"icon"`
	Hidden        bool      `json:"hidden"`
	RewardCoins   int64     `json:"reward_coins"`
	RewardDiamonds int64    `json:"reward_diamonds"`
	RewardTitle   string    `json:"reward_title,omitempty"`
}

// ─── Achievement Definitions ────────────────────────────────────────────

// AllAchievements is the master list of all 52 achievements.
var AllAchievements = []Achievement{
	// ═══ COMBAT (15 achievements) ═══════════════════════════════════
	{
		ID: "combat_first_kill", Name: "First Blood",
		Description: "Get your first kill in any mode",
		Category: AchCategoryCombat, Tier: AchBronze, Icon: "⚔️",
		MaxProgress: 1, RewardCoins: 100,
	},
	{
		ID: "combat_10_kills", Name: "Getting Started",
		Description: "Get 10 kills total",
		Category: AchCategoryCombat, Tier: AchBronze, Icon: "🎯",
		MaxProgress: 10, RewardCoins: 250,
	},
	{
		ID: "combat_100_kills", Name: "War Machine",
		Description: "Get 100 kills total",
		Category: AchCategoryCombat, Tier: AchSilver, Icon: "💀",
		MaxProgress: 100, RewardCoins: 500, RewardDiamonds: 10,
	},
	{
		ID: "combat_1000_kills", Name: "Legendary Warrior",
		Description: "Get 1,000 kills total",
		Category: AchCategoryCombat, Tier: AchGold, Icon: "👑",
		MaxProgress: 1000, RewardCoins: 2000, RewardDiamonds: 50,
	},
	{
		ID: "combat_5000_kills", Name: "Unstoppable Force",
		Description: "Get 5,000 kills total",
		Category: AchCategoryCombat, Tier: AchPlatinum, Icon: "🔥",
		MaxProgress: 5000, RewardCoins: 10000, RewardDiamonds: 200,
	},
	{
		ID: "combat_headshot_10", Name: "Precision Aim",
		Description: "Get 10 headshots",
		Category: AchCategoryCombat, Tier: AchSilver, Icon: "🎯",
		MaxProgress: 10, RewardCoins: 500,
	},
	{
		ID: "combat_headshot_100", Name: "Deadly Accuracy",
		Description: "Get 100 headshots",
		Category: AchCategoryCombat, Tier: AchGold, Icon: "💥",
		MaxProgress: 100, RewardCoins: 2000, RewardDiamonds: 25,
	},
	{
		ID: "combat_headshot_500", Name: "The Professional",
		Description: "Get 500 headshots",
		Category: AchCategoryCombat, Tier: AchPlatinum, Icon: "🎯",
		MaxProgress: 500, RewardCoins: 7500, RewardDiamonds: 100,
	},
	{
		ID: "combat_10_streak", Name: "On Fire",
		Description: "Get a 10-kill streak without dying",
		Category: AchCategoryCombat, Tier: AchSilver, Icon: "🔥",
		MaxProgress: 1, RewardCoins: 1000, RewardDiamonds: 15,
	},
	{
		ID: "combat_20_streak", Name: "Unkillable",
		Description: "Get a 20-kill streak without dying",
		Category: AchCategoryCombat, Tier: AchGold, Icon: "🛡️",
		MaxProgress: 1, RewardCoins: 3000, RewardDiamonds: 50,
	},
	{
		ID: "combat_50_streak", Name: "God Mode",
		Description: "Get a 50-kill streak without dying",
		Category: AchCategoryCombat, Tier: AchMaster, Icon: "⭐",
		MaxProgress: 1, RewardCoins: 15000, RewardDiamonds: 300,
	},
	{
		ID: "combat_5_weapons", Name: "Arsenal",
		Description: "Get kills with 5 different weapons",
		Category: AchCategoryCombat, Tier: AchSilver, Icon: "🔫",
		MaxProgress: 5, RewardCoins: 750,
	},
	{
		ID: "combat_all_weapon_types", Name: "Weapons Master",
		Description: "Get kills with every weapon type",
		Category: AchCategoryCombat, Tier: AchPlatinum, Icon: "🏆",
		MaxProgress: 1, RewardCoins: 5000, RewardDiamonds: 100,
	},
	{
		ID: "combat_10_killstreak_uses", Name: "Tactical Genius",
		Description: "Use 10 killstreaks",
		Category: AchCategoryCombat, Tier: AchSilver, Icon: "📡",
		MaxProgress: 10, RewardCoins: 1000,
	},
	{
		ID: "combat_no_death_match", Name: "Flawless Victory",
		Description: "Win a match without dying",
		Category: AchCategoryCombat, Tier: AchGold, Icon: "💎",
		MaxProgress: 1, RewardCoins: 2500, RewardDiamonds: 30,
	},

	// ═══ PROGRESSION (12 achievements) ════════════════════════════
	{
		ID: "prog_level_10", Name: "Recruit",
		Description: "Reach player level 10",
		Category: AchCategoryProgression, Tier: AchBronze, Icon: "📈",
		MaxProgress: 10, RewardCoins: 200,
	},
	{
		ID: "prog_level_25", Name: "Veteran",
		Description: "Reach player level 25",
		Category: AchCategoryProgression, Tier: AchSilver, Icon: "🎖️",
		MaxProgress: 25, RewardCoins: 500, RewardDiamonds: 10,
	},
	{
		ID: "prog_level_50", Name: "Elite",
		Description: "Reach player level 50",
		Category: AchCategoryProgression, Tier: AchGold, Icon: "🌟",
		MaxProgress: 50, RewardCoins: 1500, RewardDiamonds: 30,
	},
	{
		ID: "prog_level_100", Name: "Legend",
		Description: "Reach player level 100",
		Category: AchCategoryProgression, Tier: AchPlatinum, Icon: "👑",
		MaxProgress: 100, RewardCoins: 5000, RewardDiamonds: 100,
	},
	{
		ID: "prog_prestige_1", Name: "New Beginning",
		Description: "Prestige for the first time",
		Category: AchCategoryProgression, Tier: AchSilver, Icon: "🔄",
		MaxProgress: 1, RewardCoins: 1000, RewardDiamonds: 20,
	},
	{
		ID: "prog_prestige_5", Name: "Dedicated",
		Description: "Reach Prestige level 5",
		Category: AchCategoryProgression, Tier: AchGold, Icon: "⭐",
		MaxProgress: 5, RewardCoins: 3000, RewardDiamonds: 50,
	},
	{
		ID: "prog_prestige_10", Name: "The Prestigious",
		Description: "Reach Prestige level 10",
		Category: AchCategoryProgression, Tier: AchMaster, Icon: "💫",
		MaxProgress: 10, RewardCoins: 10000, RewardDiamonds: 200,
	},
	{
		ID: "prog_gold_camo", Name: "Golden Touch",
		Description: "Unlock a Gold camo",
		Category: AchCategoryProgression, Tier: AchSilver, Icon: "✨",
		MaxProgress: 1, RewardCoins: 750,
	},
	{
		ID: "prog_diamond_camo", Name: "Shine Bright",
		Description: "Unlock a Diamond camo",
		Category: AchCategoryProgression, Tier: AchGold, Icon: "💎",
		MaxProgress: 1, RewardCoins: 2000, RewardDiamonds: 30,
	},
	{
		ID: "prog_damascus_camo", Name: "The Grind",
		Description: "Unlock Damascus camo",
		Category: AchCategoryProgression, Tier: AchPlatinum, Icon: "🏆",
		MaxProgress: 1, RewardCoins: 7500, RewardDiamonds: 150,
	},
	{
		ID: "prog_dark_matter", Name: "Obsidian",
		Description: "Unlock Dark Matter camo",
		Category: AchCategoryProgression, Tier: AchMaster, Icon: "🪐",
		MaxProgress: 1, RewardCoins: 20000, RewardDiamonds: 500,
	},
	{
		ID: "prog_battle_pass_10", Name: "Seasoned",
		Description: "Complete 10 Battle Pass tiers",
		Category: AchCategoryProgression, Tier: AchSilver, Icon: "🎫",
		MaxProgress: 10, RewardCoins: 1000,
	},

	// ═══ SOCIAL (10 achievements) ═══════════════════════════════
	{
		ID: "social_join_clan", Name: "Together Strong",
		Description: "Join a clan",
		Category: AchCategorySocial, Tier: AchBronze, Icon: "🤝",
		MaxProgress: 1, RewardCoins: 200,
	},
	{
		ID: "social_create_clan", Name: "Leader",
		Description: "Create your own clan",
		Category: AchCategorySocial, Tier: AchSilver, Icon: "👑",
		MaxProgress: 1, RewardCoins: 500,
	},
	{
		ID: "social_clan_level_5", Name: "Growing Strong",
		Description: "Help your clan reach level 5",
		Category: AchCategorySocial, Tier: AchSilver, Icon: "📊",
		MaxProgress: 5, RewardCoins: 1000,
	},
	{
		ID: "social_clan_level_10", Name: "Clan Powerhouse",
		Description: "Help your clan reach level 10",
		Category: AchCategorySocial, Tier: AchGold, Icon: "🏰",
		MaxProgress: 10, RewardCoins: 3000, RewardDiamonds: 50,
	},
	{
		ID: "social_war_win", Name: "Victory!",
		Description: "Win your first clan war",
		Category: AchCategorySocial, Tier: AchSilver, Icon: "🏆",
		MaxProgress: 1, RewardCoins: 1000, RewardDiamonds: 15,
	},
	{
		ID: "social_war_10_wins", Name: "War Veterans",
		Description: "Win 10 clan wars",
		Category: AchCategorySocial, Tier: AchGold, Icon: "⚔️",
		MaxProgress: 10, RewardCoins: 5000, RewardDiamonds: 75,
	},
	{
		ID: "social_5_friends", Name: "Social Butterfly",
		Description: "Add 5 friends",
		Category: AchCategorySocial, Tier: AchBronze, Icon: "👋",
		MaxProgress: 5, RewardCoins: 250,
	},
	{
		ID: "social_20_friends", Name: "Popular",
		Description: "Add 20 friends",
		Category: AchCategorySocial, Tier: AchSilver, Icon: "🌟",
		MaxProgress: 20, RewardCoins: 1000,
	},
	{
		ID: "social_50_friends", Name: "Influencer",
		Description: "Add 50 friends",
		Category: AchCategorySocial, Tier: AchGold, Icon: "📢",
		MaxProgress: 50, RewardCoins: 2500, RewardDiamonds: 40,
	},
	{
		ID: "social_match_50", Name: "Team Player",
		Description: "Play 50 multiplayer matches",
		Category: AchCategorySocial, Tier: AchSilver, Icon: "🎮",
		MaxProgress: 50, RewardCoins: 1500,
	},

	// ═══ EXPLORATION (8 achievements) ════════════════════════════
	{
		ID: "explore_5_maps", Name: "Tourist",
		Description: "Play on 5 different maps",
		Category: AchCategoryExploration, Tier: AchBronze, Icon: "🗺️",
		MaxProgress: 5, RewardCoins: 300,
	},
	{
		ID: "explore_all_maps", Name: "Globetrotter",
		Description: "Play on all 8 maps",
		Category: AchCategoryExploration, Tier: AchSilver, Icon: "🌍",
		MaxProgress: 8, RewardCoins: 1000, RewardDiamonds: 15,
	},
	{
		ID: "explore_survival_10", Name: "Survivor",
		Description: "Survive 10 waves in Survival mode",
		Category: AchCategoryExploration, Tier: AchSilver, Icon: "🔰",
		MaxProgress: 10, RewardCoins: 750,
	},
	{
		ID: "explore_survival_30", Name: "Iron Will",
		Description: "Survive 30 waves in Survival mode",
		Category: AchCategoryExploration, Tier: AchGold, Icon: "🛡️",
		MaxProgress: 30, RewardCoins: 3000, RewardDiamonds: 50,
	},
	{
		ID: "explore_zombie_20", Name: "Zombie Hunter",
		Description: "Kill 20 zombies in Zombie Survival",
		Category: AchCategoryExploration, Tier: AchBronze, Icon: "🧟",
		MaxProgress: 20, RewardCoins: 400,
	},
	{
		ID: "explore_zombie_500", Name: "Zombie Slayer",
		Description: "Kill 500 zombies in Zombie Survival",
		Category: AchCategoryExploration, Tier: AchSilver, Icon: "⚔️",
		MaxProgress: 500, RewardCoins: 2000,
	},
	{
		ID: "explore_zombie_5000", Name: "Apocalypse Survivor",
		Description: "Kill 5,000 zombies total",
		Category: AchCategoryExploration, Tier: AchGold, Icon: "💀",
		MaxProgress: 5000, RewardCoins: 7500, RewardDiamonds: 100,
	},
	{
		ID: "explore_campaign_complete", Name: "The Story Ends",
		Description: "Complete the campaign",
		Category: AchCategoryExploration, Tier: AchPlatinum, Icon: "📖",
		MaxProgress: 1, RewardCoins: 5000, RewardDiamonds: 150,
	},

	// ═══ SPECIAL (7 achievements) ══════════════════════════════
	{
		ID: "special_first_crate", Name: "Gamble",
		Description: "Open your first crate",
		Category: AchCategorySpecial, Tier: AchBronze, Icon: "📦",
		MaxProgress: 1, RewardCoins: 150,
		Hidden: true,
	},
	{
		ID: "special_crate_50", Name: "Crate Addict",
		Description: "Open 50 crates",
		Category: AchCategorySpecial, Tier: AchSilver, Icon: "📦",
		MaxProgress: 50, RewardCoins: 1000,
	},
	{
		ID: "special_vehicle_destroy", Name: "Explosive Personality",
		Description: "Destroy a vehicle",
		Category: AchCategorySpecial, Tier: AchSilver, Icon: "💥",
		MaxProgress: 1, RewardCoins: 500,
	},
	{
		ID: "special_subscribe", Name: "Premium Member",
		Description: "Subscribe to any premium tier",
		Category: AchCategorySpecial, Tier: AchSilver, Icon: "💎",
		MaxProgress: 1, RewardCoins: 500, RewardDiamonds: 20,
	},
	{
		ID: "special_jackpot_win", Name: "Lucky!",
		Description: "Win the casino jackpot",
		Category: AchCategorySpecial, Tier: AchGold, Icon: "🍀",
		MaxProgress: 1, RewardCoins: 2500, RewardDiamonds: 50,
		Hidden: true,
	},
	{
		ID: "special_100_daily_logins", Name: "Loyal Soldier",
		Description: "Log in 100 times",
		Category: AchCategorySpecial, Tier: AchGold, Icon: "📅",
		MaxProgress: 100, RewardCoins: 5000, RewardDiamonds: 100,
	},
	{
		ID: "special_exotic_weapon", Name: "Exotic Collector",
		Description: "Acquire an exotic weapon",
		Category: AchCategorySpecial, Tier: AchGold, Icon: "🔮",
		MaxProgress: 1, RewardCoins: 3000, RewardDiamonds: 50,
	},
}

// ─── Achievement Indexing ───────────────────────────────────────────────

var AchievementsByID map[string]*Achievement

func init() {
	AchievementsByID = make(map[string]*Achievement, len(AllAchievements))
	for i := range AllAchievements {
		AchievementsByID[AllAchievements[i].ID] = &AllAchievements[i]
	}
}

func GetAchievement(id string) (*Achievement, bool) {
	a, ok := AchievementsByID[id]
	return a, ok
}

// GetAchievementsByCategory returns all achievements in a category.
func GetAchievementsByCategory(cat AchievementCategory) []Achievement {
	var result []Achievement
	for _, a := range AllAchievements {
		if a.Category == cat {
			result = append(result, a)
		}
	}
	return result
}

// GetAchievementSummary returns counts by tier for UI display.
func GetAchievementSummary() map[string]int {
	summary := make(map[string]int)
	for _, a := range AllAchievements {
		summary[string(a.Tier)]++
		summary[string(a.Category)]++
	}
	summary["total"] = len(AllAchievements)
	return summary
}

// ─── Player Achievement Progress ────────────────────────────────────────

func InitPlayerAchievements(ctx context.Context, pool *pgxpool.Pool, playerID int64) error {
	// Batch insert all achievement progress rows
	for _, a := range AllAchievements {
		_, err := pool.Exec(ctx, `
			INSERT INTO player_achievements (player_id, achievement_id, progress, max_progress)
			VALUES ($1, $2, 0, $3)
			ON CONFLICT (player_id, achievement_id) DO NOTHING`,
			playerID, a.ID, a.MaxProgress)
		if err != nil {
			return err
		}
	}
	return nil
}

func GetPlayerAchievements(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]PlayerAchievement, error) {
	rows, err := pool.Query(ctx, `
		SELECT pa.achievement_id, pa.progress, pa.max_progress, pa.unlocked, pa.unlocked_at
		FROM player_achievements pa
		WHERE pa.player_id = $1
		ORDER BY pa.achievement_id`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var achievements []PlayerAchievement
	for rows.Next() {
		var pa PlayerAchievement
		var unlockedAt *time.Time
		if err := rows.Scan(&pa.AchievementID, &pa.Progress, &pa.MaxProgress,
			&pa.Unlocked, &unlockedAt); err != nil {
			return nil, err
		}
		pa.UnlockedAt = unlockedAt

		// Enrich with definition data
		if def, ok := GetAchievement(pa.AchievementID); ok {
			pa.Name = def.Name
			pa.Description = def.Description
			pa.Category = string(def.Category)
			pa.Tier = string(def.Tier)
			pa.Icon = def.Icon
			pa.Hidden = def.Hidden
			pa.RewardCoins = def.RewardCoins
			pa.RewardDiamonds = def.RewardDiamonds
			pa.RewardTitle = def.RewardTitle
			pa.MaxProgress = def.MaxProgress
		}
		achievements = append(achievements, pa)
	}
	return achievements, nil
}

// GetUnlockedAchievements returns only the unlocked achievements.
func GetUnlockedAchievements(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]PlayerAchievement, error) {
	all, err := GetPlayerAchievements(ctx, pool, playerID)
	if err != nil {
		return nil, err
	}
	var unlocked []PlayerAchievement
	for _, a := range all {
		if a.Unlocked {
			unlocked = append(unlocked, a)
		}
	}
	return unlocked, nil
}

// ─── Progress Tracking ──────────────────────────────────────────────────

// ProgressAchievement increments progress for an achievement and returns
// whether it was newly unlocked.
func ProgressAchievement(ctx context.Context, pool *pgxpool.Pool, playerID int64, achievementID string, amount int) (bool, error) {
	def, ok := GetAchievement(achievementID)
	if !ok {
		return false, errors.New("achievement not found: " + achievementID)
	}

	// Increment progress (capped at max)
	var newProgress int
	var wasUnlocked bool
	err := pool.QueryRow(ctx, `
		UPDATE player_achievements SET
			progress = LEAST(progress + $1, max_progress),
			unlocked = CASE WHEN progress + $1 >= max_progress THEN TRUE ELSE unlocked END,
			unlocked_at = CASE WHEN progress + $1 >= max_progress AND NOT unlocked THEN now() ELSE unlocked_at END
		WHERE player_id = $2 AND achievement_id = $3
		RETURNING progress, unlocked`,
		amount, playerID, achievementID).Scan(&newProgress, &wasUnlocked)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Auto-init then retry
			if err2 := InitPlayerAchievements(ctx, pool, playerID); err2 != nil {
				return false, err2
			}
			return ProgressAchievement(ctx, pool, playerID, achievementID, amount)
		}
		return false, err
	}

	newlyUnlocked := !wasUnlocked && newProgress >= def.MaxProgress

	// Award rewards if newly unlocked
	if newlyUnlocked {
		if def.RewardCoins > 0 {
			_ = AddCoins(ctx, pool, playerID, def.RewardCoins)
		}
		if def.RewardDiamonds > 0 {
			_ = AddDiamonds(ctx, pool, playerID, def.RewardDiamonds)
		}
		if def.RewardTitle != "" {
			_ = AwardTitle(ctx, pool, playerID, def.RewardTitle)
		}
	}

	return newlyUnlocked, nil
}

// ProgressAchievementByDelta processes an achievement event.
// Designed to be called from combat resolution, match end, etc.
type AchievementEvent struct {
	PlayerID      int64  `json:"player_id"`
	EventType     string `json:"event_type"`
	WeaponUsed    string `json:"weapon_used,omitempty"`
	MapPlayed     string `json:"map_played,omitempty"`
	Count         int    `json:"count"`
	Metadata      json.RawMessage `json:"metadata,omitempty"`
}

var achievementEventMap = map[string]string{
	"kill":              "combat_first_kill",
	"kill_10":           "combat_10_kills",
	"kill_100":          "combat_100_kills",
	"kill_1000":         "combat_1000_kills",
	"kill_5000":         "combat_5000_kills",
	"headshot":          "combat_headshot_10",
	"headshot_10":       "combat_headshot_10",
	"headshot_100":      "combat_headshot_100",
	"headshot_500":      "combat_headshot_500",
	"killstreak_10":     "combat_10_streak",
	"killstreak_20":     "combat_20_streak",
	"killstreak_50":     "combat_50_streak",
	"killstreak_use":    "combat_10_killstreak_uses",
	"level_up":          "prog_level_10",
	"prestige":          "prog_prestige_1",
	"crate_open":        "special_first_crate",
	"vehicle_destroy":   "special_vehicle_destroy",
	"subscribe":         "special_subscribe",
	"daily_login":       "special_100_daily_logins",
}

func ProcessAchievementEvent(ctx context.Context, pool *pgxpool.Pool, event AchievementEvent) ([]string, error) {
	var newlyUnlocked []string

	// Map event type to achievement IDs
	achID, exists := achievementEventMap[event.EventType]
	if exists {
		unlocked, err := ProgressAchievement(ctx, pool, event.PlayerID, achID, event.Count)
		if err == nil && unlocked {
			newlyUnlocked = append(newlyUnlocked, achID)
		}
	}

	// Check tiered kill achievements
	if event.EventType == "kill" {
		total, _ := getTotalKills(ctx, pool, event.PlayerID)
		for _, threshold := range []int{10, 100, 1000, 5000} {
			if total >= threshold && total-event.Count < threshold {
				var achID string
				switch threshold {
				case 10:
					achID = "combat_10_kills"
				case 100:
					achID = "combat_100_kills"
				case 1000:
					achID = "combat_1000_kills"
				case 5000:
					achID = "combat_5000_kills"
				}
				if achID != "" {
					unlocked, err := ProgressAchievement(ctx, pool, event.PlayerID, achID, 0)
					if err == nil && unlocked {
						newlyUnlocked = append(newlyUnlocked, achID)
					}
				}
			}
		}

		// Weapon diversity check
		if event.WeaponUsed != "" {
			weaponsUsed, _ := getDistinctWeaponsUsed(ctx, pool, event.PlayerID)
			if weaponsUsed >= 5 {
				unlocked, err := ProgressAchievement(ctx, pool, event.PlayerID, "combat_5_weapons", 0)
				if err == nil && unlocked {
					newlyUnlocked = append(newlyUnlocked, "combat_5_weapons")
				}
			}
		}
	}

	// Check headshot tiered achievements
	if event.EventType == "headshot" {
		total, _ := getTotalHeadshots(ctx, pool, event.PlayerID)
		for _, threshold := range []int{10, 100, 500} {
			if total >= threshold && total-event.Count < threshold {
				var achID string
				switch threshold {
				case 10:
					achID = "combat_headshot_10"
				case 100:
					achID = "combat_headshot_100"
				case 500:
					achID = "combat_headshot_500"
				}
				if achID != "" {
					unlocked, err := ProgressAchievement(ctx, pool, event.PlayerID, achID, 0)
					if err == nil && unlocked {
						newlyUnlocked = append(newlyUnlocked, achID)
					}
				}
			}
		}
	}

	return newlyUnlocked, nil
}

// ─── Helper Queries ─────────────────────────────────────────────────────

func getTotalKills(ctx context.Context, pool *pgxpool.Pool, playerID int64) (int, error) {
	var total int
	err := pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(kills), 0) FROM (
			SELECT kills FROM game_players WHERE player_id = $1
			UNION ALL
			SELECT kills FROM survival_runs WHERE player_id = $1
		) sub`, playerID).Scan(&total)
	return total, err
}

func getTotalHeadshots(ctx context.Context, pool *pgxpool.Pool, playerID int64) (int, error) {
	var total int
	err := pool.QueryRow(ctx, `
		SELECT COALESCE(headshots, 0) FROM player_stats WHERE player_id = $1`, playerID).Scan(&total)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return total, err
}

func getDistinctWeaponsUsed(ctx context.Context, pool *pgxpool.Pool, playerID int64) (int, error) {
	var total int
	err := pool.QueryRow(ctx, `
		SELECT COUNT(DISTINCT weapon_used) FROM game_events
		WHERE player_id = $1 AND event_type = 'kill'`, playerID).Scan(&total)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return total, err
}

// ─── Title Awards ───────────────────────────────────────────────────────

func AwardTitle(ctx context.Context, pool *pgxpool.Pool, playerID int64, title string) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO player_titles (player_id, title)
		VALUES ($1, $2)
		ON CONFLICT (player_id, title) DO NOTHING`,
		playerID, title)
	return err
}

func GetPlayerTitles(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]string, error) {
	rows, err := pool.Query(ctx, `
		SELECT title FROM player_titles WHERE player_id = $1 ORDER BY title`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var titles []string
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return nil, err
		}
		titles = append(titles, title)
	}
	return titles, nil
}

// ─── Achievement Stats ──────────────────────────────────────────────────

func GetAchievementStats(ctx context.Context, pool *pgxpool.Pool, playerID int64) (map[string]any, error) {
	achievements, err := GetPlayerAchievements(ctx, pool, playerID)
	if err != nil {
		return nil, err
	}

	total := len(AllAchievements)
	unlocked := 0
	byTier := map[string]int{"bronze": 0, "silver": 0, "gold": 0, "platinum": 0, "master": 0}
	var recentUnlocks []PlayerAchievement

	for _, a := range achievements {
		if a.Unlocked {
			unlocked++
			byTier[a.Tier]++
			if len(recentUnlocks) < 5 {
				recentUnlocks = append(recentUnlocks, a)
			}
		}
	}

	percentComplete := 0.0
	if total > 0 {
		percentComplete = float64(unlocked) / float64(total) * 100.0
	}

	return map[string]any{
		"total_achievements":  total,
		"unlocked":            unlocked,
		"percent_complete":    percentComplete,
		"by_tier":             byTier,
		"recent_unlocks":      recentUnlocks,
	}, nil
}
