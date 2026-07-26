// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — DESTRUCTIBLE ENVIRONMENT SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Rainbow Six Siege-style procedural destruction:
//   — Material types (breachable, semi-breachable, reinforced, unbreakable)
//   — Breakable walls, floors, barricades with real-time damage tracking
//   — Raycast-based destruction calculation on explosions/impacts
//   — Per-surface damage threshold, hole creation, debris particles
//   — Reinforcement system (defenders make walls unbreakable)
//   — Wall penetration for bullets (damage attenuation through materials)
// ═════════════════════════════════════════════════════════════════════

export const SurfaceMaterial = {
  DRYWALL:   { name: 'Drywall',   hp: 80,  penetrable: true,  bulletStop: 0.3, breakable: true,  reinforceable: true },
  WOOD:      { name: 'Wood',      hp: 150, penetrable: true,  bulletStop: 0.5, breakable: true,  reinforceable: true },
  METAL:     { name: 'Metal',     hp: 400, penetrable: false, bulletStop: 0.8, breakable: true,  reinforceable: true },
  CONCRETE:  { name: 'Concrete',  hp: 800, penetrable: false, bulletStop: 0.9, breakable: false, reinforceable: false },
  REINFORCED:{ name: 'Reinforced',hp: 9999,penetrable: false, bulletStop: 1.0, breakable: false, reinforceable: false },
  GLASS:     { name: 'Glass',     hp: 20,  penetrable: true,  bulletStop: 0.0, breakable: true,  reinforceable: false },
  BARRICADE: { name: 'Barricade', hp: 200, penetrable: true,  bulletStop: 0.4, breakable: true,  reinforceable: false },
};

export class DestructibleSurface {
  constructor(config) {
    this.id = config.id || `wall_${Math.random().toString(36).slice(2,8)}`;
    this.x = config.x;
    this.y = config.y;
    this.width = config.width || 80;
    this.height = config.height || 200;
    this.material = typeof config.material === 'string' ? SurfaceMaterial[config.material] : (config.material || SurfaceMaterial.DRYWALL);
    this.maxHp = this.material.hp;
    this.hp = this.maxHp;
    this.reinforced = false;
    this.breached = false; // large enough hole to walk through
    this.holes = [];       // { x, y, radius } — visual holes

    // Wall-specific
    this.isFloor = config.isFloor || false;
    this.isWall = config.isWall !== false;

    // Penetration tracking
    this.penetrations = []; // { x, y, caliber }

    // Adjacency: adjacent surfaces share destruction for realism
    this.adjacentIds = config.adjacentIds || [];

    // Visual state
    this.damageLevel = 0; // 0=pristine, 1=scratched, 2=cracked, 3=hole, 4=dust
  }

  // ─── Take Damage ─────────────────────────────────────────────────

  takeDamage(amount, x, y, caliber = 'bullet') {
    if (this.reinforced) return { destroyed: false, penetrated: false, debris: false };

    const actualDamage = this.material.breakable ? amount : amount * 0.1;
    this.hp -= actualDamage;
    this.hp = Math.max(0, this.hp);

    // Track hit location
    this.penetrations.push({ x, y, caliber, time: performance.now() });

    // Create visual hole
    const holeRadius = caliber === 'explosive' ? 20 + Math.random() * 15 :
                       caliber === 'shotgun' ? 8 + Math.random() * 6 :
                       caliber === 'sniper' ? 6 + Math.random() * 4 : 3 + Math.random() * 3;

    this.holes.push({ x: x - this.x, y: y - this.y, radius: holeRadius });

    // Update damage level
    const hpPct = this.hp / this.maxHp;
    if (hpPct <= 0) {
      this.damageLevel = 4;
      this.breached = this._isLargeEnough(15);
    } else if (hpPct <= 0.25) {
      this.damageLevel = 3;
      this.breached = this._isLargeEnough(10);
    } else if (hpPct <= 0.5) {
      this.damageLevel = 2;
    } else if (hpPct <= 0.75) {
      this.damageLevel = 1;
    }

    // Bullet penetration check
    const penetrated = this.hp <= 0 && this.material.penetrable;

    return {
      destroyed: this.hp <= 0,
      penetrated,
      material: this.material.name,
      holeRadius,
      debris: hpPct <= 0.3,
      damageLevel: this.damageLevel,
    };
  }

  // ─── Reinforce ───────────────────────────────────────────────────

  reinforce() {
    if (!this.material.reinforceable) return false;
    this.reinforced = true;
    this.hp = SurfaceMaterial.REINFORCED.hp;
    this.maxHp = SurfaceMaterial.REINFORCED.hp;
    return true;
  }

  // ─── Breach Check ────────────────────────────────────────────────

  _isLargeEnough(minRadius) {
    if (this.holes.length === 0) return false;

    // Check if holes cluster enough to create a walkable breach
    let totalArea = 0;
    for (const hole of this.holes) {
      totalArea += Math.PI * hole.radius * hole.radius;
    }
    const surfaceArea = this.width * this.height;
    return totalArea / surfaceArea > 0.3 || this.holes.some(h => h.radius >= minRadius);
  }

  // ─── Bullet Penetration Attenuation ─────────────────────────────

  getPenetrationFactor() {
    if (this.reinforced) return 0;
    if (this.hp <= 0) return this.material.bulletStop;
    const hpPct = this.hp / this.maxHp;
    return this.material.bulletStop * (0.5 + hpPct * 0.5);
  }

  // ─── Serialize for Network ──────────────────────────────────────

  toJSON() {
    return {
      id: this.id,
      x: this.x, y: this.y,
      w: this.width, h: this.height,
      material: this.material.name,
      hp: this.hp,
      maxHp: this.maxHp,
      reinforced: this.reinforced,
      breached: this.breached,
      damageLevel: this.damageLevel,
      holes: this.holes.slice(-20), // Last 20 holes for bandwidth
    };
  }
}

// ─── Surface Manager ─────────────────────────────────────────────────

export class DestructionManager {
  constructor() {
    this.surfaces = new Map();   // id → DestructibleSurface
    this.barricades = [];        // wooden barricades on doors/windows
    this.debris = [];            // visual debris particles
    this._nextId = 0;
  }

  // ─── Create Surface ──────────────────────────────────────────────

  createWall(x, y, width, height, material = 'DRYWALL', isFloor = false) {
    const surface = new DestructibleSurface({
      id: `wall_${this._nextId++}`,
      x, y, width, height, material, isFloor, isWall: !isFloor,
    });
    this.surfaces.set(surface.id, surface);
    return surface;
  }

  createBarricade(x, y, width = 60, height = 120) {
    const barr = new DestructibleSurface({
      id: `barr_${this._nextId++}`,
      x, y, width, height, material: 'BARRICADE',
      isWall: true,
    });
    this.barricades.push(barr);
    return barr;
  }

  // ─── Process Impact / Explosion ─────────────────────────────────

  processImpact(x, y, radius, damage, caliber = 'explosive') {
    const results = [];

    for (const [, surface] of this.surfaces) {
      // Check if impact is within surface bounds
      if (x >= surface.x && x <= surface.x + surface.width &&
          y >= surface.y && y <= surface.y + surface.height) {
        const result = surface.takeDamage(damage, x, y, caliber);
        results.push({ surfaceId: surface.id, ...result });

        // Spawn debris
        if (result.debris) {
          for (let i = 0; i < 5; i++) {
            this.debris.push({
              x: x + (Math.random() - 0.5) * 20,
              y: y + (Math.random() - 0.5) * 20,
              vx: (Math.random() - 0.5) * 3,
              vy: -Math.random() * 3 - 1,
              life: 1 + Math.random(),
              size: 2 + Math.random() * 4,
              color: surface.material.name === 'Wood' ? '#8B5E3C' : '#998877',
            });
          }
        }

        // Chain damage to adjacent surfaces
        for (const adjId of surface.adjacentIds) {
          const adj = this.surfaces.get(adjId);
          if (adj && adj.hp > 0) {
            adj.takeDamage(damage * 0.3, x, y, caliber);
          }
        }
      }
    }

    return results;
  }

  // ─── Bullet Penetration ─────────────────────────────────────────

  getWallPenetration(x, y, startX, startY) {
    // Raycast check for wall between shooter and target
    let strongestWall = null;
    let weakestFactor = 1.0;

    for (const [, surface] of this.surfaces) {
      if (surface.reinforced) continue;
      // Simple AABB + line intersection check
      if (this._lineIntersectsRect(startX, startY, x, y, surface)) {
        const factor = surface.getPenetrationFactor();
        if (factor < weakestFactor) {
          weakestFactor = factor;
          strongestWall = surface;
        }
      }
    }

    return { wall: strongestWall, damageMultiplier: 1 - weakestFactor };
  }

  // ─── Line-Rect Intersection Helper ─────────────────────────────

  _lineIntersectsRect(x1, y1, x2, y2, rect) {
    // Simple bounding box check with line
    const minX = Math.min(x1, x2), maxX = Math.max(x1, x2);
    const minY = Math.min(y1, y2), maxY = Math.max(y1, y2);
    return !(maxX < rect.x || minX > rect.x + rect.width ||
             maxY < rect.y || minY > rect.y + rect.height);
  }

  // ─── Reinforce All Nearby ──────────────────────────────────────

  reinforceArea(x, y, radius = 100) {
    const results = [];
    for (const [, surface] of this.surfaces) {
      const dist = Math.sqrt((surface.x - x) ** 2 + (surface.y - y) ** 2);
      if (dist < radius && !surface.reinforced) {
        if (surface.reinforce()) {
          results.push(surface.id);
        }
      }
    }
    return results;
  }

  // ─── Update Debris ─────────────────────────────────────────────

  update(dt) {
    for (let i = this.debris.length - 1; i >= 0; i--) {
      const d = this.debris[i];
      d.x += d.vx;
      d.y += d.vy;
      d.vy += 0.15; // gravity
      d.life -= dt * 0.001;
      if (d.life <= 0) this.debris.splice(i, 1);
    }
  }

  // ─── Render (called from renderer) ─────────────────────────────

  render(ctx) {
    // Draw surfaces
    for (const [, surface] of this.surfaces) {
      ctx.save();

      // Base surface
      switch (surface.damageLevel) {
        case 0: ctx.fillStyle = surface.reinforced ? 'rgba(60,65,80,0.6)' : 'rgba(180,160,140,0.4)'; break;
        case 1: ctx.fillStyle = surface.reinforced ? 'rgba(60,65,80,0.6)' : 'rgba(170,150,130,0.45)'; break;
        case 2: ctx.fillStyle = surface.reinforced ? 'rgba(60,65,80,0.6)' : 'rgba(150,130,110,0.5)'; break;
        case 3: ctx.fillStyle = surface.reinforced ? 'rgba(60,65,80,0.6)' : 'rgba(120,100,80,0.55)'; break;
        case 4: ctx.fillStyle = 'rgba(40,35,30,0.3)'; break;
      }
      ctx.fillRect(surface.x, surface.y, surface.width, surface.height);

      // Border
      if (surface.reinforced) {
        ctx.strokeStyle = 'rgba(100,120,160,0.5)';
        ctx.lineWidth = 3;
        ctx.strokeRect(surface.x, surface.y, surface.width, surface.height);
        // Reinforcement cross-bars
        ctx.strokeStyle = 'rgba(100,120,160,0.3)';
        ctx.lineWidth = 1;
        ctx.beginPath();
        ctx.moveTo(surface.x, surface.y);
        ctx.lineTo(surface.x + surface.width, surface.y + surface.height);
        ctx.moveTo(surface.x + surface.width, surface.y);
        ctx.lineTo(surface.x, surface.y + surface.height);
        ctx.stroke();
      }

      // Holes
      for (const hole of surface.holes) {
        ctx.fillStyle = 'rgba(20,20,20,0.8)';
        ctx.beginPath();
        ctx.arc(surface.x + hole.x, surface.y + hole.y, hole.radius, 0, Math.PI * 2);
        ctx.fill();
        // Edge glow for destroyed area
        ctx.strokeStyle = 'rgba(100,80,60,0.3)';
        ctx.lineWidth = 1;
        ctx.beginPath();
        ctx.arc(surface.x + hole.x, surface.y + hole.y, hole.radius * 1.1, 0, Math.PI * 2);
        ctx.stroke();
      }

      ctx.restore();
    }

    // Draw barricades
    for (const barr of this.barricades) {
      ctx.save();
      const hpPct = barr.hp / barr.maxHp;
      ctx.fillStyle = hpPct > 0.5 ? 'rgba(160,120,80,0.6)' : 'rgba(120,80,50,0.7)';
      ctx.fillRect(barr.x, barr.y, barr.width, barr.height);
      // Barricade planks
      ctx.strokeStyle = 'rgba(100,70,40,0.5)';
      ctx.lineWidth = 1;
      const plankCount = Math.floor(barr.height / 25);
      for (let i = 0; i < plankCount; i++) {
        const py = barr.y + i * (barr.height / plankCount);
        ctx.beginPath();
        ctx.moveTo(barr.x, py);
        ctx.lineTo(barr.x + barr.width, py);
        ctx.stroke();
      }
      // HP indicator
      if (hpPct < 1) {
        ctx.fillStyle = 'rgba(0,0,0,0.6)';
        ctx.fillRect(barr.x, barr.y - 6, barr.width, 4);
        ctx.fillStyle = hpPct > 0.5 ? '#4caf7d' : '#e03a3a';
        ctx.fillRect(barr.x, barr.y - 6, barr.width * hpPct, 4);
      }
      ctx.restore();
    }

    // Draw debris
    for (const d of this.debris) {
      ctx.save();
      ctx.globalAlpha = Math.max(0, d.life);
      ctx.fillStyle = d.color;
      ctx.fillRect(d.x - d.size / 2, d.y - d.size / 2, d.size, d.size);
      ctx.restore();
    }
  }
}
