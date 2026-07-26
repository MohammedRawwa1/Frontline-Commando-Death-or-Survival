// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — PIXEL-ART SPRITE GENERATOR
// ═════════════════════════════════════════════════════════════════════
// Generates all game sprites procedurally using offscreen canvases.
// Sprites are cached as Image objects for efficient rendering.
// No external assets required — all pixel art is drawn via Canvas 2D.
// ═════════════════════════════════════════════════════════════════════

export class SpriteGen {
  constructor() {
    this._cache = {};
    this._ready = false;
  }

  // ─── Initialize all sprites ────────────────────────────────────

  init() {
    if (this._ready) return;

    this._soldiers = this._genSoldiers();
    this._tiles = this._genTiles();
    this._weapons = this._genWeapons();
    this._ui = this._genUI();
    this._effects = this._genEffects();
    this._vehicles = this._genVehicles();

    this._ready = true;
  }

  get ready() { return this._ready; }

  // ─── Helpers ───────────────────────────────────────────────────

  _canvas(w, h) {
    const c = document.createElement('canvas');
    c.width = w;
    c.height = h;
    return { canvas: c, ctx: c.getContext('2d') };
  }

  _toImage(canvas) {
    // Return the canvas itself — drawImage(canvas, ...) works synchronously
    // Using new Image() with toDataURL causes async loading issues
    return canvas;
  }

  // ─── Color helpers ─────────────────────────────────────────────

  _hex(r, g, b) { return `rgb(${r},${g},${b})`; }
  _hexa(r, g, b, a) { return `rgba(${r},${g},${b},${a})`; }

  // ═══════════════════════════════════════════════════════════════
  // SOLDIER SPRITES (32×48 per frame)
  // ═══════════════════════════════════════════════════════════════

  _genSoldiers() {
    const sprites = {};
    const teams = [
      { id: 'atk', body: '#3a5a7a', helmet: '#2a3a4a', skin: '#6a7a6a', vest: '#4a6a5a', label: 'ATK' },
      { id: 'def', body: '#7a4a3a', helmet: '#5a3a2a', skin: '#8a7a6a', vest: '#6a5a3a', label: 'DEF' },
      { id: 'spec', body: '#3a3a5a', helmet: '#2a2a4a', skin: '#7a7a8a', vest: '#4a4a6a', label: 'SPEC' },
    ];

    for (const team of teams) {
      for (const dir of ['down', 'up', 'left', 'right']) {
        const { canvas, ctx } = this._canvas(32, 48);
        this._drawSoldier(ctx, team, dir);
        sprites[`soldier_${team.id}_${dir}`] = this._toImage(canvas);
      }
      // Standing frame (no dir = facing forward)
      const { canvas, ctx } = this._canvas(32, 48);
      this._drawSoldier(ctx, team, 'down');
      sprites[`soldier_${team.id}`] = this._toImage(canvas);
    }

    // Dead soldier marker
    const { canvas, ctx } = this._canvas(20, 20);
    ctx.strokeStyle = '#666';
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.arc(10, 8, 5, 0, Math.PI * 2);
    ctx.stroke();
    ctx.beginPath();
    ctx.moveTo(4, 15); ctx.lineTo(16, 5);
    ctx.moveTo(16, 15); ctx.lineTo(4, 5);
    ctx.stroke();
    sprites['soldier_dead'] = this._toImage(canvas);

    return sprites;
  }

  _drawSoldier(ctx, team, dir) {
    const w = 32, h = 48;
    const cx = w / 2;

    // === LEGS ===
    ctx.fillStyle = '#2a2a3a';
    // Left leg
    ctx.fillRect(10, 28, 5, 14);
    // Right leg
    ctx.fillRect(17, 28, 5, 14);
    // Boots
    ctx.fillStyle = '#1a1a1a';
    ctx.fillRect(9, 40, 6, 5);
    ctx.fillRect(17, 40, 6, 5);

    // === BODY (torso) ===
    ctx.fillStyle = team.body;
    // Main torso
    ctx.fillRect(8, 12, 16, 18);
    // Shoulder pads
    ctx.fillStyle = team.helmet;
    ctx.fillRect(6, 12, 4, 4);
    ctx.fillRect(22, 12, 4, 4);

    // === VEST / armor ===
    ctx.fillStyle = team.vest;
    ctx.fillRect(9, 16, 14, 10);
    // Vest pouches
    ctx.fillStyle = this._hexa(255, 255, 255, 0.1);
    ctx.fillRect(11, 18, 4, 3);
    ctx.fillRect(17, 18, 4, 3);
    ctx.fillRect(11, 22, 4, 3);
    ctx.fillRect(17, 22, 4, 3);

    // === HEAD ===
    ctx.fillStyle = team.skin;
    ctx.beginPath();
    ctx.arc(cx, 8, 7, 0, Math.PI * 2);
    ctx.fill();

    // === HELMET ===
    ctx.fillStyle = team.helmet;
    ctx.beginPath();
    ctx.arc(cx, 6, 7, Math.PI, 0);
    ctx.fill();
    // Helmet brim
    ctx.fillRect(cx - 8, 6, 16, 2);
    // Helmet highlight
    ctx.fillStyle = this._hexa(255, 255, 255, 0.08);
    ctx.fillRect(cx - 1, 1, 2, 4);

    // === WEAPON ARM ===
    let armX, armY, armW, armH;
    switch (dir) {
      case 'down':
        armX = 22; armY = 16; armW = 6; armH = 10;
        break;
      case 'up':
        armX = 22; armY = 16; armW = 6; armH = 10;
        break;
      case 'left':
        armX = 2; armY = 16; armW = 8; armH = 5;
        break;
      case 'right':
        armX = 22; armY = 16; armW = 8; armH = 5;
        break;
    }
    // Arm
    ctx.fillStyle = team.skin;
    ctx.fillRect(armX, armY, armW, armH);

    // === WEAPON ===
    ctx.fillStyle = '#444';
    let wpX, wpY, wpW, wpH;
    switch (dir) {
      case 'down':
      case 'up':
        wpX = 23; wpY = 16; wpW = 8; wpH = 3;
        ctx.fillRect(wpX, wpY, wpW, wpH);
        // Barrel up
        ctx.fillRect(wpX + 0, wpY - 2, 2, 2);
        break;
      case 'left':
        wpX = 2; wpY = 18; wpW = 4; wpH = 2;
        ctx.fillRect(wpX, wpY, 10, 2);
        break;
      case 'right':
        wpX = 28; wpY = 18; wpW = 4; wpH = 2;
        ctx.fillRect(wpX - 6, wpY, 10, 2);
        break;
    }

    // === TEAM INDICATOR (armband) ===
    ctx.fillStyle = team.id === 'atk' ? '#4a7aff' : team.id === 'def' ? '#ff4a4a' : '#aa66ff';
    ctx.fillRect(7, 13, 2, 3);

    // === LEGS ANIMATION DOTS (movement indicator) ===
    ctx.fillStyle = this._hexa(255, 255, 255, 0.1);
    ctx.fillRect(11, 30, 3, 2);
    ctx.fillRect(18, 32, 3, 2);
  }

  getSoldier(team, dir) {
    const key = team && dir ? `soldier_${team}_${dir}` : `soldier_${team || 'atk'}`;
    return this._soldiers?.[key] || this._soldiers?.soldier_atk;
  }

  // ═══════════════════════════════════════════════════════════════
  // TERRAIN TILES (32×32)
  // ═══════════════════════════════════════════════════════════════

  _genTiles() {
    const tiles = {};

    // ── Grass tile ──
    const grassColors = ['#2a4a2a', '#2a4d2a', '#2e4e2e', '#284828', '#2c4c2c'];
    for (let v = 0; v < 4; v++) {
      const { canvas, ctx } = this._canvas(32, 32);
      const base = grassColors[v % grassColors.length];
      ctx.fillStyle = base;
      ctx.fillRect(0, 0, 32, 32);
      // Noise dots
      for (let i = 0; i < 20; i++) {
        const x = (i * 37 + v * 13) % 32;
        const y = (i * 53 + v * 17) % 32;
        ctx.fillStyle = this._hexa(50 + i % 3 * 10, 80 + i % 2 * 15, 40, 0.3);
        ctx.fillRect(x, y, 2, 2);
      }
      tiles[`grass_${v}`] = this._toImage(canvas);
    }

    // ── Road tile ──
    const { canvas: rCanvas, ctx: rCtx } = this._canvas(32, 32);
    rCtx.fillStyle = '#3a3a3a';
    rCtx.fillRect(0, 0, 32, 32);
    rCtx.fillStyle = '#4a4a4a';
    rCtx.fillRect(0, 14, 32, 4);
    rCtx.fillStyle = '#5a5a5a';
    rCtx.setLineDash([4, 4]);
    rCtx.strokeStyle = '#6a6a6a';
    rCtx.lineWidth = 1;
    rCtx.beginPath(); rCtx.moveTo(0, 16); rCtx.lineTo(32, 16); rCtx.stroke();
    rCtx.setLineDash([]);
    tiles['road'] = this._toImage(rCanvas);

    // ── Building tiles ──
    const bldgColors = ['#445566', '#556677', '#665544', '#446688', '#554444'];
    for (let v = 0; v < 5; v++) {
      const { canvas, ctx } = this._canvas(32, 32);
      ctx.fillStyle = bldgColors[v % bldgColors.length];
      ctx.fillRect(0, 0, 32, 32);
      ctx.strokeStyle = 'rgba(0,0,0,0.2)';
      ctx.lineWidth = 0.5;
      ctx.strokeRect(0, 0, 32, 32);
      // Windows
      ctx.fillStyle = 'rgba(255,255,200,0.15)';
      for (let wx = 3; wx < 29; wx += 8) {
        for (let wy = 3; wy < 29; wy += 8) {
          if ((wx * 7 + wy * 3) % 10 > 4) ctx.fillRect(wx, wy, 4, 4);
        }
      }
      tiles[`building_${v}`] = this._toImage(canvas);
    }

    // ── Water tile ──
    const { canvas: wCanvas, ctx: wCtx } = this._canvas(32, 32);
    wCtx.fillStyle = '#1a2a4a';
    wCtx.fillRect(0, 0, 32, 32);
    wCtx.fillStyle = 'rgba(255,255,255,0.05)';
    for (let i = 0; i < 10; i++) {
      const x = (i * 31 + 7) % 32;
      const y = (i * 23 + 11) % 32;
      wCtx.fillRect(x, y, 8, 1);
    }
    tiles['water'] = this._toImage(wCanvas);

    // ── Sand tile ──
    const { canvas: sCanvas, ctx: sCtx } = this._canvas(32, 32);
    sCtx.fillStyle = '#5a4a3a';
    sCtx.fillRect(0, 0, 32, 32);
    for (let i = 0; i < 15; i++) {
      const x = (i * 17 + 5) % 32;
      const y = (i * 29 + 13) % 32;
      sCtx.fillStyle = this._hexa(80 + i % 2 * 10, 70 + i % 3 * 10, 50, 0.3);
      sCtx.fillRect(x, y, 1, 1);
    }
    tiles['sand'] = this._toImage(sCanvas);

    // ── Concrete tile ──
    const { canvas: cCanvas, ctx: cCtx } = this._canvas(32, 32);
    cCtx.fillStyle = '#4a4a4a';
    cCtx.fillRect(0, 0, 32, 32);
    for (let i = 0; i < 10; i++) {
      const x = (i * 13 + 3) % 32;
      const y = (i * 23 + 7) % 32;
      cCtx.fillStyle = this._hexa(60 + i % 2 * 5, 60 + i % 3 * 5, 70 + i % 2 * 5, 0.2);
      cCtx.fillRect(x, y, 2, 1);
    }
    tiles['concrete'] = this._toImage(cCanvas);

    return tiles;
  }

  getTile(type, variant = 0) {
    if (type === 'grass') return this._tiles?.[`grass_${variant % 4}`];
    return this._tiles?.[type];
  }

  // ═══════════════════════════════════════════════════════════════
  // WEAPON SPRITES
  // ═══════════════════════════════════════════════════════════════

  _genWeapons() {
    const sprites = {};
    const weapons = [
      // id, bodyColor, accentColor, barrelLen, hasGrip
      ['pist_glock', '#555', '#888', 8, false],
      ['pist_desert', '#666', '#999', 10, false],
      ['ar_m4', '#3a4a5a', '#6a8aaa', 16, true],
      ['ar_ak47', '#4a3a3a', '#8a6a5a', 14, true],
      ['ar_hk416', '#3a4a4a', '#7a9aaa', 16, true],
      ['smg_mp5', '#4a4a4a', '#7a7a7a', 10, true],
      ['smg_vector', '#3a3a4a', '#6a6a8a', 10, true],
      ['shot_mossberg', '#4a3a2a', '#8a6a4a', 14, true],
      ['shot_aa12', '#3a3a3a', '#7a7a7a', 12, true],
      ['sniper_l96', '#2a3a2a', '#5a8a5a', 20, true],
      ['sniper_amr', '#3a2a2a', '#8a4a4a', 22, true],
      ['rpg_rpg7', '#3a3a2a', '#8a8a4a', 8, false],
    ];

    for (const [id, body, accent, barrelLen, hasGrip] of weapons) {
      const totalLen = barrelLen + 10;
      const { canvas, ctx } = this._canvas(totalLen, 8);

      // Main body
      ctx.fillStyle = body;
      ctx.fillRect(0, 1, 8, 6);
      // Barrel
      ctx.fillStyle = accent;
      ctx.fillRect(8, 2, barrelLen, 4);
      // Barrel tip
      ctx.fillStyle = '#333';
      ctx.fillRect(8 + barrelLen - 1, 2, 1, 4);
      // Sight
      ctx.fillStyle = '#666';
      ctx.fillRect(2, 0, 3, 2);
      // Magazine
      ctx.fillStyle = body;
      ctx.fillRect(2, 5, 3, 3);
      // Grip
      if (hasGrip) {
        ctx.fillStyle = '#5a4a3a';
        ctx.fillRect(0, 5, 2, 3);
      }

      sprites[`weapon_${id}`] = this._toImage(canvas);
    }

    // Melee
    const { canvas: mCanvas, ctx: mCtx } = this._canvas(16, 6);
    mCtx.fillStyle = '#666';
    mCtx.fillRect(0, 2, 6, 2);
    mCtx.fillStyle = '#aaa';
    mCtx.fillRect(6, 1, 10, 4);
    mCtx.strokeStyle = '#888';
    mCtx.lineWidth = 0.5;
    mCtx.strokeRect(6, 1, 10, 4);
    sprites['weapon_melee_combat'] = this._toImage(mCanvas);
    sprites['weapon_melee_knife'] = this._toImage(mCanvas);

    return sprites;
  }

  getWeapon(id) {
    return this._weapons?.[`weapon_${id}`];
  }

  // ═══════════════════════════════════════════════════════════════
  // UI SPRITES
  // ═══════════════════════════════════════════════════════════════

  _genUI() {
    const sprites = {};

    // ── Crosshair ──
    const { canvas: xCanvas, ctx: xCtx } = this._canvas(24, 24);
    xCtx.strokeStyle = 'rgba(255,255,255,0.8)';
    xCtx.lineWidth = 2;
    xCtx.beginPath(); xCtx.moveTo(12, 3); xCtx.lineTo(12, 9); xCtx.stroke();
    xCtx.beginPath(); xCtx.moveTo(12, 15); xCtx.lineTo(12, 21); xCtx.stroke();
    xCtx.beginPath(); xCtx.moveTo(3, 12); xCtx.lineTo(9, 12); xCtx.stroke();
    xCtx.beginPath(); xCtx.moveTo(15, 12); xCtx.lineTo(21, 12); xCtx.stroke();
    xCtx.fillStyle = 'rgba(255,255,255,0.5)';
    xCtx.beginPath(); xCtx.arc(12, 12, 1.5, 0, Math.PI * 2); xCtx.fill();
    sprites['crosshair'] = this._toImage(xCanvas);

    // ── Health icon ──
    const { canvas: hCanvas, ctx: hCtx } = this._canvas(14, 12);
    hCtx.fillStyle = '#e03a3a';
    hCtx.beginPath();
    hCtx.moveTo(7, 2);
    hCtx.bezierCurveTo(12, -2, 16, 4, 7, 11);
    hCtx.bezierCurveTo(-2, 4, 2, -2, 7, 2);
    hCtx.fill();
    sprites['health_icon'] = this._toImage(hCanvas);

    // ── Shield icon ──
    const { canvas: sCanvas, ctx: sCtx } = this._canvas(12, 14);
    sCtx.fillStyle = '#4488dd';
    sCtx.beginPath();
    sCtx.moveTo(6, 1);
    sCtx.lineTo(11, 3);
    sCtx.lineTo(11, 8);
    sCtx.lineTo(6, 13);
    sCtx.lineTo(1, 8);
    sCtx.lineTo(1, 3);
    sCtx.closePath();
    sCtx.fill();
    sprites['shield_icon'] = this._toImage(sCanvas);

    // ── Ammo icon ──
    const { canvas: aCanvas, ctx: aCtx } = this._canvas(16, 10);
    aCtx.fillStyle = '#d4a844';
    aCtx.fillRect(2, 1, 12, 8);
    aCtx.strokeStyle = '#b89030';
    aCtx.lineWidth = 1;
    aCtx.strokeRect(2, 1, 12, 8);
    aCtx.fillStyle = '#333';
    aCtx.fillRect(4, 3, 3, 5);
    aCtx.fillRect(9, 3, 3, 5);
    sprites['ammo_icon'] = this._toImage(aCanvas);

    // ── Minimap player dot ──
    const { canvas: mCanvas, ctx: mCtx } = this._canvas(8, 8);
    mCtx.fillStyle = '#ffffff';
    mCtx.beginPath(); mCtx.arc(4, 4, 3, 0, Math.PI * 2); mCtx.fill();
    mCtx.strokeStyle = 'rgba(0,0,0,0.5)';
    mCtx.lineWidth = 0.5;
    mCtx.beginPath(); mCtx.arc(4, 4, 3, 0, Math.PI * 2); mCtx.stroke();
    sprites['minimap_player'] = this._toImage(mCanvas);

    // ── Minimap enemy dot ──
    const { canvas: eCanvas, ctx: eCtx } = this._canvas(6, 6);
    eCtx.fillStyle = '#ff4444';
    eCtx.beginPath(); eCtx.arc(3, 3, 2, 0, Math.PI * 2); eCtx.fill();
    sprites['minimap_enemy'] = this._toImage(eCanvas);

    return sprites;
  }

  getUI(name) {
    return this._ui?.[name];
  }

  // ═══════════════════════════════════════════════════════════════
  // EFFECT SPRITES
  // ═══════════════════════════════════════════════════════════════

  _genEffects() {
    const sprites = {};

    // ── Muzzle flash (multiple frames) ──
    for (let f = 0; f < 3; f++) {
      const { canvas, ctx } = this._canvas(20, 20);
      const size = 6 + f * 3;
      const alpha = 0.9 - f * 0.3;

      // Outer glow
      ctx.fillStyle = this._hexa(255, 200, 50, alpha * 0.4);
      ctx.beginPath(); ctx.arc(10, 10, size * 1.5, 0, Math.PI * 2); ctx.fill();

      // Inner bright
      ctx.fillStyle = this._hexa(255, 255, 200, alpha * 0.8);
      ctx.beginPath(); ctx.arc(10, 10, size * 0.8, 0, Math.PI * 2); ctx.fill();

      // Core white
      ctx.fillStyle = this._hexa(255, 255, 255, alpha);
      ctx.beginPath(); ctx.arc(10, 10, size * 0.3, 0, Math.PI * 2); ctx.fill();

      sprites[`muzzle_${f}`] = this._toImage(canvas);
    }

    // ── Explosion ──
    for (let f = 0; f < 3; f++) {
      const { canvas, ctx } = this._canvas(48, 48);
      const r = 8 + f * 8;
      const alpha = 0.8 - f * 0.25;

      // Outer fire
      const grad = ctx.createRadialGradient(24, 24, 0, 24, 24, r);
      grad.addColorStop(0, this._hexa(255, 255, 200, alpha));
      grad.addColorStop(0.3, this._hexa(255, 150, 50, alpha * 0.7));
      grad.addColorStop(0.7, this._hexa(200, 50, 0, alpha * 0.3));
      grad.addColorStop(1, this._hexa(100, 0, 0, 0));
      ctx.fillStyle = grad;
      ctx.beginPath(); ctx.arc(24, 24, r, 0, Math.PI * 2); ctx.fill();

      // Shockwave ring
      ctx.strokeStyle = this._hexa(255, 255, 255, alpha * 0.3);
      ctx.lineWidth = 2;
      ctx.beginPath(); ctx.arc(24, 24, r * 0.8, 0, Math.PI * 2); ctx.stroke();

      sprites[`explosion_${f}`] = this._toImage(canvas);
    }

    // ── Hit marker ──
    const { canvas: hCanvas, ctx: hCtx } = this._canvas(20, 20);
    hCtx.strokeStyle = '#ff4444';
    hCtx.lineWidth = 2;
    hCtx.beginPath();
    hCtx.moveTo(4, 4); hCtx.lineTo(16, 16);
    hCtx.moveTo(16, 4); hCtx.lineTo(4, 16);
    hCtx.stroke();
    hCtx.strokeStyle = 'rgba(255,255,255,0.3)';
    hCtx.lineWidth = 1;
    hCtx.beginPath(); hCtx.arc(10, 10, 10, 0, Math.PI * 2); hCtx.stroke();
    sprites['hit_marker'] = this._toImage(hCanvas);

    return sprites;
  }

  getEffect(name, frame = 0) {
    return this._effects?.[`${name}_${frame}`] || this._effects?.[name];
  }

  // ═══════════════════════════════════════════════════════════════
  // VEHICLE SPRITES
  // ═══════════════════════════════════════════════════════════════

  _genVehicles() {
    const sprites = {};

    // ── Civilian car ──
    const { canvas: cCanvas, ctx: cCtx } = this._canvas(24, 14);
    cCtx.fillStyle = '#445566';
    cCtx.fillRect(2, 2, 20, 10);
    cCtx.strokeStyle = '#556677';
    cCtx.lineWidth = 0.5;
    cCtx.strokeRect(2, 2, 20, 10);
    // windows
    cCtx.fillStyle = 'rgba(150,180,200,0.4)';
    cCtx.fillRect(4, 3, 6, 4);
    cCtx.fillRect(12, 3, 7, 4);
    // headlights
    cCtx.fillStyle = '#ffeeaa';
    cCtx.fillRect(21, 3, 2, 2);
    cCtx.fillRect(21, 9, 2, 2);
    sprites['car_civilian'] = this._toImage(cCanvas);

    // ── Jeep ──
    const { canvas: jCanvas, ctx: jCtx } = this._canvas(24, 14);
    jCtx.fillStyle = '#4a5a3a';
    jCtx.fillRect(2, 3, 20, 8);
    // open top
    jCtx.fillStyle = '#3a4a2a';
    jCtx.fillRect(4, 1, 8, 4);
    // wheels
    jCtx.fillStyle = '#222';
    jCtx.fillRect(4, 10, 4, 3);
    jCtx.fillRect(16, 10, 4, 3);
    sprites['jeep'] = this._toImage(jCanvas);

    // ── Tank ──
    const { canvas: tCanvas, ctx: tCtx } = this._canvas(32, 18);
    // hull
    tCtx.fillStyle = '#3a4a3a';
    tCtx.fillRect(2, 4, 28, 10);
    // turret
    tCtx.fillStyle = '#4a5a4a';
    tCtx.fillRect(8, 2, 14, 12);
    // barrel
    tCtx.fillStyle = '#3a3a3a';
    tCtx.fillRect(22, 5, 8, 3);
    // tracks
    tCtx.fillStyle = '#2a3a2a';
    tCtx.fillRect(2, 2, 3, 14);
    tCtx.fillRect(27, 2, 3, 14);
    sprites['tank'] = this._toImage(tCanvas);

    // ── Helicopter ──
    const { canvas: hCanvas, ctx: hCtx } = this._canvas(28, 20);
    // body
    hCtx.fillStyle = '#3a4a4a';
    hCtx.beginPath();
    hCtx.moveTo(4, 10);
    hCtx.lineTo(14, 4);
    hCtx.lineTo(24, 6);
    hCtx.lineTo(22, 14);
    hCtx.lineTo(14, 18);
    hCtx.lineTo(6, 16);
    hCtx.closePath();
    hCtx.fill();
    // cockpit
    hCtx.fillStyle = 'rgba(150,200,220,0.4)';
    hCtx.beginPath();
    hCtx.arc(10, 10, 3, 0, Math.PI * 2);
    hCtx.fill();
    // rotor
    hCtx.strokeStyle = '#555';
    hCtx.lineWidth = 1;
    hCtx.beginPath(); hCtx.moveTo(2, 2); hCtx.lineTo(26, 2); hCtx.stroke();
    sprites['helicopter'] = this._toImage(hCanvas);

    return sprites;
  }

  getVehicle(type) {
    const key = `vehicle_${type}`;
    return this._vehicles?.[key] || this._vehicles?.[type];
  }
}

// ─── Singleton ──────────────────────────────────────────────────────

export const spriteGen = new SpriteGen();
