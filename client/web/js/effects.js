// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — PARTICLE & EFFECTS ENGINE
// ═════════════════════════════════════════════════════════════════════
// Manages all visual effects:
//   — Screen shake (weapon fire, explosions, damage taken)
//   — Blood spatter (hit effects on enemies)
//   — Debris/rock chips (bullet impacts on environment)
//   — Explosion fireballs + shockwaves
//   — Damage numbers floating above hit targets
//   — Smoke trails (from rockets, grenade arcs)
//   — Muzzle flash (handled by WeaponSprites)
//   — Hit confirmation cross
//   — Kill confirmation (large center-text popup)
// ═════════════════════════════════════════════════════════════════════

export class EffectsEngine {
  constructor(game) {
    this.game = game;
    this.particles = [];
    this.screenShake = { x: 0, y: 0, intensity: 0, decay: 0.92 };
    this.popups = [];       // floating damage numbers
    this.centerPopups = []; // kill confirm, headshot, multikill
    this.explosions = [];
    this.bulletImpacts = []; // wall/ground hit sparks
    this._lastImpactTime = 0;

    // Phase 6: Performance cap — max particles to prevent canvas lag
    this._MAX_PARTICLES = 600;
    this._MAX_EXPLOSIONS = 20;
    this._MAX_POPUPS = 30;
    this._MAX_IMPACTS = 20;
  }

  // ─── Update (called every tick) ──────────────────────────────────

  update(dt) {
    // Decay screen shake
    if (this.screenShake.intensity > 0.01) {
      this.screenShake.x = (Math.random() - 0.5) * this.screenShake.intensity * 20;
      this.screenShake.y = (Math.random() - 0.5) * this.screenShake.intensity * 20;
      this.screenShake.intensity *= this.screenShake.decay;
    } else {
      this.screenShake.x = 0;
      this.screenShake.y = 0;
      this.screenShake.intensity = 0;
    }

    // Update particles
    for (let i = this.particles.length - 1; i >= 0; i--) {
      const p = this.particles[i];
      p.x += p.vx * dt;
      p.y += p.vy * dt;
      p.vy += (p.gravity || 0.0005) * dt; // gravity
      p.life -= dt * 0.001;
      if (p.life <= 0) {
        this.particles.splice(i, 1);
      }
    }

    // Update explosions
    for (let i = this.explosions.length - 1; i >= 0; i--) {
      const e = this.explosions[i];
      e.life -= dt * 0.001;
      e.radius += dt * 0.003;
      if (e.life <= 0) {
        this.explosions.splice(i, 1);
      }
    }

    // Update bullet impacts
    for (let i = this.bulletImpacts.length - 1; i >= 0; i--) {
      const bi = this.bulletImpacts[i];
      bi.life -= dt * 0.001;
      if (bi.life <= 0) {
        this.bulletImpacts.splice(i, 1);
      }
    }

    // Update popups
    for (let i = this.popups.length - 1; i >= 0; i--) {
      const p = this.popups[i];
      p.y -= dt * 0.03; // float upward
      p.life -= dt * 0.001;
      if (p.life <= 0) {
        this.popups.splice(i, 1);
      }
    }

    // Update center popups
    for (let i = this.centerPopups.length - 1; i >= 0; i--) {
      const cp = this.centerPopups[i];
      cp.life -= dt * 0.001;
      cp.scale = Math.min(1, cp.scale + dt * 0.005);
      if (cp.life <= 0) {
        this.centerPopups.splice(i, 1);
      }
    }

    // Enforce performance cap
    this._enforceCap();
  }

  // ─── Screen Shake Triggers ───────────────────────────────────────

  shake(intensity) {
    this.screenShake.intensity = Math.max(this.screenShake.intensity, intensity);
  }

  shakeFire() {
    this.shake(2);
  }

  shakeHit() {
    this.shake(5);
  }

  shakeExplosion() {
    this.shake(15);
  }

  // ─── Enforce particle cap ────────────────────────────────────────

  _enforceCap() {
    if (this.particles.length > this._MAX_PARTICLES) {
      this.particles.splice(0, this.particles.length - this._MAX_PARTICLES);
    }
    if (this.explosions.length > this._MAX_EXPLOSIONS) {
      this.explosions.splice(0, this.explosions.length - this._MAX_EXPLOSIONS);
    }
    if (this.popups.length > this._MAX_POPUPS) {
      this.popups.splice(0, this.popups.length - this._MAX_POPUPS);
    }
    if (this.bulletImpacts.length > this._MAX_IMPACTS) {
      this.bulletImpacts.splice(0, this.bulletImpacts.length - this._MAX_IMPACTS);
    }
  }

  // ─── Blood Spatter ───────────────────────────────────────────────

  spawnBlood(x, y, count = 8) {
    const colors = ["#cc2222", "#dd3333", "#aa1111", "#bb2222", "#ff4444"];
    for (let i = 0; i < count; i++) {
      const angle = Math.random() * Math.PI * 2;
      const speed = 0.05 + Math.random() * 0.15;
      this.particles.push({
        x, y,
        vx: Math.cos(angle) * speed,
        vy: Math.sin(angle) * speed - 0.08,
        size: 1 + Math.random() * 2.5,
        color: colors[Math.floor(Math.random() * colors.length)],
        life: 0.6 + Math.random() * 0.8,
        gravity: 0.001,
        type: "blood",
      });
    }
    // Pool of blood on ground
    this.particles.push({
      x: x + (Math.random() - 0.5) * 5,
      y: y + (Math.random() - 0.5) * 5,
      vx: 0, vy: 0,
      size: 4 + Math.random() * 6,
      color: "#660000",
      life: 3 + Math.random() * 2,
      gravity: 0,
      type: "blood_pool",
    });
  }

  // ─── Bullet Impact (wall/ground sparks) ──────────────────────────

  spawnBulletImpact(x, y, isHit = false) {
    if (performance.now() - this._lastImpactTime < 30) return; // throttle
    this._lastImpactTime = performance.now();

    // Impact spark particles
    const sparkColors = ["#ffdd88", "#ffcc44", "#ffaa33", "#ffffff"];
    for (let i = 0; i < 4; i++) {
      const angle = Math.random() * Math.PI * 2;
      const speed = 0.1 + Math.random() * 0.2;
      this.particles.push({
        x, y,
        vx: Math.cos(angle) * speed,
        vy: Math.sin(angle) * speed - 0.05,
        size: 0.5 + Math.random() * 1.5,
        color: sparkColors[Math.floor(Math.random() * sparkColors.length)],
        life: 0.15 + Math.random() * 0.2,
        gravity: 0.005,
        type: "spark",
      });
    }

    // Concrete/rock chip
    const chipColors = ["#887766", "#998877", "#776655"];
    for (let i = 0; i < 3; i++) {
      const angle = Math.PI * (0.5 + Math.random() * 0.5);
      const speed = 0.03 + Math.random() * 0.08;
      this.particles.push({
        x, y,
        vx: Math.cos(angle) * speed * (isHit ? 2 : 1),
        vy: Math.sin(angle) * speed,
        size: 1 + Math.random() * 2,
        color: chipColors[Math.floor(Math.random() * chipColors.length)],
        life: 0.5 + Math.random() * 0.5,
        gravity: 0.003,
        type: "debris",
      });
    }

    // Impact flash
    this.bulletImpacts.push({
      x, y,
      radius: isHit ? 6 : 3,
      life: 0.15,
      hit: isHit,
    });
  }

  // ─── Explosion ───────────────────────────────────────────────────

  spawnExplosion(x, y, radius = 60, damage = 100) {
    this.shakeExplosion();

    // Fireball core
    this.explosions.push({
      x, y,
      radius: 10,
      maxRadius: radius,
      life: 0.8,
      type: "explosion_core",
    });

    // Shockwave ring
    this.explosions.push({
      x, y,
      radius: 5,
      maxRadius: radius * 2,
      life: 0.5,
      type: "shockwave",
    });

    // Fire particles
    for (let i = 0; i < 20; i++) {
      const angle = Math.random() * Math.PI * 2;
      const speed = 0.1 + Math.random() * 0.25;
      const fireColors = ["#ff4400", "#ff6600", "#ffaa00", "#ff2200", "#ffee00"];
      this.particles.push({
        x, y,
        vx: Math.cos(angle) * speed,
        vy: Math.sin(angle) * speed - 0.1,
        size: 3 + Math.random() * 6,
        color: fireColors[Math.floor(Math.random() * fireColors.length)],
        life: 0.6 + Math.random() * 0.8,
        gravity: 0.002,
        type: "fire",
      });
    }

    // Smoke cloud
    for (let i = 0; i < 12; i++) {
      const angle = Math.random() * Math.PI * 2;
      const speed = 0.05 + Math.random() * 0.1;
      this.particles.push({
        x, y,
        vx: Math.cos(angle) * speed,
        vy: Math.sin(angle) * speed - 0.06,
        size: 8 + Math.random() * 12,
        color: `rgba(60,60,60,${0.3 + Math.random() * 0.3})`,
        life: 1.5 + Math.random() * 1.5,
        gravity: -0.001, // rises
        type: "smoke",
      });
    }

    // Debris chunks
    for (let i = 0; i < 8; i++) {
      const angle = Math.PI * (0.3 + Math.random() * 0.4);
      const speed = 0.08 + Math.random() * 0.15;
      this.particles.push({
        x, y,
        vx: Math.cos(angle) * speed * (Math.random() > 0.5 ? 1 : -1),
        vy: Math.sin(angle) * speed,
        size: 2 + Math.random() * 4,
        color: "#665544",
        life: 0.8 + Math.random() * 1.2,
        gravity: 0.005,
        type: "debris",
      });
    }
  }

  // ─── Damage Number ───────────────────────────────────────────────

  spawnDamageNumber(x, y, damage, isHeadshot = false, isCrit = false) {
    this.popups.push({
      x, y,
      text: String(damage),
      color: isHeadshot ? "#ffaa00" : isCrit ? "#ff4444" : "#ffffff",
      fontSize: isHeadshot ? 22 : isCrit ? 18 : 14,
      life: 1.2,
      scale: 1,
    });
  }

  // ─── Center Popups ───────────────────────────────────────────────

  spawnKillConfirm(killerName, victimName, weaponName) {
    this.centerPopups.push({
      text: `${killerName} eliminated ${victimName}`,
      subtext: weaponName,
      color: "#ff4444",
      life: 2.5,
      scale: 0,
    });
  }

  spawnHeadshot() {
    this.centerPopups.push({
      text: "HEADSHOT",
      subtext: "+50 bonus",
      color: "#ffaa00",
      life: 1.8,
      scale: 0,
    });
  }

  spawnMultiKill(count) {
    const labels = ["", "DOUBLE KILL", "TRIPLE KILL", "QUAD KILL", "PENTA KILL"];
    const label = labels[Math.min(count, 5)] || "LEGENDARY";
    const colors = ["#fff", "#ffaa00", "#ff6600", "#ff2200", "#ff00ff"];
    this.centerPopups.push({
      text: label,
      subtext: `${count}x multikill`,
      color: colors[Math.min(count - 1, 4)],
      life: 2.0,
      scale: 0,
    });
  }

  // ─── Rocket/Grenade Trail ────────────────────────────────────────

  // ─── Vehicle Smoke (from body damage) ────────────────────────────

  spawnVehicleSmoke(x, y, intensity = 1, altitude = 0) {
    // For helicopters: smoke trails at altitude
    if (altitude > 0) {
      for (let i = 0; i < intensity * 3; i++) {
        this.particles.push({
          x: x + (Math.random() - 0.5) * 20,
          y: y + (Math.random() - 0.5) * 20,
          vx: (Math.random() - 0.5) * 0.02,
          vy: (Math.random() - 0.5) * 0.02 - 0.08,
          size: 6 + Math.random() * 10,
          color: `rgba(80,80,80,${0.3 + Math.random() * 0.3})`,
          life: 1.5 + Math.random() * 1.5,
          gravity: -0.002,
          type: "smoke",
        });
      }
      return;
    }

    // Ground vehicle: gray smoke rising from engine bay
    for (let i = 0; i < intensity * 4; i++) {
      const offsetX = (Math.random() - 0.5) * 24;
      const offsetY = (Math.random() - 0.5) * 12 - 8;
      this.particles.push({
        x: x + offsetX,
        y: y + offsetY,
        vx: (Math.random() - 0.5) * 0.04,
        vy: -0.04 - Math.random() * 0.06,
        size: 4 + Math.random() * 8,
        color: `rgba(60,60,60,${0.2 + Math.random() * 0.4})`,
        life: 1.0 + Math.random() * 2.0,
        gravity: -0.001,
        type: "smoke",
      });
    }
  }

  // ─── Vehicle Fire (heavy damage) ─────────────────────────────────

  spawnVehicleFire(x, y, intensity = 1) {
    // Orange/red fire particles rising from vehicle
    const fireColors = ["#ff4400", "#ff6600", "#ffaa00", "#ff3300", "#ffee00"];
    for (let i = 0; i < intensity * 6; i++) {
      const offsetX = (Math.random() - 0.5) * 30;
      const offsetY = (Math.random() - 0.5) * 20;
      this.particles.push({
        x: x + offsetX,
        y: y + offsetY,
        vx: (Math.random() - 0.5) * 0.06,
        vy: -0.06 - Math.random() * 0.1,
        size: 3 + Math.random() * 7,
        color: fireColors[Math.floor(Math.random() * fireColors.length)],
        life: 0.5 + Math.random() * 1.0,
        gravity: 0.001,
        type: "fire",
      });
    }

    // Extra black smoke on fire
    for (let i = 0; i < intensity * 3; i++) {
      this.particles.push({
        x: x + (Math.random() - 0.5) * 20,
        y: y + (Math.random() - 0.5) * 15 - 10,
        vx: (Math.random() - 0.5) * 0.03,
        vy: -0.08 - Math.random() * 0.08,
        size: 8 + Math.random() * 12,
        color: `rgba(20,20,20,${0.4 + Math.random() * 0.4})`,
        life: 1.0 + Math.random() * 2.0,
        gravity: -0.003,
        type: "smoke",
      });
    }
  }

  spawnTrail(x, y, targetX, targetY) {
    const dx = targetX - x;
    const dy = targetY - y;
    const dist = Math.sqrt(dx * dx + dy * dy);
    const steps = Math.min(Math.floor(dist / 10), 30);
    for (let i = 0; i < steps; i++) {
      const t = i / steps;
      this.particles.push({
        x: x + dx * t + (Math.random() - 0.5) * 5,
        y: y + dy * t + (Math.random() - 0.5) * 5,
        vx: (Math.random() - 0.5) * 0.02,
        vy: (Math.random() - 0.5) * 0.02 - 0.02,
        size: 2 + Math.random() * 3,
        color: "rgba(200,200,200,0.5)",
        life: 0.4 + Math.random() * 0.3,
        gravity: 0,
        type: "trail_smoke",
      });
    }
  }

  // ─── Render Effects ──────────────────────────────────────────────

  render(ctx, cam) {
    const g = this.game;
    const shake = this.screenShake;

    // Apply screen shake to canvas transform
    if (shake.intensity > 0.01) {
      ctx.save();
      ctx.translate(shake.x, shake.y);
    }

    // ── Render bullet impacts (world space) ──
    for (const bi of this.bulletImpacts) {
      const alpha = Math.max(0, bi.life / 0.15);
      const size = bi.radius * (1 + (1 - alpha) * 2);
      ctx.save();
      ctx.globalAlpha = alpha;
      if (bi.hit) {
        // Hit marker cross
        ctx.strokeStyle = "#ff4444";
        ctx.lineWidth = 2;
        ctx.beginPath();
        ctx.moveTo(bi.x - size, bi.y - size);
        ctx.lineTo(bi.x + size, bi.y + size);
        ctx.moveTo(bi.x + size, bi.y - size);
        ctx.lineTo(bi.x - size, bi.y + size);
        ctx.stroke();
        // Outer glow ring
        ctx.strokeStyle = `rgba(255,68,68,${alpha * 0.3})`;
        ctx.lineWidth = 1;
        ctx.beginPath(); ctx.arc(bi.x, bi.y, size * 2, 0, Math.PI * 2); ctx.stroke();
      } else {
        // Spark flash
        ctx.fillStyle = "#ffdd88";
        ctx.beginPath(); ctx.arc(bi.x, bi.y, size * 0.5, 0, Math.PI * 2); ctx.fill();
      }
      ctx.restore();
    }

    // ── Render particles (world space) ──
    for (const p of this.particles) {
      const alpha = p.life;
      ctx.save();
      ctx.globalAlpha = Math.max(0, alpha);

      if (p.type === "blood" || p.type === "blood_pool") {
        // Blood splatter
        ctx.fillStyle = p.color;
        ctx.beginPath();
        if (p.type === "blood_pool") {
          ctx.ellipse(p.x, p.y, p.size, p.size * 0.5, 0, 0, Math.PI * 2);
        } else {
          ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2);
        }
        ctx.fill();
      } else if (p.type === "spark") {
        // Bright spark
        ctx.fillStyle = p.color;
        ctx.beginPath(); ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2); ctx.fill();
        // Glow
        ctx.fillStyle = `rgba(255,200,100,${alpha * 0.3})`;
        ctx.beginPath(); ctx.arc(p.x, p.y, p.size * 2, 0, Math.PI * 2); ctx.fill();
      } else if (p.type === "fire") {
        // Fire particle with glow
        ctx.shadowColor = p.color;
        ctx.shadowBlur = 10;
        ctx.fillStyle = p.color;
        ctx.beginPath(); ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2); ctx.fill();
        ctx.shadowBlur = 0;
      } else if (p.type === "smoke") {
        // Smoke puff
        ctx.fillStyle = p.color;
        ctx.beginPath(); ctx.arc(p.x, p.y, p.size * (1 + (1 - alpha)), 0, Math.PI * 2); ctx.fill();
      } else if (p.type === "trail_smoke") {
        ctx.fillStyle = p.color;
        ctx.beginPath(); ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2); ctx.fill();
      } else {
        // Generic debris
        ctx.fillStyle = p.color;
        ctx.fillRect(p.x - p.size / 2, p.y - p.size / 2, p.size, p.size);
      }

      ctx.restore();
    }

    // ── Render explosions ──
    for (const e of this.explosions) {
      const alpha = Math.max(0, e.life / (e.type === "shockwave" ? 0.5 : 0.8));
      const r = e.radius * (1 + (1 - alpha) * 0.5);
      const maxR = e.maxRadius || r;

      ctx.save();
      ctx.globalAlpha = alpha;

      if (e.type === "explosion_core") {
        // Fireball
        const grad = ctx.createRadialGradient(e.x, e.y, 0, e.x, e.y, r);
        grad.addColorStop(0, `rgba(255,255,200,${0.9 * alpha})`);
        grad.addColorStop(0.3, `rgba(255,200,100,${0.7 * alpha})`);
        grad.addColorStop(0.6, `rgba(255,100,50,${0.4 * alpha})`);
        grad.addColorStop(1, `rgba(200,50,0,0)`);
        ctx.fillStyle = grad;
        ctx.beginPath(); ctx.arc(e.x, e.y, r, 0, Math.PI * 2); ctx.fill();

        // Inner bright core
        ctx.fillStyle = `rgba(255,255,255,${0.5 * alpha})`;
        ctx.beginPath(); ctx.arc(e.x, e.y, r * 0.3, 0, Math.PI * 2); ctx.fill();
      } else if (e.type === "shockwave") {
        // Expanding ring
        ctx.strokeStyle = `rgba(255,255,255,${0.3 * alpha})`;
        ctx.lineWidth = 2;
        ctx.beginPath(); ctx.arc(e.x, e.y, r * 2, 0, Math.PI * 2); ctx.stroke();

        ctx.strokeStyle = `rgba(255,200,100,${0.15 * alpha})`;
        ctx.lineWidth = 4;
        ctx.beginPath(); ctx.arc(e.x, e.y, r * 1.5, 0, Math.PI * 2); ctx.stroke();
      }

      ctx.restore();
    }

    // Restore from screen shake
    if (shake.intensity > 0.01) {
      ctx.restore();
    }

    // ── Render damage number popups ──
    for (const p of this.popups) {
      const alpha = Math.max(0, p.life);
      ctx.save();
      ctx.globalAlpha = alpha;
      ctx.fillStyle = p.color;
      ctx.font = `bold ${p.fontSize}px Share Tech Mono, monospace`;
      ctx.textAlign = "center";
      ctx.shadowColor = "rgba(0,0,0,0.5)";
      ctx.shadowBlur = 4;
      ctx.fillText(p.text, p.x, p.y);
      ctx.shadowBlur = 0;
      ctx.restore();
    }

    // ── Render center popups ──
    const w = g.canvas.width;
    const h = g.canvas.height;
    for (const cp of this.centerPopups) {
      const alpha = Math.min(1, cp.life * 2);
      const scale = cp.scale;
      ctx.save();
      ctx.globalAlpha = alpha;
      ctx.translate(w / 2, h / 2 - 60);
      ctx.scale(scale, scale);
      ctx.fillStyle = cp.color;
      ctx.font = `bold 28px Orbitron, monospace`;
      ctx.textAlign = "center";
      ctx.shadowColor = cp.color;
      ctx.shadowBlur = 20;
      ctx.fillText(cp.text, 0, 0);
      ctx.shadowBlur = 0;
      if (cp.subtext) {
        ctx.fillStyle = "rgba(200,212,227,0.6)";
        ctx.font = "12px Share Tech Mono, monospace";
        ctx.fillText(cp.subtext, 0, 22);
      }
      ctx.restore();
    }
  }
}
