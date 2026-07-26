// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — CAMO COLOR RENDERER
// ═════════════════════════════════════════════════════════════════════
// Maps camo definition IDs to weapon base colors for in-game rendering.
// Each camo defines a primary weapon color and an accent/dark color.
// The WeaponSprites.draw(ctx, id, x, y, scale, angle, color) method
// uses the color parameter as the weapon's metal/base color, and
// derives dark/light variants from it. We override the base color
// based on the equipped camo.
// ═════════════════════════════════════════════════════════════════════

// ─── Camo Color Map ────────────────────────────────────────────────
// Maps camo_id → { base: weapon color, accent: darker variant }
// The base color replaces the default "#dddddd" metal color.

export const CAMO_COLORS = {
  // ── Universal Challenge Camos ─────────────────────────────────
  "universal_spray":       { base: "#5a6a7c", accent: "#2a3038", name: "Spray Paint" },
  "universal_tiger":       { base: "#b8860b", accent: "#2a1a00", name: "Tiger Stripe" },
  "universal_woodland":    { base: "#2d5a27", accent: "#1a3015", name: "Woodland" },
  "universal_urban":       { base: "#667788", accent: "#334455", name: "Urban Digital" },
  "universal_arctic":      { base: "#d0d8e0", accent: "#8090a0", name: "Arctic White" },
  "universal_red_dragon":  { base: "#cc2233", accent: "#661122", name: "Red Dragon" },
  "universal_blue_streak": { base: "#2266ff", accent: "#001155", name: "Blue Streak" },
  "universal_neon_viper":  { base: "#00ff66", accent: "#003311", name: "Neon Viper" },
  "universal_gold_leaf":   { base: "#d4a844", accent: "#443300", name: "Gold Leaf" },
  "universal_platinum":    { base: "#e0e8f0", accent: "#8899aa", name: "Platinum" },
  "universal_dark_matter": { base: "#1a0033", accent: "#8800ff", name: "Dark Matter" },

  // ── Mastery Camos ────────────────────────────────────────────
  "gold_mastery":          { base: "#ffd700", accent: "#8b6914", name: "Gold" },
  "diamond_mastery":       { base: "#88ccff", accent: "#004488", name: "Diamond" },

  // ── Prestige Camos ───────────────────────────────────────────
  "obsidian":              { base: "#111118", accent: "#444466", name: "Obsidian" },
  "icarus":                { base: "#ff6600", accent: "#ff0033", name: "Icarus" },

  // ── Purchase Camos ───────────────────────────────────────────
  "midnight_sun":          { base: "#0044ff", accent: "#ff00ff", name: "Midnight Sun" },
  "blood_diamond":         { base: "#cc0044", accent: "#220011", name: "Blood Diamond" },
  "cyberpunk_2077":        { base: "#ff00ff", accent: "#00ffff", name: "Neon Dynasty" },

  // ── Seasonal Camos ───────────────────────────────────────────
  "winter_ops":            { base: "#c0d8ff", accent: "#406080", name: "Winter Ops" },
  "hellfire":              { base: "#ff4400", accent: "#ff0000", name: "Hellfire" },

  // ── Default (no camo) ────────────────────────────────────────
  "__default__":           { base: "#dddddd", accent: "#888899", name: "Default" },
};

// ─── Get Camo Color ────────────────────────────────────────────────
// Returns the base weapon color for a given camo ID.
// Falls back to default gray if camo not found.

export function getCamoColor(camoId) {
  const camo = CAMO_COLORS[camoId];
  if (!camo) return CAMO_COLORS["__default__"];
  return camo;
}

// ─── Get All Camo Entries (for arsenal UI) ───────────────────────
// Returns camo entries sorted by unlock progression.

export function getAllCamoEntries() {
  return Object.entries(CAMO_COLORS)
    .filter(([id]) => id !== "__default__")
    .map(([id, colors]) => ({ id, ...colors }));
}

// ─── Apply Camo Tint to Canvas ─────────────────────────────────────
// Renders a small camo swatch preview on a canvas context.
// Used in the arsenal panel for visual previews.

export function drawCamoSwatch(ctx, camoId, x, y, w, h) {
  const camo = getCamoColor(camoId);
  if (!camo) return;

  // Base fill
  ctx.fillStyle = camo.base;
  ctx.fillRect(x, y, w, h);

  // Accent stripe
  ctx.fillStyle = camo.accent;
  ctx.fillRect(x, y + h * 0.3, w, h * 0.15);
  ctx.fillRect(x, y + h * 0.6, w, h * 0.1);

  // Border
  ctx.strokeStyle = "rgba(255,255,255,0.15)";
  ctx.lineWidth = 1;
  ctx.strokeRect(x, y, w, h);
}

// ─── Camo Progression Display ──────────────────────────────────────
// Returns a CSS-style color string for rarity-based glow effects.

export function getCamoRarityGlow(rarity) {
  const glows = {
    common:    "rgba(154,160,176,0.3)",
    uncommon:  "rgba(76,175,125,0.3)",
    rare:      "rgba(74,158,255,0.3)",
    epic:      "rgba(168,85,247,0.3)",
    legendary: "rgba(212,168,68,0.3)",
    exotic:    "rgba(255,68,119,0.3)",
    mythic:    "rgba(255,102,255,0.3)",
  };
  return glows[rarity] || glows.common;
}
