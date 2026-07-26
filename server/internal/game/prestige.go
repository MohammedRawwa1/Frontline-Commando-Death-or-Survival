package game

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const MaxPlayerLevel = 100
const xpPerWeaponLevel = 500

// ═════════════════════════════════════════════════════════════════════
// PRESTIGE SYSTEM
// ═════════════════════════════════════════════════════════════════════

type PrestigeData struct {
	PlayerID       int64      `json:"player_id"`
	PrestigeLevel  int        `json:"prestige_level"`
	TotalXPEarned  int64      `json:"total_xp_earned"`
	TotalPrestiges int        `json:"total_prestiges"`
	LastPrestigeAt *time.Time `json:"last_prestige_at"`
}

type PrestigeRewardDef struct {
	Level           int    `json:"level"`
	Title           string `json:"title"`
	BonusXPPct      int    `json:"bonus_xp_pct"`
	BonusCreditsPct int    `json:"bonus_credits_pct"`
	RewardDesc      string `json:"reward_desc"`
}

var PrestigeRewards = map[int]PrestigeRewardDef{
	1:  {Level: 1, Title: "Veteran", BonusXPPct: 5, BonusCreditsPct: 5, RewardDesc: "Veteran Title + 5% XP Bonus"},
	2:  {Level: 2, Title: "Elite", BonusXPPct: 8, BonusCreditsPct: 8, RewardDesc: "Elite Title + Exclusive Weapon Charm"},
	3:  {Level: 3, Title: "Commando", BonusXPPct: 10, BonusCreditsPct: 10, RewardDesc: "Commando Title + Commando Skin"},
	4:  {Level: 4, Title: "Specialist", BonusXPPct: 12, BonusCreditsPct: 12, RewardDesc: "Specialist Title + XP Boost"},
	5:  {Level: 5, Title: "Master", BonusXPPct: 15, BonusCreditsPct: 15, RewardDesc: "Master Title + Golden Weapon Crate"},
	6:  {Level: 6, Title: "Legend", BonusXPPct: 18, BonusCreditsPct: 18, RewardDesc: "Legend Title + Legendary Crate"},
	7:  {Level: 7, Title: "Mythic", BonusXPPct: 20, BonusCreditsPct: 20, RewardDesc: "Mythic Title + Mythic Charm"},
	8:  {Level: 8, Title: "Immortal", BonusXPPct: 25, BonusCreditsPct: 25, RewardDesc: "Immortal Title + Exclusive Skin"},
	9:  {Level: 9, Title: "Prime", BonusXPPct: 30, BonusCreditsPct: 30, RewardDesc: "Prime Title + Prime Weapon Blueprint"},
	10: {Level: 10, Title: "Dark Matter", BonusXPPct: 50, BonusCreditsPct: 50, RewardDesc: "DARK MATTER — Ultimate Prestige + Exclusive Dark Matter Weapon Camo"},
}

func GetPlayerPrestige(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*PrestigeData, error) {
	p := &PrestigeData{PlayerID: playerID}
	err := pool.QueryRow(ctx, `
		SELECT prestige_level, total_xp_earned, total_prestiges, last_prestige_at
		FROM player_prestige WHERE player_id = $1`, playerID).
		Scan(&p.PrestigeLevel, &p.TotalXPEarned, &p.TotalPrestiges, &p.LastPrestigeAt)
	if errors.Is(err, pgx.ErrNoRows) {
		_, err = pool.Exec(ctx, `INSERT INTO player_prestige (player_id) VALUES ($1) ON CONFLICT DO NOTHING`, playerID)
		return &PrestigeData{PlayerID: playerID, PrestigeLevel: 0}, err
	}
	return p, err
}

func PrestigePlayer(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*PrestigeData, error) {
	p, err := GetPlayerPrestige(ctx, pool, playerID)
	if err != nil {
		return nil, err
	}
	if p.PrestigeLevel >= 10 {
		return nil, errors.New("maximum prestige level already reached")
	}

	// Must be max level 100 to prestige (at ANY prestige level)
	var playerLevel int
	err = pool.QueryRow(ctx, `SELECT level FROM players WHERE id = $1`, playerID).Scan(&playerLevel)
	if err != nil || playerLevel < MaxPlayerLevel {
		return nil, errors.New("must be level 100 to prestige")
	}

	nextLevel := p.PrestigeLevel + 1
	now := time.Now()

	_, err = pool.Exec(ctx, `
		UPDATE player_prestige SET prestige_level = $2, total_prestiges = total_prestiges + 1,
			last_prestige_at = $3, updated_at = $3 WHERE player_id = $1`,
		playerID, nextLevel, now)
	if err != nil {
		return nil, err
	}

	// Reset player to level 1
	_, err = pool.Exec(ctx, `UPDATE players SET level = 1, xp = 0 WHERE id = $1`, playerID)
	if err != nil {
		return nil, err
	}

	bonusCredits := 500 * nextLevel
	_ = AddCredits(ctx, pool, playerID, bonusCredits)

	return GetPlayerPrestige(ctx, pool, playerID)
}

func GetXPBonus(prestigeLevel int) int {
	if r, ok := PrestigeRewards[prestigeLevel]; ok {
		return r.BonusXPPct
	}
	return 0
}

// ═════════════════════════════════════════════════════════════════════
// WEAPON MASTERY
// ═════════════════════════════════════════════════════════════════════

type WeaponMasteryData struct {
	PlayerID      int64  `json:"player_id"`
	WeaponID      string `json:"weapon_id"`
	Level         int    `json:"level"`
	XP            int    `json:"xp"`
	Kills         int    `json:"kills"`
	Headshots     int    `json:"headshots"`
	UnlockedCamos string `json:"unlocked_camos"`
}

func GetWeaponMastery(ctx context.Context, pool *pgxpool.Pool, playerID int64, weaponID string) (*WeaponMasteryData, error) {
	m := &WeaponMasteryData{PlayerID: playerID, WeaponID: weaponID, Level: 1}
	err := pool.QueryRow(ctx, `
		SELECT level, xp, kills, headshots, unlocked_camos
		FROM weapon_mastery WHERE player_id = $1 AND weapon_id = $2`,
		playerID, weaponID).Scan(&m.Level, &m.XP, &m.Kills, &m.Headshots, &m.UnlockedCamos)
	if errors.Is(err, pgx.ErrNoRows) {
		_, err = pool.Exec(ctx, `INSERT INTO weapon_mastery (player_id, weapon_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			playerID, weaponID)
		return m, err
	}
	return m, err
}

func AddWeaponKill(ctx context.Context, pool *pgxpool.Pool, playerID int64, weaponID string, isHeadshot bool) (*WeaponMasteryData, error) {
	m, err := GetWeaponMastery(ctx, pool, playerID, weaponID)
	if err != nil {
		return nil, err
	}

	m.Kills++
	// +10 XP per 100 kills milestone, +25 base per kill
	streakBonus := 10 * (m.Kills / 100)
	m.XP += 25 + streakBonus
	if isHeadshot {
		m.Headshots++
		m.XP += 15
	}

	for m.XP >= xpPerWeaponLevel && m.Level < 100 {
		m.XP -= xpPerWeaponLevel
		m.Level++
		if camo := weaponMilestoneCamo(m.Level); camo != "" {
			if m.UnlockedCamos == "" {
				m.UnlockedCamos = camo
			} else {
				m.UnlockedCamos += "," + camo
			}
		}
	}
	if m.Level >= 100 && m.XP > xpPerWeaponLevel-1 {
		m.XP = xpPerWeaponLevel - 1
	}

	_, err = pool.Exec(ctx, `
		UPDATE weapon_mastery SET level = $3, xp = $4, kills = $5, headshots = $6,
			unlocked_camos = $7, updated_at = now()
		WHERE player_id = $1 AND weapon_id = $2`,
		playerID, weaponID, m.Level, m.XP, m.Kills, m.Headshots, m.UnlockedCamos)
	return m, err
}

func weaponMilestoneCamo(level int) string {
	switch level {
	case 10:
		return "camo_woodland"
	case 20:
		return "camo_desert"
	case 30:
		return "camo_arctic"
	case 40:
		return "camo_tiger"
	case 50:
		return "camo_leopard"
	case 60:
		return "camo_digital"
	case 70:
		return "camo_urban"
	case 80:
		return "camo_jungle"
	case 90:
		return "camo_gold"
	case 100:
		return "camo_diamond"
	}
	return ""
}

// ═════════════════════════════════════════════════════════════════════
// BATTLE PASS
// ═════════════════════════════════════════════════════════════════════

type BattlePassData struct {
	SeasonID   int    `json:"season_id"`
	Tier       int    `json:"tier"`
	XP         int    `json:"xp"`
	HasPremium bool   `json:"has_premium"`
	ClaimedStr string `json:"claimed_tiers"`
}

func GetBattlePass(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*BattlePassData, error) {
	var seasonID int
	err := pool.QueryRow(ctx,
		`SELECT id FROM battle_pass_seasons WHERE is_active = TRUE ORDER BY season_number DESC LIMIT 1`).Scan(&seasonID)
	if err != nil {
		return &BattlePassData{}, nil
	}

	bp := &BattlePassData{SeasonID: seasonID, Tier: 1}
	err = pool.QueryRow(ctx, `
		SELECT tier, xp, has_premium, claimed_tiers
		FROM player_battle_pass WHERE player_id = $1 AND season_id = $2`,
		playerID, seasonID).Scan(&bp.Tier, &bp.XP, &bp.HasPremium, &bp.ClaimedStr)
	if errors.Is(err, pgx.ErrNoRows) {
		_, err = pool.Exec(ctx,
			`INSERT INTO player_battle_pass (player_id, season_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			playerID, seasonID)
		return &BattlePassData{SeasonID: seasonID, Tier: 1}, err
	}
	return bp, err
}

func AddBattlePassXP(ctx context.Context, pool *pgxpool.Pool, playerID int64, xp int) (*BattlePassData, error) {
	bp, err := GetBattlePass(ctx, pool, playerID)
	if err != nil {
		return nil, err
	}
	if bp.SeasonID == 0 {
		return bp, nil
	}

	bp.XP += xp
	for bp.XP >= 10000 && bp.Tier < 100 {
		bp.XP -= 10000
		bp.Tier++
	}
	if bp.Tier >= 100 && bp.XP > 9999 {
		bp.XP = 9999
	}

	_, err = pool.Exec(ctx,
		`UPDATE player_battle_pass SET tier = $3, xp = $4, updated_at = now()
		 WHERE player_id = $1 AND season_id = $2`,
		playerID, bp.SeasonID, bp.Tier, bp.XP)
	return bp, err
}

func ClaimBattlePassTier(ctx context.Context, pool *pgxpool.Pool, playerID int64, tier int) error {
	bp, err := GetBattlePass(ctx, pool, playerID)
	if err != nil {
		return err
	}
	if bp.SeasonID == 0 {
		return errors.New("no active battle pass season")
	}
	if tier > bp.Tier {
		return errors.New("tier not yet unlocked")
	}

	for _, t := range parseCSVInts(bp.ClaimedStr) {
		if t == tier {
			return errors.New("tier already claimed")
		}
	}

	newClaimed := bp.ClaimedStr
	if newClaimed == "" {
		newClaimed = fmt.Sprintf("%d", tier)
	} else {
		newClaimed += fmt.Sprintf(",%d", tier)
	}

	_, err = pool.Exec(ctx,
		`UPDATE player_battle_pass SET claimed_tiers = $3, updated_at = now()
		 WHERE player_id = $1 AND season_id = $2`,
		playerID, bp.SeasonID, newClaimed)
	return err
}

func parseCSVInts(s string) []int {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	ids := make([]int, 0, len(parts))
	for _, p := range parts {
		if id, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

func GetMasteryProgress(ctx context.Context, pool *pgxpool.Pool, playerID int64) (map[string]any, error) {
	rows, err := pool.Query(ctx, `SELECT weapon_id, level FROM weapon_mastery WHERE player_id = $1`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totalLevels := 0
	weaponCount := 0
	goldCamos := 0
	diamondCamos := 0

	for rows.Next() {
		var wid string
		var lvl int
		if err := rows.Scan(&wid, &lvl); err != nil {
			return nil, err
		}
		totalLevels += lvl
		weaponCount++
		if lvl >= 90 {
			goldCamos++
		}
		if lvl >= 100 {
			diamondCamos++
		}
	}

	return map[string]any{
		"weapons_leveled": weaponCount,
		"total_levels":    totalLevels,
		"gold_camos":      goldCamos,
		"diamond_camos":   diamondCamos,
	}, nil
}
