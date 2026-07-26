// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — WEAPON ASSET MAP
// ═════════════════════════════════════════════════════════════════════
// Maps every weapon ID to its visual representation.
// Uses Unicode emoji as fallback icons. When real sprite assets are
// loaded, swap iconKey for actual image paths or sprite coordinates.
//
// Sprite system is designed for a single spritesheet:
//   weapons.png (grid of 64x64 icons, rows by category)
// ═════════════════════════════════════════════════════════════════════

// Sprite coordinate in a 64px-grid spritesheet: { row, col }
// or null to use the emoji fallback.

export const WEAPON_ASSETS = {
  // ── Pistols ─────────────────────────────────────────────────
  "pist_glock":       { name: "Glock 17",          emoji: "🔫", category: "pistol",   rarity: "common",    sprite: { row: 0, col: 0 } },
  "pist_desert":      { name: "Desert Eagle",      emoji: "🔫", category: "pistol",   rarity: "epic",      sprite: { row: 0, col: 1 } },
  "burst_trinity":    { name: "Trinity PDW",       emoji: "🔫", category: "pistol",   rarity: "epic",      sprite: { row: 0, col: 2 } },

  // ── SMGs ───────────────────────────────────────────────────
  "smg_mp5":          { name: "MP5",               emoji: "🔫", category: "smg",      rarity: "common",    sprite: { row: 1, col: 0 } },
  "smg_vector":       { name: "Vector .45",        emoji: "🔫", category: "smg",      rarity: "epic",      sprite: { row: 1, col: 1 } },
  "sub_p90":          { name: "P90",               emoji: "🔫", category: "smg",      rarity: "rare",      sprite: { row: 1, col: 2 } },
  "sub_mp7":          { name: "MP7",               emoji: "🔫", category: "smg",      rarity: "epic",      sprite: { row: 1, col: 3 } },
  "prem_valkyrie":    { name: "Valkyrie Twins",    emoji: "🔫", category: "smg",      rarity: "legendary", sprite: { row: 1, col: 4 }, premium: true },

  // ── Assault Rifles ─────────────────────────────────────────
  "ar_m4":            { name: "M4 Carbine",         emoji: "🔫", category: "rifle",    rarity: "common",    sprite: { row: 2, col: 0 } },
  "ar_hk416":         { name: "HK416",             emoji: "🔫", category: "rifle",    rarity: "rare",      sprite: { row: 2, col: 1 } },
  "ar_beowulf":       { name: "FN SCAR-H",         emoji: "🔫", category: "rifle",    rarity: "epic",      sprite: { row: 2, col: 2 } },
  "burst_impaler":    { name: "GR-1 Impaler",      emoji: "🔫", category: "rifle",    rarity: "rare",      sprite: { row: 2, col: 3 } },
  "cryo_blizzard":    { name: "Blizzard AR",       emoji: "❄️", category: "rifle",    rarity: "epic",      sprite: { row: 2, col: 4 } },
  "zap_overload":     { name: "Overcharge Rifle",  emoji: "⚡", category: "rifle",    rarity: "epic",      sprite: { row: 2, col: 5 } },
  "prem_obsidian":    { name: "Obsidian Void",     emoji: "🖤", category: "rifle",    rarity: "legendary", sprite: { row: 2, col: 6 }, premium: true },

  // ── Shotguns ───────────────────────────────────────────────
  "shot_mossberg":    { name: "Mossberg 500",      emoji: "💥", category: "shotgun",  rarity: "common",    sprite: { row: 3, col: 0 } },
  "shot_aa12":        { name: "AA-12",             emoji: "💥", category: "shotgun",  rarity: "legendary", sprite: { row: 3, col: 1 } },
  "shotgun_auto_origin": { name: "Origin-12",      emoji: "💥", category: "shotgun",  rarity: "legendary", sprite: { row: 3, col: 2 } },
  "incin_dragon":     { name: "Dragon's Breath",   emoji: "🐉", category: "shotgun",  rarity: "legendary", sprite: { row: 3, col: 3 } },
  "prem_doombringer":  { name: "Doombringer",      emoji: "💀", category: "shotgun",  rarity: "legendary", sprite: { row: 3, col: 4 }, premium: true },
  "prem_phoenix":     { name: "Phoenix Rising",    emoji: "🔥", category: "shotgun",  rarity: "legendary", sprite: { row: 3, col: 5 }, premium: true },

  // ── Snipers ────────────────────────────────────────────────
  "sniper_l96":       { name: "L115A3 Arctic",     emoji: "🎯", category: "sniper",   rarity: "rare",      sprite: { row: 4, col: 0 } },
  "sniper_amr":       { name: "Barrett M107A1",    emoji: "🎯", category: "sniper",   rarity: "legendary", sprite: { row: 4, col: 1 } },
  "cryo_glacier":     { name: "Glacier Cannon",    emoji: "🧊", category: "sniper",   rarity: "legendary", sprite: { row: 4, col: 2 } },

  // ── DMRs / Marksman ─────────────────────────────────────────
  "dmr_svds":         { name: "SVD Dragunov",      emoji: "🎯", category: "dmr",      rarity: "rare",      sprite: { row: 5, col: 0 } },
  "dmr_mk14":         { name: "MK14 EBR",          emoji: "🎯", category: "dmr",      rarity: "epic",      sprite: { row: 5, col: 1 } },
  "dmr_m110":         { name: "M110 SASS",         emoji: "🎯", category: "dmr",      rarity: "legendary", sprite: { row: 5, col: 2 } },
  "burst_hammer":     { name: "TH-7 Hammer",       emoji: "🔨", category: "dmr",      rarity: "epic",      sprite: { row: 5, col: 3 } },

  // ── LMGs / Machine Guns ────────────────────────────────────
  "lmg_m249":         { name: "M249 SAW",          emoji: "🔫", category: "lmg",      rarity: "rare",      sprite: { row: 6, col: 0 } },
  "lmg_m60":          { name: "M60",               emoji: "🔫", category: "lmg",      rarity: "epic",      sprite: { row: 6, col: 1 } },
  "lmg_negev":        { name: "Negev NG7",         emoji: "🔫", category: "lmg",      rarity: "legendary", sprite: { row: 6, col: 2 } },

  // ── RPGs / Launchers ───────────────────────────────────────
  "rpg_rpg7":         { name: "RPG-7",             emoji: "🚀", category: "launcher", rarity: "rare",      sprite: { row: 7, col: 0 } },
  "launcher_at4":     { name: "AT4",               emoji: "🚀", category: "launcher", rarity: "epic",      sprite: { row: 7, col: 1 } },
  "launcher_javelin": { name: "FGM-148 Javelin",   emoji: "🚀", category: "launcher", rarity: "legendary", sprite: { row: 7, col: 2 } },
  "launcher_stinger": { name: "FIM-92 Stinger",    emoji: "🚀", category: "launcher", rarity: "legendary", sprite: { row: 7, col: 3 } },
  "incin_hellfire":   { name: "Hellfire Launcher", emoji: "🔥", category: "launcher", rarity: "legendary", sprite: { row: 7, col: 4 } },
  "prem_nightmare":   { name: "Nightmare",         emoji: "👻", category: "launcher", rarity: "legendary", sprite: { row: 7, col: 5 }, premium: true },

  // ── Laser / Energy ─────────────────────────────────────────
  "laser_cutter":     { name: "PHASE-1 Cutter",    emoji: "🔴", category: "energy",   rarity: "rare",      sprite: { row: 8, col: 0 } },
  "laser_pulse":      { name: "MK-7 Pulse Laser", emoji: "🔵", category: "energy",   rarity: "epic",      sprite: { row: 8, col: 1 } },
  "laser_heavylaser": { name: "MK-9 Annihilator",  emoji: "⚪", category: "energy",   rarity: "legendary", sprite: { row: 8, col: 2 } },
  "cryo_frost":       { name: "Cryo-1 Frost",      emoji: "❄️", category: "energy",   rarity: "rare",      sprite: { row: 8, col: 3 } },
  "zap_lightning":    { name: "Stormcaller",       emoji: "⚡", category: "energy",   rarity: "legendary", sprite: { row: 8, col: 4 } },

  // ── Flamethrowers / Fire ───────────────────────────────────
  "flame_m2":         { name: "M2 Flamethrower",   emoji: "🔥", category: "special",  rarity: "epic",      sprite: { row: 9, col: 0 } },
  "incin_melta":      { name: "MELTA-1 Cannon",    emoji: "🔥", category: "special",  rarity: "epic",      sprite: { row: 9, col: 1 } },

  // ── Grenades / Explosives ──────────────────────────────────
  "grenade_frag":     { name: "M67 Frag",          emoji: "💣", category: "grenade",  rarity: "common",    sprite: { row: 10, col: 0 } },
  "grenade_flash":    { name: "Flashbang",         emoji: "💥", category: "grenade",  rarity: "common",    sprite: { row: 10, col: 1 } },
  "grenade_smoke":    { name: "Smoke",             emoji: "🌫️", category: "grenade",  rarity: "common",    sprite: { row: 10, col: 2 } },
  "grenade_molotov":  { name: "Molotov",           emoji: "🔥", category: "grenade",  rarity: "uncommon",  sprite: { row: 10, col: 3 } },

  // ── Deployables ────────────────────────────────────────────
  "deployable_c4":    { name: "C4 Charge",         emoji: "💣", category: "deploy",   rarity: "epic",      sprite: { row: 11, col: 0 } },
  "deployable_claymore": { name: "M18 Claymore",   emoji: "💣", category: "deploy",   rarity: "rare",      sprite: { row: 11, col: 1 } },

  // ── Railguns ───────────────────────────────────────────────
  "railgun_arc":      { name: "EMRG-1 Railgun",    emoji: "⚡", category: "energy",   rarity: "legendary", sprite: { row: 12, col: 0 } },
  "railgun_volta":    { name: "Mk 1 EMRG",         emoji: "⚡", category: "energy",   rarity: "epic",      sprite: { row: 12, col: 1 } },

  // ── Electric / Zap ─────────────────────────────────────────
  "zap_shocker":      { name: "TS-3 Shocker",      emoji: "⚡", category: "smg",      rarity: "rare",      sprite: { row: 13, col: 0 } },

  // ── Melee ──────────────────────────────────────────────────
  "melee_combat":     { name: "M9 Bayonet",        emoji: "🔪", category: "melee",    rarity: "common",    sprite: { row: 14, col: 0 } },
  "prem_sunfury":     { name: "Sunfury Blade",     emoji: "⚔️", category: "melee",    rarity: "legendary", sprite: { row: 14, col: 1 }, premium: true },
};

// ─── Category groupings for Arsenal panel ──────────────────────────

export const WEAPON_CATEGORIES = [
  { id: "pistol",    name: "Pistols",      icon: "🔫" },
  { id: "smg",       name: "SMGs",         icon: "🔫" },
  { id: "rifle",     name: "Assault Rifles", icon: "🔫" },
  { id: "shotgun",   name: "Shotguns",     icon: "💥" },
  { id: "sniper",    name: "Snipers",      icon: "🎯" },
  { id: "dmr",       name: "Marksman",     icon: "🎯" },
  { id: "lmg",       name: "LMGs",         icon: "🔫" },
  { id: "launcher",  name: "Launchers",    icon: "🚀" },
  { id: "energy",    name: "Energy",       icon: "⚡" },
  { id: "special",   name: "Special",      icon: "🔥" },
  { id: "grenade",   name: "Grenades",     icon: "💣" },
  { id: "deploy",    name: "Deployables",  icon: "📦" },
  { id: "melee",     name: "Melee",        icon: "🔪" },
];

// ─── Asset helpers ───────────────────────────────────────────────

// Get weapon icon — returns emoji fallback or sprite URL if loaded.
export function getWeaponIcon(weaponId, useSprite = false) {
  const asset = WEAPON_ASSETS[weaponId];
  if (!asset) return "🔫"; // fallback
  if (useSprite && asset.sprite) {
    return `assets/weapons.png?r=${asset.sprite.row}&c=${asset.sprite.col}`;
  }
  return asset.emoji;
}

// Get weapon display name from asset map
export function getWeaponDisplayName(weaponId) {
  const asset = WEAPON_ASSETS[weaponId];
  return asset?.name || weaponId;
}

// Get weapon category
export function getWeaponCategory(weaponId) {
  const asset = WEAPON_ASSETS[weaponId];
  return asset?.category || "rifle";
}

// Check if weapon is premium (diamond-cost)
export function isPremiumWeapon(weaponId) {
  return WEAPON_ASSETS[weaponId]?.premium || false;
}

// Get weapons by category
export function getWeaponsByCategory(category) {
  return Object.entries(WEAPON_ASSETS)
    .filter(([, asset]) => asset.category === category)
    .map(([id]) => id);
}

// ─── Sprite sheet loader ─────────────────────────────────────────
// Loads the weapon spritesheet and renders weapon icons onto a canvas
// context. Call after DOM is ready.

let _spriteSheet = null;
let _spriteLoaded = false;

export async function loadWeaponSprites(sheetUrl = "assets/weapons.png") {
  return new Promise((resolve) => {
    const img = new Image();
    img.onload = () => {
      _spriteSheet = img;
      _spriteLoaded = true;
      resolve(true);
    };
    img.onerror = () => {
      _spriteLoaded = false;
      resolve(false); // fall back to emoji
    };
    img.src = sheetUrl;
  });
}

export function isSpriteLoaded() {
  return _spriteLoaded;
}

// Draw a weapon icon onto a canvas context at the given position.
// Uses sprite if loaded, otherwise draws the emoji text.
export function drawWeaponIcon(ctx, weaponId, x, y, size = 64) {
  const asset = WEAPON_ASSETS[weaponId];
  if (!asset) {
    ctx.fillStyle = "#667788";
    ctx.fillRect(x, y, size, size);
    return;
  }

  if (_spriteLoaded && asset.sprite) {
    const s = 64; // sprite cell size
    ctx.drawImage(
      _spriteSheet,
      asset.sprite.col * s, asset.sprite.row * s, s, s,
      x, y, size, size
    );
  } else {
    // Emoji fallback — render as text
    ctx.font = `${size * 0.6}px serif`;
    ctx.textAlign = "center";
    ctx.textBaseline = "middle";
    ctx.fillText(asset.emoji, x + size / 2, y + size / 2);
  }
}

// ═════════════════════════════════════════════════════════════════════
// WEAPON-TO-MISSION MAPPING
// ═════════════════════════════════════════════════════════════════════
// Maps specific weapon IDs to campaign story acts they are required or
// recommended for. Missions without specific weapon requirements can
// use any weapon.
// ═════════════════════════════════════════════════════════════════════

export const WEAPON_MISSION_MAP = {
  // ── ACT I: Training / Starter missions ─────────────────
  "pist_glock":       { act: "ACT I",  type: "required",  mission: "a1_wake",     reason: "Sidearm training — prove your marksmanship" },
  "ar_m4":            { act: "ACT I",  type: "required",  mission: "a1_breach",   reason: "Breach and clear requires a standard-issue rifle" },
  "smg_mp5":          { act: "ACT I",  type: "recommended", mission: "a1_intel",  reason: "CQB in the metro tunnels — SMG recommended" },
  "shot_mossberg":    { act: "ACT I",  type: "recommended", mission: "a1_intel",  reason: "Door breaching — shotgun recommended" },

  // ── ACT II: Serpent's Nest ────────────────────────────
  "ar_hk416":         { act: "ACT II", type: "recommended", mission: "a2_assault", reason: "Refinery assault — precision rifle recommended" },
  "sniper_l96":       { act: "ACT II", type: "recommended", mission: "a2_assault", reason: "Counter-sniper duty on the ridge" },
  "smg_vector":       { act: "ACT II", type: "recommended", mission: "a2_tunnels", reason: "Flood tunnels — high-RPM SMG excels in tight spaces" },
  "grenade_frag":     { act: "ACT II", type: "recommended", mission: "a2_tunnels", reason: "Clear rooms with fragmentation" },
  "laser_cutter":     { act: "ACT II", type: "optional",   mission: "a2_betrayal", reason: "Energy weapon cuts through betrayal" },

  // ── ACT III: Death or Survival ────────────────────────
  "ar_beowulf":       { act: "ACT III", type: "required",  mission: "a3_siege",    reason: "Uplink defense — heavy-hitting rifle required" },
  "dmr_mk14":         { act: "ACT III", type: "recommended", mission: "a3_siege",  reason: "Mid-range precision for ridge defense" },
  "shot_aa12":        { act: "ACT III", type: "recommended", mission: "a3_bleak",  reason: "Last stand — automatic shotgun" },
  "lmg_m249":         { act: "ACT III", type: "recommended", mission: "a3_siege",  reason: "Suppressive fire on the ridge" },

  // ── Operation: Urban Sweep ────────────────────────────
  "burst_impaler":    { act: "ACT IV",  type: "recommended", mission: "a4_urban",  reason: "Urban combat — burst fire for precision" },
  "cryo_blizzard":    { act: "ACT IV",  type: "optional",   mission: "a4_cold",   reason: "Cryo rounds slow enemy advances" },
  "zap_shocker":      { act: "ACT IV",  type: "optional",   mission: "a4_power",  reason: "Electric SMG disrupts electronics" },

  // ── Operation: Desert Storm ──────────────────────────
  "dmr_svds":         { act: "ACT V",  type: "recommended", mission: "a5_desert",  reason: "Long-range marksman in open desert" },
  "lmg_m60":          { act: "ACT V",  type: "recommended", mission: "a5_convoy",  reason: "Convoy defense — sustained fire" },
  "launcher_at4":     { act: "ACT V",  type: "required",   mission: "a5_armor",   reason: "Anti-tank weapon for armored column" },

  // ── Operation: Jungle Shadow ──────────────────────────
  "sub_p90":          { act: "ACT VI", type: "recommended", mission: "a6_jungle",  reason: "Jungle CQB — compact PDW" },
  "incin_dragon":     { act: "ACT VI", type: "optional",   mission: "a6_fire",    reason: "Incendiary rounds burn through foliage" },
  "prem_obsidian":    { act: "ACT VI", type: "optional",   mission: "a6_night",   reason: "Void-forged — phase through shields" },

  // ── Operation: Frozen Front ──────────────────────────
  "cryo_frost":       { act: "ACT VII", type: "recommended", mission: "a7_frozen", reason: "Cryo beam slows arctic enemies" },
  "cryo_glacier":     { act: "ACT VII", type: "recommended", mission: "a7_glacier", reason: "Freeze solid — one shot, one ice statue" },
  "sniper_amr":       { act: "ACT VII", type: "required",   mission: "a7_sniper",  reason: ".50 cal needed to pierce arctic armor" },

  // ── Operation: High Voltage ──────────────────────────
  "zap_overload":     { act: "ACT VIII", type: "recommended", mission: "a8_zap",     reason: "Overcharge rifle ramps in sustained fights" },
  "zap_lightning":    { act: "ACT VIII", type: "optional",   mission: "a8_storm",   reason: "Chain lightning for grouped enemies" },
  "railgun_volta":    { act: "ACT VIII", type: "recommended", mission: "a8_power",   reason: "Railgun needed to disable power core" },

  // ── Operation: Hellfire ──────────────────────────────
  "incin_melta":      { act: "ACT IX", type: "recommended", mission: "a9_melta",   reason: "Thermal cannon melts through defenses" },
  "incin_hellfire":   { act: "ACT IX", type: "required",   mission: "a9_core",    reason: "Napalm launcher needed to destroy the core" },
  "flame_m2":         { act: "ACT IX", type: "recommended", mission: "a9_fire",    reason: "Area denial in the burning facility" },

  // ── Operation: Final Stand ───────────────────────────
  "prem_doombringer": { act: "ACT X",  type: "optional",   mission: "a10_hell",   reason: "Legendary auto shotgun for the final push" },
  "prem_valkyrie":    { act: "ACT X",  type: "optional",   mission: "a10_last",   reason: "Dual-wield SMGs — blaze of glory" },
  "prem_nightmare":   { act: "ACT X",  type: "optional",   mission: "a10_final",  reason: "Seeking skull rockets for the boss encounter" },
  "railgun_arc":      { act: "ACT X",  type: "required",   mission: "a10_rail",   reason: "EMRG-1 needed to breach the final door" },
  "laser_heavylaser": { act: "ACT X",  type: "recommended", mission: "a10_boss",   reason: "Annihilator cannon for the end boss" },
};

// Get weapon requirements for a specific mission node.
export function getWeaponsForMission(nodeId) {
  const results = [];
  for (const [weaponId, mapping] of Object.entries(WEAPON_MISSION_MAP)) {
    if (mapping.mission === nodeId) {
      results.push({ weaponId, ...mapping });
    }
  }
  return results;
}

// Get missions that require a specific weapon.
export function getMissionsForWeapon(weaponId) {
  const mapping = WEAPON_MISSION_MAP[weaponId];
  return mapping ? [mapping] : [];
}
