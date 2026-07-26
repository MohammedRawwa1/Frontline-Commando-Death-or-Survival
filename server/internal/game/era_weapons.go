// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — ERA-AUTHENTIC WEAPONS
// ═════════════════════════════════════════════════════════════════════
// Authentic period weapons from 1800s to 2026.
// Each era has distinct weapon technology reflecting real-world development.
// Barrel development: smoothbore musket → rifled musket → bolt-action →
// semi-auto → assault rifle → smart weapons.
// ═════════════════════════════════════════════════════════════════════

package game

// EraWeaponPresets contains weapons from all historical periods.
// These are merged into WeaponPresets at init time for unified weapon lookup.
// Each weapon has a prefix matching its era:
//   nap_ = Napoleonic (musket, cannon, saber)
//   civ_ = Civil War (rifled musket, revolver, gatling)
//   ww1_ = World War I (bolt-action, mg, gas)
//   ww2_ = World War II (Garand, Thompson, STG-44)
//   cold_ = Cold War (AK-47, M16, RPG)
//   viet_ = Vietnam (M16A1, AK, M60)
//   mod_ = Modern (M4, M249, Javelin)
//   iof_ = Israel (Tavor, Negev, Iron Dome)
//   drn_ = Drone Age (FPV, Switchblade, HIMARS)
var EraWeaponPresets = map[string]WeaponDef{
	// ════════════════════════════════════════════════════════════════
	// ERA: NAPOLEONIC WARS (1800-1815)
	// Technology: Smoothbore musket, cannon, saber, bayonet
	// Tactics: Line infantry, column, square
	// ════════════════════════════════════════════════════════════════
	"nap_musket_brown_bess": {
		ID: "nap_musket_brown_bess", Name: "Brown Bess Musket (.75 cal)", Type: WeaponAssaultRifle, Rarity: RarityCommon,
		Damage: 60, FireRate: 6, MagSize: 1, ReloadMS: 20000,
		Range: 80, Accuracy: 0.35, Weight: 4.5, BasePrice: 50, MinLevel: 1,
		Description: "Land Pattern Musket. Smoothbore, .75 caliber ball. Effective range: 80 yards. Rate of fire: 3 rounds per minute. The weapon that built the British Empire.",
	},
	"nap_musket_charleville": {
		ID: "nap_musket_charleville", Name: "Charleville Musket Model 1777", Type: WeaponAssaultRifle, Rarity: RarityCommon,
		Damage: 55, FireRate: 5, MagSize: 1, ReloadMS: 22000,
		Range: 70, Accuracy: 0.30, Weight: 4.2, BasePrice: 40, MinLevel: 1,
		Description: "French standard infantry musket. Carried by Napoleon's Grande Armée. .69 caliber. Used from Egypt to Waterloo.",
	},
	"nap_rifle_baker": {
		ID: "nap_rifle_baker", Name: "Baker Rifle", Type: WeaponDMR, Rarity: RarityRare,
		Damage: 80, FireRate: 4, MagSize: 1, ReloadMS: 25000,
		Range: 200, Accuracy: 0.70, Weight: 4.8, BasePrice: 200, MinLevel: 3,
		Description: "British 95th Rifles weapon. Rifled barrel with .625 cal. Effective range: 200 yards. Seven times more accurate than smoothbore. Issued to rifle companies and sharpshooters.",
	},
	"nap_cannon_6lb": {
		ID: "nap_cannon_6lb", Name: "6-Pounder Field Cannon", Type: WeaponLauncher, Rarity: RarityEpic,
		Damage: 250, FireRate: 2, MagSize: 1, ReloadMS: 30000,
		Range: 400, Accuracy: 0.40, Weight: 100.0, BasePrice: 500, MinLevel: 5,
		Description: "Gribeauval system 6-pounder. Standard field artillery of the Napoleonic era. Fires solid shot, canister, or shell. Effective range: 400 yards. Crew of 6.",
	},
	"nap_saber_light": {
		ID: "nap_saber_light", Name: "Light Cavalry Saber (Pattern 1796)", Type: WeaponMelee, Rarity: RarityCommon,
		Damage: 35, FireRate: 120, MagSize: 0, ReloadMS: 0,
		Range: 5, Accuracy: 0.90, Weight: 0.9, BasePrice: 30, MinLevel: 1,
		Description: "British light cavalry saber. Curved blade for slashing. Used by hussars and light dragoons. Deadly in the hands of experienced cavalrymen.",
	},
	"nap_pistol_dueling": {
		ID: "nap_pistol_dueling", Name: "Dueling Pistol (Wogdon)", Type: WeaponPistol, Rarity: RarityUncommon,
		Damage: 40, FireRate: 3, MagSize: 1, ReloadMS: 15000,
		Range: 40, Accuracy: 0.55, Weight: 1.2, BasePrice: 100, MinLevel: 2,
		Description: "Wogdon & Barton flintlock dueling pistol. .52 caliber. Smoothbore. Used by officers as a sidearm. Accurate at dueling range (20 paces).",

	},

	// ════════════════════════════════════════════════════════════════
	// ERA: AMERICAN CIVIL WAR (1861-1865)
	// Technology: Rifled musket, revolver, Gatling gun, carbine
	// Tactics: Line of battle, skirmish, trench
	// ════════════════════════════════════════════════════════════════
	"civ_rifle_springfield": {
		ID: "civ_rifle_springfield", Name: "Springfield Model 1861 (.58 cal)", Type: WeaponDMR, Rarity: RarityCommon,
		Damage: 85, FireRate: 4, MagSize: 1, ReloadMS: 18000,
		Range: 300, Accuracy: 0.60, Weight: 4.2, BasePrice: 80, MinLevel: 1,
		Description: "US standard rifled musket. .58 caliber Minié ball. Effective range: 300 yards. The most widely used Union weapon. Rifling made it vastly more accurate than smoothbores.",
	},
	"civ_rifle_enfield": {
		ID: "civ_rifle_enfield", Name: "Pattern 1853 Enfield", Type: WeaponDMR, Rarity: RarityRare,
		Damage: 90, FireRate: 4, MagSize: 1, ReloadMS: 18000,
		Range: 350, Accuracy: 0.65, Weight: 4.1, BasePrice: 100, MinLevel: 2,
		Description: "British-made rifle used extensively by both sides in the Civil War. .577 caliber. Used by Confederate sharpshooters. Known for its accuracy and reliability.",
	},
	"civ_revolver_colt": {
		ID: "civ_revolver_colt", Name: "Colt Army Model 1860 (.44 cal)", Type: WeaponPistol, Rarity: RarityUncommon,
		Damage: 45, FireRate: 60, MagSize: 6, ReloadMS: 10000,
		Range: 50, Accuracy: 0.50, Weight: 1.2, BasePrice: 120, MinLevel: 1,
		Description: "Six-shot cap-and-ball revolver. .44 caliber. The most widely used handgun of the Civil War. Effective range: 50 yards. Slow to reload but devastating at close range.",
	},
	"civ_gatling": {
		ID: "civ_gatling", Name: "Gatling Gun Model 1862", Type: WeaponLMG, Rarity: RarityLegendary,
		Damage: 40, FireRate: 200, MagSize: 100, ReloadMS: 60000,
		Range: 500, Accuracy: 0.40, Weight: 60.0, BasePrice: 1000, MinLevel: 8,
		Description: "Dr. Gatling's rapid-firing gun. Six barrels rotated by hand crank. 200 rounds per minute. The first successful machine gun, though not widely fielded in the Civil War itself.",
	},
	"civ_repeater_spencer": {
		ID: "civ_repeater_spencer", Name: "Spencer Repeating Rifle", Type: WeaponSMG, Rarity: RarityEpic,
		Damage: 50, FireRate: 30, MagSize: 7, ReloadMS: 8000,
		Range: 250, Accuracy: 0.55, Weight: 4.6, BasePrice: 400, MinLevel: 4,
		Description: "Seven-shot lever-action repeater. .56-56 Spencer rimfire. A Union soldier could fire 7 rounds before a Confederate with a muzzle-loader fired once. 'You can't hit what you can't catch.'",

	},

	// ════════════════════════════════════════════════════════════════
	// ERA: WORLD WAR I (1914-1918)
	// Technology: Bolt-action, machine gun, trench weapons, gas
	// Tactics: Trench warfare, stormtrooper infiltration
	// ════════════════════════════════════════════════════════════════
	"ww1_rifle_lee_enfield": {
		ID: "ww1_rifle_lee_enfield", Name: "Lee-Enfield SMLE Mk III", Type: WeaponDMR, Rarity: RarityRare,
		Damage: 70, FireRate: 30, MagSize: 10, ReloadMS: 5000,
		Range: 500, Accuracy: 0.80, Weight: 4.0, BasePrice: 300, MinLevel: 1,
		Description: "Short Magazine Lee-Enfield Mk III. .303 British. 10-round detachable magazine. The 'Mad Minute': trained soldiers could fire 15 aimed rounds in 60 seconds. The standard British rifle of WWI.",
	},
	"ww1_rifle_mauser": {
		ID: "ww1_rifle_mauser", Name: "Mauser Gewehr 98", Type: WeaponDMR, Rarity: RarityRare,
		Damage: 75, FireRate: 20, MagSize: 5, ReloadMS: 6000,
		Range: 600, Accuracy: 0.82, Weight: 4.2, BasePrice: 350, MinLevel: 1,
		Description: "German standard-issue bolt-action rifle. 7.92x57mm Mauser. 5-round internal magazine. Effective range: 600 yards. Considered the finest bolt-action rifle of the war.",
	},
	"ww1_mg_maxim": {
		ID: "ww1_mg_maxim", Name: "Maxim MG 08", Type: WeaponLMG, Rarity: RarityLegendary,
		Damage: 45, FireRate: 450, MagSize: 250, ReloadMS: 30000,
		Range: 800, Accuracy: 0.55, Weight: 26.0, BasePrice: 2000, MinLevel: 6,
		Description: "Hiram Maxim's invention that defined WWI. Water-cooled, belt-fed. 450 rounds per minute. Effective range: 800 yards. Required 4-man crew. The weapon that made trench warfare possible.",
	},
	"ww1_gas_chlorine": {
		ID: "ww1_gas_chlorine", Name: "Chlorine Gas Canister", Type: WeaponGrenade, Rarity: RarityEpic,
		Damage: 60, FireRate: 2, MagSize: 1, ReloadMS: 50000,
		Range: 30, Accuracy: 0.60, Weight: 10.0, BasePrice: 500, MinLevel: 4,
		Description: "First chemical weapon. Chlorine gas released from canisters. Green-yellow cloud. Burns lungs, causes drowning sensation. First used by Germany at Ypres, April 1915.",
	},
	"ww1_tank_mk1": {
		ID: "ww1_tank_mk1", Name: "Mark I Tank (Male)", Type: WeaponLauncher, Rarity: RarityLegendary,
		Damage: 200, FireRate: 10, MagSize: 10, ReloadMS: 120000,
		Range: 300, Accuracy: 0.30, Weight: 200.0, BasePrice: 5000, MinLevel: 10,
		Description: "The first tank. Rhomboid shape to cross trenches. Armed with two 6-pounder guns (Male variant). 4 mph top speed. Crew of 8. First deployed at Flers-Courcelette, September 1916.",
	},
	"ww1_flamethrower": {
		ID: "ww1_flamethrower", Name: "Flammenwerfer M.16", Type: WeaponFlamethrower, Rarity: RarityEpic,
		Damage: 40, FireRate: 120, MagSize: 20, ReloadMS: 60000,
		Range: 25, Accuracy: 0.50, Weight: 30.0, BasePrice: 800, MinLevel: 5,
		Description: "German flamethrower. Backpack-mounted. 20-second burn time. Effective range: 25 meters. Psychological terror weapon of the trenches. First used at Verdun.",

	},

	// ════════════════════════════════════════════════════════════════
	// ERA: WORLD WAR II (1939-1945)
	// Technology: Semi-auto rifles, SMGs, early assault rifles, AT weapons
	// Tactics: Blitzkrieg, combined arms, airborne
	// ════════════════════════════════════════════════════════════════
	"ww2_garand": {
		ID: "ww2_garand", Name: "M1 Garand", Type: WeaponAssaultRifle, Rarity: RarityRare,
		Damage: 55, FireRate: 60, MagSize: 8, ReloadMS: 4000,
		Range: 400, Accuracy: 0.78, Weight: 4.3, BasePrice: 500, MinLevel: 1,
		Description: "US standard-issue semi-auto rifle. .30-06 Springfield. 8-round en-bloc clip. George S. Patton called it 'the greatest battle implement ever devised.' Semi-automatic fire gave US infantry a massive advantage.",
	},
	"ww2_kar98k": {
		ID: "ww2_kar98k", Name: "Karabiner 98k", Type: WeaponDMR, Rarity: RarityRare,
		Damage: 70, FireRate: 20, MagSize: 5, ReloadMS: 5000,
		Range: 500, Accuracy: 0.83, Weight: 3.9, BasePrice: 400, MinLevel: 1,
		Description: "German standard bolt-action rifle. 7.92x57mm Mauser. 5-round magazine. Effective range: 500 yards. The Kar98k served through WWII and remains a collectible today.",
	},
	"ww2_thompson": {
		ID: "ww2_thompson", Name: "Thompson M1A1 Submachine Gun", Type: WeaponSMG, Rarity: RarityEpic,
		Damage: 30, FireRate: 700, MagSize: 30, ReloadMS: 3000,
		Range: 150, Accuracy: 0.65, Weight: 4.8, BasePrice: 800, MinLevel: 3,
		Description: ".45 ACP submachine gun. 30-round stick magazine. 700 rpm. 'The Chicago Typewriter.' Used by US paratroopers, rangers, and special forces. Heavy but reliable.",
	},
	"ww2_mp40": {
		ID: "ww2_mp40", Name: "MP 40", Type: WeaponSMG, Rarity: RarityRare,
		Damage: 28, FireRate: 500, MagSize: 32, ReloadMS: 3000,
		Range: 150, Accuracy: 0.68, Weight: 4.0, BasePrice: 600, MinLevel: 2,
		Description: "German 9mm submachine gun. 32-round magazine. 500 rpm. Iconic weapon of the Wehrmacht. Simple, reliable, and effective in close quarters.",
	},
	"ww2_stg44": {
		ID: "ww2_stg44", Name: "StG 44 (Sturmgewehr 44)", Type: WeaponAssaultRifle, Rarity: RarityLegendary,
		Damage: 45, FireRate: 500, MagSize: 30, ReloadMS: 4000,
		Range: 350, Accuracy: 0.72, Weight: 5.2, BasePrice: 2000, MinLevel: 8,
		Description: "The first assault rifle. 7.92x33mm Kurz. 30-round magazine. 500 rpm. Hitler's 'storm rifle.' The father of all modern assault rifles. Its concept directly influenced the AK-47.",
	},
	"ww2_bazooka": {
		ID: "ww2_bazooka", Name: "M1 Bazooka", Type: WeaponLauncher, Rarity: RarityEpic,
		Damage: 250, FireRate: 4, MagSize: 1, ReloadMS: 20000,
		Range: 150, Accuracy: 0.55, Weight: 6.0, BasePrice: 1500, MinLevel: 6,
		Description: "US anti-tank rocket launcher. 2.36-inch rocket. Effective range: 150 yards. 250 damage. The first man-portable anti-tank weapon. German copy: Panzerschreck.",
	},
	"ww2_panzerfaust": {
		ID: "ww2_panzerfaust", Name: "Panzerfaust 60", Type: WeaponLauncher, Rarity: RarityEpic,
		Damage: 300, FireRate: 2, MagSize: 1, ReloadMS: 60000,
		Range: 60, Accuracy: 0.60, Weight: 6.0, BasePrice: 1800, MinLevel: 7,
		Description: "German single-shot anti-tank weapon. Shaped charge warhead. 300 damage. Effective range: 60 meters. Disposable — one shot. Simple, cheap, and devastatingly effective against Allied armor.",

	},

	// ════════════════════════════════════════════════════════════════
	// ERA: COLD WAR / VIETNAM (1947-1975)
	// Technology: AK-47, M16, RPG, helicopter warfare
	// ════════════════════════════════════════════════════════════════
	"cold_ak47": {
		ID: "cold_ak47", Name: "AK-47 (Type 3)", Type: WeaponAssaultRifle, Rarity: RarityRare,
		Damage: 38, FireRate: 600, MagSize: 30, ReloadMS: 3000,
		Range: 350, Accuracy: 0.68, Weight: 4.3, BasePrice: 600, MinLevel: 2,
		Description: "Mikhail Kalashnikov's masterpiece. 7.62x39mm. 30-round magazine. 600 rpm. The most-produced firearm in history (over 100 million). Reliable in mud, sand, and water. The symbol of revolution.",
	},
	"viet_m16a1": {
		ID: "viet_m16a1", Name: "M16A1", Type: WeaponAssaultRifle, Rarity: RarityRare,
		Damage: 35, FireRate: 700, MagSize: 20, ReloadMS: 3000,
		Range: 400, Accuracy: 0.75, Weight: 3.5, BasePrice: 700, MinLevel: 3,
		Description: "US standard-issue rifle in Vietnam. 5.56x45mm. 20-round magazine. 700 rpm. Lighter than the M14. Initially plagued by reliability issues. After improvements, became a world-class battle rifle.",
	},
	"viet_m60": {
		ID: "viet_m60", Name: "M60 General Purpose Machine Gun", Type: WeaponLMG, Rarity: RarityEpic,
		Damage: 35, FireRate: 550, MagSize: 100, ReloadMS: 8000,
		Range: 550, Accuracy: 0.58, Weight: 10.5, BasePrice: 2000, MinLevel: 5,
		Description: "US 7.62x51mm GPMG. 100-round belt. 550 rpm. The 'Pig.' Iconic weapon of the Vietnam War. Used by machine gunners in jungle patrols. Belt-fed sustained fire.",
	},
	"cold_rpg7": {
		ID: "cold_rpg7", Name: "RPG-7", Type: WeaponLauncher, Rarity: RarityEpic,
		Damage: 350, FireRate: 5, MagSize: 1, ReloadMS: 10000,
		Range: 300, Accuracy: 0.45, Weight: 8.0, BasePrice: 2500, MinLevel: 8,
		Description: "Soviet rocket-propelled grenade launcher. 85mm HEAT warhead. 350 damage. Effective range: 300 meters. The most widely used anti-tank weapon in history. Simple, cheap, effective.",
	},
	"viet_m79": {
		ID: "viet_m79", Name: "M79 Grenade Launcher ('Thumper')", Type: WeaponGrenade, Rarity: RarityRare,
		Damage: 150, FireRate: 6, MagSize: 1, ReloadMS: 4000,
		Range: 150, Accuracy: 0.50, Weight: 2.7, BasePrice: 800, MinLevel: 4,
		Description: "Single-shot 40mm grenade launcher. Break-action. 150 damage in 5m blast radius. The 'Thumper.' Issued to US squad leaders in Vietnam. Fired high-explosive, smoke, and flechette rounds.",

	},

	// ════════════════════════════════════════════════════════════════
	// ERA: MODERN WARFARE (1990-2000)
	// Technology: M4, M249, Javelin, GPS munitions
	// ════════════════════════════════════════════════════════════════
	"mod_m4a1": {
		ID: "mod_m4a1", Name: "M4A1 Carbine", Type: WeaponAssaultRifle, Rarity: RarityRare,
		Damage: 32, FireRate: 750, MagSize: 30, ReloadMS: 2500,
		Range: 400, Accuracy: 0.82, Weight: 3.5, BasePrice: 800, MinLevel: 1,
		Description: "US standard carbine. 5.56x45mm. 30-round STANAG magazine. 750 rpm. M4A1 variant has fully automatic fire. Modular rail system for accessories. The backbone of US forces since Desert Storm.",
	},
	"mod_m249": {
		ID: "mod_m249", Name: "M249 SAW", Type: WeaponLMG, Rarity: RarityEpic,
		Damage: 28, FireRate: 800, MagSize: 200, ReloadMS: 6000,
		Range: 500, Accuracy: 0.62, Weight: 7.5, BasePrice: 3000, MinLevel: 6,
		Description: "FN Minimi. 5.56x45mm. 200-round belt. 800 rpm. Squad Automatic Weapon. Provides suppressive fire for infantry squads. Bipod and collapsible stock.",
	},
	"mod_javelin": {
		ID: "mod_javelin", Name: "FGM-148 Javelin", Type: WeaponLauncher, Rarity: RarityLegendary,
		Damage: 600, FireRate: 2, MagSize: 1, ReloadMS: 30000,
		Range: 600, Accuracy: 0.95, Weight: 15.0, BasePrice: 15000, MinLevel: 15,
		Description: "Fire-and-forget anti-tank missile. Top-attack profile. Infrared guidance. 600 damage. The most advanced man-portable ATGM in the world. Lock-on before launch, then the operator can take cover.",
	},

	// ════════════════════════════════════════════════════════════════
	// ERA: ISRAEL CONFLICTS (1948-2026)
	// Technology: Tavor, Negev, Iron Dome, Trophy APS
	// ════════════════════════════════════════════════════════════════
	"iof_tavor": {
		ID: "iof_tavor", Name: "IWI Tavor X95", Type: WeaponAssaultRifle, Rarity: RarityEpic,
		Damage: 34, FireRate: 750, MagSize: 30, ReloadMS: 2200,
		Range: 400, Accuracy: 0.85, Weight: 3.2, BasePrice: 3000, MinLevel: 8,
		Description: "Israeli bullpup assault rifle. 5.56x45mm. 30-round magazine. 750 rpm. Compact design ideal for urban combat. Standard-issue for the IDF. Short overall length with full-length barrel.",
	},
	"iof_negev": {
		ID: "iof_negev", Name: "IWI Negev NG7", Type: WeaponLMG, Rarity: RarityLegendary,
		Damage: 32, FireRate: 1000, MagSize: 150, ReloadMS: 8000,
		Range: 600, Accuracy: 0.60, Weight: 8.0, BasePrice: 8000, MinLevel: 14,
		Description: "Israeli light machine gun. 7.62x51mm. 150-round belt. 1000 rpm. The Negev's extreme fire rate makes it devastating in urban engagements. Bipod and assault grip.",
	},
	"iof_iron_dome": {
		ID: "iof_iron_dome", Name: "Iron Dome Interceptor", Type: WeaponLauncher, Rarity: RarityLegendary,
		Damage: 0, FireRate: 20, MagSize: 20, ReloadMS: 60000,
		Range: 150, Accuracy: 0.90, Weight: 50.0, BasePrice: 50000, MinLevel: 25,
		Description: "Israeli mobile air defense system. Intercepts rockets, mortars, and drones. 90% interception rate. Has protected Israeli civilians from over 4,000 incoming rockets since deployment.",
	},
	"iof_spike": {
		ID: "iof_spike", Name: "Spike LR2 Anti-Tank Missile", Type: WeaponLauncher, Rarity: RarityLegendary,
		Damage: 500, FireRate: 2, MagSize: 1, ReloadMS: 25000,
		Range: 800, Accuracy: 0.92, Weight: 12.0, BasePrice: 25000, MinLevel: 20,
		Description: "Israeli fire-and-forget ATGM. Fiber-optic or RF guidance. 500 damage. Lock-on before or after launch. Man-in-the-loop or autonomous modes. Effective against tanks and fortifications.",

	},

	// ════════════════════════════════════════════════════════════════
	// ERA: DRONE AGE (2022-2026)
	// Technology: FPV drones, loitering munitions, HIMARS, DEW
	// ════════════════════════════════════════════════════════════════
	"drn_fpv_kamikaze": {
		ID: "drn_fpv_kamikaze", Name: "FPV Attack Drone", Type: WeaponDroneLauncher, Rarity: RarityEpic,
		Damage: 250, FireRate: 1, MagSize: 5, ReloadMS: 30000,
		Range: 400, Accuracy: 0.80, Weight: 2.0, BasePrice: 5000, MinLevel: 12,
		Description: "First-person view attack quadcopter. Shaped charge warhead. 250 damage. Operator flies via FPV goggles at speeds up to 100mph. Can be produced for under $500. The weapon that revolutionized modern warfare.",
	},
	"drn_switchblade": {
		ID: "drn_switchblade", Name: "Switchblade 600 (Loitering Munition)", Type: WeaponDroneLauncher, Rarity: RarityLegendary,
		Damage: 450, FireRate: 2, MagSize: 1, ReloadMS: 45000,
		Range: 800, Accuracy: 0.88, Weight: 15.0, BasePrice: 15000, MinLevel: 18,
		Description: "Tube-launched loitering munition. Anti-armor warhead. 450 damage. 40-minute loiter time. Can be aborted mid-flight. The 'suicide drone' that changed modern warfare.",
	},
	"drn_himars": {
		ID: "drn_himars", Name: "M142 HIMARS (Guided Rocket)", Type: WeaponLauncher, Rarity: RarityLegendary,
		Damage: 800, FireRate: 4, MagSize: 6, ReloadMS: 60000,
		Range: 900, Accuracy: 0.92, Weight: 40.0, BasePrice: 35000, MinLevel: 24,
		Description: "High Mobility Artillery Rocket System. Fire 6 GMLRS rockets. GPS-guided. 800 damage in 20m radius. 'Shoot-and-scoot' tactics. The most feared artillery system in the Ukraine war.",
	},
	"drn_laser_dew": {
		ID: "drn_laser_dew", Name: "HEL-MD Directed Energy Laser", Type: WeaponRailgun, Rarity: RarityLegendary,
		Damage: 80, FireRate: 600, MagSize: 100, ReloadMS: 30000,
		Range: 600, Accuracy: 0.99, Weight: 30.0, BasePrice: 40000, MinLevel: 22,
		Description: "High Energy Laser - Mobile Demonstrator. Continuous beam. 80 damage per second. Infinite ammunition (generator-limited). Silently burns through drones, mortars, and aircraft. The future of air defense.",
	},
}

// MergeEraWeaponsIntoPresets merges all era-specific weapons into WeaponPresets.
// Called from init() in this file so all era weapons are available at startup.
func MergeEraWeaponsIntoPresets() {
	for id, def := range EraWeaponPresets {
		WeaponPresets[id] = def
	}
}

func init() {
	MergeEraWeaponsIntoPresets()
}
