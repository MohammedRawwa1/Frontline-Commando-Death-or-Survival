// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — WORLD RENDERER (Enhanced)
// ═════════════════════════════════════════════════════════════════════
// Handles all Canvas rendering for the game world:
//   — Terrain with ground textures, grass, mud, blood pools
//   — Player rendering with realistic weapon sprites
//   — Bullet trails with tracer physics
//   — Muzzle flash via WeaponSprites
//   — Encounter enemies with vehicle-specific silhouettes
//   — Deployable equipment, tactical zones, explosive barrels
//   — Terrain effects: dust, fog, weather
// ═════════════════════════════════════════════════════════════════════

import { WeaponSprites } from "./weapon_sprites.js";
import { EffectsEngine } from "./effects.js";
import { getCamoColor } from "./camo-renderer.js";
import { spriteGen } from "./sprite-gen.js";

export class Renderer {
  constructor(game) {
    this.game = game;
    this.effects = new EffectsEngine(game);

    // Initialize sprite generator
    spriteGen.init();

    // Terrain noise (pseudo-random map features)
    this._terrainSeed = Date.now();
    this._fogParticles = this._generateFog();
    this._weatherTime = 0;

    // Blood pools (persistent)
    this._bloodPools = [];

    // ── Offscreen canvas for static map layers (Phase 6 perf) ──
    this._staticMapCanvas = null;
    this._staticMapNeedsRedraw = true;
  }

  getEffects() {
    return this.effects;
  }

  // ─── Main Render ───────────────────────────────────────────────────

  renderWorld(ctx) {
    const g = this.game;
    const me = g._getMyPlayer();
    const w = ctx.canvas.width;
    const h = ctx.canvas.height;

    ctx.save();

    // Apply effects screen shake
    const shake = this.effects.screenShake;
    if (shake.intensity > 0.5) {
      ctx.translate(shake.x, shake.y);
    }

    // ── Camera Transform ────────────────────────────────────────
    ctx.translate(-g.camera.x * g.camera.zoom, -g.camera.y * g.camera.zoom);
    ctx.scale(g.camera.zoom, g.camera.zoom);

    // ── Phase 6: Offscreen canvas for static map layers ──
    if (!this._staticMapCanvas || this._staticMapNeedsRedraw) {
      this._staticMapCanvas = document.createElement('canvas');
      this._staticMapCanvas.width = 1000;
      this._staticMapCanvas.height = 1000;
      const staticCtx = this._staticMapCanvas.getContext('2d');
      this._drawTerrain(staticCtx);
      this._staticMapNeedsRedraw = false;
    }
    ctx.drawImage(this._staticMapCanvas, 0, 0);

    // ── Render Layers (back to front) ───────────────────────────
    this._drawBloodPools(ctx);

    // GTA V Open World Map (districts, buildings, roads, POIs)
    if (g.world) g.world.render(ctx, g.camera);

    // R6 Siege Destructible Environment
    if (g.destruction) g.destruction.render(ctx);

    this._drawTacticalZones(ctx);
    this._drawExplosiveBarrels(ctx);

    // Dead players
    if (g.state?.players) {
      for (const [, p] of Object.entries(g.state.players)) {
        if (!p.alive) this._drawPlayer(ctx, p, 0.2);
      }
    }

    // Encounter enemies
    this._drawEncounterEnemies(ctx);

    // Deployable equipment
    this._drawDeployables(ctx);

    // Alive players
    if (g.state?.players) {
      for (const [, p] of Object.entries(g.state.players)) {
        if (p.alive) this._drawPlayer(ctx, p, 1.0);
      }
    }

    // Vehicle headlight beams
    this._drawVehicleHeadlights(ctx);

    // Police helicopter searchlights
    this._drawPoliceSearchlights(ctx);

    // Vehicle damage VFX (smoke + fire based on bodyDamage)
    this._drawVehicleDamageVFX(ctx);

    // Police response units as vehicle models
    this._drawPoliceResponseUnits(ctx);

    // Vehicle wrecks (destroyed vehicle hulls)
    this._drawVehicleWrecks(ctx);

    // Bullet trails
    this._drawBulletTrails(ctx);

    // Map border
    this._drawMapBorder(ctx);

    // Fog overlay
    this._drawFog(ctx);

    // Render effects particles (world space)
    this.effects.render(ctx, g.camera);

    ctx.restore();

    // ── Phase 5: Low health vignette (screen-space) ──
    const myP = g._getMyPlayer();
    if (myP && myP.alive) {
      const hpct = (myP.health || 100) / (myP.max_health || 100);
      if (hpct < 0.35) {
        ctx.save();
        const vignetteIntensity = Math.pow(1 - hpct / 0.35, 1.5);
        const vGrad = ctx.createRadialGradient(w/2, h/2, w*0.2, w/2, h/2, w*0.7);
        const va = Math.min(0.7, vignetteIntensity * 0.6);
        vGrad.addColorStop(0, 'transparent');
        vGrad.addColorStop(0.4, 'transparent');
        vGrad.addColorStop(1, `rgba(180,20,20,${va})`);
        ctx.fillStyle = vGrad;
        ctx.fillRect(0, 0, w, h);
        ctx.restore();
      }
    }
  }

  // ─── Terrain ───────────────────────────────────────────────────────

  _drawTerrain(ctx) {
    const g = this.game;
    const w = ctx.canvas.width / g.camera.zoom + 100;
    const h = ctx.canvas.height / g.camera.zoom + 100;
    const ox = Math.max(0, g.camera.x - 50);
    const oy = Math.max(0, g.camera.y - 50);

    // ════════════════════════════════════════════════════════
    // 8-DISTRICT TACTICAL MAP
    // Render the 1000x1000 world as 8 named districts
    // with roads, buildings, and terrain detail.
    // ════════════════════════════════════════════════════════

    const DISTRICTS = [
      { id: 'FOREST',     name: 'Pine Forest',     icon: '🌲', x: 0,   y: 0,   w: 250, h: 333, bg: '#1e3320', color: '#3a6b3a', bldgColor: '#4a7a4a', threat: 2 },
      { id: 'INDUSTRIAL', name: 'Industrial Zone',  icon: '🏭', x: 250, y: 0,   w: 250, h: 333, bg: '#3a3530', color: '#8a7a5a', bldgColor: '#6a5a4a', threat: 3 },
      { id: 'DOWNTOWN',   name: 'Downtown Core',    icon: '🏙️', x: 500, y: 0,   w: 250, h: 333, bg: '#2a3038', color: '#6a8aaa', bldgColor: '#5a7a9a', threat: 4 },
      { id: 'AIRPORT',    name: 'Airport',          icon: '✈️', x: 750, y: 0,   w: 250, h: 333, bg: '#303840', color: '#7a8a9a', bldgColor: '#5a6a7a', threat: 3 },
      { id: 'HIGHLANDS',  name: 'Highlands',        icon: '⛰️', x: 0,   y: 333, w: 250, h: 333, bg: '#2a3035', color: '#6a7a8a', bldgColor: '#5a6a7a', threat: 3 },
      { id: 'SUBURBAN',   name: 'Suburban Hills',   icon: '🏘️', x: 250, y: 333, w: 300, h: 333, bg: '#2a402a', color: '#7a9a5a', bldgColor: '#6a8a4a', threat: 1 },
      { id: 'DOCKS',      name: 'Docks & Harbor',   icon: '⚓', x: 550, y: 333, w: 220, h: 333, bg: '#203040', color: '#4a7a9a', bldgColor: '#3a6a8a', threat: 3 },
      { id: 'MILITARY',   name: 'Military Base',    icon: '🎖️', x: 770, y: 333, w: 230, h: 334, bg: '#3a2a2a', color: '#7a5a4a', bldgColor: '#5a4a3a', threat: 5 },
    ];

    // ── Base dark fill ──
    ctx.fillStyle = '#1a1a1a';
    ctx.fillRect(0, 0, 1000, 1000);

    // ── Draw each district with tile sprites ──
    for (const d of DISTRICTS) {
      // District background using tiled sprites
      const tileType = d.id === 'FOREST' ? 'grass' :
                       d.id === 'SUBURBAN' ? 'grass' :
                       d.id === 'INDUSTRIAL' ? 'concrete' :
                       d.id === 'DOWNTOWN' ? 'concrete' :
                       d.id === 'AIRPORT' ? 'concrete' :
                       d.id === 'HIGHLANDS' ? 'sand' :
                       d.id === 'DOCKS' ? 'concrete' :
                       d.id === 'MILITARY' ? 'sand' : 'grass';

      // Tile the background
      const tileSize = 32;
      const startCol = Math.floor(d.x / tileSize);
      const endCol = Math.ceil((d.x + d.w) / tileSize);
      const startRow = Math.floor(d.y / tileSize);
      const endRow = Math.ceil((d.y + d.h) / tileSize);

      for (let tx = startCol; tx < endCol; tx++) {
        for (let ty = startRow; ty < endRow; ty++) {
          const tileX = tx * tileSize;
          const tileY = ty * tileSize;
          if (tileX >= d.x && tileX < d.x + d.w && tileY >= d.y && tileY < d.y + d.h) {
            const variant = (tx * 7 + ty * 13 + d.id.length) % 4;
            const tile = spriteGen.getTile(tileType, variant);
            if (tile) {
              ctx.drawImage(tile, tileX, tileY, tileSize, tileSize);
            }
          }
        }
      }

      // ── Building sprites ──
      const bldgCount = d.id === 'SUBURBAN' ? 28 : d.id === 'DOWNTOWN' ? 20 : d.id === 'INDUSTRIAL' ? 14 : d.id === 'FOREST' ? 6 : d.id === 'HIGHLANDS' ? 8 : 12;
      for (let i = 0; i < bldgCount; i++) {
        const bw = 24 + ((i * 37 + 5) % 20);
        const bh = 24 + ((i * 53 + 7) % 20);
        const bx = d.x + 10 + ((i * 97 + 11) % Math.max(10, d.w - bw - 20));
        const by = d.y + 10 + ((i * 73 + 13) % Math.max(10, d.h - bh - 20));
        const bldgVariant = (i + d.id.length) % 5;
        const bldgTile = spriteGen.getTile('building', bldgVariant);
        if (bldgTile) {
          ctx.drawImage(bldgTile, bx, by, bw, bh);
        }
      }

      // ── District border ──
      ctx.strokeStyle = d.color + '66';
      ctx.lineWidth = 2;
      ctx.setLineDash([6, 4]);
      ctx.strokeRect(d.x, d.y, d.w, d.h);
      ctx.setLineDash([]);

      // ── District name label ──
      ctx.fillStyle = d.color + '99';
      ctx.font = 'bold 13px "Orbitron", monospace';
      ctx.textAlign = 'center';
      ctx.fillText(`${d.icon} ${d.name}`, d.x + d.w / 2, d.y + 22);
      ctx.fillStyle = d.color + '55';
      ctx.font = '9px "Share Tech Mono", monospace';
      ctx.fillText(`THREAT LVL ${d.threat}`, d.x + d.w / 2, d.y + 36);

      // ── Roads (sprite-based) ──
      const roadTile = spriteGen.getTile('road');
      if (roadTile) {
        for (let rx = d.x + 60; rx < d.x + d.w; rx += 80) {
          for (let ry = d.y; ry < d.y + d.h; ry += tileSize) {
            ctx.drawImage(roadTile, rx - 16, ry, tileSize, tileSize);
          }
        }
        for (let ry = d.y + 60; ry < d.y + d.h; ry += 80) {
          for (let rx = d.x; rx < d.x + d.w; rx += tileSize) {
            ctx.drawImage(roadTile, rx, ry - 16, tileSize, tileSize);
          }
        }
      }
    }

    // ── Major roads between districts ──
    ctx.strokeStyle = '#3a4a4a';
    ctx.lineWidth = 10;
    // Horizontal arteries
    ctx.beginPath(); ctx.moveTo(0, 333); ctx.lineTo(1000, 333); ctx.stroke();
    ctx.beginPath(); ctx.moveTo(0, 666); ctx.lineTo(1000, 666); ctx.stroke();
    // Vertical arteries
    ctx.beginPath(); ctx.moveTo(250, 0); ctx.lineTo(250, 1000); ctx.stroke();
    ctx.beginPath(); ctx.moveTo(500, 0); ctx.lineTo(500, 666); ctx.stroke();
    ctx.beginPath(); ctx.moveTo(750, 0); ctx.lineTo(770, 333); ctx.stroke();
    // Border roads
    ctx.strokeRect(0, 0, 1000, 1000);
    // Road center dashes on major roads
    ctx.strokeStyle = '#5a6a6a';
    ctx.lineWidth = 1.5;
    ctx.setLineDash([6, 8]);
    ctx.beginPath(); ctx.moveTo(0, 333); ctx.lineTo(1000, 333); ctx.stroke();
    ctx.beginPath(); ctx.moveTo(0, 666); ctx.lineTo(1000, 666); ctx.stroke();
    ctx.beginPath(); ctx.moveTo(250, 0); ctx.lineTo(250, 1000); ctx.stroke();
    ctx.beginPath(); ctx.moveTo(500, 0); ctx.lineTo(500, 666); ctx.stroke();
    ctx.beginPath(); ctx.moveTo(750, 0); ctx.lineTo(770, 333); ctx.stroke();
    ctx.setLineDash([]);

    // ── Map border wall ──
    ctx.strokeStyle = 'rgba(200,50,50,0.5)';
    ctx.lineWidth = 4;
    ctx.strokeRect(0, 0, 1000, 1000);

    // ── Compass Rose ──
    const cx = 50, cy = 50;
    ctx.fillStyle = 'rgba(255,255,255,0.2)';
    ctx.font = 'bold 10px monospace';
    ctx.textAlign = 'center';
    ctx.fillText('N', cx, cy - 14);
    ctx.strokeStyle = 'rgba(255,255,255,0.15)';
    ctx.lineWidth = 1;
    ctx.beginPath(); ctx.moveTo(cx, cy - 8); ctx.lineTo(cx, cy + 8); ctx.stroke();
    ctx.beginPath(); ctx.moveTo(cx - 8, cy); ctx.lineTo(cx + 8, cy); ctx.stroke();
  }

  // ─── Blood Pools ──────────────────────────────────────────────────

  _drawBloodPools(ctx) {
    // Blood pools are spawned by EffectsEngine.spawnBlood and stored here
    // They persist until cleaned up by the game loop
    for (const bp of this._bloodPools) {
      ctx.fillStyle = `rgba(80,0,0,${bp.alpha})`;
      ctx.beginPath();
      ctx.ellipse(bp.x, bp.y, bp.w, bp.h, 0, 0, Math.PI * 2);
      ctx.fill();
    }
  }

  // ─── Player Drawing (Sprite-based) ─────────────────────────────────

  _drawPlayer(ctx, p, alpha) {
    const g = this.game;
    const colors = g.teamColors[p.team] || g.teamColors[0];
    const isMe = p.player_id === g.playerId;
    const isAlive = p.alive;
    const now = performance.now();

    ctx.save();
    ctx.globalAlpha = alpha;

    if (!isAlive) {
      const deadSprite = spriteGen.getEffect('soldier_dead', 0) || spriteGen.getEffect('hit_marker', 0);
      if (deadSprite) {
        ctx.drawImage(deadSprite, p.position[0] - 10, p.position[1] - 10, 20, 20);
      }
      ctx.restore();
      return;
    }

    const px = p.position[0];
    const py = p.position[1];
    const aimAngle = this._getPlayerWeaponAngle(p);

    // ── Ground shadow ──
    ctx.fillStyle = 'rgba(0,0,0,0.12)';
    ctx.beginPath();
    ctx.ellipse(px, py + 10, 12, 4, 0, 0, Math.PI * 2);
    ctx.fill();

    // ── Soldier sprite ──
    const teamId = p.team === 0 ? 'atk' : p.team === 1 ? 'def' : 'spec';
    let dir = 'down';
    const angleDeg = aimAngle * (180 / Math.PI);
    if (angleDeg > -45 && angleDeg <= 45) dir = 'right';
    else if (angleDeg > 45 && angleDeg <= 135) dir = 'down';
    else if (angleDeg > 135 || angleDeg <= -135) dir = 'left';
    else dir = 'up';

    const soldierSprite = spriteGen.getSoldier(teamId, dir);
    if (soldierSprite) {
      ctx.drawImage(soldierSprite, px - 16, py - 24, 32, 48);
    } else {
      // Fallback: colored dot
      ctx.fillStyle = colors.primary || '#888';
      ctx.beginPath();
      ctx.arc(px, py, isMe ? 8 : 6, 0, Math.PI * 2);
      ctx.fill();
    }

    // ── Glow for current player ──
    if (isMe) {
      ctx.strokeStyle = 'rgba(255,255,255,0.2)';
      ctx.lineWidth = 1;
      ctx.beginPath();
      ctx.arc(px, py, 16, 0, Math.PI * 2);
      ctx.stroke();
    }

    // ── Muzzle flash ──
    if (p._lastFireTime && now - p._lastFireTime < 100) {
      const flashAlpha = 1 - (now - p._lastFireTime) / 100;
      const flashFrame = Math.min(2, Math.floor((1 - flashAlpha) * 3));
      const flash = spriteGen.getEffect('muzzle', flashFrame);
      if (flash) {
        ctx.save();
        ctx.translate(px, py);
        ctx.rotate(aimAngle);
        ctx.globalAlpha = flashAlpha * 0.8;
        ctx.drawImage(flash, 10, -10, 20, 20);
        ctx.restore();
      }
    }

    // ── Name tag ──
    ctx.fillStyle = isMe ? '#ffffff' : '#c9d4e3';
    ctx.font = `bold ${isMe ? 11 : 9}px Consolas, monospace`;
    ctx.textAlign = 'center';
    const nameLabel = isMe ? 'YOU' : (p.username || `P${p.player_id}`);
    ctx.fillText(nameLabel, px, py - 28);

    // ── Health bar ──
    const barW = 26, barH = 3;
    const barX = px - barW / 2, barY = py - 26;
    ctx.fillStyle = 'rgba(0,0,0,0.5)';
    ctx.fillRect(barX - 1, barY - 1, barW + 2, barH + 2);
    const hpct = Math.max(0, (p.health || 100) / (p.max_health || 100));
    const hColor = hpct > 0.5 ? '#4caf7d' : hpct > 0.25 ? '#d4a844' : '#e03a3a';
    ctx.fillStyle = hColor;
    ctx.fillRect(barX, barY, barW * hpct, barH);

    // ── Team indicator dot ──
    ctx.fillStyle = colors.primary || '#888';
    ctx.beginPath();
    ctx.arc(px + 14, py - 18, 3, 0, Math.PI * 2);
    ctx.fill();

    ctx.restore();
  }

  // ─── Get Player Weapon Angle ───────────────────────────────────────

  _getPlayerWeaponAngle(p) {
    const g = this.game;
    const me = g._getMyPlayer();
    if (!me) return 0;

    // For the current player, use aim direction
    if (p.player_id === g.playerId && g.aimDirection) {
      return Math.atan2(g.aimDirection.y, g.aimDirection.x);
    }

    // For other players, point toward their nearest enemy or in a default direction
    // Check if they have a target by looking at recent shots
    if (g.state?.shots) {
      for (const shot of g.state.shots) {
        if (shot.ox === p.position[0] && shot.oy === p.position[1]) {
          return Math.atan2(shot.ty - shot.oy, shot.tx - shot.ox);
        }
      }
    }

    // Default: point up (north is up on the map)
    return -Math.PI / 2;
  }

  // ─── Encounter Enemies (Enhanced) ──────────────────────────────────

  _drawEncounterEnemies(ctx) {
    const g = this.game;
    if (!g.state?.encounters || !Array.isArray(g.state.encounters)) return;

    for (const enc of g.state.encounters) {
      if (!enc.enemies || !Array.isArray(enc.enemies)) continue;

      for (const enemy of enc.enemies) {
        if (!enemy.position) continue;
        const x = enemy.position[0], y = enemy.position[1];
        const type = enemy.type || "grunt";
        const alive = enemy.alive !== false;
        const alpha = alive ? 1.0 : 0.25;

        // Frustum culling
        if (g.camera) {
          const screenX = (x - g.camera.x) * g.camera.zoom;
          const screenY = (y - g.camera.y) * g.camera.zoom;
          const margin = 100;
          const cw = g.canvas?.width || 800, ch = g.canvas?.height || 600;
          if (screenX < -margin || screenX > cw + margin || screenY < -margin || screenY > ch + margin) continue;
        }

        ctx.save();
        ctx.globalAlpha = alpha;

        // Color by type
        let bodyColor, accentColor, size;
        switch (type) {
          case "tank":       bodyColor = "#445544"; accentColor = "#88aa44"; size = 24; break;
          case "helicopter": bodyColor = "#446677"; accentColor = "#66aacc"; size = 20; break;
          case "boss":       bodyColor = "#662233"; accentColor = "#ff4477"; size = 28; break;
          case "elite_guard": bodyColor = "#553366"; accentColor = "#aa66dd"; size = 18; break;
          case "heavy":      bodyColor = "#554433"; accentColor = "#cc8844"; size = 16; break;
          case "sniper":     bodyColor = "#335566"; accentColor = "#4488aa"; size = 14; break;
          case "commander":  bodyColor = "#663344"; accentColor = "#dd5588"; size = 16; break;
          default:           bodyColor = "#555566"; accentColor = "#8888aa"; size = 12;
        }

        // Glow for alive enemies
        if (alive) {
          const r = parseInt(accentColor.slice(1,3),16);
          const g2 = parseInt(accentColor.slice(3,5),16);
          const b = parseInt(accentColor.slice(5,7),16);
          ctx.fillStyle = `rgba(${r},${g2},${b},0.12)`;
          ctx.beginPath(); ctx.arc(x, y, size * 2, 0, Math.PI * 2); ctx.fill();
        }

        // Draw enemy using sprites
        let enemySprite = null;
        switch (type) {
          case "tank": enemySprite = spriteGen.getVehicle('tank'); break;
          case "helicopter": enemySprite = spriteGen.getVehicle('helicopter'); break;
          case "boss": enemySprite = spriteGen.getSoldier('def', 'down'); break;
          case "elite_guard": enemySprite = spriteGen.getSoldier('spec', 'down'); break;
          case "heavy": enemySprite = spriteGen.getSoldier('def', 'down'); break;
          case "sniper": enemySprite = spriteGen.getSoldier('def', 'up'); break;
          case "commander": enemySprite = spriteGen.getSoldier('def', 'down'); break;
          default: enemySprite = spriteGen.getSoldier('def', 'down'); // Grunt
        }

        if (enemySprite && spriteGen.ready) {
          ctx.strokeStyle = accentColor;
          ctx.lineWidth = alive ? 2 : 1;
          const s = type === 'tank' || type === 'helicopter' || type === 'boss' ? 32 : 24;
          ctx.drawImage(enemySprite, x - s/2, y - s/2, s, s * 1.4);
          // Enemy type label
          if (alive) {
            ctx.fillStyle = accentColor;
            ctx.font = '7px Consolas, monospace';
            ctx.textAlign = 'center';
            ctx.fillText(type.toUpperCase(), x, y - s * 0.5);
          }
        } else {
          // Fallback: colored geometric shape
          ctx.strokeStyle = accentColor;
          ctx.lineWidth = alive ? 2 : 1;
          switch (type) {
            case "tank": this._drawTank(ctx, x, y, size, bodyColor, accentColor); break;
            case "helicopter": this._drawHelicopter(ctx, x, y, size, bodyColor, accentColor); break;
            case "boss": this._drawBoss(ctx, x, y, size, bodyColor, accentColor); break;
            default:
              ctx.fillStyle = bodyColor;
              ctx.beginPath(); ctx.arc(x, y, size/2, 0, Math.PI * 2); ctx.fill(); ctx.stroke();
          }
        }

        // Health bar for alive enemies
        if (alive && enemy.health !== undefined && enemy.max_health) {
          const hpct = Math.max(0, enemy.health / enemy.max_health);
          const barW = size + 8, barH = 4;
          const barX = x - barW / 2, barY = y - size/2 - 10;
          ctx.fillStyle = "rgba(0,0,0,0.6)";
          ctx.fillRect(barX - 1, barY - 1, barW + 2, barH + 2);
          ctx.fillStyle = hpct > 0.5 ? "#4caf7d" : hpct > 0.25 ? "#d4a844" : "#e03a3a";
          ctx.fillRect(barX, barY, barW * hpct, barH);
        }

        // Phase indicator (alert/combat)
        if (alive && enemy.phase && (enemy.phase === "alert" || enemy.phase === "combat")) {
          ctx.fillStyle = enemy.phase === "combat" ? "rgba(224,58,58,0.6)" : "rgba(212,168,68,0.6)";
          ctx.beginPath(); ctx.arc(x, y - size/2 - 14, 3, 0, Math.PI * 2); ctx.fill();
        }

        ctx.restore();
      }
    }
  }

  // ─── Enemy Shape Helpers ─────────────────────────────────────────

  _drawTank(ctx, x, y, s, body, accent) {
    const h = s / 2;
    ctx.fillStyle = body;
    ctx.fillRect(x - h, y - h * 0.6, s, s * 1.2);
    ctx.strokeRect(x - h, y - h * 0.6, s, s * 1.2);
    // Turret
    ctx.fillStyle = accent;
    ctx.fillRect(x - 4, y - h * 0.3, 8, s * 0.6);
    // Cannon
    ctx.strokeStyle = accent;
    ctx.lineWidth = 4;
    ctx.beginPath(); ctx.moveTo(x + h, y); ctx.lineTo(x + h + 14, y); ctx.stroke();
  }

  _drawHelicopter(ctx, x, y, s, body, accent) {
    const h = s / 2;
    ctx.fillStyle = body;
    ctx.beginPath();
    ctx.moveTo(x, y - h);
    ctx.lineTo(x + h * 1.2, y);
    ctx.lineTo(x, y + h);
    ctx.lineTo(x - h * 1.2, y);
    ctx.closePath(); ctx.fill(); ctx.stroke();
    // Rotor blades
    ctx.strokeStyle = accent;
    ctx.lineWidth = 1.5;
    ctx.setLineDash([3, 4]);
    ctx.beginPath(); ctx.moveTo(x - h * 1.8, y - h * 1.3);
    ctx.lineTo(x + h * 1.8, y - h * 1.3); ctx.stroke();
    ctx.setLineDash([]);
  }

  _drawBoss(ctx, x, y, s, body, accent) {
    const h = s / 2;
    ctx.fillStyle = body;
    ctx.beginPath(); ctx.arc(x, y, h, 0, Math.PI * 2); ctx.fill(); ctx.stroke();
    ctx.strokeStyle = accent;
    ctx.lineWidth = 3;
    for (let i = 0; i < 5; i++) {
      const angle = (i / 5) * Math.PI * 2 - Math.PI / 2;
      ctx.beginPath();
      ctx.moveTo(x + Math.cos(angle) * h * 0.7, y + Math.sin(angle) * h * 0.7);
      ctx.lineTo(x + Math.cos(angle) * h * 1.4, y + Math.sin(angle) * h * 1.4);
      ctx.stroke();
    }
  }

  // ─── Deployable Equipment ──────────────────────────────────────────

  _drawDeployables(ctx) {
    const g = this.game;
    if (!g.deployables || !Array.isArray(g.deployables)) return;

    for (const dep of g.deployables) {
      if (!dep.alive) continue;
      const x = dep.position[0], y = dep.position[1];

      ctx.save();

      switch (dep.type) {
        case "sentry_turret":
          ctx.fillStyle = "#555566";
          ctx.strokeStyle = "#8888aa";
          ctx.lineWidth = 2;
          ctx.beginPath(); ctx.moveTo(x - 8, y + 8); ctx.lineTo(x, y); ctx.lineTo(x + 8, y + 8); ctx.stroke();
          ctx.fillRect(x - 6, y - 6, 12, 10);
          ctx.strokeStyle = "#aaaacc"; ctx.lineWidth = 3;
          ctx.beginPath(); ctx.moveTo(x, y - 6); ctx.lineTo(x, y - 14); ctx.stroke();
          break;
        case "portable_shield":
          ctx.fillStyle = "rgba(40,80,140,0.6)";
          ctx.strokeStyle = "#4488cc";
          ctx.lineWidth = 2;
          ctx.fillRect(x - 16, y - 4, 32, 8);
          ctx.strokeRect(x - 16, y - 4, 32, 8);
          break;
        case "ammo_box":
          ctx.fillStyle = "#665544";
          ctx.strokeStyle = "#aa8844";
          ctx.lineWidth = 2;
          ctx.fillRect(x - 6, y - 6, 12, 12);
          ctx.strokeRect(x - 6, y - 6, 12, 12);
          ctx.strokeStyle = "#d4a844"; ctx.lineWidth = 1;
          ctx.beginPath(); ctx.moveTo(x, y - 4); ctx.lineTo(x, y + 4); ctx.stroke();
          ctx.beginPath(); ctx.moveTo(x - 4, y); ctx.lineTo(x + 4, y); ctx.stroke();
          break;
      }
      ctx.restore();
    }
  }

  // ─── Tactical Zones ────────────────────────────────────────────────

  _drawTacticalZones(ctx) {
    const g = this.game;
    if (!g.tacticalZones || !Array.isArray(g.tacticalZones)) return;
    const now = performance.now();

    for (const zone of g.tacticalZones) {
      const x = zone.position[0], y = zone.position[1], r = zone.radius || 100;
      const pulse = Math.sin(now / 500) * 0.3 + 0.7;

      ctx.save();

      if (zone.type === "gas") {
        const grad = ctx.createRadialGradient(x, y, 0, x, y, r);
        grad.addColorStop(0, `rgba(80,180,40,${0.15 * pulse})`);
        grad.addColorStop(1, 'rgba(80,180,40,0)');
        ctx.fillStyle = grad;
        ctx.beginPath(); ctx.arc(x, y, r, 0, Math.PI * 2); ctx.fill();
        ctx.strokeStyle = `rgba(80,200,40,${0.2 * pulse})`;
        ctx.lineWidth = 2; ctx.setLineDash([6, 10]);
        ctx.beginPath(); ctx.arc(x, y, r, 0, Math.PI * 2); ctx.stroke(); ctx.setLineDash([]);
      }

      if (zone.type === "smoke") {
        const grad = ctx.createRadialGradient(x, y, 0, x, y, r);
        grad.addColorStop(0, `rgba(180,190,200,${0.2 * pulse})`);
        grad.addColorStop(1, 'rgba(160,175,190,0)');
        ctx.fillStyle = grad;
        ctx.beginPath(); ctx.arc(x, y, r, 0, Math.PI * 2); ctx.fill();
      }
      ctx.restore();
    }
  }

  // ─── Explosive Barrels ─────────────────────────────────────────────

  _drawExplosiveBarrels(ctx) {
    const g = this.game;
    if (!g.explosiveBarrels || !Array.isArray(g.explosiveBarrels)) return;

    for (const barrel of g.explosiveBarrels) {
      const x = barrel.position[0], y = barrel.position[1];
      ctx.save();

      if (barrel.exploded) {
        ctx.fillStyle = "rgba(100,60,30,0.3)";
        ctx.beginPath(); ctx.arc(x, y, 10, 0, Math.PI * 2); ctx.fill();
      } else if (barrel.alive) {
        ctx.fillStyle = "#883333";
        ctx.strokeStyle = "#cc4444";
        ctx.lineWidth = 2;
        ctx.fillRect(x - 8, y - 10, 16, 20);
        ctx.strokeRect(x - 8, y - 10, 16, 20);
        ctx.strokeStyle = "#aa3333";
        ctx.lineWidth = 1;
        ctx.beginPath(); ctx.moveTo(x - 8, y - 4); ctx.lineTo(x + 8, y - 4); ctx.stroke();
        ctx.beginPath(); ctx.moveTo(x - 8, y + 4); ctx.lineTo(x + 8, y + 4); ctx.stroke();
      }
      ctx.restore();
    }
  }

  // ─── Vehicle Headlights ───────────────────────────────────────────
  // Renders a cone of light in front of vehicles that have headlights on.

  _drawVehicleHeadlights(ctx) {
    const g = this.game;
    if (!g.vehicleManager) return;

    for (const [, v] of g.vehicleManager.vehicles) {
      if (!v.headlights || v._destroyed || !v.driver) continue;

      const coneLength = 120;
      const coneAngle = 0.5; // ~28 degrees each side
      const lightAngle = v.rotation - Math.PI / 2; // rotation is screen-north relative

      ctx.save();

      // Primary cone (warm white)
      const grad = ctx.createRadialGradient(v.x, v.y, 0, v.x, v.y, coneLength);
      grad.addColorStop(0, 'rgba(255,240,200,0.12)');
      grad.addColorStop(0.5, 'rgba(255,220,180,0.06)');
      grad.addColorStop(1, 'rgba(255,200,150,0)');
      ctx.fillStyle = grad;
      ctx.beginPath();
      ctx.moveTo(v.x, v.y);
      ctx.arc(v.x, v.y, coneLength, lightAngle - coneAngle, lightAngle + coneAngle);
      ctx.closePath();
      ctx.fill();

      // Secondary cone (brighter inner beam)
      const grad2 = ctx.createRadialGradient(v.x, v.y, 0, v.x, v.y, coneLength * 0.6);
      grad2.addColorStop(0, 'rgba(255,255,255,0.15)');
      grad2.addColorStop(1, 'rgba(255,255,255,0)');
      ctx.fillStyle = grad2;
      ctx.beginPath();
      ctx.moveTo(v.x, v.y);
      ctx.arc(v.x, v.y, coneLength * 0.6, lightAngle - coneAngle * 0.5, lightAngle + coneAngle * 0.5);
      ctx.closePath();
      ctx.fill();

      // Left headlight point
      ctx.fillStyle = 'rgba(255,255,220,0.4)';
      ctx.shadowColor = '#ffffdd';
      ctx.shadowBlur = 12;
      ctx.beginPath();
      const hlOff = 8;
      ctx.arc(
        v.x + Math.cos(lightAngle + 0.2) * hlOff,
        v.y + Math.sin(lightAngle + 0.2) * hlOff,
        2, 0, Math.PI * 2
      );
      ctx.arc(
        v.x + Math.cos(lightAngle - 0.2) * hlOff,
        v.y + Math.sin(lightAngle - 0.2) * hlOff,
        2, 0, Math.PI * 2
      );
      ctx.fill();
      ctx.shadowBlur = 0;

      ctx.restore();
    }
  }

  // ─── Vehicle Damage VFX (Smoke + Fire) ────────────────────────────
  // Renders color-coded smoke particles when bodyDamage > 30 and fiery
  // sparks when bodyDamage > 60, directly on drivable vehicles.

  _drawVehicleDamageVFX(ctx) {
    const g = this.game;
    if (!g.vehicleManager) return;

    const now = performance.now();

    for (const [, v] of g.vehicleManager.vehicles) {
      if (v._destroyed || v.isWreck || !v.bodyDamage) continue;
      const dmg = v.bodyDamage;

      // Light smoke at 30%+ damage
      if (dmg > 30) {
        const smokeIntensity = (dmg - 30) / 70; // 0-1
        const pulse = 0.5 + Math.sin(now * 0.003 + v.id.length) * 0.3;

        ctx.save();
        ctx.globalAlpha = smokeIntensity * 0.25 * pulse;

        // Smoke color: gray → dark gray as damage increases
        const gray = Math.round(60 + smokeIntensity * 40);
        ctx.fillStyle = `rgba(${gray},${gray-10},${gray-15},0.2)`;
        ctx.beginPath();
        ctx.arc(v.x + 4, v.y - 12 - smokeIntensity * 6, 6 + smokeIntensity * 8 * pulse, 0, Math.PI * 2);
        ctx.fill();

        ctx.restore();
      }

      // Fire/sparks at 60%+ damage
      if (dmg > 60) {
        const fireIntensity = (dmg - 60) / 40; // 0-1
        const flicker = Math.sin(now * 0.01 + v.x) * 0.3 + 0.7;

        ctx.save();
        ctx.globalAlpha = fireIntensity * 0.6 * flicker;

        // Orange glow
        const glow = ctx.createRadialGradient(v.x, v.y, 0, v.x, v.y, 20 * fireIntensity);
        glow.addColorStop(0, `rgba(255,${Math.round(150 * flicker)},0,${0.3 * fireIntensity * flicker})`);
        glow.addColorStop(0.5, `rgba(255,${Math.round(80 * flicker)},0,${0.1 * fireIntensity})`);
        glow.addColorStop(1, 'rgba(255,0,0,0)');
        ctx.fillStyle = glow;
        ctx.beginPath();
        ctx.arc(v.x, v.y, 20 * fireIntensity, 0, Math.PI * 2);
        ctx.fill();

        // Spark particles (rising)
        ctx.fillStyle = `rgba(255,200,50,${fireIntensity * 0.5 * flicker})`;
        for (let s = 0; s < 3; s++) {
          const offset = (now * 0.005 + s * 2.1) % 6 - 3;
          const sparkY = v.y - 8 + ((now * 0.003 + s * 3.7) % 12) - 6;
          ctx.beginPath();
          ctx.arc(v.x + offset, sparkY, 1.5 + fireIntensity, 0, Math.PI * 2);
          ctx.fill();
        }

        ctx.restore();
      }
    }
  }

  // ─── Police Response Units (Vehicle Models) ───────────────────────
  // Renders police, swat, and military response units as colored vehicle
  // shapes on the world map so players can see them approaching.

  _drawPoliceResponseUnits(ctx) {
    const g = this.game;
    if (!g.wanted || !g.wanted.responseUnits || g.wanted.responseUnits.length === 0) return;

    for (const unit of g.wanted.responseUnits) {
      if (!unit.alive) continue;

      const x = unit.x, y = unit.y;

      // Frustum culling (same as encounter enemies)
      if (g.camera) {
        const sx = (x - g.camera.x) * g.camera.zoom;
        const sy = (y - g.camera.y) * g.camera.zoom;
        const margin = 100;
        const cw = g.canvas?.width || 800, ch = g.canvas?.height || 600;
        if (sx < -margin || sx > cw + margin || sy < -margin || sy > ch + margin) continue;
      }

      ctx.save();

      // Determine color and size based on unit type
      let bodyColor, accentColor, size, shape;
      switch (unit.type) {
        case 'police':
          bodyColor = '#334466'; accentColor = '#5588cc'; size = 12; shape = 'sedan'; break;
        case 'police_heli':
          bodyColor = '#335566'; accentColor = '#66aacc'; size = 16; shape = 'heli'; break;
        case 'swat':
          bodyColor = '#443333'; accentColor = '#cc6666'; size = 14; shape = 'suv'; break;
        case 'military':
          bodyColor = '#445544'; accentColor = '#88aa44'; size = 14; shape = 'jeep'; break;
        case 'attack_heli':
          bodyColor = '#444433'; accentColor = '#cc8844'; size = 18; shape = 'heli'; break;
        default:
          bodyColor = '#555566'; accentColor = '#8888aa'; size = 10; shape = 'sedan';
      }

      // State indicator (spawning → pursuing → attacking → searching)
      const stateColor = unit.state === 'attacking' ? '#e03a3a' :
                         unit.state === 'pursuing' ? '#d4a844' :
                         unit.state === 'searching' ? '#667788' : '#4488dd';

      // Glow
      ctx.fillStyle = `rgba(255,0,0,0.06)`;
      ctx.beginPath(); ctx.arc(x, y, size * 2, 0, Math.PI * 2); ctx.fill();

      // Draw vehicle shape
      ctx.fillStyle = bodyColor;
      ctx.strokeStyle = accentColor;
      ctx.lineWidth = 1.5;

      if (shape === 'heli') {
        // Helicopter shape
        ctx.beginPath();
        ctx.moveTo(x, y - size * 0.6);
        ctx.lineTo(x + size * 0.8, y);
        ctx.lineTo(x, y + size * 0.6);
        ctx.lineTo(x - size * 0.8, y);
        ctx.closePath(); ctx.fill(); ctx.stroke();
        // Rotor
        ctx.strokeStyle = accentColor;
        ctx.lineWidth = 1;
        ctx.setLineDash([2, 3]);
        ctx.beginPath(); ctx.moveTo(x - size * 1.2, y - size * 0.8);
        ctx.lineTo(x + size * 1.2, y - size * 0.8); ctx.stroke();
        ctx.setLineDash([]);
      } else {
        // Vehicle body
        ctx.fillRect(x - size * 0.7, y - size * 0.4, size * 1.4, size * 0.8);
        ctx.strokeRect(x - size * 0.7, y - size * 0.4, size * 1.4, size * 0.8);
        // Roof/windows
        ctx.fillStyle = accentColor + '44';
        ctx.fillRect(x - size * 0.4, y - size * 0.3, size * 0.8, size * 0.6);
      }

      // State dot indicator
      ctx.fillStyle = stateColor;
      ctx.beginPath(); ctx.arc(x, y - size * 0.7, 3, 0, Math.PI * 2); ctx.fill();

      // Type label
      ctx.fillStyle = accentColor;
      ctx.font = '8px Consolas, monospace';
      ctx.textAlign = 'center';
      ctx.fillText(unit.type.toUpperCase(), x, y - size * 1.2);

      ctx.restore();
    }
  }

  // ─── Vehicle Wrecks (Destroyed Hulls) ─────────────────────────────
  // Renders destroyed vehicle wreckage as a burnt-out hull that blocks
  // movement. The wreck persists on the map as a visual debris marker.

  // ─── Police Helicopter Searchlights ──────────────────────────────
  // Renders cone-of-light for police helicopter response units.

  _drawPoliceSearchlights(ctx) {
    const g = this.game;
    if (!g.wanted) return;

    for (const unit of g.wanted.responseUnits) {
      if (!unit.alive || !unit.type.includes('heli')) continue;

      // Only show spotlight when actively pursuing (wanted > 2)
      const isAggressive = g.wanted.level > 2;
      if (!isAggressive && unit.state !== 'attacking') continue;

      const coneLength = 150;
      const coneAngle = 0.35;
      const angle = Math.atan2(g._getMyPlayer()?.position[0] - unit.x || 0,
                               -(g._getMyPlayer()?.position[1] - unit.y || 0));

      ctx.save();
      // Wide ambient light cone
      const grad = ctx.createRadialGradient(unit.x, unit.y, 0, unit.x, unit.y, coneLength);
      grad.addColorStop(0, 'rgba(255,255,220,0.08)');
      grad.addColorStop(0.6, 'rgba(255,255,200,0.04)');
      grad.addColorStop(1, 'rgba(255,255,200,0)');
      ctx.fillStyle = grad;
      ctx.beginPath();
      ctx.moveTo(unit.x, unit.y);
      ctx.arc(unit.x, unit.y, coneLength, angle - coneAngle, angle + coneAngle);
      ctx.closePath();
      ctx.fill();

      // Brighter inner beam
      const grad2 = ctx.createRadialGradient(
        unit.x + Math.cos(angle) * 30, unit.y + Math.sin(angle) * 30, 0,
        unit.x + Math.cos(angle) * 30, unit.y + Math.sin(angle) * 30, coneLength * 0.5
      );
      grad2.addColorStop(0, 'rgba(255,255,255,0.12)');
      grad2.addColorStop(0.5, 'rgba(255,255,220,0.03)');
      grad2.addColorStop(1, 'rgba(255,255,220,0)');
      ctx.fillStyle = grad2;
      ctx.beginPath();
      ctx.moveTo(unit.x + Math.cos(angle) * 20, unit.y + Math.sin(angle) * 20);
      ctx.arc(unit.x + Math.cos(angle) * 20, unit.y + Math.sin(angle) * 20,
              coneLength * 0.5, angle - coneAngle * 0.6, angle + coneAngle * 0.6);
      ctx.closePath();
      ctx.fill();

      // Thin light ray from helicopter to ground
      ctx.strokeStyle = 'rgba(255,255,200,0.06)';
      ctx.lineWidth = 1;
      ctx.setLineDash([4, 8]);
      ctx.beginPath();
      ctx.moveTo(unit.x, unit.y);
      ctx.lineTo(unit.x + Math.cos(angle) * coneLength,
                 unit.y + Math.sin(angle) * coneLength);
      ctx.stroke();
      ctx.setLineDash([]);

      ctx.restore();
    }
  }

  _drawVehicleWrecks(ctx) {
    const g = this.game;
    if (!g.vehicleManager) return;

    for (const [, v] of g.vehicleManager.vehicles) {
      if (!v.isWreck || !v._destroyed) continue;

      const x = v.x, y = v.y;
      const now = performance.now();
      const smokePulse = 0.5 + Math.sin(now * 0.002) * 0.3;

      ctx.save();
      ctx.globalAlpha = 0.8;

      // Burnt-out hull
      const hullColor = '#2a2a2a';
      ctx.fillStyle = hullColor;
      ctx.strokeStyle = '#3a3a3a';
      ctx.lineWidth = 1.5;

      if (v.isTank || v.class === 'tank') {
        // Tank-shaped wreck
        ctx.fillRect(x - 18, y - 12, 36, 24);
        ctx.strokeRect(x - 18, y - 12, 36, 24);
        // Broken turret
        ctx.fillRect(x - 6, y - 8, 12, 16);
      } else if (v.isHelicopter || v.class === 'helicopter') {
        // Helicopter wreck — upside-down
        ctx.fillStyle = '#1a1a1a';
        ctx.beginPath();
        ctx.moveTo(x, y - 6);
        ctx.lineTo(x + 16, y);
        ctx.lineTo(x, y + 6);
        ctx.lineTo(x - 16, y);
        ctx.closePath();
        ctx.fill();
        ctx.stroke();
        // Broken rotor
        ctx.strokeStyle = '#444';
        ctx.lineWidth = 1;
        ctx.setLineDash([2, 3]);
        ctx.beginPath(); ctx.moveTo(x - 20, y - 10); ctx.lineTo(x + 20, y - 10); ctx.stroke();
        ctx.setLineDash([]);
      } else {
        // Standard car wreck
        ctx.fillRect(x - 14, y - 8, 28, 16);
        ctx.strokeRect(x - 14, y - 8, 28, 16);
        // Burnt windows
        ctx.fillStyle = '#111';
        ctx.fillRect(x - 8, y - 6, 16, 12);
      }

      // Thin smoke rising from wreck (deterministic offset, no jitter)
      ctx.globalAlpha = 0.15 * smokePulse;
      ctx.fillStyle = 'rgba(60,60,60,0.15)';
      ctx.beginPath();
      ctx.arc(x + 4, y - 10, 6 + 4 * smokePulse, 0, Math.PI * 2);
      ctx.fill();

      ctx.restore();
    }
  }

  // ─── Map Border ───────────────────────────────────────────────────

  _drawMapBorder(ctx) {
    ctx.strokeStyle = "rgba(255,68,68,0.3)";
    ctx.lineWidth = 2;
    ctx.strokeRect(0, 0, 1000, 1000);
  }

  // ─── Fog Overlay ──────────────────────────────────────────────────

  _drawFog(ctx) {
    const g = this.game;
    for (const f of this._fogParticles) {
      ctx.fillStyle = `rgba(180,190,195,${f.alpha * 0.04})`;
      ctx.beginPath();
      ctx.arc(f.x + Math.sin(performance.now() / 10000 + f.offset) * 20,
             f.y + Math.cos(performance.now() / 12000 + f.offset) * 20,
             f.size, 0, Math.PI * 2);
      ctx.fill();
    }
  }

  // ─── Bullet Trails (Enhanced Tracers) ──────────────────────────────

  _drawBulletTrails(ctx) {
    const g = this.game;
    const now = performance.now();

    ctx.save();
    for (const trail of g.bulletTrails) {
      const age = now - trail.spawnTime;
      const progress = Math.min(age / trail.duration, 1);
      const alpha = 1 - progress;
      if (alpha <= 0) continue;

      const travelProgress = Math.min(age / 100, 1);
      const curX = trail.ox + (trail.tx - trail.ox) * travelProgress;
      const curY = trail.oy + (trail.ty - trail.oy) * travelProgress;

      // ── Outer glow (large dim halo) ──
      ctx.globalAlpha = alpha * 0.15;
      ctx.strokeStyle = trail.color || '#ffaa44';
      ctx.lineWidth = 14;
      ctx.lineCap = 'round';
      ctx.shadowColor = trail.color || '#ffaa44';
      ctx.shadowBlur = 30;
      ctx.beginPath(); ctx.moveTo(trail.ox, trail.oy); ctx.lineTo(curX, curY); ctx.stroke();

      // ── Tracer core (bright white) ──
      ctx.globalAlpha = alpha * 0.9;
      ctx.strokeStyle = '#ffffff';
      ctx.lineWidth = 3;
      ctx.shadowBlur = 0;
      ctx.beginPath(); ctx.moveTo(trail.ox, trail.oy); ctx.lineTo(curX, curY); ctx.stroke();

      // ── Color streak ──
      ctx.globalAlpha = alpha * 0.7;
      ctx.strokeStyle = trail.color || '#ffaa44';
      ctx.lineWidth = 2;
      ctx.beginPath(); ctx.moveTo(trail.ox, trail.oy); ctx.lineTo(curX, curY); ctx.stroke();

      // ── Bullet tip spark (trailing edge brightest) ──
      if (travelProgress < 1) {
        const sparkSize = 5 + (1 - travelProgress) * 8;
        ctx.globalAlpha = alpha * 0.9;
        ctx.fillStyle = trail.color || '#ffaa44';
        ctx.shadowColor = trail.color || '#ffaa44';
        ctx.shadowBlur = 20;
        ctx.beginPath(); ctx.arc(curX, curY, sparkSize, 0, Math.PI * 2); ctx.fill();
        // Bright center
        ctx.fillStyle = '#ffffff';
        ctx.shadowBlur = 10;
        ctx.beginPath(); ctx.arc(curX, curY, sparkSize * 0.4, 0, Math.PI * 2); ctx.fill();
      }

      // ── Hit marker ──
      if (trail.hit && now < trail.spawnTime + 620) {
        const hitAge = Math.max(0, now - (trail.spawnTime + 100));
        const hitAlpha = Math.max(0, 1 - hitAge / 500) * 0.7;
        ctx.globalAlpha = hitAlpha;
        ctx.strokeStyle = trail.color || '#ff4444';
        ctx.lineWidth = 2.5;
        ctx.shadowBlur = 12;
        ctx.shadowColor = trail.color || '#ff4444';
        const crossSize = 7 + (1 - Math.min(hitAge / 500, 1)) * 5;
        ctx.beginPath();
        ctx.moveTo(trail.tx - crossSize, trail.ty - crossSize);
        ctx.lineTo(trail.tx + crossSize, trail.ty + crossSize);
        ctx.moveTo(trail.tx + crossSize, trail.ty - crossSize);
        ctx.lineTo(trail.tx - crossSize, trail.ty + crossSize);
        ctx.stroke();
        // Hit ring
        ctx.strokeStyle = 'rgba(255,255,255,0.3)';
        ctx.lineWidth = 1;
        ctx.beginPath(); ctx.arc(trail.tx, trail.ty, crossSize * 1.5, 0, Math.PI * 2); ctx.stroke();
      }

      // ── Shell casing drop (at origin) ──
      if (travelProgress > 0.1 && travelProgress < 0.2) {
        const casingAge = (age - 10) / 60;
        const casingAlpha = Math.min(1, casingAge * 2) * alpha;
        ctx.globalAlpha = casingAlpha * 0.6;
        ctx.fillStyle = '#aa8844';
        ctx.strokeStyle = '#886622';
        ctx.lineWidth = 0.5;
        const cxOff = 4 + casingAge * 3;
        const cyOff = -2 + casingAge * 6;
        ctx.save();
        ctx.translate(trail.ox + cxOff, trail.oy + cyOff);
        ctx.rotate(casingAge * 8);
        ctx.fillRect(-2, -1.5, 4, 3);
        ctx.strokeRect(-2, -1.5, 4, 3);
        ctx.restore();
      }
    }
    ctx.restore();
  }

  // ─── Fog Generation ───────────────────────────────────────────────

  _generateFog() {
    const fog = [];
    for (let i = 0; i < 20; i++) {
      fog.push({
        x: Math.random() * 1000,
        y: Math.random() * 1000,
        size: 30 + Math.random() * 60,
        alpha: 0.3 + Math.random() * 0.7,
        offset: Math.random() * Math.PI * 2,
      });
    }
    return fog;
  }

}

