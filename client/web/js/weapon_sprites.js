// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — PROCEDURAL WEAPON SPRITE RENDERER
// ═════════════════════════════════════════════════════════════════════
// Renders realistic weapon silhouettes using Canvas 2D vector paths,
// not emoji icons. Each weapon category has a distinct shape:
//
//   Assault Rifles  — long barrel, magazine well, stock, carry handle
//   SMGs            — compact, forward magazine, telescoping stock
//   LMGs            — heavy barrel, box/drum mag, bipod, heat shield
//   Sniper Rifles   — extended barrel, cheek riser, bipod, scope
//   DMRs            — medium barrel, adjustable stock, rail system
//   Shotguns        — wide barrel, pump/foregrip, tube magazine
//   Pistols         — short slide, grip, trigger guard
//   RPGs/Launchers — tube with sight, grip, rocket protrusion
//   Melee           — blade shape
//
// WeaponSprites.draw(ctx, weaponId, x, y, scale, angle, teamColor)
// ═════════════════════════════════════════════════════════════════════

export class WeaponSprites {
  // ─── Master Draw ──────────────────────────────────────────────────
  // Draws the correct weapon silhouette for the given weapon_id.
  // Falls back to category-based drawing if specific ID not recognized.

  static draw(ctx, weaponId, x, y, scale = 1.0, angle = 0, color = "#dddddd") {
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(angle);
    const s = scale * 1.0;

    // Determine weapon category from ID prefix
    const cat = WeaponSprites._categorize(weaponId);

    // Draw based on category
    switch (cat) {
      case "pistol":      WeaponSprites._drawPistol(ctx, s, color); break;
      case "smg":         WeaponSprites._drawSMG(ctx, s, color); break;
      case "assault_rifle": WeaponSprites._drawAssaultRifle(ctx, s, color); break;
      case "lmg":         WeaponSprites._drawLMG(ctx, s, color); break;
      case "sniper":      WeaponSprites._drawSniper(ctx, s, color); break;
      case "dmr":         WeaponSprites._drawDMR(ctx, s, color); break;
      case "shotgun":     WeaponSprites._drawShotgun(ctx, s, color); break;
      case "rpg":         WeaponSprites._drawLauncher(ctx, s, color); break;
      case "launcher":    WeaponSprites._drawLauncher(ctx, s, color); break;
      case "flamethrower": WeaponSprites._drawFlamethrower(ctx, s, color); break;
      case "melee":       WeaponSprites._drawMelee(ctx, s, color); break;
      case "grenade":     WeaponSprites._drawGrenade(ctx, s, color); break;
      default:            WeaponSprites._drawAssaultRifle(ctx, s * 0.8, color); break;
    }

    // Muzzle flash overlay if active (called separately)
    ctx.restore();
  }

  // ─── Category Detection ──────────────────────────────────────────

  static _categorize(weaponId) {
    if (!weaponId) return "assault_rifle";
    if (weaponId.startsWith("pist_")) return "pistol";
    if (weaponId.startsWith("smg_") || weaponId.startsWith("sub_")) return "smg";
    if (weaponId.startsWith("ar_") || weaponId.startsWith("rifle_")) return "assault_rifle";
    if (weaponId.startsWith("lmg_") || weaponId.startsWith("mg_")) return "lmg";
    if (weaponId.startsWith("sniper_") || weaponId.startsWith("railgun_")) return "sniper";
    if (weaponId.startsWith("dmr_")) return "dmr";
    if (weaponId.startsWith("shot_") || weaponId.startsWith("shotgun_")) return "shotgun";
    if (weaponId.startsWith("rpg_") || weaponId.startsWith("rocket_")) return "rpg";
    if (weaponId.startsWith("launcher_")) return "launcher";
    if (weaponId.startsWith("flame_")) return "flamethrower";
    if (weaponId.startsWith("melee_") || weaponId.startsWith("knife_")) return "melee";
    if (weaponId.startsWith("grenade_") || weaponId.startsWith("deployable_")) return "grenade";
    return "assault_rifle";
  }

  // ─── Weapon Silhouette Draw Functions ─────────────────────────────
  // Each draws a right-facing weapon. The caller rotates as needed.
  // Scale (s) = 1.0 draws at ~64px long × ~20px tall.
  // Color = primary metal color (barrel, receiver).

  // ═══ ASSAULT RIFLE (AR-15/M4 pattern) ═══════════════════════════

  static _drawAssaultRifle(ctx, s, color) {
    const dark = this._darken(color, 0.4);
    const light = this._lighten(color, 0.3);

    ctx.strokeStyle = dark;
    ctx.fillStyle = color;
    ctx.lineWidth = 1.5 * s;

    // Barrel (long, thin)
    ctx.fillRect(6 * s, -1.5 * s, 42 * s, 3 * s);
    // Muzzle brake
    ctx.fillRect(46 * s, -2.5 * s, 6 * s, 5 * s);
    // Gas block
    ctx.fillRect(24 * s, -2.5 * s, 5 * s, 5 * s);
    // Handguard (M-LOK rail)
    ctx.fillStyle = dark;
    ctx.fillRect(12 * s, -3.5 * s, 14 * s, 7 * s);
    // Rail slots
    ctx.fillStyle = "#222";
    for (let i = 0; i < 4; i++) {
      ctx.fillRect((14 + i * 3) * s, -3 * s, 1.5 * s, 6 * s);
    }
    // Receiver upper
    ctx.fillStyle = color;
    ctx.fillRect(2 * s, -4 * s, 14 * s, 8 * s);
    // Carry handle / rear sight
    ctx.fillRect(5 * s, -6 * s, 6 * s, 3 * s);
    // Charging handle
    ctx.fillRect(2 * s, -3 * s, 3 * s, 2 * s);
    // Magazine well
    ctx.fillStyle = dark;
    ctx.beginPath();
    ctx.moveTo(4 * s, 4 * s);
    ctx.lineTo(8 * s, 4 * s);
    ctx.lineTo(6 * s, 14 * s);
    ctx.lineTo(2 * s, 14 * s);
    ctx.closePath(); ctx.fill(); ctx.stroke();
    // Magazine
    ctx.fillStyle = this._darken(dark, 0.3);
    ctx.fillRect(3 * s, 14 * s, 4 * s, 8 * s);
    // Stock
    ctx.fillStyle = dark;
    ctx.beginPath();
    ctx.moveTo(2 * s, 4 * s);
    ctx.lineTo(-8 * s, 4 * s);
    ctx.lineTo(-10 * s, 6 * s);
    ctx.lineTo(-10 * s, 8 * s);
    ctx.lineTo(-8 * s, 8 * s);
    ctx.lineTo(-2 * s, 8 * s);
    ctx.lineTo(2 * s, 6 * s);
    ctx.closePath(); ctx.fill(); ctx.stroke();
    // Buffer tube
    ctx.fillStyle = this._darken(dark, 0.2);
    ctx.fillRect(-8 * s, 2 * s, 10 * s, 4 * s);
    // Pistol grip
    ctx.fillStyle = dark;
    ctx.beginPath();
    ctx.moveTo(0 * s, 6 * s);
    ctx.lineTo(4 * s, 6 * s);
    ctx.lineTo(2 * s, 12 * s);
    ctx.lineTo(-2 * s, 12 * s);
    ctx.closePath(); ctx.fill(); ctx.stroke();
    // Trigger guard
    ctx.strokeStyle = dark;
    ctx.beginPath();
    ctx.moveTo(0 * s, 8 * s);
    ctx.lineTo(3 * s, 8 * s);
    ctx.lineTo(2 * s, 10 * s);
    ctx.lineTo(-1 * s, 10 * s);
    ctx.closePath(); ctx.stroke();
    // Foregrip (optional)
    ctx.fillStyle = dark;
    ctx.fillRect(16 * s, 5 * s, 3 * s, 4 * s);
  }

  // ═══ SMG (MP5/Vector pattern) ═════════════════════════════════

  static _drawSMG(ctx, s, color) {
    const dark = this._darken(color, 0.4);
    const light = this._lighten(color, 0.3);

    // Barrel (shorter than AR)
    ctx.fillStyle = color;
    ctx.fillRect(6 * s, -1 * s, 24 * s, 2 * s);
    // Flash hider
    ctx.fillRect(28 * s, -2 * s, 5 * s, 4 * s);
    // Handguard
    ctx.fillStyle = dark;
    ctx.fillRect(10 * s, -2.5 * s, 12 * s, 5 * s);
    // Receiver
    ctx.fillStyle = color;
    ctx.fillRect(2 * s, -3 * s, 12 * s, 6 * s);
    // Rear sight
    ctx.fillRect(4 * s, -4.5 * s, 4 * s, 2 * s);
    // Magazine well (behind grip for MP5 pattern)
    ctx.fillStyle = dark;
    ctx.beginPath();
    ctx.moveTo(4 * s, 3 * s);
    ctx.lineTo(7 * s, 3 * s);
    ctx.lineTo(5 * s, 10 * s);
    ctx.lineTo(2 * s, 10 * s);
    ctx.closePath(); ctx.fill();
    // Magazine
    ctx.fillStyle = this._darken(dark, 0.3);
    ctx.fillRect(2.5 * s, 10 * s, 3 * s, 6 * s);
    // Telescoping stock
    ctx.fillStyle = this._darken(dark, 0.2);
    ctx.fillRect(-8 * s, -2 * s, 10 * s, 2 * s);
    ctx.fillRect(-6 * s, 2 * s, 8 * s, 2 * s);
    // Stock butt
    ctx.fillStyle = dark;
    ctx.fillRect(-10 * s, -3 * s, 3 * s, 8 * s);
    // Pistol grip
    ctx.beginPath();
    ctx.moveTo(0 * s, 4 * s);
    ctx.lineTo(3 * s, 4 * s);
    ctx.lineTo(1 * s, 9 * s);
    ctx.lineTo(-2 * s, 9 * s);
    ctx.closePath(); ctx.fill();
    // Trigger guard
    ctx.strokeStyle = dark;
    ctx.beginPath();
    ctx.moveTo(0 * s, 5 * s);
    ctx.lineTo(2 * s, 5 * s);
    ctx.lineTo(1.5 * s, 7 * s);
    ctx.lineTo(-1 * s, 7 * s);
    ctx.closePath(); ctx.stroke();
  }

  // ═══ LMG (M249 SAW pattern) ═══════════════════════════════════

  static _drawLMG(ctx, s, color) {
    const dark = this._darken(color, 0.4);
    const metal = this._lighten(color, 0.2);

    // Heavy barrel with heat shield
    ctx.fillStyle = color;
    ctx.fillRect(8 * s, -2 * s, 44 * s, 4 * s);
    // Heat shield with holes
    ctx.fillStyle = dark;
    ctx.fillRect(12 * s, -3 * s, 18 * s, 6 * s);
    ctx.fillStyle = "#111";
    for (let i = 0; i < 6; i++) {
      ctx.beginPath(); ctx.arc((15 + i * 3) * s, 0, 0.8 * s, 0, Math.PI * 2); ctx.fill();
    }
    // Flash hider
    ctx.fillRect(50 * s, -3.5 * s, 6 * s, 7 * s);
    // Bipod (folded forward)
    ctx.strokeStyle = this._darken(dark, 0.2);
    ctx.lineWidth = 1.5 * s;
    ctx.beginPath();
    ctx.moveTo(30 * s, 4 * s);
    ctx.lineTo(26 * s, 14 * s);
    ctx.stroke();
    ctx.beginPath();
    ctx.moveTo(34 * s, 4 * s);
    ctx.lineTo(38 * s, 14 * s);
    ctx.stroke();
    // Bipod feet
    ctx.fillStyle = dark;
    ctx.fillRect(25 * s, 14 * s, 2 * s, 2 * s);
    ctx.fillRect(37 * s, 14 * s, 2 * s, 2 * s);
    // Receiver
    ctx.fillStyle = color;
    ctx.fillRect(2 * s, -3.5 * s, 14 * s, 7 * s);
    // Feed tray cover
    ctx.fillStyle = metal;
    ctx.fillRect(4 * s, -4.5 * s, 10 * s, 2 * s);
    // Box magazine on top
    ctx.fillStyle = this._darken(dark, 0.3);
    ctx.fillRect(6 * s, -10 * s, 6 * s, 5 * s);
    // Stock
    ctx.fillStyle = dark;
    ctx.beginPath();
    ctx.moveTo(2 * s, -2 * s);
    ctx.lineTo(-10 * s, -2 * s);
    ctx.lineTo(-12 * s, 2 * s);
    ctx.lineTo(-12 * s, 5 * s);
    ctx.lineTo(-10 * s, 5 * s);
    ctx.lineTo(-2 * s, 5 * s);
    ctx.lineTo(2 * s, 3 * s);
    ctx.closePath(); ctx.fill();
    // Pistol grip
    ctx.beginPath();
    ctx.moveTo(0 * s, 4 * s);
    ctx.lineTo(3 * s, 4 * s);
    ctx.lineTo(1 * s, 10 * s);
    ctx.lineTo(-2 * s, 10 * s);
    ctx.closePath(); ctx.fill();
    // Trigger guard
    ctx.strokeStyle = dark;
    ctx.beginPath();
    ctx.moveTo(-1 * s, 6 * s);
    ctx.lineTo(2 * s, 6 * s);
    ctx.lineTo(1.5 * s, 8 * s);
    ctx.lineTo(-1.5 * s, 8 * s);
    ctx.closePath(); ctx.stroke();
  }

  // ═══ SNIPER (L115A3 / Arctic Warfare pattern) ════════════════

  static _drawSniper(ctx, s, color) {
    const dark = this._darken(color, 0.5);
    const metal = this._lighten(color, 0.2);

    // Extended heavy barrel
    ctx.fillStyle = color;
    ctx.fillRect(8 * s, -1.5 * s, 56 * s, 3 * s);
    // Muzzle brake (large)
    ctx.fillRect(62 * s, -3 * s, 8 * s, 6 * s);
    // Bolt handle (visible)
    ctx.fillStyle = dark;
    ctx.beginPath();
    ctx.arc(10 * s, -4 * s, 2 * s, 0, Math.PI * 2);
    ctx.fill();
    ctx.fillRect(9 * s, -6 * s, 2 * s, 3 * s);
    // Receiver
    ctx.fillStyle = color;
    ctx.fillRect(2 * s, -3.5 * s, 14 * s, 7 * s);
    // Scope
    ctx.fillStyle = "#222";
    ctx.fillRect(6 * s, -7 * s, 28 * s, 5 * s);
    // Scope lens
    ctx.fillStyle = "rgba(100,180,255,0.15)";
    ctx.fillRect(7 * s, -6 * s, 3 * s, 3 * s);
    ctx.fillRect(30 * s, -6 * s, 3 * s, 3 * s);
    // Scope rings
    ctx.fillStyle = dark;
    ctx.fillRect(10 * s, -7.5 * s, 2 * s, 1 * s);
    ctx.fillRect(24 * s, -7.5 * s, 2 * s, 1 * s);
    // Cheek riser
    ctx.fillStyle = this._darken(dark, 0.2);
    ctx.fillRect(-6 * s, 2 * s, 14 * s, 3 * s);
    // Stock (thumbhole)
    ctx.fillStyle = dark;
    ctx.beginPath();
    ctx.moveTo(2 * s, 3.5 * s);
    ctx.lineTo(-12 * s, 3.5 * s);
    ctx.lineTo(-14 * s, 0 * s);
    ctx.lineTo(-14 * s, -2 * s);
    ctx.lineTo(-12 * s, -2 * s);
    ctx.lineTo(2 * s, -3 * s);
    ctx.closePath(); ctx.fill();
    // Bipod (folded under)
    ctx.strokeStyle = this._darken(dark, 0.2);
    ctx.lineWidth = 1.5 * s;
    ctx.beginPath();
    ctx.moveTo(38 * s, 3 * s);
    ctx.lineTo(34 * s, 14 * s);
    ctx.stroke();
    ctx.beginPath();
    ctx.moveTo(42 * s, 3 * s);
    ctx.lineTo(46 * s, 14 * s);
    ctx.stroke();
    // Bipod feet
    ctx.fillStyle = dark;
    ctx.fillRect(33 * s, 14 * s, 2 * s, 2 * s);
    ctx.fillRect(45 * s, 14 * s, 2 * s, 2 * s);
    // Magazine
    ctx.fillStyle = this._darken(dark, 0.3);
    ctx.fillRect(4 * s, 4 * s, 3 * s, 5 * s);
    // Pistol grip (integrated into stock for thumbhole)
    ctx.beginPath();
    ctx.moveTo(-2 * s, 2 * s);
    ctx.lineTo(0 * s, 2 * s);
    ctx.lineTo(-1 * s, 6 * s);
    ctx.lineTo(-3 * s, 6 * s);
    ctx.closePath(); ctx.fill();
    // Trigger guard
    ctx.strokeStyle = dark;
    ctx.beginPath();
    ctx.moveTo(-1 * s, 3 * s);
    ctx.lineTo(1 * s, 3 * s);
    ctx.lineTo(0.5 * s, 5 * s);
    ctx.lineTo(-1.5 * s, 5 * s);
    ctx.closePath(); ctx.stroke();
  }

  // ═══ DMR (M14 EBR / Mk 14 pattern) ═══════════════════════════

  static _drawDMR(ctx, s, color) {
    const dark = this._darken(color, 0.4);
    const wood = "#8B5E3C";

    // Barrel
    ctx.fillStyle = color;
    ctx.fillRect(8 * s, -1.5 * s, 36 * s, 3 * s);
    // Flash hider
    ctx.fillRect(42 * s, -2.5 * s, 5 * s, 5 * s);
    // Wood handguard
    ctx.fillStyle = wood;
    ctx.fillRect(12 * s, -3 * s, 16 * s, 6 * s);
    // Ventilation holes
    ctx.fillStyle = "#333";
    for (let i = 0; i < 5; i++) {
      ctx.fillRect((14 + i * 3) * s, -1 * s, 1.5 * s, 2 * s);
    }
    // Receiver
    ctx.fillStyle = color;
    ctx.fillRect(2 * s, -3.5 * s, 14 * s, 7 * s);
    // Scope rail
    ctx.fillStyle = dark;
    ctx.fillRect(4 * s, -4.5 * s, 12 * s, 1.5 * s);
    // Scope
    ctx.fillStyle = "#222";
    ctx.fillRect(6 * s, -7 * s, 18 * s, 4 * s);
    ctx.fillStyle = "rgba(100,180,255,0.15)";
    ctx.fillRect(7 * s, -6.5 * s, 2.5 * s, 2.5 * s);
    ctx.fillRect(21 * s, -6.5 * s, 2.5 * s, 2.5 * s);
    // Wood stock
    ctx.fillStyle = wood;
    ctx.beginPath();
    ctx.moveTo(2 * s, -3 * s);
    ctx.lineTo(-10 * s, -3 * s);
    ctx.lineTo(-10 * s, 0 * s);
    ctx.lineTo(-6 * s, 0 * s);
    ctx.lineTo(-6 * s, 4 * s);
    ctx.lineTo(2 * s, 4 * s);
    ctx.closePath(); ctx.fill();
    // Magazine
    ctx.fillStyle = this._darken(dark, 0.3);
    ctx.fillRect(4 * s, 4 * s, 3.5 * s, 7 * s);
    // Pistol grip
    ctx.fillStyle = wood;
    ctx.beginPath();
    ctx.moveTo(-1 * s, 3.5 * s);
    ctx.lineTo(2 * s, 3.5 * s);
    ctx.lineTo(0 * s, 9 * s);
    ctx.lineTo(-3 * s, 9 * s);
    ctx.closePath(); ctx.fill();
    // Trigger guard
    ctx.strokeStyle = dark;
    ctx.beginPath();
    ctx.moveTo(-1 * s, 5 * s);
    ctx.lineTo(1 * s, 5 * s);
    ctx.lineTo(0.5 * s, 7 * s);
    ctx.lineTo(-1.5 * s, 7 * s);
    ctx.closePath(); ctx.stroke();
  }

  // ═══ SHOTGUN (Mossberg 500 pattern) ══════════════════════════

  static _drawShotgun(ctx, s, color) {
    const dark = this._darken(color, 0.5);
    const wood = "#8B5E3C";

    // Wide barrel
    ctx.fillStyle = color;
    ctx.fillRect(8 * s, -2.5 * s, 38 * s, 5 * s);
    // Bead sight
    ctx.fillStyle = "#ff4444";
    ctx.beginPath(); ctx.arc(46 * s, 0, 1.2 * s, 0, Math.PI * 2); ctx.fill();
    // Magazine tube (under barrel)
    ctx.fillStyle = this._darken(color, 0.2);
    ctx.fillRect(10 * s, 3 * s, 34 * s, 2.5 * s);
    // Pump foregrip
    ctx.fillStyle = wood;
    ctx.fillRect(14 * s, -3.5 * s, 10 * s, 7 * s);
    // Pump action grooves
    ctx.fillStyle = "#333";
    for (let i = 0; i < 3; i++) {
      ctx.fillRect((16 + i * 3) * s, -2.5 * s, 0.5 * s, 5 * s);
    }
    // Receiver
    ctx.fillStyle = color;
    ctx.fillRect(2 * s, -3 * s, 12 * s, 6 * s);
    // Ejection port
    ctx.fillStyle = "#222";
    ctx.fillRect(4 * s, -1 * s, 5 * s, 2 * s);
    // Stock
    ctx.fillStyle = wood;
    ctx.beginPath();
    ctx.moveTo(2 * s, -2 * s);
    ctx.lineTo(-14 * s, -2 * s);
    ctx.lineTo(-16 * s, 1 * s);
    ctx.lineTo(-16 * s, 4 * s);
    ctx.lineTo(-14 * s, 4 * s);
    ctx.lineTo(-2 * s, 4 * s);
    ctx.lineTo(2 * s, 3 * s);
    ctx.closePath(); ctx.fill();
    // Pistol grip (part of stock for shotgun)
    ctx.fillStyle = this._darken(wood, 0.2);
    ctx.beginPath();
    ctx.moveTo(-2 * s, 3 * s);
    ctx.lineTo(0 * s, 3 * s);
    ctx.lineTo(-1 * s, 7 * s);
    ctx.lineTo(-3 * s, 7 * s);
    ctx.closePath(); ctx.fill();
    // Trigger guard
    ctx.strokeStyle = dark;
    ctx.beginPath();
    ctx.moveTo(-1 * s, 4 * s);
    ctx.lineTo(1 * s, 4 * s);
    ctx.lineTo(0.5 * s, 6 * s);
    ctx.lineTo(-1.5 * s, 6 * s);
    ctx.closePath(); ctx.stroke();
  }

  // ═══ PISTOL (Glock 17 pattern) ═══════════════════════════════

  static _drawPistol(ctx, s, color) {
    const dark = this._darken(color, 0.4);
    const grip = "#222";

    // Slide
    ctx.fillStyle = color;
    ctx.fillRect(4 * s, -2 * s, 20 * s, 4 * s);
    // Barrel protrusion
    ctx.fillRect(22 * s, -1.5 * s, 6 * s, 3 * s);
    // Muzzle
    ctx.fillRect(27 * s, -2 * s, 2 * s, 4 * s);
    // Slide serrations (rear)
    ctx.fillStyle = "#333";
    for (let i = 0; i < 3; i++) {
      ctx.fillRect((6 + i * 1.5) * s, -2.5 * s, 0.5 * s, 1 * s);
    }
    // Ejection port
    ctx.fillStyle = "#222";
    ctx.fillRect(10 * s, -1 * s, 6 * s, 2 * s);
    // Rear sight
    ctx.fillStyle = dark;
    ctx.fillRect(5 * s, -3 * s, 3 * s, 1 * s);
    // Front sight
    ctx.fillRect(20 * s, -3 * s, 2 * s, 1 * s);
    // Frame
    ctx.fillStyle = grip;
    ctx.fillRect(2 * s, 2 * s, 14 * s, 4 * s);
    // Trigger guard
    ctx.strokeStyle = grip;
    ctx.lineWidth = 1.5 * s;
    ctx.beginPath();
    ctx.moveTo(8 * s, 4 * s);
    ctx.lineTo(8 * s, 7 * s);
    ctx.lineTo(14 * s, 7 * s);
    ctx.lineTo(14 * s, 4 * s);
    ctx.stroke();
    // Trigger
    ctx.fillStyle = "#444";
    ctx.fillRect(10 * s, 5 * s, 2 * s, 3 * s);
    // Magazine base
    ctx.fillStyle = this._darken(grip, 0.2);
    ctx.fillRect(4 * s, 6 * s, 10 * s, 4 * s);
    // Magazine floor plate
    ctx.fillStyle = color;
    ctx.fillRect(4 * s, 10 * s, 10 * s, 1.5 * s);
  }

  // ═══ LAUNCHER (RPG-7 / AT4 pattern) ═════════════════════════

  static _drawLauncher(ctx, s, color) {
    const dark = this._darken(color, 0.4);

    // Launch tube
    ctx.fillStyle = color;
    ctx.fillRect(2 * s, -3 * s, 52 * s, 6 * s);
    // Warhead bulge (front)
    ctx.fillStyle = this._lighten(color, 0.2);
    ctx.fillRect(48 * s, -4.5 * s, 8 * s, 9 * s);
    // Warhead tip
    ctx.fillStyle = dark;
    ctx.beginPath();
    ctx.moveTo(56 * s, -2 * s);
    ctx.lineTo(60 * s, 0);
    ctx.lineTo(56 * s, 2 * s);
    ctx.closePath(); ctx.fill();
    // Rear venturi
    ctx.fillStyle = this._darken(dark, 0.2);
    ctx.fillRect(-4 * s, -3.5 * s, 6 * s, 7 * s);
    ctx.beginPath();
    ctx.moveTo(2 * s, -3 * s);
    ctx.lineTo(-4 * s, -5 * s);
    ctx.lineTo(-4 * s, 5 * s);
    ctx.lineTo(2 * s, 3 * s);
    ctx.closePath(); ctx.stroke();
    // Front grip
    ctx.fillStyle = dark;
    ctx.fillRect(30 * s, 4 * s, 4 * s, 5 * s);
    // Rear grip (pistol type)
    ctx.fillStyle = "#222";
    ctx.beginPath();
    ctx.moveTo(10 * s, 3 * s);
    ctx.lineTo(14 * s, 3 * s);
    ctx.lineTo(13 * s, 7 * s);
    ctx.lineTo(9 * s, 7 * s);
    ctx.closePath(); ctx.fill();
    // Sight rail
    ctx.fillStyle = dark;
    ctx.fillRect(12 * s, -4.5 * s, 16 * s, 2 * s);
    // Sight post
    ctx.fillRect(24 * s, -6.5 * s, 1.5 * s, 3 * s);
  }

  // ═══ FLAMETHROWER (M2 pattern) ═══════════════════════════════

  static _drawFlamethrower(ctx, s, color) {
    const dark = this._darken(color, 0.3);
    const red = "#cc3333";

    // Wand / nozzle
    ctx.fillStyle = color;
    ctx.fillRect(8 * s, -1 * s, 36 * s, 2 * s);
    // Nozzle tip
    ctx.fillRect(42 * s, -2 * s, 6 * s, 4 * s);
    // Igniter
    ctx.fillStyle = red;
    ctx.fillRect(44 * s, -2.5 * s, 2 * s, 1 * s);
    // Handle
    ctx.fillStyle = dark;
    ctx.fillRect(6 * s, -2.5 * s, 4 * s, 5 * s);
    // Fuel hose
    ctx.fillStyle = "#444";
    ctx.lineWidth = 3 * s;
    ctx.beginPath();
    ctx.moveTo(6 * s, 0);
    ctx.quadraticCurveTo(0, 8 * s, -6 * s, 0);
    ctx.stroke();
    // Fuel tank (backpack)
    ctx.fillStyle = color;
    ctx.fillRect(-14 * s, -6 * s, 10 * s, 12 * s);
    // Fuel tank cap
    ctx.fillStyle = dark;
    ctx.fillRect(-12 * s, -7.5 * s, 6 * s, 2 * s);
    // Pressure gauge
    ctx.fillStyle = "#222";
    ctx.beginPath(); ctx.arc(-9 * s, -1 * s, 2 * s, 0, Math.PI * 2); ctx.fill();
    ctx.fillStyle = "#ff4444";
    ctx.beginPath(); ctx.arc(-9 * s, -1 * s, 0.8 * s, 0, Math.PI * 2); ctx.fill();
    // Tank straps
    ctx.fillStyle = this._darken(dark, 0.2);
    ctx.fillRect(-12 * s, -4 * s, 6 * s, 0.8 * s);
    ctx.fillRect(-12 * s, 2 * s, 6 * s, 0.8 * s);
  }

  // ═══ MELEE (Combat Knife) ════════════════════════════════════

  static _drawMelee(ctx, s, color) {
    const dark = this._darken(color, 0.3);
    const grip = "#222";

    // Blade
    ctx.fillStyle = color;
    ctx.beginPath();
    ctx.moveTo(8 * s, 0);
    ctx.lineTo(28 * s, -2 * s);
    ctx.lineTo(32 * s, 0);
    ctx.lineTo(28 * s, 2 * s);
    ctx.closePath(); ctx.fill();
    // Blade edge (sharpened)
    ctx.strokeStyle = this._lighten(color, 0.3);
    ctx.lineWidth = 1 * s;
    ctx.beginPath();
    ctx.moveTo(8 * s, 0);
    ctx.lineTo(28 * s, 2 * s);
    ctx.stroke();
    // Blade tip
    ctx.fillStyle = this._lighten(color, 0.2);
    ctx.beginPath();
    ctx.moveTo(30 * s, -0.5 * s);
    ctx.lineTo(34 * s, 0);
    ctx.lineTo(30 * s, 0.5 * s);
    ctx.closePath(); ctx.fill();
    // Blood groove (fuller)
    ctx.fillStyle = this._darken(color, 0.15);
    ctx.fillRect(12 * s, -0.5 * s, 14 * s, 1 * s);
    // Guard (crossguard)
    ctx.fillStyle = dark;
    ctx.fillRect(6 * s, -3 * s, 3 * s, 6 * s);
    // Handle
    ctx.fillStyle = grip;
    ctx.fillRect(2 * s, -2 * s, 6 * s, 4 * s);
    // Handle wrapping
    ctx.fillStyle = this._lighten(grip, 0.15);
    for (let i = 0; i < 3; i++) {
      ctx.fillRect((3 + i * 1.5) * s, -2.5 * s, 0.5 * s, 5 * s);
    }
    // Pommel
    ctx.fillStyle = dark;
    ctx.fillRect(0, -2.5 * s, 3 * s, 5 * s);
  }

  // ═══ GRENADE (M67 / deployable) ══════════════════════════════

  static _drawGrenade(ctx, s, color) {
    const dark = this._darken(color, 0.3);

    // Body (spherical/frag pattern)
    ctx.fillStyle = color;
    ctx.beginPath();
    ctx.arc(0, 0, 5 * s, 0, Math.PI * 2);
    ctx.fill();
    ctx.strokeStyle = dark;
    ctx.lineWidth = 1 * s;
    ctx.stroke();

    // Fragmentation grid
    ctx.strokeStyle = this._darken(color, 0.15);
    ctx.lineWidth = 0.5 * s;
    for (let i = 0; i < 4; i++) {
      const a1 = (i / 4) * Math.PI * 2;
      const a2 = ((i + 0.5) / 4) * Math.PI * 2;
      ctx.beginPath();
      ctx.moveTo(Math.cos(a1) * 3 * s, Math.sin(a1) * 3 * s);
      ctx.lineTo(Math.cos(a2) * 5 * s, Math.sin(a2) * 5 * s);
      ctx.stroke();
    }

    // Fuse assembly
    ctx.fillStyle = dark;
    ctx.fillRect(-1 * s, -7 * s, 2 * s, 3 * s);
    // Safety lever (spoon)
    ctx.strokeStyle = "#666";
    ctx.lineWidth = 1.5 * s;
    ctx.beginPath();
    ctx.moveTo(4 * s, -3 * s);
    ctx.lineTo(6 * s, -5 * s);
    ctx.lineTo(6 * s, -8 * s);
    ctx.lineTo(-2 * s, -8 * s);
    ctx.stroke();
    // Pin ring
    ctx.strokeStyle = "#888";
    ctx.lineWidth = 1 * s;
    ctx.beginPath();
    ctx.arc(6 * s, -8 * s, 1.5 * s, 0, Math.PI * 2);
    ctx.stroke();
  }

  // ═══ Muzzle Flash ════════════════════════════════════════════
  // Call this after the weapon draw for a firing animation.

  static drawMuzzleFlash(ctx, x, y, angle, scale = 1.0, intensity = 1.0) {
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(angle);
    const s = scale;

    const alpha = Math.min(1, intensity);
    const flashLen = 20 * s * intensity;

    // Outer glow
    const grad = ctx.createRadialGradient(0, 0, 0, 0, 0, flashLen * 1.5);
    grad.addColorStop(0, `rgba(255,255,200,${0.6 * alpha})`);
    grad.addColorStop(0.3, `rgba(255,200,100,${0.4 * alpha})`);
    grad.addColorStop(0.6, `rgba(255,100,50,${0.15 * alpha})`);
    grad.addColorStop(1, "rgba(255,50,0,0)");
    ctx.fillStyle = grad;
    ctx.beginPath(); ctx.arc(flashLen * 0.5, 0, flashLen * 1.5, 0, Math.PI * 2); ctx.fill();

    // Core flash (bright white center)
    ctx.fillStyle = `rgba(255,255,255,${0.9 * alpha})`;
    ctx.beginPath();
    ctx.moveTo(0, -3 * s);
    ctx.lineTo(flashLen, 0);
    ctx.lineTo(0, 3 * s);
    ctx.closePath(); ctx.fill();

    // Secondary flash (orange/yellow streaks)
    ctx.fillStyle = `rgba(255,180,50,${0.5 * alpha})`;
    for (let i = -2; i <= 2; i++) {
      if (i === 0) continue;
      ctx.beginPath();
      ctx.moveTo(0, i * s);
      ctx.lineTo(flashLen * (0.7 + Math.random() * 0.3), i * (1.5 + Math.random()) * s);
      ctx.lineTo(0, (i + 0.5) * s);
      ctx.closePath(); ctx.fill();
    }

    // Smoke puff
    ctx.fillStyle = `rgba(200,200,200,${0.08 * alpha})`;
    ctx.beginPath();
    ctx.arc(flashLen * 0.8, (Math.random() - 0.5) * 5 * s, flashLen * 0.4, 0, Math.PI * 2);
    ctx.fill();

    ctx.restore();
  }

  // ═══ Color Helpers ═══════════════════════════════════════════

  static _darken(hex, amount) {
    if (!hex || hex === "#") return "#333";
    const r = Math.max(0, parseInt(hex.slice(1,3), 16) - Math.round(amount * 255));
    const g = Math.max(0, parseInt(hex.slice(3,5), 16) - Math.round(amount * 255));
    const b = Math.max(0, parseInt(hex.slice(5,7), 16) - Math.round(amount * 255));
    return `rgb(${r},${g},${b})`;
  }

  static _lighten(hex, amount) {
    if (!hex || hex === "#") return "#999";
    const r = Math.min(255, parseInt(hex.slice(1,3), 16) + Math.round(amount * 255));
    const g = Math.min(255, parseInt(hex.slice(3,5), 16) + Math.round(amount * 255));
    const b = Math.min(255, parseInt(hex.slice(5,7), 16) + Math.round(amount * 255));
    return `rgb(${r},${g},${b})`;
  }

  // ═══ Mini-Map Icon ──────────────────────────────────────────
  // Draws a small abstract icon for the minimap (no detail, just shape)

  static drawMinimapIcon(ctx, weaponId, x, y, size = 4, color = "#fff") {
    const cat = WeaponSprites._categorize(weaponId);
    ctx.fillStyle = color;
    ctx.beginPath();

    switch (cat) {
      case "sniper":
        // Arrow pointing up (long range)
        ctx.moveTo(x, y - size * 1.5);
        ctx.lineTo(x + size, y + size);
        ctx.lineTo(x - size, y + size);
        break;
      case "lmg":
        // Wide T shape
        ctx.rect(x - size * 1.2, y - size * 0.5, size * 2.4, size);
        break;
      case "shotgun":
        // Fat rectangle
        ctx.rect(x - size * 0.8, y - size, size * 1.6, size * 2);
        break;
      case "smg":
        // Small diamond
        ctx.moveTo(x, y - size);
        ctx.lineTo(x + size * 0.8, y);
        ctx.lineTo(x, y + size);
        ctx.lineTo(x - size * 0.8, y);
        break;
      case "rpg":
      case "launcher":
        // Circle (explosive)
        ctx.arc(x, y, size, 0, Math.PI * 2);
        break;
      default:
        // Standard cross
        ctx.moveTo(x - size, y);
        ctx.lineTo(x + size, y);
        ctx.moveTo(x, y - size);
        ctx.lineTo(x, y + size);
    }
    ctx.closePath(); ctx.fill();
  }
}
