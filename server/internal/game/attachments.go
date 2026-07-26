package game

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ═════════════════════════════════════════════════════════════════════
// ATTACHMENT DEFINITION
// ═════════════════════════════════════════════════════════════════════

type AttachmentSlot string

const (
	AttachOptic       AttachmentSlot = "optic"
	AttachBarrel      AttachmentSlot = "barrel"
	AttachUnderbarrel AttachmentSlot = "underbarrel"
	AttachMagazine    AttachmentSlot = "magazine"
	AttachPerk        AttachmentSlot = "perk"
	AttachAmmunition  AttachmentSlot = "ammunition"
)

// AttachmentDef mirrors the attachment_defs database table.
type AttachmentDef struct {
	ID               string        `json:"id"`
	Name             string        `json:"name"`
	Slot             AttachmentSlot `json:"slot"`
	Rarity           Rarity        `json:"rarity"`
	CompatibleTypes  string        `json:"compatible_types"`
	ADSSpeedMS       int           `json:"ads_speed_ms"`       // + = slower, - = faster
	SprintToFireMS   int           `json:"sprint_to_fire_ms"`  // + = slower, - = faster
	DamagePct        float64       `json:"damage_pct"`         // + = more damage
	RangePct         float64       `json:"range_pct"`          // + = more range
	AccuracyPct      float64       `json:"accuracy_pct"`       // + = better accuracy
	StabilityPct     float64       `json:"stability_pct"`      // + = better stability
	RecoilPct        float64       `json:"recoil_pct"`         // - = less recoil (better)
	BulletSpeedPct   float64       `json:"bullet_speed_pct"`   // + = faster bullets
	MovementSpeedPct float64       `json:"movement_speed_pct"` // + = faster movement, - = slower
	BasePrice        int           `json:"base_price"`
	MinLevel         int           `json:"min_level"`
	Description      string        `json:"description"`
}

// WeaponAttachmentStats combines all modifiers from attached attachments.
type WeaponAttachmentStats struct {
	TotalADSSpeedMS       int     `json:"total_ads_speed_ms"`
	TotalSprintToFireMS   int     `json:"total_sprint_to_fire_ms"`
	TotalDamagePct        float64 `json:"total_damage_pct"`
	TotalRangePct         float64 `json:"total_range_pct"`
	TotalAccuracyPct      float64 `json:"total_accuracy_pct"`
	TotalStabilityPct     float64 `json:"total_stability_pct"`
	TotalRecoilPct        float64 `json:"total_recoil_pct"`
	TotalBulletSpeedPct   float64 `json:"total_bullet_speed_pct"`
	TotalMovementSpeedPct float64 `json:"total_movement_speed_pct"`
}

// ═════════════════════════════════════════════════════════════════════
// ATTACHMENT PRESETS (cached from DB on startup, with fallback)
// ═════════════════════════════════════════════════════════════════════

// AttachmentPresets is a cached in-memory map of all attachment definitions.
// Initialize with LoadAllAttachments or use the hardcoded fallback.
var AttachmentPresets = loadAttachmentPresets()

func loadAttachmentPresets() map[string]AttachmentDef {
	m := make(map[string]AttachmentDef)
	for _, a := range builtinAttachments {
		m[a.ID] = a
	}
	return m
}

// builtinAttachments provides hardcoded fallback attachment definitions
// matching the seed data in 0007_attachments_seed.sql.
var builtinAttachments = []AttachmentDef{
	// ── Optics ─────────────────────────────────────────────────
	{ID: "optic_red_dot", Name: "Red Dot Sight", Slot: AttachOptic, Rarity: RarityCommon, CompatibleTypes: "any", AccuracyPct: 8.0, BasePrice: 200, MinLevel: 1, Description: "Standard red dot. Clear sight picture for faster target acquisition."},
	{ID: "optic_holo", Name: "Holographic Sight", Slot: AttachOptic, Rarity: RarityUncommon, CompatibleTypes: "any", ADSSpeedMS: 10, AccuracyPct: 12.0, BasePrice: 500, MinLevel: 5, Description: "Holographic reticle with wider field of view."},
	{ID: "optic_2x", Name: "2x Scope", Slot: AttachOptic, Rarity: RarityUncommon, CompatibleTypes: "assault_rifle,smg", ADSSpeedMS: 30, AccuracyPct: 15.0, RecoilPct: -3.0, BasePrice: 800, MinLevel: 8, Description: "Low-zoom scope for medium-range engagements."},
	{ID: "optic_4x", Name: "4x ACOG", Slot: AttachOptic, Rarity: RarityRare, CompatibleTypes: "assault_rifle,sniper", ADSSpeedMS: 60, AccuracyPct: 20.0, StabilityPct: 5.0, RecoilPct: -5.0, BasePrice: 2000, MinLevel: 15, Description: "ACOG scope for precision mid-range combat."},
	{ID: "optic_8x", Name: "8x Sniper Scope", Slot: AttachOptic, Rarity: RarityEpic, CompatibleTypes: "sniper", ADSSpeedMS: 120, AccuracyPct: 25.0, StabilityPct: 10.0, RecoilPct: -8.0, BasePrice: 5000, MinLevel: 25, Description: "Long-range precision scope with mildot reticle."},
	{ID: "optic_thermal", Name: "Thermal Hybrid", Slot: AttachOptic, Rarity: RarityLegendary, CompatibleTypes: "assault_rifle,sniper", ADSSpeedMS: 80, AccuracyPct: 18.0, StabilityPct: 5.0, RecoilPct: -5.0, BasePrice: 12000, MinLevel: 40, Description: "Thermal imaging with hybrid switch. See enemies through smoke."},

	// ── Barrels ────────────────────────────────────────────────
	{ID: "barrel_compensator", Name: "Muzzle Compensator", Slot: AttachBarrel, Rarity: RarityCommon, CompatibleTypes: "any", AccuracyPct: 3.0, RecoilPct: -15.0, BasePrice: 300, MinLevel: 1, Description: "Reduces vertical recoil for better sustained fire."},
	{ID: "barrel_suppressor", Name: "Suppressor", Slot: AttachBarrel, Rarity: RarityRare, CompatibleTypes: "any", ADSSpeedMS: 15, DamagePct: -5.0, RangePct: -10.0, AccuracyPct: 5.0, RecoilPct: -5.0, BulletSpeedPct: -5.0, BasePrice: 2000, MinLevel: 10, Description: "Silences shots. Hides muzzle flash and minimap pings."},
	{ID: "barrel_long", Name: "Long Barrel", Slot: AttachBarrel, Rarity: RarityRare, CompatibleTypes: "assault_rifle,sniper", ADSSpeedMS: 25, DamagePct: 3.0, RangePct: 20.0, StabilityPct: 5.0, RecoilPct: -5.0, BulletSpeedPct: 10.0, BasePrice: 3500, MinLevel: 15, Description: "Extended barrel. Increases range and bullet velocity."},
	{ID: "barrel_short", Name: "Short Barrel", Slot: AttachBarrel, Rarity: RarityUncommon, CompatibleTypes: "assault_rifle,smg,shotgun", ADSSpeedMS: -20, DamagePct: -3.0, RangePct: -15.0, AccuracyPct: -5.0, StabilityPct: -5.0, RecoilPct: 5.0, BulletSpeedPct: -10.0, BasePrice: 1500, MinLevel: 8, Description: "Compact barrel. Faster ADS but reduced range."},
	{ID: "barrel_choke", Name: "Full Choke", Slot: AttachBarrel, Rarity: RarityEpic, CompatibleTypes: "shotgun", RangePct: 10.0, AccuracyPct: 20.0, RecoilPct: -10.0, BasePrice: 4000, MinLevel: 20, Description: "Tightens shotgun pellet spread. Better accuracy at range."},
	{ID: "barrel_heavy", Name: "Heavy Barrel", Slot: AttachBarrel, Rarity: RarityEpic, CompatibleTypes: "assault_rifle,smg", ADSSpeedMS: 30, DamagePct: 8.0, RangePct: 5.0, AccuracyPct: 5.0, StabilityPct: 10.0, RecoilPct: -12.0, BulletSpeedPct: 5.0, BasePrice: 6000, MinLevel: 30, Description: "Heavy-walled barrel. Better damage and stability at cost of handling."},

	// ── Underbarrel ─────────────────────────────────────────────
	{ID: "underbarrel_foregrip", Name: "Foregrip", Slot: AttachUnderbarrel, Rarity: RarityCommon, CompatibleTypes: "assault_rifle,smg", AccuracyPct: 5.0, StabilityPct: 8.0, RecoilPct: -10.0, BasePrice: 400, MinLevel: 1, Description: "Vertical foregrip. Improves hip-fire accuracy and recoil control."},
	{ID: "underbarrel_angled", Name: "Angled Grip", Slot: AttachUnderbarrel, Rarity: RarityUncommon, CompatibleTypes: "assault_rifle,smg", SprintToFireMS: -10, AccuracyPct: 3.0, StabilityPct: 5.0, RecoilPct: -8.0, BasePrice: 800, MinLevel: 5, Description: "Angled foregrip. Faster sprint-to-fire transition."},
	{ID: "underbarrel_ranger", Name: "Ranger Grip", Slot: AttachUnderbarrel, Rarity: RarityRare, CompatibleTypes: "assault_rifle", ADSSpeedMS: 10, AccuracyPct: 8.0, StabilityPct: 12.0, RecoilPct: -12.0, MovementSpeedPct: -2.0, BasePrice: 2500, MinLevel: 15, Description: "Full-length grip. Maximum stability at cost of mobility."},
	{ID: "underbarrel_merc", Name: "Merc Foregrip", Slot: AttachUnderbarrel, Rarity: RarityEpic, CompatibleTypes: "smg,shotgun", ADSSpeedMS: -5, AccuracyPct: 10.0, StabilityPct: 15.0, RecoilPct: -15.0, MovementSpeedPct: -1.0, BasePrice: 5000, MinLevel: 25, Description: "Heavy foregrip for SMGs and shotguns. Superior recoil control."},
	{ID: "underbarrel_bipod", Name: "Bipod", Slot: AttachUnderbarrel, Rarity: RarityEpic, CompatibleTypes: "sniper,assault_rifle", ADSSpeedMS: 50, SprintToFireMS: 20, AccuracyPct: 20.0, StabilityPct: 25.0, RecoilPct: -20.0, MovementSpeedPct: -5.0, BasePrice: 4000, MinLevel: 20, Description: "Deployable bipod. Massive stability when prone or on cover."},
	{ID: "underbarrel_laser", Name: "Tactical Laser", Slot: AttachUnderbarrel, Rarity: RarityLegendary, CompatibleTypes: "any", ADSSpeedMS: -15, SprintToFireMS: -8, AccuracyPct: 15.0, StabilityPct: 5.0, RecoilPct: -5.0, MovementSpeedPct: 2.0, BasePrice: 10000, MinLevel: 35, Description: "Visible laser. Improves hip-fire and handling but reveals position."},

	// ── Magazines ────────────────────────────────────────────────
	{ID: "mag_extended", Name: "Extended Mag", Slot: AttachMagazine, Rarity: RarityCommon, CompatibleTypes: "any", MovementSpeedPct: -2.0, BasePrice: 500, MinLevel: 3, Description: "Extended magazine. More ammo per reload."},
	{ID: "mag_fast", Name: "Fast Mag", Slot: AttachMagazine, Rarity: RarityUncommon, CompatibleTypes: "any", ADSSpeedMS: -10, SprintToFireMS: -5, BasePrice: 800, MinLevel: 5, Description: "Quick-change magazine. Faster reload speed."},
	{ID: "mag_extended_fast", Name: "Extended Fast Mag", Slot: AttachMagazine, Rarity: RarityRare, CompatibleTypes: "any", ADSSpeedMS: 5, MovementSpeedPct: -3.0, BasePrice: 2500, MinLevel: 12, Description: "Extended + faster reload. Best of both worlds."},
	{ID: "mag_drum", Name: "Drum Magazine", Slot: AttachMagazine, Rarity: RarityEpic, CompatibleTypes: "assault_rifle,smg", ADSSpeedMS: 25, SprintToFireMS: 10, MovementSpeedPct: -5.0, BasePrice: 6000, MinLevel: 28, Description: "High-capacity drum. Massive ammo pool, slower handling."},
	{ID: "mag_belt", Name: "Belt Feed", Slot: AttachMagazine, Rarity: RarityEpic, CompatibleTypes: "assault_rifle", ADSSpeedMS: 35, SprintToFireMS: 15, MovementSpeedPct: -8.0, BasePrice: 8000, MinLevel: 32, Description: "Belt-fed conversion. Continuous fire capability."},
	{ID: "mag_quick", Name: "Quickdraw Mag", Slot: AttachMagazine, Rarity: RarityLegendary, CompatibleTypes: "any", ADSSpeedMS: -15, SprintToFireMS: -10, BasePrice: 12000, MinLevel: 40, Description: "Ultra-fast mag changes. Best handling in class."},

	// ── Perks ──────────────────────────────────────────────────
	{ID: "perk_sleight", Name: "Sleight of Hand", Slot: AttachPerk, Rarity: RarityUncommon, CompatibleTypes: "any", ADSSpeedMS: -20, SprintToFireMS: -10, BasePrice: 1000, MinLevel: 8, Description: "Faster reload and weapon switch."},
	{ID: "perk_focus", Name: "Tunnel Focus", Slot: AttachPerk, Rarity: RarityRare, CompatibleTypes: "sniper", ADSSpeedMS: -30, RangePct: 5.0, AccuracyPct: 10.0, BasePrice: 3000, MinLevel: 18, Description: "Reduced flinch and increased hold breath time."},
	{ID: "perk_fmj", Name: "FMJ Rounds", Slot: AttachPerk, Rarity: RarityRare, CompatibleTypes: "any", BasePrice: 2500, MinLevel: 15, Description: "Full metal jacket. Increased bullet penetration through cover."},
	{ID: "perk_lightweight", Name: "Lightweight", Slot: AttachPerk, Rarity: RarityEpic, CompatibleTypes: "smg,pistol", ADSSpeedMS: -25, SprintToFireMS: -15, MovementSpeedPct: 5.0, BasePrice: 5000, MinLevel: 22, Description: "Reduced weapon weight. Faster movement and ADS."},
	{ID: "perk_stabilizer", Name: "Stabilizer", Slot: AttachPerk, Rarity: RarityEpic, CompatibleTypes: "assault_rifle", RangePct: 5.0, AccuracyPct: 10.0, BasePrice: 6000, MinLevel: 28, Description: "Integrated stabilizer. Reduced weapon sway and idle bounce."},
	{ID: "perk_frangible", Name: "Frangibile Rounds", Slot: AttachPerk, Rarity: RarityLegendary, CompatibleTypes: "smg,shotgun,assault_rifle", BasePrice: 14000, MinLevel: 45, Description: "Frangible ammunition. Increased damage to legs and reduced ricochet."},

	// ── Ammunition ───────────────────────────────────────────────
	{ID: "ammo_hollow", Name: "Hollow Point", Slot: AttachAmmunition, Rarity: RarityUncommon, CompatibleTypes: "pistol,smg", DamagePct: 15.0, RangePct: -10.0, BulletSpeedPct: -5.0, BasePrice: 1200, MinLevel: 8, Description: "Expanding rounds. Higher damage, reduced range."},
	{ID: "ammo_armor", Name: "Armor Piercing", Slot: AttachAmmunition, Rarity: RarityRare, CompatibleTypes: "assault_rifle,sniper", DamagePct: 5.0, BulletSpeedPct: 10.0, BasePrice: 3000, MinLevel: 15, Description: "Tungsten-core rounds. Penetrates armor more effectively."},
	{ID: "ammo_incendiary", Name: "Incendiary", Slot: AttachAmmunition, Rarity: RarityEpic, CompatibleTypes: "shotgun,sniper", DamagePct: 10.0, BulletSpeedPct: -10.0, BasePrice: 6000, MinLevel: 25, Description: "Incendiary tracer rounds. Burns targets over time."},
	{ID: "ammo_subsonic", Name: "Subsonic", Slot: AttachAmmunition, Rarity: RarityEpic, CompatibleTypes: "smg,sniper", DamagePct: -8.0, RangePct: -15.0, BulletSpeedPct: -25.0, BasePrice: 7000, MinLevel: 28, Description: "Subsonic ammunition. Completely silent with suppressor. No damage drop at close range."},
	{ID: "ammo_premium", Name: "Premium Match", Slot: AttachAmmunition, Rarity: RarityLegendary, CompatibleTypes: "assault_rifle,sniper", DamagePct: 8.0, RangePct: 5.0, BulletSpeedPct: 15.0, BasePrice: 14000, MinLevel: 38, Description: "Match-grade ammunition. Superior ballistics across all ranges."},
	{ID: "ammo_overpressure", Name: "Overpressure", Slot: AttachAmmunition, Rarity: RarityLegendary, CompatibleTypes: "assault_rifle,smg", DamagePct: 12.0, RangePct: 10.0, BulletSpeedPct: 20.0, BasePrice: 18000, MinLevel: 45, Description: "High-pressure rounds. Significant damage and velocity boost at cost of weapon wear."},
}

// ═════════════════════════════════════════════════════════════════════
// LOOKUP HELPERS
// ═════════════════════════════════════════════════════════════════════

// GetAttachment returns the attachment definition by ID from the in-memory cache.
func GetAttachment(id string) (*AttachmentDef, bool) {
	a, ok := AttachmentPresets[id]
	if !ok {
		return nil, false
	}
	return &a, true
}

// GetAttachmentsBySlot returns all attachments for a given slot.
func GetAttachmentsBySlot(slot AttachmentSlot) []AttachmentDef {
	var result []AttachmentDef
	for _, a := range AttachmentPresets {
		if a.Slot == slot {
			result = append(result, a)
		}
	}
	return result
}

// GetAttachmentsForWeapon returns all attachments compatible with a given weapon type.
func GetAttachmentsForWeapon(weaponType WeaponType) []AttachmentDef {
	var result []AttachmentDef
	typeStr := string(weaponType)
	for _, a := range AttachmentPresets {
		if a.CompatibleTypes == "any" || strings.Contains(a.CompatibleTypes, typeStr) {
			result = append(result, a)
		}
	}
	return result
}

// GetAllAttachments returns all attachment definitions.
func GetAllAttachments() []AttachmentDef {
	result := make([]AttachmentDef, 0, len(AttachmentPresets))
	for _, a := range AttachmentPresets {
		result = append(result, a)
	}
	return result
}

// ═════════════════════════════════════════════════════════════════════
// STAT COMPUTATION
// ═════════════════════════════════════════════════════════════════════

// ComputeAttachmentStats aggregates all stat modifiers from a list of attachments.
func ComputeAttachmentStats(attachments []AttachmentDef) WeaponAttachmentStats {
	var stats WeaponAttachmentStats
	for _, a := range attachments {
		stats.TotalADSSpeedMS += a.ADSSpeedMS
		stats.TotalSprintToFireMS += a.SprintToFireMS
		stats.TotalDamagePct += a.DamagePct
		stats.TotalRangePct += a.RangePct
		stats.TotalAccuracyPct += a.AccuracyPct
		stats.TotalStabilityPct += a.StabilityPct
		stats.TotalRecoilPct += a.RecoilPct
		stats.TotalBulletSpeedPct += a.BulletSpeedPct
		stats.TotalMovementSpeedPct += a.MovementSpeedPct
	}
	return stats
}

// ApplyAttachmentModifiersToWeapon applies attachment stats to a base weapon,
// returning modified stats. This is used in combat calculations.
func ApplyAttachmentModifiersToWeapon(base WeaponDef, attachments []AttachmentDef) WeaponDef {
	stats := ComputeAttachmentStats(attachments)
	modified := base

	// Damage
	modified.Damage = applyPct(base.Damage, stats.TotalDamagePct)
	// Range
	modified.Range = applyPct(base.Range, stats.TotalRangePct)
	// Accuracy - cap at 0.1 to 1.0
	modified.Accuracy = base.Accuracy + (stats.TotalAccuracyPct/100.0)
	if modified.Accuracy < 0.1 {
		modified.Accuracy = 0.1
	}
	if modified.Accuracy > 1.0 {
		modified.Accuracy = 1.0
	}
	// Weight - add attachment weight (each attachment adds ~0.2 kg)
	for _, a := range attachments {
		var weightBonus float64
		switch a.Rarity {
		case RarityCommon:
			weightBonus = 0.15
		case RarityUncommon:
			weightBonus = 0.20
		case RarityRare:
			weightBonus = 0.30
		case RarityEpic:
			weightBonus = 0.40
		case RarityLegendary:
			weightBonus = 0.50
		default:
			weightBonus = 0.20
		}
		modified.Weight += weightBonus
	}

	return modified
}

func applyPct(base int, pct float64) int {
	if pct == 0 {
		return base
	}
	result := float64(base) * (1.0 + pct/100.0)
	if result < 0 {
		return 0
	}
	return int(result + 0.5) // round
}

// ═════════════════════════════════════════════════════════════════════
// DATABASE OPERATIONS
// ═════════════════════════════════════════════════════════════════════

var (
	ErrSlotFull           = errors.New("attachment slot already occupied")
	ErrSlotNotCompatible  = errors.New("attachment not compatible with this weapon type")
	ErrWeaponNotOwned     = errors.New("weapon not found in inventory")
	ErrAttachmentNotOwned = errors.New("attachment not found in inventory")
)

// GetWeaponInventoryIDByItemID finds the inventory row for a weapon owned by the player.
func GetWeaponInventoryIDByItemID(ctx context.Context, pool *pgxpool.Pool, playerID int64, weaponItemID string) (int64, error) {
	var invID int64
	err := pool.QueryRow(ctx,
		`SELECT id FROM player_inventory WHERE player_id = $1 AND item_type = 'weapon' AND item_id = $2 AND quantity > 0`,
		playerID, weaponItemID).Scan(&invID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrWeaponNotOwned
	}
	return invID, err
}

// GetWeaponInventoryIDByInvID validates that an inventory item is a weapon owned by the player.
func GetWeaponInventoryIDByInvID(ctx context.Context, pool *pgxpool.Pool, playerID int64, inventoryID int64) (string, error) {
	var itemID, itemType string
	err := pool.QueryRow(ctx,
		`SELECT item_type, item_id FROM player_inventory WHERE id = $1 AND player_id = $2 AND quantity > 0`,
		inventoryID, playerID).Scan(&itemType, &itemID)
	if err != nil {
		return "", ErrWeaponNotOwned
	}
	if itemType != "weapon" {
		return "", ErrWeaponNotOwned
	}
	return itemID, nil
}

// AttachAttachment attaches an attachment to a weapon slot.
func AttachAttachment(ctx context.Context, pool *pgxpool.Pool, playerID int64, weaponInvID int64, attachmentID string) error {
	// Verify attachment exists
	attach, ok := GetAttachment(attachmentID)
	if !ok {
		return ErrItemNotFound
	}

	// Verify weapon is owned by player and get its type for compatibility check
	var itemType, itemID string
	err := pool.QueryRow(ctx,
		`SELECT item_type, item_id FROM player_inventory WHERE id = $1 AND player_id = $2 AND quantity > 0`,
		weaponInvID, playerID).Scan(&itemType, &itemID)
	if err != nil {
		return ErrWeaponNotOwned
	}
	if itemType != "weapon" {
		return ErrWeaponNotOwned
	}

	// Check weapon type compatibility
	weaponDef, ok := WeaponPresets[itemID]
	if !ok {
		return ErrItemNotFound
	}
	if !isCompatible(attach.CompatibleTypes, string(weaponDef.Type)) {
		return ErrSlotNotCompatible
	}

	// Check player owns the attachment in inventory
	var attachInvCount int
	err = pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(quantity), 0) FROM player_inventory WHERE player_id = $1 AND item_type = 'attachment' AND item_id = $2`,
		playerID, attachmentID).Scan(&attachInvCount)
	if err != nil {
		return err
	}
	if attachInvCount < 1 {
		return ErrAttachmentNotOwned
	}

	// Check slot is not already occupied on this weapon
	var existing int
	err = pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM weapon_attachments WHERE player_id = $1 AND weapon_inventory_id = $2 AND slot = $3`,
		playerID, weaponInvID, string(attach.Slot)).Scan(&existing)
	if err != nil {
		return err
	}
	if existing > 0 {
		return ErrSlotFull
	}

	// Insert the attachment
	_, err = pool.Exec(ctx, `
		INSERT INTO weapon_attachments (player_id, weapon_inventory_id, slot, attachment_id)
		VALUES ($1, $2, $3, $4)`,
		playerID, weaponInvID, string(attach.Slot), attachmentID)
	return err
}

// DetachAttachment removes an attachment from a weapon slot.
func DetachAttachment(ctx context.Context, pool *pgxpool.Pool, playerID int64, weaponInvID int64, slot string) error {
	validSlots := map[string]bool{"optic": true, "barrel": true, "underbarrel": true, "magazine": true, "perk": true, "ammunition": true}
	if !validSlots[slot] {
		return errors.New("invalid slot: " + slot)
	}

	result, err := pool.Exec(ctx, `
		DELETE FROM weapon_attachments
		WHERE player_id = $1 AND weapon_inventory_id = $2 AND slot = $3`,
		playerID, weaponInvID, slot)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errors.New("no attachment found in that slot")
	}
	return nil
}

// WeaponAttachRow represents a single attachment equipped on a weapon.
type WeaponAttachRow struct {
	ID           int64          `json:"id"`
	Slot         string         `json:"slot"`
	AttachmentID string         `json:"attachment_id"`
	Definition   *AttachmentDef `json:"definition"`
}

// GetWeaponAttachments returns all attachments currently equipped on a weapon.
func GetWeaponAttachments(ctx context.Context, pool *pgxpool.Pool, playerID int64, weaponInvID int64) ([]WeaponAttachRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, slot, attachment_id
		FROM weapon_attachments
		WHERE player_id = $1 AND weapon_inventory_id = $2
		ORDER BY slot`, playerID, weaponInvID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []WeaponAttachRow
	for rows.Next() {
		var row WeaponAttachRow
		if err := rows.Scan(&row.ID, &row.Slot, &row.AttachmentID); err != nil {
			return nil, err
		}
		if def, ok := GetAttachment(row.AttachmentID); ok {
			row.Definition = def
		}
		result = append(result, row)
	}
	return result, nil
}

// ComputeWeaponWithAttachments loads a weapon's attachments and computes final stats.
func ComputeWeaponWithAttachments(ctx context.Context, pool *pgxpool.Pool, playerID int64, weaponInvID int64) (*WeaponDef, *WeaponAttachmentStats, error) {
	// Get the weapon type
	itemID, err := GetWeaponInventoryIDByInvID(ctx, pool, playerID, weaponInvID)
	if err != nil {
		return nil, nil, err
	}
	base, ok := WeaponPresets[itemID]
	if !ok {
		return nil, nil, ErrItemNotFound
	}

	// Get attachments
	attachments, err := GetWeaponAttachments(ctx, pool, playerID, weaponInvID)
	if err != nil {
		return nil, nil, err
	}

	// Extract definitions
	var defs []AttachmentDef
	for _, a := range attachments {
		if a.Definition != nil {
			defs = append(defs, *a.Definition)
		}
	}
	stats := ComputeAttachmentStats(defs)
	modified := ApplyAttachmentModifiersToWeapon(base, defs)
	return &modified, &stats, nil
}

// isCompatible checks if a weapon type is in the comma-separated compatible types list.
func isCompatible(compatibleTypes, weaponType string) bool {
	if compatibleTypes == "any" {
		return true
	}
	for _, t := range strings.Split(compatibleTypes, ",") {
		if strings.TrimSpace(t) == weaponType {
			return true
		}
	}
	return false
}

// ─── Attachment Tuning ──────────────────────────────────────────────

// AttachmentTuneResult holds the result of a tuning adjustment.
type AttachmentTuneResult struct {
	AttachmentID  string  `json:"attachment_id"`
	OriginalPct   float64 `json:"original_pct"`
	AdjustedPct   float64 `json:"adjusted_pct"`
	Adjustment    float64 `json:"adjustment"`
	WeightDelta   float64 `json:"weight_delta"`
}

// TuneAttachment applies a tuning adjustment to a specific attachment on a weapon.
// The tuning_adjustment ranges from -100 to +100, where:
//   - Negative values shift stat allocation toward handling (less damage, better ADS)
//   - Positive values shift stat allocation toward power (more damage, worse handling)
// This creates meaningful trade-offs — no free stat boosts.
func TuneAttachment(ctx context.Context, pool *pgxpool.Pool, playerID int64, weaponInvID int64, attachmentID string, tuningAdjustment float64) (*AttachmentTuneResult, error) {
	// Verify attachment is equipped on this weapon
	var slot string
	err := pool.QueryRow(ctx, `
		SELECT slot FROM weapon_attachments
		WHERE player_id = $1 AND weapon_inventory_id = $2 AND attachment_id = $3`,
		playerID, weaponInvID, attachmentID).Scan(&slot)
	if err != nil {
		return nil, errors.New("attachment not equipped on this weapon")
	}

	// Get base attachment definition
	def, ok := GetAttachment(attachmentID)
	if !ok {
		return nil, ErrItemNotFound
	}

	// Clamp tuning adjustment
	if tuningAdjustment < -100 {
		tuningAdjustment = -100
	}
	if tuningAdjustment > 100 {
		tuningAdjustment = 100
	}

	// Compute stat shifts based on tuning:
	// Positive tuning (power focus): +damage%, +range%, -handling (ADS speed, movement)
	// Negative tuning (handling focus): +handling, -damage%, -range%
	// All shifts are computed in-memory and returned to the caller
	shiftFactor := tuningAdjustment / 100.0
	damageShift := shiftFactor * 15.0    // up to ±15% damage
	rangeShift := shiftFactor * 10.0      // up to ±10% range (future use)
	handlingShift := -shiftFactor * 20.0  // up to ±20ms ADS  (inverse)

	// Compute effective stat changes (in-memory only; tuning overrides are ephemeral)
	originalDamagePct := def.DamagePct
	effectiveDamagePct := originalDamagePct + damageShift

	_ = rangeShift // range shift reserved for future use

	result := &AttachmentTuneResult{
		AttachmentID: attachmentID,
		OriginalPct:  originalDamagePct,
		AdjustedPct:  effectiveDamagePct,
		Adjustment:   tuningAdjustment,
		WeightDelta:  handlingShift * 0.01, // small weight change for balance
	}

	return result, nil
}

// LoadAllAttachmentsFromDB populates the in-memory cache from the database.
// Call during server startup.
func LoadAllAttachmentsFromDB(ctx context.Context, pool *pgxpool.Pool) error {
	rows, err := pool.Query(ctx, `
		SELECT id, name, slot, rarity, compatible_types,
			ads_speed_ms, sprint_to_fire_ms, damage_pct, range_pct,
			accuracy_pct, stability_pct, recoil_pct, bullet_speed_pct,
			movement_speed_pct, base_price, min_level, description
		FROM attachment_defs`)
	if err != nil {
		// Table might not exist yet; use builtin defaults
		return nil
	}
	defer rows.Close()

	m := make(map[string]AttachmentDef)
	for rows.Next() {
		var a AttachmentDef
		if err := rows.Scan(&a.ID, &a.Name, &a.Slot, &a.Rarity, &a.CompatibleTypes,
			&a.ADSSpeedMS, &a.SprintToFireMS, &a.DamagePct, &a.RangePct,
			&a.AccuracyPct, &a.StabilityPct, &a.RecoilPct, &a.BulletSpeedPct,
			&a.MovementSpeedPct, &a.BasePrice, &a.MinLevel, &a.Description); err != nil {
			return fmt.Errorf("scan attachment: %w", err)
		}
		m[a.ID] = a
	}
	if len(m) > 0 {
		AttachmentPresets = m
	}
	return nil
}
