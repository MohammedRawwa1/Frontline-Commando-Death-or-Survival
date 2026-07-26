// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — SPECIAL WEAPONS CATALOG
// ═════════════════════════════════════════════════════════════════════
// Laser beams, fire/incendiary, freeze/cryo, burst blasters,
// zap/electric, and premium diamond-cost weapons.
//
// Inspired by Borderlands, Destiny 2, DOOM, Warframe, and
// classic arcade shooters — each weapon type breaks the rules
// of conventional ballistic guns.
// ═════════════════════════════════════════════════════════════════════

package game

// ═════════════════════════════════════════════════════════════════════
// SPECIAL WEAPON PRESETS
// ═════════════════════════════════════════════════════════════════════
// These are merged into WeaponPresets from weapons.go during init().

func init() {
	// Register all special weapons into the global WeaponPresets map
	for id, def := range SpecialWeaponPresets {
		WeaponPresets[id] = def
	}
}

// SpecialWeaponPresets contains all laser, fire, freeze, burst, zap,
// and premium weapons. These are available alongside the conventional
// arsenal in WeaponPresets.
var SpecialWeaponPresets = map[string]WeaponDef{

	// ═════════════════════════════════════════════════════════════════
	// LASER WEAPONS — Continuous energy beams
	// ═════════════════════════════════════════════════════════════════
	// All laser weapons deal DamageEnergy type. They have instant travel
	// time (zero bullet drop), high accuracy, and visually distinct
	// colored beams. Effective against shields, weaker against armor.

	"laser_cutter": {
		ID: "laser_cutter", Name: "PHASE-1 Cutter Beam", Type: WeaponLaser, Rarity: RarityRare,
		Damage: 15, FireRate: 1200, MagSize: 80, ReloadMS: 4000,
		Range: 350, Accuracy: 0.92, Weight: 4.0, BasePrice: 8500, MinLevel: 18,
		Description: "Continuous-wave laser. Each tick deals 15 energy damage. Burns through shields. Red beam tracer.",
	},
	"laser_pulse": {
		ID: "laser_pulse", Name: "MK-7 Pulse Laser", Type: WeaponLaser, Rarity: RarityEpic,
		Damage: 40, FireRate: 450, MagSize: 24, ReloadMS: 3000,
		Range: 450, Accuracy: 0.95, Weight: 3.8, BasePrice: 16000, MinLevel: 30,
		Description: "Pulse laser rifle. 3-round burst, each pulse deals 40 energy damage. Bright blue bolts.",
	},
	"laser_heavylaser": {
		ID: "laser_heavylaser", Name: "MK-9 Annihilator", Type: WeaponLaser, Rarity: RarityLegendary,
		Damage: 120, FireRate: 60, MagSize: 6, ReloadMS: 6000,
		Range: 700, Accuracy: 0.98, Weight: 12.0, BasePrice: 45000, MinLevel: 48,
		Description: "Heavy laser cannon. Charged shot deals 120 energy damage with 30% splash. Massive recoil. White-hot beam.",
	},

	// ═════════════════════════════════════════════════════════════════
	// FIRE / INCENDIARY WEAPONS — Burn damage over time
	// ═════════════════════════════════════════════════════════════════
	// Fire weapons apply a burning DOT that deals 10% of weapon damage
	// per second for 4 seconds. Extra effective against infantry and
	// unshielded targets.

	"incin_melta": {
		ID: "incin_melta", Name: "MELTA-1 Thermal Cannon", Type: WeaponFlamethrower, Rarity: RarityEpic,
		Damage: 55, FireRate: 120, MagSize: 30, ReloadMS: 6000,
		Range: 35, Accuracy: 0.35, Weight: 14.0, BasePrice: 18000, MinLevel: 32,
		Description: "Thermal cannon. Short-range cone attack. Sets targets on fire for 4s. Melts through armor.",
	},
	"incin_dragon": {
		ID: "incin_dragon", Name: "Dragon's Breath", Type: WeaponShotgun, Rarity: RarityLegendary,
		Damage: 60, FireRate: 45, MagSize: 5, ReloadMS: 4000,
		Range: 40, Accuracy: 0.30, Weight: 3.5, BasePrice: 22000, MinLevel: 38,
		Description: "Shotgun loaded with incendiary magnum shells. Each pellet ignites targets. Burning vengeance.",
	},
	"incin_hellfire": {
		ID: "incin_hellfire", Name: "Hellfire Launcher", Type: WeaponLauncher, Rarity: RarityLegendary,
		Damage: 200, FireRate: 8, MagSize: 3, ReloadMS: 10000,
		Range: 250, Accuracy: 0.55, Weight: 11.0, BasePrice: 38000, MinLevel: 45,
		Description: "Napalm rocket launcher. Creates a fire zone that burns for 6s. Hell rains from above.",
	},

	// ═════════════════════════════════════════════════════════════════
	// FREEZE / CRYO WEAPONS — Slow and freeze mechanics
	// ═════════════════════════════════════════════════════════════════
	// Cryo weapons build up a "freeze meter" on the target. At 100%
	// freeze, the target is rooted and slowed by 80% for 2 seconds.
	// Each hit adds ~20% freeze (varies by weapon).

	"cryo_frost": {
		ID: "cryo_frost", Name: "Cryo-1 Frost Beam", Type: WeaponLaser, Rarity: RarityRare,
		Damage: 12, FireRate: 900, MagSize: 60, ReloadMS: 3500,
		Range: 300, Accuracy: 0.90, Weight: 4.5, BasePrice: 9000, MinLevel: 20,
		Description: "Cryogenic beam rifle. Low damage but builds freeze meter. Slows enemies to a crawl. White-blue beam.",
	},
	"cryo_glacier": {
		ID: "cryo_glacier", Name: "Glacier Cannon", Type: WeaponSniper, Rarity: RarityLegendary,
		Damage: 90, FireRate: 25, MagSize: 3, ReloadMS: 5000,
		Range: 600, Accuracy: 0.95, Weight: 8.0, BasePrice: 30000, MinLevel: 42,
		Description: "Cryo sniper cannon. Direct hit freezes target solid for 3s. Shatter on subsequent hit for 2x damage.",
	},
	"cryo_blizzard": {
		ID: "cryo_blizzard", Name: "Blizzard AR", Type: WeaponAssaultRifle, Rarity: RarityEpic,
		Damage: 20, FireRate: 650, MagSize: 35, ReloadMS: 2500,
		Range: 350, Accuracy: 0.82, Weight: 3.8, BasePrice: 14000, MinLevel: 25,
		Description: "Assault rifle with cryo rounds. Each hit stacks 10% slow. Sustained fire freezes targets solid.",
	},

	// ═════════════════════════════════════════════════════════════════
	// BURST BLASTER WEAPONS — 3 rounds per trigger pull
	// ═════════════════════════════════════════════════════════════════
	// These weapons fire 3 shots per trigger pull with a fixed burst
	// delay between bursts. High burst damage, moderate sustained DPS.

	"burst_impaler": {
		ID: "burst_impaler", Name: "GR-1 Impaler", Type: WeaponAssaultRifle, Rarity: RarityRare,
		Damage: 35, FireRate: 300, MagSize: 27, ReloadMS: 2500,
		Range: 400, Accuracy: 0.88, Weight: 3.5, BasePrice: 7500, MinLevel: 15,
		Description: "3-round burst blaster. Each burst fires 3 rounds in a tight spread. High burst DPS, accurate.",
	},
	"burst_hammer": {
		ID: "burst_hammer", Name: "TH-7 Hammer", Type: WeaponDMR, Rarity: RarityEpic,
		Damage: 55, FireRate: 180, MagSize: 18, ReloadMS: 3000,
		Range: 550, Accuracy: 0.92, Weight: 5.0, BasePrice: 15000, MinLevel: 28,
		Description: "Heavy burst DMR. 3-round burst, each shot hits like a truck. Devastating at mid-long range.",
	},
	"burst_trinity": {
		ID: "burst_trinity", Name: "Trinity PDW", Type: WeaponPistol, Rarity: RarityEpic,
		Damage: 30, FireRate: 240, MagSize: 15, ReloadMS: 1500,
		Range: 180, Accuracy: 0.80, Weight: 1.5, BasePrice: 9000, MinLevel: 22,
		Description: "Burst-fire PDW pistol. Fires 3 bullets in a tight triangle spread. Deadly at close range.",
	},

	// ═════════════════════════════════════════════════════════════════
	// ELECTRIC / ZAP WEAPONS — Chain lightning & shock
	// ═════════════════════════════════════════════════════════════════
	// Electric weapons deal DamageEnergy with a chance to arc to nearby
	// enemies. Arcs deal 30% of original damage. Extra effective against
	// shields and groups.

	"zap_shocker": {
		ID: "zap_shocker", Name: "TS-3 Shocker", Type: WeaponSMG, Rarity: RarityRare,
		Damage: 18, FireRate: 700, MagSize: 40, ReloadMS: 2200,
		Range: 200, Accuracy: 0.78, Weight: 2.5, BasePrice: 6800, MinLevel: 16,
		Description: "Tesla SMG. High fire rate with 25% chance to arc to 1 nearby enemy. Purple electric tracers.",
	},
	"zap_overload": {
		ID: "zap_overload", Name: "Overcharge Rifle", Type: WeaponAssaultRifle, Rarity: RarityEpic,
		Damage: 25, FireRate: 550, MagSize: 30, ReloadMS: 2800,
		Range: 350, Accuracy: 0.85, Weight: 3.8, BasePrice: 14000, MinLevel: 26,
		Description: "Overcharge assault rifle. Sustained fire ramps up electric damage by 50% over 2s. Arcs on kill.",
	},
	"zap_lightning": {
		ID: "zap_lightning", Name: "Stormcaller", Type: WeaponLaser, Rarity: RarityLegendary,
		Damage: 35, FireRate: 600, MagSize: 50, ReloadMS: 3500,
		Range: 300, Accuracy: 0.88, Weight: 5.5, BasePrice: 28000, MinLevel: 40,
		Description: "Lightning gun. Continuous zap that ramps damage. 40% chance to chain to 2 more targets. Thunderous.",
	},

	// ═════════════════════════════════════════════════════════════════
	// PREMIUM / PAID WEAPONS — Cost diamonds (war-$$)
	// ═════════════════════════════════════════════════════════════════
	// These are the "featured" weapons — high-tier weapons that can
	// only be purchased with premium currency. They are NOT available
	// from regular crates or credits. Borderlands-inspired legendaries.

	"prem_obsidian": {
		ID: "prem_obsidian", Name: "Obsidian Void", Type: WeaponAssaultRifle, Rarity: RarityLegendary,
		Damage: 42, FireRate: 680, MagSize: 28, ReloadMS: 2000,
		Range: 480, Accuracy: 0.92, Weight: 3.6, BasePrice: 50000, MinLevel: 30,
		Description: "⭐ PREMIUM — Void-forged assault rifle. Rounds phase through shields dealing 100% damage to HP. 500 💎",
	},
	"prem_phoenix": {
		ID: "prem_phoenix", Name: "Phoenix Rising", Type: WeaponShotgun, Rarity: RarityLegendary,
		Damage: 100, FireRate: 55, MagSize: 4, ReloadMS: 3200,
		Range: 55, Accuracy: 0.35, Weight: 4.2, BasePrice: 35000, MinLevel: 25,
		Description: "⭐ PREMIUM — Phoenix-fire shotgun. Kills refund 1 shell and leave a fire pool. 300 💎",
	},
	"prem_nightmare": {
		ID: "prem_nightmare", Name: "Nightmare Launcher", Type: WeaponRPG, Rarity: RarityLegendary,
		Damage: 400, FireRate: 4, MagSize: 2, ReloadMS: 8000,
		Range: 350, Accuracy: 0.65, Weight: 9.0, BasePrice: 80000, MinLevel: 45,
		Description: "⭐ PREMIUM — Fires seeking skull rockets that track enemies. Each kill spawns a ghost. 1000 💎",
	},
	"prem_valkyrie": {
		ID: "prem_valkyrie", Name: "Valkyrie Twins", Type: WeaponSMG, Rarity: RarityLegendary,
		Damage: 28, FireRate: 1100, MagSize: 60, ReloadMS: 3000,
		Range: 220, Accuracy: 0.82, Weight: 3.0, BasePrice: 45000, MinLevel: 35,
		Description: "⭐ PREMIUM — Dual-wield SMGs. 1100 RPM blazing fire. Kills grant 20% movement speed for 3s. 400 💎",
	},
	"prem_doombringer": {
		ID: "prem_doombringer", Name: "Doombringer", Type: WeaponShotgunAuto, Rarity: RarityLegendary,
		Damage: 85, FireRate: 350, MagSize: 10, ReloadMS: 3500,
		Range: 65, Accuracy: 0.32, Weight: 6.0, BasePrice: 65000, MinLevel: 50,
		Description: "⭐ PREMIUM — Auto shotgun from another dimension. Each kill makes the next shot deal 2x damage. 750 💎",
	},
	"prem_sunfury": {
		ID: "prem_sunfury", Name: "Sunfury Blade", Type: WeaponMelee, Rarity: RarityLegendary,
		Damage: 100, FireRate: 120, MagSize: 0, ReloadMS: 0,
		Range: 8, Accuracy: 1.0, Weight: 2.0, BasePrice: 25000, MinLevel: 20,
		Description: "⭐ PREMIUM — Solar-empowered blade. Lunge attack deals 2x damage. Kills explode targets. 250 💎",
	},
}
