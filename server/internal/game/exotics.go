package game

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ═════════════════════════════════════════════════════════════════════
// EXOTIC PERK SYSTEM
// ═════════════════════════════════════════════════════════════════════

type ExoticRarity string

const (
	ExoticRarityExotic   ExoticRarity = "exotic"
	ExoticRarityMythic   ExoticRarity = "mythic"
	ExoticRarityHeirloom ExoticRarity = "heirloom"
)

type PerkType string

const (
	PerkPassive   PerkType = "passive"
	PerkActive    PerkType = "active"
	PerkOnKill    PerkType = "on_kill"
	PerkOnDamage  PerkType = "on_damage"
	PerkOnReload  PerkType = "on_reload"
	PerkUnique    PerkType = "unique"
)

type AcquisitionType string

const (
	AcqCrafting   AcquisitionType = "crafting"
	AcqRareDrop   AcquisitionType = "rare_drop"
	AcqChallenge  AcquisitionType = "challenge"
	AcqBattlePass AcquisitionType = "battle_pass"
	AcqEvent      AcquisitionType = "event"
)

type ExoticWeaponDef struct {
	ID                    string          `json:"id"`
	Name                  string          `json:"name"`
	BaseWeaponID          string          `json:"base_weapon_id"`
	Rarity                ExoticRarity    `json:"rarity"`
	DamageBonus           int             `json:"damage_bonus"`
	PerkID                string          `json:"perk_id"`
	PerkName              string          `json:"perk_name"`
	PerkDescription       string          `json:"perk_description"`
	PerkType              PerkType        `json:"perk_type"`
	PerkValue             float64         `json:"perk_value"`
	VisualEffect          string          `json:"visual_effect"`
	AcquisitionType       AcquisitionType `json:"acquisition_type"`
	AcquisitionDetails    string          `json:"acquisition_details"`
	BasePrice             int             `json:"base_price"`
}

// PerkEffect defines what happens when a perk triggers.
type PerkEffect struct {
	Type        string  `json:"type"`        // heal, damage_boost, invisibility, chain_lightning, slow, gravity_pull, multi_rocket, xp_boost, phase_shot, reset_cooldowns
	Value       float64 `json:"value"`       // numeric value
	Duration    int     `json:"duration_ms"` // effect duration in ms
	Chance      float64 `json:"chance"`      // proc chance 0.0-1.0
	Description string  `json:"description"`
}

// ═════════════════════════════════════════════════════════════════════
// EXOTIC WEAPON PRESETS
// ═════════════════════════════════════════════════════════════════════

// ExoticWeaponPresets — the hidden treasures. Each one breaks a rule.
var ExoticWeaponPresets = map[string]ExoticWeaponDef{
	// ── TIER 1: EXOTIC ─────────────────────────────────────────
	"ex_gilded": {
		ID: "ex_gilded", Name: "The Gilded", BaseWeaponID: "ar_m4",
		Rarity: ExoticRarityExotic, DamageBonus: 5,
		PerkID: "kings_midas", PerkName: "King's Midas",
		PerkDescription: "Kills grant double XP. Rounds leave golden tracers. The rich get richer.",
		PerkType: PerkOnKill, PerkValue: 2.0, VisualEffect: "gold_tracers",
		AcquisitionType: AcqChallenge, AcquisitionDetails: "Get 500 kills with M4 Carbine",
		BasePrice: 0, // cannot buy — must earn
	},
	"ex_shadow": {
		ID: "ex_shadow", Name: "Shadow Walker", BaseWeaponID: "smg_mp5",
		Rarity: ExoticRarityExotic, DamageBonus: -3,
		PerkID: "phase_shroud", PerkName: "Phase Shroud",
		PerkDescription: "While moving, you are invisible to enemy minimaps and thermal optics. Become the shadow.",
		PerkType: PerkPassive, PerkValue: 1.0, VisualEffect: "ghost_trail",
		AcquisitionType: AcqCrafting, AcquisitionDetails: "Craft with 200 scrap_metal + 10,000 credits",
		BasePrice: 20000,
	},
	"ex_permafrost": {
		ID: "ex_permafrost", Name: "Permafrost", BaseWeaponID: "sniper_l96",
		Rarity: ExoticRarityExotic, DamageBonus: 10,
		PerkID: "cryogenic_rounds", PerkName: "Cryogenic Rounds",
		PerkDescription: "Hits slow targets by 50% for 3 seconds. Frost spreads. They never see the second shot.",
		PerkType: PerkOnDamage, PerkValue: 0.5, VisualEffect: "ice_slow",
		AcquisitionType: AcqRareDrop, AcquisitionDetails: "Rare drop from Survival Wave 50+",
		BasePrice: 0,
	},
	"ex_bloodmoon": {
		ID: "ex_bloodmoon", Name: "Blood Moon", BaseWeaponID: "ar_hk416",
		Rarity: ExoticRarityExotic, DamageBonus: 8,
		PerkID: "sanguine_touch", PerkName: "Sanguine Touch",
		PerkDescription: "Each kill heals 25 HP. The blood of your enemies is your remedy.",
		PerkType: PerkOnKill, PerkValue: 25.0, VisualEffect: "blood_heal",
		AcquisitionType: AcqBattlePass, AcquisitionDetails: "Battle Pass Season 1 Tier 90",
		BasePrice: 0,
	},

	// ── TIER 2: MYTHIC ────────────────────────────────────────
	"myth_stormfront": {
		ID: "myth_stormfront", Name: "Storm Front", BaseWeaponID: "smg_vector",
		Rarity: ExoticRarityMythic, DamageBonus: 12,
		PerkID: "chain_reaction", PerkName: "Chain Reaction",
		PerkDescription: "35% chance on kill: chain lightning strikes 3 nearby enemies for 40% damage. The storm follows you.",
		PerkType: PerkOnKill, PerkValue: 0.35, VisualEffect: "lightning_chain",
		AcquisitionType: AcqChallenge, AcquisitionDetails: "Get 1000 kills with Vector .45",
		BasePrice: 0,
	},
	"myth_nova": {
		ID: "myth_nova", Name: "Nova", BaseWeaponID: "rpg_rpg7",
		Rarity: ExoticRarityMythic, DamageBonus: 50,
		PerkID: "star_splitter", PerkName: "Star Splitter",
		PerkDescription: "Active: Fires 3 cluster rockets in a spread pattern. Each rocket deals 60% of normal damage. The sky explodes.",
		PerkType: PerkActive, PerkValue: 3.0, VisualEffect: "cluster_rockets",
		AcquisitionType: AcqEvent, AcquisitionDetails: "Limited-time event: Operation Starfall",
		BasePrice: 0,
	},
	"myth_soulreaver": {
		ID: "myth_soulreaver", Name: "Soul Reaver", BaseWeaponID: "melee_combat",
		Rarity: ExoticRarityMythic, DamageBonus: 30,
		PerkID: "soul_harvest", PerkName: "Soul Harvest",
		PerkDescription: "On kill: instantly reset all ability cooldowns. The souls of the fallen fuel your power.",
		PerkType: PerkOnKill, PerkValue: 1.0, VisualEffect: "soul_absorb",
		AcquisitionType: AcqCrafting, AcquisitionDetails: "Craft with 500 scrap_metal + 50,000 credits + 1000 headshots",
		BasePrice: 75000,
	},
	"myth_archangel": {
		ID: "myth_archangel", Name: "Archangel's Wrath", BaseWeaponID: "ar_beowulf",
		Rarity: ExoticRarityMythic, DamageBonus: 15,
		PerkID: "divine_wrath", PerkName: "Divine Wrath",
		PerkDescription: "Active: For 10 seconds, all damage is tripled. Cooldown: 90 seconds. When angels fall, they fall hard.",
		PerkType: PerkActive, PerkValue: 3.0, VisualEffect: "angel_wings",
		AcquisitionType: AcqRareDrop, AcquisitionDetails: "Rare drop from any PvP match (0.5% chance)",
		BasePrice: 0,
	},

	// ── TIER 3: HEIRLOOM (rarest of the rare) ─────────────────
	"heirloom_singularity": {
		ID: "heirloom_singularity", Name: "Singularity", BaseWeaponID: "shot_mossberg",
		Rarity: ExoticRarityHeirloom, DamageBonus: 20,
		PerkID: "gravitic_pull", PerkName: "Gravitic Pull",
		PerkDescription: "On kill: creates a gravity well pulling all enemies within 15m toward the impact point for 3 seconds. They cannot escape.",
		PerkType: PerkOnKill, PerkValue: 15.0, VisualEffect: "gravity_well",
		AcquisitionType: AcqEvent, AcquisitionDetails: "Heirloom — only obtainable during Eclipse events. Ultra rare.",
		BasePrice: 0,
	},
	"heirloom_voidwalker": {
		ID: "heirloom_voidwalker", Name: "Void Walker", BaseWeaponID: "pist_desert",
		Rarity: ExoticRarityHeirloom, DamageBonus: 25,
		PerkID: "phase_shot", PerkName: "Phase Shot",
		PerkDescription: "Unique: Bullets phase through walls and cover. Cannot be suppressed. Where there is a will, there is a way through.",
		PerkType: PerkUnique, PerkValue: 1.0, VisualEffect: "void_tracers",
		AcquisitionType: AcqChallenge, AcquisitionDetails: "Heirloom — Get 10,000 kills with Desert Eagle. Only the worthy.",
		BasePrice: 0,
	},
}

// ═════════════════════════════════════════════════════════════════════
// PERK EFFECTS
// ═════════════════════════════════════════════════════════════════════

// GetPerkEffect returns the gameplay effect for an exotic's perk.
func GetPerkEffect(exoticID string) *PerkEffect {
	switch exoticID {
	case "ex_gilded":
		return &PerkEffect{Type: "xp_boost", Value: 2.0, Duration: 0, Chance: 1.0, Description: "Double XP from kills"}
	case "ex_shadow":
		return &PerkEffect{Type: "invisibility", Value: 1.0, Duration: 0, Chance: 1.0, Description: "Off minimap while moving"}
	case "ex_permafrost":
		return &PerkEffect{Type: "slow", Value: 0.5, Duration: 3000, Chance: 1.0, Description: "50% slow for 3s on hit"}
	case "ex_bloodmoon":
		return &PerkEffect{Type: "heal", Value: 25.0, Duration: 0, Chance: 1.0, Description: "Heal 25 HP on kill"}
	case "myth_stormfront":
		return &PerkEffect{Type: "chain_lightning", Value: 0.4, Duration: 0, Chance: 0.35, Description: "35% chance: chain lightning to 3 enemies"}
	case "myth_nova":
		return &PerkEffect{Type: "multi_rocket", Value: 3.0, Duration: 0, Chance: 1.0, Description: "Fires 3 cluster rockets"}
	case "myth_soulreaver":
		return &PerkEffect{Type: "reset_cooldowns", Value: 1.0, Duration: 0, Chance: 1.0, Description: "Reset all cooldowns on kill"}
	case "myth_archangel":
		return &PerkEffect{Type: "damage_boost", Value: 3.0, Duration: 10000, Chance: 1.0, Description: "3x damage for 10s (90s cooldown)"}
	case "heirloom_singularity":
		return &PerkEffect{Type: "gravity_pull", Value: 15.0, Duration: 3000, Chance: 1.0, Description: "Gravity well on kill, pulls enemies within 15m"}
	case "heirloom_voidwalker":
		return &PerkEffect{Type: "phase_shot", Value: 1.0, Duration: 0, Chance: 1.0, Description: "Bullets phase through walls and cover"}
	}
	return nil
}

// ═════════════════════════════════════════════════════════════════════
// PLAYER EXOTIC COLLECTION
// ═════════════════════════════════════════════════════════════════════

type PlayerExotic struct {
	ExoticID   string `json:"exotic_id"`
	Name       string `json:"name"`
	Rarity     string `json:"rarity"`
	AcquiredAt string `json:"acquired_at"`
}

// GetPlayerExotics returns all exotics a player has acquired.
func GetPlayerExotics(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]PlayerExotic, error) {
	rows, err := pool.Query(ctx, `
		SELECT pe.exotic_id, ewd.name, ewd.rarity, pe.acquired_at
		FROM player_exotics pe
		JOIN exotic_weapon_defs ewd ON ewd.id = pe.exotic_id
		WHERE pe.player_id = $1
		ORDER BY pe.acquired_at DESC`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exotics []PlayerExotic
	for rows.Next() {
		var ex PlayerExotic
		var acquiredAt interface{}
		if err := rows.Scan(&ex.ExoticID, &ex.Name, &ex.Rarity, &acquiredAt); err != nil {
			return nil, err
		}
		ex.AcquiredAt = fmt.Sprintf("%v", acquiredAt)
		exotics = append(exotics, ex)
	}
	return exotics, nil
}

// AcquireExotic gives an exotic weapon to a player.
func AcquireExotic(ctx context.Context, pool *pgxpool.Pool, playerID int64, exoticID string) error {
	def, ok := ExoticWeaponPresets[exoticID]
	if !ok {
		return errors.New("exotic weapon not found")
	}

	// Check if already owned
	var count int
	err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM player_exotics WHERE player_id = $1 AND exotic_id = $2`,
		playerID, exoticID).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("exotic already acquired")
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO player_exotics (player_id, exotic_id) VALUES ($1, $2)`,
		playerID, exoticID)
	if err != nil {
		return err
	}

	// Also add the base weapon to inventory so it can be equipped
	AddItemToInventory(ctx, pool, playerID, "weapon", def.BaseWeaponID, 1)

	return nil
}

// CheckExoticAcquisitionEligibility checks if a player meets the requirements to earn an exotic.
func CheckExoticAcquisitionEligibility(ctx context.Context, pool *pgxpool.Pool, playerID int64, exoticID string) (bool, string, error) {
	def, ok := ExoticWeaponPresets[exoticID]
	if !ok {
		return false, "", errors.New("exotic weapon not found")
	}

	// Check if already owned
	var count int
	err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM player_exotics WHERE player_id = $1 AND exotic_id = $2`,
		playerID, exoticID).Scan(&count)
	if err != nil {
		return false, "", err
	}
	if count > 0 {
		return false, "Already acquired", nil
	}

	switch def.AcquisitionType {
	case AcqCrafting:
		// Check credits
		credits, err := GetCredits(ctx, pool, playerID)
		if err != nil {
			return false, "", err
		}
		if credits < def.BasePrice {
			return false, fmt.Sprintf("Need %d credits (have %d)", def.BasePrice, credits), nil
		}
		// Check scrap_metal in inventory
		rows, err := pool.Query(ctx,
			`SELECT quantity FROM player_inventory WHERE player_id = $1 AND item_type = 'material' AND item_id = 'scrap_metal'`,
			playerID)
		if err != nil {
			return false, "", err
		}
		defer rows.Close()

		if !rows.Next() {
			return false, "Need scrap_metal", nil
		}
		var scrapQty int
		if err := rows.Scan(&scrapQty); err != nil {
			return false, "", err
		}

		// How much scrap? Parse from acquisition details
		requiredScrap := 200
		if exoticID == "myth_soulreaver" {
			requiredScrap = 500
		}

		if scrapQty < requiredScrap {
			return false, fmt.Sprintf("Need %d scrap_metal (have %d)", requiredScrap, scrapQty), nil
		}

	case AcqRareDrop:
		return true, "Rare drop — requires luck", nil

	case AcqChallenge:
		return true, "Complete the challenge to earn this exotic", nil

	case AcqBattlePass:
		return true, "Unlock via Battle Pass reward", nil

	case AcqEvent:
		return true, "Available during limited-time events only", nil
	}

	return true, "Eligible", nil
}

// PurchaseExotic handles the full exotic acquisition flow (credits + materials).
func PurchaseExotic(ctx context.Context, pool *pgxpool.Pool, playerID int64, exoticID string) error {
	def, ok := ExoticWeaponPresets[exoticID]
	if !ok {
		return errors.New("exotic weapon not found")
	}

	// Validate acquisition type
	if def.AcquisitionType != AcqCrafting {
		return errors.New("this exotic cannot be purchased — must be earned through " + string(def.AcquisitionType))
	}

	// Parse scrap requirement from acquisition details
	requiredScrap := 200
	if exoticID == "myth_soulreaver" {
		requiredScrap = 500
	}

	// Check and consume credits
	if def.BasePrice > 0 {
		if err := SpendCredits(ctx, pool, playerID, def.BasePrice); err != nil {
			return fmt.Errorf("need %d credits: %w", def.BasePrice, err)
		}
	}

	// Check and consume scrap
	if err := RemoveItemFromInventory(ctx, pool, playerID, "material", "scrap_metal", requiredScrap); err != nil {
		return fmt.Errorf("need %d scrap_metal: %w", requiredScrap, err)
	}

	return AcquireExotic(ctx, pool, playerID, exoticID)
}

// ═════════════════════════════════════════════════════════════════════
// PERK APPLICATION
// ═════════════════════════════════════════════════════════════════════

// ExoticPerkResult is returned when a perk triggers during gameplay.
type ExoticPerkResult struct {
	PerkName    string `json:"perk_name"`
	PerkType    string `json:"perk_type"`
	Effect      string `json:"effect"`
	Value       float64 `json:"value"`
	Description string `json:"description"`
}

// TriggerExoticPerk checks and applies an exotic's perk effect based on current context.
// This is called from the combat system when relevant events occur.
func TriggerExoticPerk(exoticID string, contextType string) *ExoticPerkResult {
	def, ok := ExoticWeaponPresets[exoticID]
	if !ok {
		return nil
	}

	effect := GetPerkEffect(exoticID)
	if effect == nil {
		return nil
	}

	// Verify perk context matches
	switch def.PerkType {
	case PerkPassive:
		// Passive always applies
		return &ExoticPerkResult{
			PerkName: def.PerkName, PerkType: string(def.PerkType),
			Effect: effect.Type, Value: effect.Value, Description: effect.Description,
		}

	case PerkOnKill:
		if contextType != "kill" {
			return nil
		}
		// Proc chance check: mythic+ weapons roll against their chance
		if effect.Chance < 1.0 && !strings.HasPrefix(exoticID, "ex_") {
			if rand.Float64() >= effect.Chance {
				return nil // didn't proc this time
			}
		}
		return &ExoticPerkResult{
			PerkName: def.PerkName, PerkType: string(def.PerkType),
			Effect: effect.Type, Value: effect.Value, Description: effect.Description,
		}

	case PerkOnDamage:
		if contextType != "damage" {
			return nil
		}
		return &ExoticPerkResult{
			PerkName: def.PerkName, PerkType: string(def.PerkType),
			Effect: effect.Type, Value: effect.Value, Description: effect.Description,
		}

	case PerkActive, PerkUnique:
		// Manually activated or always on
		return &ExoticPerkResult{
			PerkName: def.PerkName, PerkType: string(def.PerkType),
			Effect: effect.Type, Value: effect.Value, Description: effect.Description,
		}
	}

	return nil
}

// ═════════════════════════════════════════════════════════════════════
// EXOTIC SHOP — all available exotics for browsing
// ═════════════════════════════════════════════════════════════════════

func GetAllExoticDefs() []ExoticWeaponDef {
	defs := make([]ExoticWeaponDef, 0, len(ExoticWeaponPresets))
	for _, def := range ExoticWeaponPresets {
		defs = append(defs, def)
	}
	return defs
}

// HasExotic checks if a player owns a specific exotic.
func HasExotic(ctx context.Context, pool *pgxpool.Pool, playerID int64, exoticID string) (bool, error) {
	var count int
	err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM player_exotics WHERE player_id = $1 AND exotic_id = $2`,
		playerID, exoticID).Scan(&count)
	return count > 0, err
}
