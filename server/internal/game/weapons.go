package game

import "math/rand/v2"

// ─── Damage Types ──────────────────────────────────────────────────────

type DamageType string

const (
	DamageKinetic   DamageType = "kinetic"
	DamageExplosive DamageType = "explosive"
	DamageEnergy    DamageType = "energy"
	DamageMelee     DamageType = "melee"
	DamageFire      DamageType = "fire"     // burning DOT — melts armor, spreads
	DamageIce       DamageType = "ice"      // cryo — slows, freezes, shatters
	DamageLaser     DamageType = "laser"    // focused energy beam — ignores some armor
	DamageElectric  DamageType = "electric" // shock — arcs between targets, stuns
)

// ─── Weapon Definitions ────────────────────────────────────────────────

type WeaponType string

const (
	WeaponAssaultRifle    WeaponType = "assault_rifle"
	WeaponSMG             WeaponType = "smg"
	WeaponShotgun         WeaponType = "shotgun"
	WeaponSniper          WeaponType = "sniper"
	WeaponPistol          WeaponType = "pistol"
	WeaponRPG             WeaponType = "rpg"
	WeaponMelee           WeaponType = "melee"
	WeaponLMG             WeaponType = "lmg"         // light machine gun — suppressive fire
	WeaponDMR             WeaponType = "dmr"          // designated marksman rifle — mid-range precision
	WeaponGrenade         WeaponType = "grenade"      // throwable explosives
	WeaponRailgun         WeaponType = "railgun"      // energy weapon, high penetration
	WeaponFlamethrower    WeaponType = "flamethrower" // area denial, short range
	WeaponLauncher        WeaponType = "launcher"     // AT4, Javelin, Stinger
	WeaponShotgunAuto     WeaponType = "shotgun_auto" // fully automatic shotgun
	WeaponSubMachine      WeaponType = "submachine"   // ultra-compact SMG
	WeaponLaser           WeaponType = "laser"       // energy beam — continuous or pulsed
)

type Rarity string

const (
	RarityCommon    Rarity = "common"
	RarityUncommon  Rarity = "uncommon"
	RarityRare      Rarity = "rare"
	RarityEpic      Rarity = "epic"
	RarityLegendary Rarity = "legendary"
)

type WeaponDef struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Type        WeaponType `json:"type"`
	Rarity      Rarity     `json:"rarity"`
	Damage      int        `json:"damage"`
	FireRate    int        `json:"fire_rate"`    // rounds per minute
	MagSize     int        `json:"mag_size"`
	ReloadMS    int        `json:"reload_ms"`
	Range       int        `json:"range"`
	Accuracy    float64    `json:"accuracy"`
	Weight      float64    `json:"weight"`
	BasePrice   int        `json:"base_price"`
	MinLevel    int        `json:"min_level"`
	Description string     `json:"description"`
}

// RarityMultiplier returns damage/stat multiplier per rarity tier.
func RarityMultiplier(r Rarity) float64 {
	switch r {
	case RarityCommon:
		return 1.0
	case RarityUncommon:
		return 1.15
	case RarityRare:
		return 1.35
	case RarityEpic:
		return 1.6
	case RarityLegendary:
		return 2.0
	default:
		return 1.0
	}
}

// CalculateDamage computes actual damage accounting for weapon, distance, and armor.
func (w *WeaponDef) CalculateDamage(distance int, targetDefense int) int {
	base := float64(w.Damage) * RarityMultiplier(w.Rarity)

	// Distance falloff: full damage at close range, halved at max range.
	falloff := 1.0
	if distance > 0 && w.Range > 0 {
		ratio := float64(distance) / float64(w.Range)
		falloff = 1.0 - (ratio * 0.5)
		if falloff < 0.5 {
			falloff = 0.5
		}
	}

	// Armor mitigation: each point of defense reduces damage by 0.5%.
	mitigation := float64(targetDefense) * 0.005
	if mitigation > 0.8 {
		mitigation = 0.8
	}

	// Random variance: +/- 10%
	variance := 0.9 + rand.Float64()*0.2

	total := int(base * falloff * (1 - mitigation) * variance)
	if total < 0 {
		total = 0
	}
	return total
}

// ─── Weapon Presets ────────────────────────────────────────────────────

var WeaponPresets = map[string]WeaponDef{
	// ── Assault Rifles ──────────────────────────────────────────
	"ar_m4": {
		ID: "ar_m4", Name: "M4 Carbine", Type: WeaponAssaultRifle, Rarity: RarityCommon,
		Damage: 28, FireRate: 700, MagSize: 30, ReloadMS: 2500,
		Range: 400, Accuracy: 0.85, Weight: 3.5, BasePrice: 500, MinLevel: 1,
		Description: "Standard-issue assault rifle. Reliable in any condition.",
	},
	"ar_hk416": {
		ID: "ar_hk416", Name: "HK416", Type: WeaponAssaultRifle, Rarity: RarityRare,
		Damage: 32, FireRate: 750, MagSize: 30, ReloadMS: 2200,
		Range: 450, Accuracy: 0.90, Weight: 3.6, BasePrice: 2500, MinLevel: 10,
		Description: "Precision-engineered German assault rifle.",
	},
	"ar_beowulf": {
		ID: "ar_beowulf", Name: "FN SCAR-H (Mk 17 Mod 0)", Type: WeaponAssaultRifle, Rarity: RarityEpic,
		Damage: 40, FireRate: 650, MagSize: 25, ReloadMS: 2400,
		Range: 500, Accuracy: 0.88, Weight: 4.0, BasePrice: 8000, MinLevel: 25,
		Description: "7.62x51mm battle rifle. Superior stopping power over 5.56mm platforms.",
	},

	// ── SMGs ───────────────────────────────────────────────────
	"smg_mp5": {
		ID: "smg_mp5", Name: "MP5", Type: WeaponSMG, Rarity: RarityCommon,
		Damage: 22, FireRate: 800, MagSize: 30, ReloadMS: 2000,
		Range: 200, Accuracy: 0.80, Weight: 2.7, BasePrice: 400, MinLevel: 1,
		Description: "Compact SMG ideal for close quarters.",
	},
	"smg_vector": {
		ID: "smg_vector", Name: "Vector .45", Type: WeaponSMG, Rarity: RarityEpic,
		Damage: 26, FireRate: 1200, MagSize: 25, ReloadMS: 1800,
		Range: 250, Accuracy: 0.85, Weight: 2.5, BasePrice: 6000, MinLevel: 20,
		Description: "Extremely high fire rate with superior handling.",
	},

	// ── Shotguns ───────────────────────────────────────────────
	"shot_mossberg": {
		ID: "shot_mossberg", Name: "Mossberg 500", Type: WeaponShotgun, Rarity: RarityCommon,
		Damage: 80, FireRate: 60, MagSize: 6, ReloadMS: 3500,
		Range: 50, Accuracy: 0.40, Weight: 3.2, BasePrice: 600, MinLevel: 1,
		Description: "Pump-action shotgun. Devastating at close range.",
	},
	"shot_aa12": {
		ID: "shot_aa12", Name: "AA-12", Type: WeaponShotgun, Rarity: RarityLegendary,
		Damage: 68, FireRate: 300, MagSize: 20, ReloadMS: 4000,
		Range: 60, Accuracy: 0.35, Weight: 5.0, BasePrice: 15000, MinLevel: 40,
		Description: "Fully automatic shotgun with drum magazine.",
	},

	// ── Snipers ────────────────────────────────────────────────
	"sniper_l96": {
		ID: "sniper_l96", Name: "L115A3 Arctic Warfare", Type: WeaponSniper, Rarity: RarityRare,
		Damage: 120, FireRate: 40, MagSize: 5, ReloadMS: 4000,
		Range: 800, Accuracy: 0.98, Weight: 6.5, BasePrice: 5000, MinLevel: 15,
		Description: ".338 Lapua Magnum bolt-action. British Army standard precision rifle.",
	},
	"sniper_amr": {
		ID: "sniper_amr", Name: "Barrett M107A1", Type: WeaponSniper, Rarity: RarityLegendary,
		Damage: 200, FireRate: 30, MagSize: 3, ReloadMS: 5000,
		Range: 1000, Accuracy: 0.99, Weight: 12.0, BasePrice: 20000, MinLevel: 50,
		Description: ".50 BMG semi-auto anti-materiel rifle. Destroys cover and light armor.",
	},

	// ── Pistols ────────────────────────────────────────────────
	"pist_glock": {
		ID: "pist_glock", Name: "Glock 17", Type: WeaponPistol, Rarity: RarityCommon,
		Damage: 18, FireRate: 400, MagSize: 17, ReloadMS: 1500,
		Range: 100, Accuracy: 0.75, Weight: 0.6, BasePrice: 200, MinLevel: 1,
		Description: "Light sidearm. Better than nothing.",
	},
	"pist_desert": {
		ID: "pist_desert", Name: "Desert Eagle", Type: WeaponPistol, Rarity: RarityEpic,
		Damage: 55, FireRate: 200, MagSize: 7, ReloadMS: 2000,
		Range: 150, Accuracy: 0.82, Weight: 2.0, BasePrice: 4000, MinLevel: 10,
		Description: "High-caliber hand cannon.",
	},

	// ── RPGs ───────────────────────────────────────────────────
	"rpg_rpg7": {
		ID: "rpg_rpg7", Name: "RPG-7", Type: WeaponRPG, Rarity: RarityRare,
		Damage: 350, FireRate: 5, MagSize: 1, ReloadMS: 8000,
		Range: 300, Accuracy: 0.60, Weight: 8.0, BasePrice: 7500, MinLevel: 30,
		Description: "Rocket-propelled grenade launcher. Area denial.",
	},
	"launcher_javelin": {
		ID: "launcher_javelin", Name: "FGM-148 Javelin", Type: WeaponLauncher, Rarity: RarityLegendary,
		Damage: 600, FireRate: 2, MagSize: 1, ReloadMS: 15000,
		Range: 600, Accuracy: 0.95, Weight: 15.0, BasePrice: 35000, MinLevel: 50,
		Description: "Fire-and-forget anti-tank missile. Top-attack profile.",
	},
	"launcher_stinger": {
		ID: "launcher_stinger", Name: "FIM-92 Stinger", Type: WeaponLauncher, Rarity: RarityLegendary,
		Damage: 450, FireRate: 2, MagSize: 1, ReloadMS: 12000,
		Range: 800, Accuracy: 0.85, Weight: 10.0, BasePrice: 28000, MinLevel: 45,
		Description: "Surface-to-air missile. Effective against helicopters.",
	},
	"launcher_at4": {
		ID: "launcher_at4", Name: "AT4", Type: WeaponLauncher, Rarity: RarityEpic,
		Damage: 400, FireRate: 3, MagSize: 1, ReloadMS: 10000,
		Range: 400, Accuracy: 0.75, Weight: 7.0, BasePrice: 18000, MinLevel: 35,
		Description: "Disposable anti-tank weapon. High penetration.",
	},

	// ── LMGs ──────────────────────────────────────────────────
	"lmg_m249": {
		ID: "lmg_m249", Name: "M249 SAW", Type: WeaponLMG, Rarity: RarityRare,
		Damage: 26, FireRate: 800, MagSize: 200, ReloadMS: 6000,
		Range: 500, Accuracy: 0.65, Weight: 7.5, BasePrice: 6000, MinLevel: 15,
		Description: "Light machine gun. Suppressive fire and sustained damage.",
	},
	"lmg_m60": {
		ID: "lmg_m60", Name: "M60", Type: WeaponLMG, Rarity: RarityEpic,
		Damage: 32, FireRate: 600, MagSize: 100, ReloadMS: 7000,
		Range: 550, Accuracy: 0.68, Weight: 10.5, BasePrice: 10000, MinLevel: 25,
		Description: "General-purpose machine gun. Bipod deployable.",
	},
	"lmg_negev": {
		ID: "lmg_negev", Name: "Negev NG7", Type: WeaponLMG, Rarity: RarityLegendary,
		Damage: 30, FireRate: 1000, MagSize: 150, ReloadMS: 8000,
		Range: 600, Accuracy: 0.60, Weight: 8.0, BasePrice: 20000, MinLevel: 40,
		Description: "Israeli light machine gun. Extreme fire rate.",
	},

	// ── DMRs ──────────────────────────────────────────────────
	"dmr_svds": {
		ID: "dmr_svds", Name: "SVD Dragunov", Type: WeaponDMR, Rarity: RarityRare,
		Damage: 75, FireRate: 80, MagSize: 10, ReloadMS: 3000,
		Range: 600, Accuracy: 0.92, Weight: 4.5, BasePrice: 5500, MinLevel: 12,
		Description: "Semi-auto marksman rifle. Mid-long range precision.",
	},
	"dmr_mk14": {
		ID: "dmr_mk14", Name: "MK14 EBR", Type: WeaponDMR, Rarity: RarityEpic,
		Damage: 85, FireRate: 90, MagSize: 15, ReloadMS: 2800,
		Range: 650, Accuracy: 0.94, Weight: 5.0, BasePrice: 12000, MinLevel: 22,
		Description: "Enhanced battle rifle. Select-fire capability.",
	},
	"dmr_m110": {
		ID: "dmr_m110", Name: "M110 SASS", Type: WeaponDMR, Rarity: RarityLegendary,
		Damage: 95, FireRate: 100, MagSize: 20, ReloadMS: 2500,
		Range: 700, Accuracy: 0.96, Weight: 4.8, BasePrice: 22000, MinLevel: 38,
		Description: "Semi-auto sniper system. Precision at distance.",
	},

	// ── Railguns ───────────────────────────────────────────────
	"railgun_arc": {
		ID: "railgun_arc", Name: "EMRG-1 Railgun", Type: WeaponRailgun, Rarity: RarityLegendary,
		Damage: 300, FireRate: 10, MagSize: 3, ReloadMS: 8000,
		Range: 900, Accuracy: 0.99, Weight: 18.0, BasePrice: 50000, MinLevel: 55,
		Description: "Electromagnetic Railgun Gen-1. Hypersonic tungsten penetrator rounds.",
	},
	"railgun_volta": {
		ID: "railgun_volta", Name: "Mk 1 Mod 0 EMRG", Type: WeaponRailgun, Rarity: RarityEpic,
		Damage: 200, FireRate: 15, MagSize: 5, ReloadMS: 6000,
		Range: 750, Accuracy: 0.97, Weight: 14.0, BasePrice: 30000, MinLevel: 42,
		Description: "Compact electromagnetic railgun. Armor-piercing sabot rounds.",
	},

	// ── Flamethrowers ──────────────────────────────────────────
	"flame_m2": {
		ID: "flame_m2", Name: "M2 Flamethrower", Type: WeaponFlamethrower, Rarity: RarityEpic,
		Damage: 35, FireRate: 300, MagSize: 100, ReloadMS: 10000,
		Range: 40, Accuracy: 0.40, Weight: 15.0, BasePrice: 15000, MinLevel: 28,
		Description: "Napalm flamethrower. Area denial and psychological terror.",
	},

	// ── Grenades ───────────────────────────────────────────────
	"grenade_frag": {
		ID: "grenade_frag", Name: "M67 Frag Grenade", Type: WeaponGrenade, Rarity: RarityCommon,
		Damage: 120, FireRate: 10, MagSize: 2, ReloadMS: 500,
		Range: 40, Accuracy: 0.50, Weight: 0.4, BasePrice: 150, MinLevel: 3,
		Description: "Fragmentation grenade. Cook and throw.",
	},
	"grenade_flash": {
		ID: "grenade_flash", Name: "Flashbang", Type: WeaponGrenade, Rarity: RarityCommon,
		Damage: 0, FireRate: 10, MagSize: 2, ReloadMS: 500,
		Range: 40, Accuracy: 0.50, Weight: 0.3, BasePrice: 100, MinLevel: 5,
		Description: "Stun grenade. Blinds and disorients enemies.",
	},
	"grenade_smoke": {
		ID: "grenade_smoke", Name: "Smoke Grenade", Type: WeaponGrenade, Rarity: RarityCommon,
		Damage: 0, FireRate: 10, MagSize: 2, ReloadMS: 500,
		Range: 40, Accuracy: 0.50, Weight: 0.4, BasePrice: 75, MinLevel: 3,
		Description: "Smoke screen. Provides visual cover.",
	},
	"grenade_molotov": {
		ID: "grenade_molotov", Name: "Molotov Cocktail", Type: WeaponGrenade, Rarity: RarityUncommon,
		Damage: 40, FireRate: 10, MagSize: 2, ReloadMS: 500,
		Range: 35, Accuracy: 0.45, Weight: 0.5, BasePrice: 200, MinLevel: 5,
		Description: "Incendiary grenade. Burns over time.",
	},

	// ── Premium Submachine Guns ────────────────────────────────
	"sub_p90": {
		ID: "sub_p90", Name: "P90", Type: WeaponSubMachine, Rarity: RarityRare,
		Damage: 20, FireRate: 900, MagSize: 50, ReloadMS: 2000,
		Range: 180, Accuracy: 0.82, Weight: 2.5, BasePrice: 4500, MinLevel: 12,
		Description: "PDW with high-capacity magazine and low recoil.",
	},
	"sub_mp7": {
		ID: "sub_mp7", Name: "MP7", Type: WeaponSubMachine, Rarity: RarityEpic,
		Damage: 24, FireRate: 950, MagSize: 40, ReloadMS: 1800,
		Range: 220, Accuracy: 0.85, Weight: 2.0, BasePrice: 8000, MinLevel: 20,
		Description: "Compact PDW with armor-piercing ammunition.",
	},

	// ── Automatic Shotgun ──────────────────────────────────────
	"shotgun_auto_origin": {
		ID: "shotgun_auto_origin", Name: "Origin-12", Type: WeaponShotgunAuto, Rarity: RarityLegendary,
		Damage: 70, FireRate: 400, MagSize: 12, ReloadMS: 3000,
		Range: 70, Accuracy: 0.38, Weight: 4.5, BasePrice: 18000, MinLevel: 35,
		Description: "Box-mag-fed auto shotgun. Devastating follow-up shots.",
	},

	// ── Explosive Deployables ─────────────────────────────────
	"deployable_c4": {
		ID: "deployable_c4", Name: "C4 Charge", Type: WeaponGrenade, Rarity: RarityEpic,
		Damage: 300, FireRate: 2, MagSize: 1, ReloadMS: 500,
		Range: 20, Accuracy: 0.30, Weight: 1.0, BasePrice: 5000, MinLevel: 25,
		Description: "Remote-detonated explosive charge. High damage, close range.",
	},
	"deployable_claymore": {
		ID: "deployable_claymore", Name: "M18 Claymore", Type: WeaponGrenade, Rarity: RarityRare,
		Damage: 200, FireRate: 1, MagSize: 1, ReloadMS: 500,
		Range: 60, Accuracy: 0.90, Weight: 1.5, BasePrice: 3000, MinLevel: 18,
		Description: "Directional fragmentation mine. Tripwire activated.",
	},

	// ── Melee ──────────────────────────────────────────────────
	"melee_combat": {
		ID: "melee_combat", Name: "M9 Bayonet", Type: WeaponMelee, Rarity: RarityCommon,
		Damage: 40, FireRate: 200, MagSize: 0, ReloadMS: 0,
		Range: 5, Accuracy: 1.0, Weight: 0.3, BasePrice: 50, MinLevel: 1,
		Description: "Standard-issue US Army bayonet/combat knife. Silent and deadly.",
	},
}

// ─── Armor Definitions ────────────────────────────────────────────────

type ArmorSlot string

const (
	ArmorHelmet ArmorSlot = "helmet"
	ArmorVest   ArmorSlot = "vest"
	ArmorGloves ArmorSlot = "gloves"
	ArmorBoots  ArmorSlot = "boots"
)

type ArmorDef struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slot        ArmorSlot `json:"slot"`
	Rarity      Rarity    `json:"rarity"`
	Defense     int       `json:"defense"`
	Weight      float64   `json:"weight"`
	BasePrice   int       `json:"base_price"`
	MinLevel    int       `json:"min_level"`
	Description string    `json:"description"`
}

var ArmorPresets = map[string]ArmorDef{
	"helm_light":   {ID: "helm_light", Name: "Light Helmet", Slot: ArmorHelmet, Rarity: RarityCommon, Defense: 10, Weight: 1.0, BasePrice: 200, MinLevel: 1, Description: "Basic ballistic helmet."},
	"helm_tactical": {ID: "helm_tactical", Name: "Tactical Helmet", Slot: ArmorHelmet, Rarity: RarityRare, Defense: 25, Weight: 1.5, BasePrice: 2000, MinLevel: 10, Description: "Integrated comms and night vision mount."},
	"helm_exec":    {ID: "helm_exec", Name: "Exodus Helmet", Slot: ArmorHelmet, Rarity: RarityLegendary, Defense: 45, Weight: 2.0, BasePrice: 10000, MinLevel: 35, Description: "Top-tier ballistic and energy protection."},
	"vest_light":   {ID: "vest_light", Name: "Light Vest", Slot: ArmorVest, Rarity: RarityCommon, Defense: 20, Weight: 3.0, BasePrice: 400, MinLevel: 1, Description: "Basic ceramic plate carrier."},
	"vest_tactical": {ID: "vest_tactical", Name: "Tactical Vest", Slot: ArmorVest, Rarity: RarityRare, Defense: 45, Weight: 5.0, BasePrice: 4000, MinLevel: 15, Description: "Modular vest with extra pouches."},
	"vest_exec":    {ID: "vest_exec", Name: "Exodus Vest", Slot: ArmorVest, Rarity: RarityLegendary, Defense: 80, Weight: 7.0, BasePrice: 18000, MinLevel: 40, Description: "Reactive armor with energy dispersion."},
	"gloves_tac":   {ID: "gloves_tac", Name: "Tactical Gloves", Slot: ArmorGloves, Rarity: RarityUncommon, Defense: 5, Weight: 0.3, BasePrice: 150, MinLevel: 1, Description: "Improved weapon handling."},
	"gloves_exec":  {ID: "gloves_exec", Name: "Exodus Gloves", Slot: ArmorGloves, Rarity: RarityEpic, Defense: 12, Weight: 0.4, BasePrice: 3000, MinLevel: 20, Description: "Smart fabric with impact dispersion."},
	"boots_combat": {ID: "boots_combat", Name: "Combat Boots", Slot: ArmorBoots, Rarity: RarityCommon, Defense: 8, Weight: 2.0, BasePrice: 100, MinLevel: 1, Description: "Standard-issue combat footwear."},
	"boots_exec":   {ID: "boots_exec", Name: "Exodus Boots", Slot: ArmorBoots, Rarity: RarityLegendary, Defense: 20, Weight: 1.5, BasePrice: 8000, MinLevel: 30, Description: "Lightweight with shock absorption."},
}

// ─── Combat Result ────────────────────────────────────────────────────

type CombatResult struct {
	DamageDealt  int    `json:"damage_dealt"`
	WeaponUsed   string `json:"weapon_used"`
	Distance     int    `json:"distance"`
	Headshot     bool   `json:"headshot"`
}

// ResolveCombat calculates the outcome of a single attack.
func ResolveCombat(attackerWeapon *WeaponDef, attackerLevel int, defenderDefense int, distance int) CombatResult {
	// Level bonus: +2% damage per level difference (capped at 50%)
	levelBonus := 1.0 + float64(attackerLevel)*0.02
	if levelBonus > 1.5 {
		levelBonus = 1.5
	}

	headshot := rand.Float64() < 0.15 // 15% base headshot chance

	baseDamage := float64(attackerWeapon.CalculateDamage(distance, defenderDefense))
	if headshot {
		baseDamage *= 2.0 // headshot doubles damage
	}
	baseDamage *= levelBonus

	damage := int(baseDamage)
	if damage < 0 {
		damage = 0
	}

	return CombatResult{
		DamageDealt: damage,
		WeaponUsed:  attackerWeapon.ID,
		Distance:    distance,
		Headshot:    headshot,
	}
}

// ─── Player Combat Stats ──────────────────────────────────────────────

type PlayerCombatStats struct {
	Health      int `json:"health"`
	MaxHealth   int `json:"max_health"`
	Shield      int `json:"shield"`
	MaxShield   int `json:"max_shield"`
	TotalDefense  int `json:"total_defense"`
}
