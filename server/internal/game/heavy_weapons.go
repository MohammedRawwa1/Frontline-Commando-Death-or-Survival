// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — HEAVY WEAPONS SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Vehicles (tanks, helicopters), explosives (frag/flash/smoke/molly),
// heavy weapons (LMG, DMR, railgun, flamethrower), and the Hard/
// Impossible difficulty encounter presets with boss enemies.
//
// "Hard levels aren't unfair — they're just honest about what they
//  ask of you." — Design mantra for veteran/impossible difficulty
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"math"
	"math/rand/v2"
)

// ═════════════════════════════════════════════════════════════════════
// EXPLOSIVE SYSTEM
// ═════════════════════════════════════════════════════════════════════

// ExplosiveType categorises explosive weapons.
type ExplosiveType string

const (
	ExGrenadeFrag    ExplosiveType = "frag"     // fragmentation grenade
	ExGrenadeFlash   ExplosiveType = "flash"    // flashbang — blinds/stuns
	ExGrenadeSmoke   ExplosiveType = "smoke"    // smoke screen
	ExGrenadeMolly   ExplosiveType = "molotov"  // area denial / burn
	ExRocketHE       ExplosiveType = "rocket_he"  // high-explosive rocket
	ExRocketAT       ExplosiveType = "rocket_at"  // anti-tank shaped charge
	ExMortar         ExplosiveType = "mortar"   // indirect fire
	ExAirStrike      ExplosiveType = "airstrike" // precision ordnance
	ExC4             ExplosiveType = "c4"       // demolition charge
	ExClaymore       ExplosiveType = "claymore" // directional fragmentation
)

// Explosion handles area-of-effect damage calculations.
type Explosion struct {
	Type           ExplosiveType `json:"type"`
	Radius         int           `json:"radius"`          // blast radius in units
	Damage         int           `json:"damage"`          // base damage at center
	Falloff        float64       `json:"falloff"`         // damage multiplier at edge (0.0-1.0)
	Penetration    int           `json:"penetration"`     // armor penetration
	StunDurationMs int           `json:"stun_duration_ms"` // flashbang/suppression stun time
	FireDurationMs int           `json:"fire_duration_ms"` // molotov/incendiary burn duration
	SmokeDurationMs int          `json:"smoke_duration_ms"` // smoke screen duration
	ShakeIntensity float64       `json:"shake_intensity"`  // screen shake for the client
}

// ExplosionPresets holds all explosive definitions.
var ExplosionPresets = map[string]Explosion{
	// ── Personal Explosives ─────────────────────────────────
	"grenade_frag": {
		Type: ExGrenadeFrag, Radius: 80, Damage: 120, Falloff: 0.3,
		Penetration: 20, ShakeIntensity: 0.4,
	},
	"grenade_flash": {
		Type: ExGrenadeFlash, Radius: 150, Damage: 0, Falloff: 0,
		Penetration: 0, StunDurationMs: 2000, ShakeIntensity: 0.6,
	},
	"grenade_smoke": {
		Type: ExGrenadeSmoke, Radius: 120, Damage: 0, Falloff: 0,
		Penetration: 0, SmokeDurationMs: 5000, ShakeIntensity: 0.1,
	},
	"molotov": {
		Type: ExGrenadeMolly, Radius: 100, Damage: 40, Falloff: 0.5,
		Penetration: 5, FireDurationMs: 4000, ShakeIntensity: 0.3,
	},
	"c4_charge": {
		Type: ExC4, Radius: 120, Damage: 300, Falloff: 0.15,
		Penetration: 60, ShakeIntensity: 0.8,
	},
	"claymore": {
		Type: ExClaymore, Radius: 60, Damage: 200, Falloff: 0.1,
		Penetration: 30, ShakeIntensity: 0.5,
	},

	// ── Rocket / Launcher Explosives ───────────────────────
	"rpg_he_round": {
		Type: ExRocketHE, Radius: 100, Damage: 250, Falloff: 0.25,
		Penetration: 40, ShakeIntensity: 0.7,
	},
	"rpg_at_round": {
		Type: ExRocketAT, Radius: 60, Damage: 500, Falloff: 0.1,
		Penetration: 120, ShakeIntensity: 0.9,
	},
	"mortar_shell": {
		Type: ExMortar, Radius: 150, Damage: 200, Falloff: 0.2,
		Penetration: 30, ShakeIntensity: 0.6,
	},
	"airstrike_bomb": {
		Type: ExAirStrike, Radius: 200, Damage: 350, Falloff: 0.15,
		Penetration: 80, ShakeIntensity: 1.0,
	},
}

// ─── Explosion Resolution ──────────────────────────────────────────

// ExplosionResult represents damage dealt to a single target by an explosion.
type ExplosionResult struct {
	Damage     int     `json:"damage"`
	Stunned    bool    `json:"stunned"`
	KnockedDown bool   `json:"knocked_down"`
	DistanceFromBlast int `json:"distance"`
}

// ResolveExplosion calculates damage for a target at a given distance from blast center.
func ResolveExplosion(explosion *Explosion, distance int, targetDefense int) ExplosionResult {
	if distance > explosion.Radius {
		return ExplosionResult{Damage: 0}
	}

	// Distance falloff: linear from center to edge
	distRatio := float64(distance) / float64(explosion.Radius)
	falloffMultiplier := 1.0 - distRatio*(1.0-explosion.Falloff)
	if falloffMultiplier < explosion.Falloff {
		falloffMultiplier = explosion.Falloff
	}

	// Armor penetration: subtract target defense, penetration reduces effective armor
	effectiveDefense := targetDefense - explosion.Penetration
	if effectiveDefense < 0 {
		effectiveDefense = 0
	}
	armorMitigation := float64(effectiveDefense) * 0.003
	if armorMitigation > 0.6 {
		armorMitigation = 0.6
	}

	// Random variance: +/- 15%
	variance := 0.85 + rand.Float64()*0.3

	damage := int(float64(explosion.Damage) * falloffMultiplier * (1 - armorMitigation) * variance)
	if damage < 0 {
		damage = 0
	}

	// Stun check (flashbang / suppression)
	stunned := false
	if explosion.StunDurationMs > 0 && distance < explosion.Radius/2 {
		stunned = true
	}

	// Knockdown (large explosions at close range)
	knockedDown := false
	if distance < explosion.Radius/3 && explosion.Damage > 150 {
		knockedDown = true
	}

	return ExplosionResult{
		Damage:            damage,
		Stunned:           stunned,
		KnockedDown:       knockedDown,
		DistanceFromBlast: distance,
	}
}

// ═════════════════════════════════════════════════════════════════════
// VEHICLE SYSTEM
// ═════════════════════════════════════════════════════════════════════

// VehicleType identifies vehicle categories.
type VehicleType string

const (
	VehicleTank       VehicleType = "tank"
	VehicleHelicopter VehicleType = "helicopter"
	VehicleAPC        VehicleType = "apc"     // armoured personnel carrier
	VehicleTurret     VehicleType = "turret"  // static/emplaced weapon
)

// VehicleDef defines a vehicle's combat characteristics.
type VehicleDef struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Type        VehicleType `json:"type"`
	Health      int         `json:"health"`
	ArmorFront  int         `json:"armor_front"`
	ArmorSide   int         `json:"armor_side"`
	ArmorRear   int         `json:"armor_rear"`
	Speed       float64     `json:"speed"`
	Weapons     []VehicleWeapon `json:"weapons"`
	MinLevel    int         `json:"min_level"`
	Rarity      Rarity      `json:"rarity"`
	Description string      `json:"description"`
}

// VehicleWeapon defines a weapon mount on a vehicle.
type VehicleWeapon struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Damage      int    `json:"damage"`
	FireRate    int    `json:"fire_rate"`     // rounds per minute
	Range       int    `json:"range"`
	Accuracy    float64 `json:"accuracy"`
	Explosive   string `json:"explosive,omitempty"` // links to ExplosionPresets
	RotationSpeed float64 `json:"rotation_speed"`   // degrees per second
	Ammo        int    `json:"ammo"`
	ReloadMS    int    `json:"reload_ms"`
}

// VehiclePresets defines all vehicle types.
var VehiclePresets = map[string]VehicleDef{
	// ── Main Battle Tank ────────────────────────────────────
	"tank_abrams": {
		ID: "tank_abrams", Name: "M1A2 Abrams", Type: VehicleTank,
		Health: 2000, ArmorFront: 200, ArmorSide: 120, ArmorRear: 60,
		Speed: 25, MinLevel: 50, Rarity: RarityLegendary,
		Description: "Main battle tank. 120mm smoothbore cannon. Nearly impenetrable frontally.",
		Weapons: []VehicleWeapon{
			{
				ID: "tank_120mm", Name: "120mm Smoothbore Cannon",
				Damage: 500, FireRate: 6, Range: 600, Accuracy: 0.85,
				Explosive: "rpg_at_round", RotationSpeed: 15, Ammo: 30, ReloadMS: 10000,
			},
			{
				ID: "tank_coax_mg", Name: "Coaxial M240 Machine Gun",
				Damage: 15, FireRate: 600, Range: 300, Accuracy: 0.70,
				RotationSpeed: 45, Ammo: 500, ReloadMS: 5000,
			},
		},
	},
	// ── Attack Helicopter ───────────────────────────────────
	"helicopter_apache": {
		ID: "helicopter_apache", Name: "AH-64 Apache", Type: VehicleHelicopter,
		Health: 800, ArmorFront: 60, ArmorSide: 40, ArmorRear: 30,
		Speed: 80, MinLevel: 45, Rarity: RarityLegendary,
		Description: "Attack helicopter. Chain gun and hellfire missiles. Deadly from above.",
		Weapons: []VehicleWeapon{
			{
				ID: "apache_m230", Name: "M230 Chain Gun",
				Damage: 25, FireRate: 625, Range: 400, Accuracy: 0.80,
				RotationSpeed: 60, Ammo: 1200, ReloadMS: 8000,
			},
			{
				ID: "apache_hellfire", Name: "AGM-114 Hellfire",
				Damage: 400, FireRate: 4, Range: 800, Accuracy: 0.95,
				Explosive: "rpg_at_round", RotationSpeed: 30, Ammo: 16, ReloadMS: 15000,
			},
		},
	},
	// ── Armoured Personnel Carrier ─────────────────────────
	"apc_bradley": {
		ID: "apc_bradley", Name: "M2 Bradley", Type: VehicleAPC,
		Health: 1200, ArmorFront: 100, ArmorSide: 60, ArmorRear: 35,
		Speed: 40, MinLevel: 35, Rarity: RarityEpic,
		Description: "Infantry fighting vehicle. TOW missiles and chain gun.",
		Weapons: []VehicleWeapon{
			{
				ID: "bradley_25mm", Name: "Bushmaster 25mm Chain Gun",
				Damage: 35, FireRate: 200, Range: 450, Accuracy: 0.75,
				RotationSpeed: 30, Ammo: 300, ReloadMS: 6000,
			},
			{
				ID: "bradley_tow", Name: "TOW Anti-Tank Missile",
				Damage: 350, FireRate: 2, Range: 700, Accuracy: 0.90,
				Explosive: "rpg_at_round", RotationSpeed: 20, Ammo: 7, ReloadMS: 12000,
			},
		},
	},
	// ── Emplaced / Static Turret ───────────────────────────
	"turret_auto": {
		ID: "turret_auto", Name: "Auto-Turret", Type: VehicleTurret,
		Health: 400, ArmorFront: 40, ArmorSide: 40, ArmorRear: 40,
		Speed: 0, MinLevel: 20, Rarity: RarityRare,
		Description: "Automated defense turret. Motion tracking with rapid fire.",
		Weapons: []VehicleWeapon{
			{
				ID: "turret_minigun", Name: "M134 Minigun",
				Damage: 12, FireRate: 3000, Range: 350, Accuracy: 0.65,
				RotationSpeed: 90, Ammo: 2000, ReloadMS: 10000,
			},
		},
	},
}

// ─── Vehicle Damage Resolution ─────────────────────────────────────

// VehicleHitZone indicates which armor facing was hit.
type VehicleHitZone string

const (
	HitZoneFront VehicleHitZone = "front"
	HitZoneSide  VehicleHitZone = "side"
	HitZoneRear  VehicleHitZone = "rear"
	HitZoneTop   VehicleHitZone = "top"   // vulnerable to air strikes / helicopters
)

// ResolveVehicleDamage calculates damage against a vehicle from a specific angle.
func ResolveVehicleDamage(vehicle *VehicleDef, baseDamage int, penetration int, hitZone VehicleHitZone) int {
	var armor int
	switch hitZone {
	case HitZoneFront:
		armor = vehicle.ArmorFront
	case HitZoneSide:
		armor = vehicle.ArmorSide
	case HitZoneRear:
		armor = vehicle.ArmorRear
	case HitZoneTop:
		armor = vehicle.ArmorFront / 2 // top armor is weaker
	default:
		armor = vehicle.ArmorFront
	}

	// Effective armor after penetration
	effectiveArmor := armor - penetration
	if effectiveArmor < 0 {
		effectiveArmor = 0
	}

	// Damage reduction: each point of armor reduces damage by 0.5%
	mitigation := float64(effectiveArmor) * 0.005
	if mitigation > 0.95 {
		mitigation = 0.95
	}

	// Random variance: +/- 10%
	variance := 0.9 + rand.Float64()*0.2

	damage := int(float64(baseDamage) * (1 - mitigation) * variance)
	if damage < 0 {
		damage = 0
	}

	return damage
}

// ═════════════════════════════════════════════════════════════════════
// HARD / IMPOSSIBLE BOSS ENEMIES
// ═════════════════════════════════════════════════════════════════════

// BossType defines a boss enemy category.
type BossType string

const (
	BossJuggernaut  BossType = "juggernaut"  // heavy armor, slow, devastating up close
	BossCommander   BossType = "boss_commander" // calls reinforcements, buffs allies
	BossSniper     BossType = "boss_sniper"   // extreme range, one-shot threat
	BossWitch      BossType = "witch"         // stealth, hit-and-run, melee execution
	BossColossus   BossType = "colossus"      // massive HP, multiple phases, environmental attacks
)

// BossDef defines a boss enemy with phase transitions and special abilities.
type BossDef struct {
	Type      BossType       `json:"type"`
	Name      string         `json:"name"`
	Health    int            `json:"health"`
	Armor     int            `json:"armor"`
	Damage    int            `json:"damage"`
	Speed     float64        `json:"speed"`
	Abilities []BossAbility  `json:"abilities"`
	Phases    []BossPhase    `json:"phases"`
	MinLevel  int            `json:"min_level"`
	Rarity    Rarity         `json:"rarity"`
	LootMult  float64        `json:"loot_mult"` // multiplier for loot drops
}

// BossAbility defines a special attack or behavior.
type BossAbility struct {
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	CooldownMs   int     `json:"cooldown_ms"`
	Damage       int     `json:"damage"`
	Radius       int     `json:"radius"`
	StunDurationMs int   `json:"stun_duration_ms"`
	Knockback    float64 `json:"knockback"`
}

// BossPhase defines a health-threshold-based phase transition.
type BossPhase struct {
	Name           string  `json:"name"`
	HealthThreshold float64 `json:"health_threshold"` // e.g., 0.5 = phase triggers at 50% health
	EnrageDamage   int     `json:"enrage_damage"`     // bonus damage in this phase
	SpeedMult      float64 `json:"speed_mult"`
	SummonAdds     int     `json:"summon_adds"`     // number of adds to spawn
	NewAbility     string  `json:"new_ability"`     // ability unlocked at this phase
	Dialogue       string  `json:"dialogue"`        // boss voice line
}

// BossDefPresets contains all boss definitions.
var BossDefPresets = map[string]BossDef{
	// ── Juggernaut — Close-range devastator ────────────────
	"juggernaut": {
		Type: BossJuggernaut, Name: "JUGGERNAUT", Health: 5000, Armor: 100,
		Damage: 80, Speed: 15, MinLevel: 30, Rarity: RarityLegendary, LootMult: 3.0,
		Abilities: []BossAbility{
			{Name: "Ground Slam", Description: "Stuns all nearby enemies", CooldownMs: 8000, Damage: 120, Radius: 150, StunDurationMs: 1500, Knockback: 200},
			{Name: "Charge", Description: "Rushes toward the target", CooldownMs: 12000, Damage: 200, Radius: 80, Knockback: 300},
		},
		Phases: []BossPhase{
			{Name: "ENRAGED", HealthThreshold: 0.5, EnrageDamage: 40, SpeedMult: 1.3, SummonAdds: 2, NewAbility: "Double Slam", Dialogue: "YOU'RE MAKING ME ANGRY!"},
			{Name: "BERSERKER", HealthThreshold: 0.25, EnrageDamage: 80, SpeedMult: 1.5, SummonAdds: 3, Dialogue: "I'LL TEAR YOU APART!"},
		},
	},
	// ── Commander — Tactical threat ────────────────────────
	"boss_commander": {
		Type: BossCommander, Name: "SHADOW COMMANDER", Health: 2500, Armor: 60,
		Damage: 40, Speed: 25, MinLevel: 25, Rarity: RarityEpic, LootMult: 2.5,
		Abilities: []BossAbility{
			{Name: "Call Reinforcements", Description: "Spawns additional enemies", CooldownMs: 15000, Damage: 0, Radius: 200},
			{Name: "Suppressing Fire", Description: "Pins down the target", CooldownMs: 6000, Damage: 25, Radius: 100, StunDurationMs: 500},
			{Name: "Tactical Retreat", Description: "Repositions and heals", CooldownMs: 20000},
		},
		Phases: []BossPhase{
			{Name: "DESPERATE", HealthThreshold: 0.5, SummonAdds: 4, Dialogue: "ALL UNITS! CONVERGE ON MY POSITION!"},
			{Name: "LAST STAND", HealthThreshold: 0.2, EnrageDamage: 20, SummonAdds: 6, Dialogue: "IF I'M GOING DOWN, YOU'RE COMING WITH ME!"},
		},
	},
	// ── Boss Sniper — Extreme-range executioner ────────────
	"boss_sniper": {
		Type: BossSniper, Name: "PHANTOM", Health: 1200, Armor: 30,
		Damage: 200, Speed: 20, MinLevel: 35, Rarity: RarityLegendary, LootMult: 3.5,
		Abilities: []BossAbility{
			{Name: "Precision Shot", Description: "High-damage single target", CooldownMs: 4000, Damage: 250, Radius: 10},
			{Name: "Mark Target", Description: "Reveals target and increases damage taken", CooldownMs: 10000, Damage: 0, Radius: 50},
			{Name: "Phase Shift", Description: "Teleports to a new position", CooldownMs: 18000},
		},
		Phases: []BossPhase{
			{Name: "FOCUSED", HealthThreshold: 0.5, EnrageDamage: 50, SpeedMult: 1.2, NewAbility: "Double Tap", Dialogue: "You've earned my full attention."},
			{Name: "SHADOW", HealthThreshold: 0.2, SpeedMult: 1.5, SummonAdds: 2, Dialogue: "Time to fade..."},
		},
	},
	// ── Witch — Stealth executioner ─────────────────────────
	"witch": {
		Type: BossWitch, Name: "WITCH", Health: 1800, Armor: 20,
		Damage: 150, Speed: 40, MinLevel: 20, Rarity: RarityEpic, LootMult: 2.0,
		Abilities: []BossAbility{
			{Name: "Shadow Strike", Description: "Teleports behind target", CooldownMs: 7000, Damage: 180, Radius: 30, StunDurationMs: 800},
			{Name: "Smoke Bomb", Description: "Blinds and disorients", CooldownMs: 12000, Damage: 0, Radius: 150, StunDurationMs: 2000},
			{Name: "Execute", Description: "Devastating melee attack against low-health targets", CooldownMs: 5000, Damage: 300, Radius: 20},
		},
		Phases: []BossPhase{
			{Name: "HUNTED", HealthThreshold: 0.5, SpeedMult: 1.3, NewAbility: "Double Strike", Dialogue: "The hunt continues..."},
			{Name: "FURIOUS", HealthThreshold: 0.2, EnrageDamage: 60, SpeedMult: 1.5, SummonAdds: 2, Dialogue: "YOU'LL NEVER SEE ME COMING!"},
		},
	},
	// ── Colossus — Multi-phase siege engine ────────────────
	"colossus": {
		Type: BossColossus, Name: "COLOSSUS", Health: 10000, Armor: 150,
		Damage: 60, Speed: 10, MinLevel: 50, Rarity: RarityLegendary, LootMult: 5.0,
		Abilities: []BossAbility{
			{Name: "Artillery Barrage", Description: "Calls down area bombardment", CooldownMs: 15000, Damage: 150, Radius: 200, StunDurationMs: 500},
			{Name: "Shockwave", Description: "Pushes all enemies away", CooldownMs: 10000, Damage: 80, Radius: 180, Knockback: 250},
			{Name: "Target Lock", Description: "Lasers a single target for massive damage", CooldownMs: 20000, Damage: 400, Radius: 20},
		},
		Phases: []BossPhase{
			{Name: "DAMAGED", HealthThreshold: 0.7, EnrageDamage: 30, SummonAdds: 3, Dialogue: "SYSTEMS COMPROMISED. DEPLOYING COUNTERMEASURES."},
			{Name: "CRITICAL", HealthThreshold: 0.4, EnrageDamage: 60, SpeedMult: 1.2, SummonAdds: 5, NewAbility: "Rapid Fire", Dialogue: "WARNING: CATASTROPHIC FAILURE IMMINENT."},
			{Name: "SELF-DESTRUCT", HealthThreshold: 0.15, EnrageDamage: 100, SpeedMult: 1.5, SummonAdds: 8, Dialogue: "SELF-DESTRUCT SEQUENCE ACTIVATED. EVACUATE IMMEDIATELY."},
		},
	},
}

// ═════════════════════════════════════════════════════════════════════
// UTILITY — Distance calculation
// ═════════════════════════════════════════════════════════════════════

// Distance2D returns the Euclidean distance between two points.
func Distance2D(a, b [2]float64) float64 {
	dx := a[0] - b[0]
	dy := a[1] - b[1]
	return math.Sqrt(dx*dx + dy*dy)
}
