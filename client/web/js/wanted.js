// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — WANTED / HEAT SYSTEM
// ═════════════════════════════════════════════════════════════════════
// GTA V-style police response escalation:
//   — Wanted levels 1-5 with distinct response fleets
//   — Heat meter that decays when out of sight
//   — Police/NPC response spawning per wanted level
//   — Visual flash/minimap indicators per level
//   — Bribe/corruption to reduce heat
//   — Mission-specific heat suppression
// ═════════════════════════════════════════════════════════════════════

export const WantedLevel = {
  NONE: 0,
  LOW: 1,    // Local police — 1-2 patrol cars
  MEDIUM: 2, // State police — 3-4 cars, light helicopter
  HIGH: 3,   // SWAT — 5-6 cars, APC, helicopter
  EXTREME: 4,// Military — armored vehicles, attack chopper
  MAXIMUM: 5,// National guard — tanks, full air support
};

// ─── Wanted Level Definitions ──────────────────────────────────────

const WANTED_CONFIG = {
  1: {
    label: 'Police Attention',       color: '#ffaa00', icon: '⭐',
    responseTime: 8000,              // ms before first unit arrives
    responseUnits: { police: 2 },     // unit types to spawn
    heatDecayRate: 0.03,            // per frame decay when hidden
    alertRadius: 150,                // radius where NPCs notice you
    radioChance: 0.4,               // chance NPC radios description
    minimapFlash: true,
    sound: 'police_radio_low',
    maxDuration: 120000,             // ms before auto-decay to 0
  },
  2: {
    label: 'Police Chase',           color: '#ff6600', icon: '⭐⭐',
    responseTime: 5000,
    responseUnits: { police: 3, police_heli: 1 },
    heatDecayRate: 0.02,
    alertRadius: 200,
    radioChance: 0.6,
    minimapFlash: true,
    sound: 'police_siren',
    maxDuration: 90000,
  },
  3: {
    label: 'SWAT Response',          color: '#ff3300', icon: '⭐⭐⭐',
    responseTime: 4000,
    responseUnits: { swat: 4, police: 2, police_heli: 1 },
    heatDecayRate: 0.01,
    alertRadius: 250,
    radioChance: 0.8,
    minimapFlash: true,
    sound: 'swat_siren',
    maxDuration: 60000,
    spikeStrips: true,
  },
  4: {
    label: 'Military Intervention',  color: '#ff0000', icon: '⭐⭐⭐⭐',
    responseTime: 3000,
    responseUnits: { military: 3, swat: 2, attack_heli: 1 },
    heatDecayRate: 0.005,
    alertRadius: 350,
    radioChance: 0.95,
    minimapFlash: true,
    sound: 'military_alarm',
    maxDuration: 30000,
    spikeStrips: true,
    roadblocks: true,
  },
  5: {
    label: 'National Guard',         color: '#ff0044', icon: '⭐⭐⭐⭐⭐',
    responseTime: 2000,
    responseUnits: { tank: 1, military: 5, attack_heli: 2 },
    heatDecayRate: 0.002,
    alertRadius: 500,
    radioChance: 1.0,
    minimapFlash: true,
    sound: 'max_alert',
    maxDuration: 45000,
    spikeStrips: true,
    roadblocks: true,
    airStrike: true,
  },
};

// ─── Wanted Controller ─────────────────────────────────────────────

export class WantedController {
  constructor(game) {
    this.game = game;
    this.level = 0;
    this.heat = 0;                  // 0-100 internal heat, determines level
    this.maxHeat = 100;
    this.lastSeenTime = performance.now();
    this.lastCrimeTime = performance.now();
    this.lastLevelUpTime = 0;

    // Crime tracking
    this.recentCrimes = [];         // { type, severity, time, position }
    this.crimeMemory = 30000;       // ms to remember crimes
    this.totalSeverity = 0;

    // Response state
    this.responseUnits = [];        // spawned police/military entities
    this.responseSpawned = 0;
    this.responseTimer = 0;

    // Visual state
    this.flashPhase = 0;
    this.flashIntensity = 0;
    this.borderFlash = 0;

    // Corruption/bribe state
    this.bribeAmount = 0;
    this.bribeTimer = 0;

    // Suppression (missions reduce heat gain)
    this.suppression = 0;           // 0-1 multiplier on heat gain

    // Callbacks
    this.onLevelUp = null;          // called with (newLevel)
    this.onLevelDown = null;        // called with (newLevel)
    this.onResponseSpawn = null;    // called with (unitType, count)
  }

  // ─── Report Crime ────────────────────────────────────────────────

  reportCrime(type, severity, position) {
    if (this.suppression >= 1) return; // fully suppressed (e.g. story mission)

    const crime = {
      type,
      severity: severity * (1 - this.suppression),
      time: performance.now(),
      position: { x: position[0] || position.x, y: position[1] || position.y },
    };
    this.recentCrimes.push(crime);
    this.totalSeverity += crime.severity;

    this.lastCrimeTime = performance.now();
    this._updateHeat(crime.severity);

    // Radio chatter from nearby NPCs
    if (Math.random() < 0.3 + this.level * 0.1) {
      this._spawnRadioChatter(crime);
    }
  }

  // ─── Heat Update ────────────────────────────────────────────────

  _updateHeat(addedHeat) {
    this.heat = Math.min(this.maxHeat, this.heat + addedHeat);
    const newLevel = this._calculateLevel();

    if (newLevel > this.level) {
      this.level = newLevel;
      this.lastLevelUpTime = performance.now();
      this._triggerResponse();
      this._playAlertSound();
      if (this.onLevelUp) this.onLevelUp(newLevel);
    }
  }

  _calculateLevel() {
    if (this.heat >= 90) return 5;
    if (this.heat >= 70) return 4;
    if (this.heat >= 50) return 3;
    if (this.heat >= 25) return 2;
    if (this.heat >= 10) return 1;
    return 0;
  }

  // ─── Crime Severity Table ────────────────────────────────────────

  static getCrimeSeverity(type) {
    const table = {
      murder:           40,
      assault_officer:  35,
      vehicle_theft:    15,
      reckless_driving: 10,
      assault:          12,
      robbery:          20,
      shooting:         25,
      explosion:        30,
      grand_theft_auto: 20,
      trespassing:      5,
      disturbing_peace: 3,
      evading:          15,
      resisting_arrest: 18,
      terrorism:        50, // campaign mission activities
    };
    return table[type] || 5;
  }

  // ─── Response Trigger ────────────────────────────────────────────

  _triggerResponse() {
    const config = WANTED_CONFIG[this.level];
    if (!config) return;

    // Spread spawns over time for dramatic effect
    this.responseTimer = config.responseTime;
    this.responseSpawned = 0;

    // Immediate alert
    this.game.audio.playSiren(config.sound);

    // Spawn initial wave after delay
    setTimeout(() => {
      this._spawnResponseWave();
    }, config.responseTime * 0.5);
  }

  _spawnResponseWave() {
    const config = WANTED_CONFIG[this.level];
    if (!config) return;

    const me = this.game._getMyPlayer();
    if (!me) return;

    // Spawn each unit type
    for (const [unitType, count] of Object.entries(config.responseUnits)) {
      for (let i = 0; i < count; i++) {
        // Calculate spawn position — on roads/edges, outside alert radius
        const angle = Math.random() * Math.PI * 2;
        const dist = 300 + Math.random() * 200;
        const spawnX = me.position[0] + Math.cos(angle) * dist;
        const spawnY = me.position[1] + Math.sin(angle) * dist;

        this.responseUnits.push({
          id: `response_${Date.now()}_${i}`,
          type: unitType,
          x: spawnX,
          y: spawnY,
          targetX: me.position[0],
          targetY: me.position[1],
          speed: unitType === 'tank' ? 30 :
                 unitType.includes('heli') ? 80 : 50,
          hp: unitType === 'tank' ? 3000 :
              unitType.includes('heli') ? 500 : 200,
          alive: true,
          state: 'spawning', // spawning → pursuing → attacking → searching
          detectedPlayer: true,
          pursuitTimer: 0,
          weaponType: unitType === 'police' ? 'pistol' :
                      unitType === 'swat' ? 'assault_rifle' :
                      unitType === 'military' ? 'assault_rifle' : 'cannon',
        });
      }
    }

    if (this.onResponseSpawn) {
      this.onResponseSpawn(config);
    }
  }

  // ─── Update (called each frame) ──────────────────────────────────

  update(dt) {
    const now = performance.now();
    const me = this.game._getMyPlayer();
    if (!me) return;

    // ── Decay old crimes ──
    this.recentCrimes = this.recentCrimes.filter(c => now - c.time < this.crimeMemory);
    this.totalSeverity = this.recentCrimes.reduce((sum, c) => sum + c.severity, 0);

    // ── Heat decay when out of sight ──
    const config = WANTED_CONFIG[this.level];
    if (config && now - this.lastCrimeTime > 10000) {
      // No crime in 10s — start decay
      if (this.level > 0) {
        this.heat = Math.max(0, this.heat - config.heatDecayRate * dt * 0.05);
        const newLevel = this._calculateLevel();
        if (newLevel < this.level) {
          this.level = newLevel;
          if (this.onLevelDown) this.onLevelDown(newLevel);
        }
      }
    }

    // ── Auto-decay after max duration ──
    if (config && now - this.lastCrimeTime > config.maxDuration && this.level > 0) {
      this.heat = Math.max(0, this.heat - 0.5 * dt * 0.05);
      const newLevel = this._calculateLevel();
      if (newLevel < this.level) {
        this.level = newLevel;
        if (this.onLevelDown) this.onLevelDown(newLevel);
      }
    }

    // ── Update response units ──
    for (let i = this.responseUnits.length - 1; i >= 0; i--) {
      const unit = this.responseUnits[i];
      if (!unit.alive) {
        this.responseUnits.splice(i, 1);
        continue;
      }

      // Movement toward player (enhanced pursuit AI)
      const dx = me.position[0] - unit.x;
      const dy = me.position[1] - unit.y;
      const dist = Math.sqrt(dx * dx + dy * dy);

      // ── Aggressive pursuit for wanted > 2 ──
      const isAggressive = this.level > 2;
      const attackRange = isAggressive ? 25 : 15;
      const pursuitRange = isAggressive ? 600 : 300;
      const speedMult = isAggressive ? 1.5 + (this.level - 2) * 0.3 : 1.0;

      if (dist < attackRange) {
        // Close enough — stop and attack
        unit.state = 'attacking';
        unit.pursuitTimer = 0;

        // ── Ramming behavior (wanted > 2, only land vehicles) ──
        if (isAggressive && !unit.type.includes('heli')) {
          // Push toward player slightly (ramming)
          const ramX = (dx / dist) * unit.speed * dt * 0.008;
          const ramY = (dy / dist) * unit.speed * dt * 0.008;
          unit.x += ramX;
          unit.y += ramY;

          // Deal contact damage to player if in vehicle (with 500ms cooldown)
          const playerVehicle = this.game.vehicleManager?.findVehicleForPlayer(this.game.playerId);
          const now = performance.now();
          if (playerVehicle && dist < 10 && (!unit._lastContactDamage || now - unit._lastContactDamage > 500)) {
            playerVehicle.takeDamage(2 * this.level, 'engine');
            unit._lastContactDamage = now;
          }
        }
      } else if (dist < pursuitRange) {
        unit.state = 'pursuing';
        unit.detectedPlayer = true;
        unit.pursuitTimer = (unit.pursuitTimer || 0) + dt;

        // Move toward player with aggression speed boost
        const moveX = (dx / dist) * unit.speed * dt * 0.005 * speedMult;
        const moveY = (dy / dist) * unit.speed * dt * 0.005 * speedMult;
        unit.x += moveX;
        unit.y += moveY;

        // ── Flanking for wanted > 3 ──
        if (this.level > 3 && unit.pursuitTimer > 3000) {
          // Move slightly perpendicular to player for flanking
          const perpX = -dy / dist * unit.speed * dt * 0.002;
          const perpY = dx / dist * unit.speed * dt * 0.002;
          unit.x += perpX;
          unit.y += perpY;
          unit.pursuitTimer = 0; // reset flank timer
        }
      } else if (dist > 500 && isAggressive) {
        // Aggressive units pursue farther
        unit.state = 'pursuing';
        unit.detectedPlayer = true;
        const moveX = (dx / dist) * unit.speed * dt * 0.005 * speedMult;
        const moveY = (dy / dist) * unit.speed * dt * 0.005 * speedMult;
        unit.x += moveX;
        unit.y += moveY;
      } else if (dist > 500) {
        // Player lost them — searching
        unit.state = 'searching';
        unit.detectedPlayer = false;
      }

      // Despawn if too far (cleared area)
      const despawnDist = isAggressive ? 1200 : 800;
      if (dist > despawnDist && unit.state === 'searching') {
        unit.alive = false;
      }
    }

    // ── Visual flash update ──
    if (this.level > 0) {
      this.flashPhase += dt * 0.003;
      this.flashIntensity = 0.3 + Math.sin(this.flashPhase) * 0.2;
      this.borderFlash = Math.abs(Math.sin(this.flashPhase * 2));
    } else {
      this.flashIntensity = Math.max(0, this.flashIntensity - dt * 0.001);
      this.borderFlash = Math.max(0, this.borderFlash - dt * 0.002);
    }
  }

  // ─── Bribe / Corruption ──────────────────────────────────────────

  attemptBribe(amount) {
    if (this.level <= 0) return true; // no heat to bribe

    const required = this.level * 500 + this.heat * 5;
    if (amount >= required) {
      // Success — reduce heat by 2 levels
      this.heat = Math.max(0, this.heat - 40);
      this.level = Math.max(0, this._calculateLevel());
      this.lastCrimeTime = performance.now(); // pause decay
      if (this.onLevelDown) this.onLevelDown(this.level);
      return true;
    }
    return false;
  }

  // ─── Suppression (Mission Mode) ──────────────────────────────────

  setSuppression(value) {
    this.suppression = Math.max(0, Math.min(1, value));
  }

  // ─── Radio Chatter ───────────────────────────────────────────────

  _spawnRadioChatter(crime) {
    // Add contextual police radio message
    const messages = [
      '⚠️ "Suspect spotted — requesting backup"',
      '📡 "All units, suspect last seen moving southeast"',
      '🚔 "Code 3 — pursuing hostile individual"',
      '📻 "Dispatch, we have a %s — sending units"',
      '🔊 "APB — armed and dangerous, approach with caution"',
    ];
    const msg = messages[Math.floor(Math.random() * messages.length)]
      .replace('%s', crime.type.replace(/_/g, ' '));

    // Push to contextual chat if available
    if (this.game.contextualChat) {
      this.game.contextualChat.addSystemMessage(msg);
    }
  }

  // ─── Alert Sound ─────────────────────────────────────────────────

  _playAlertSound() {
    try {
      if (this.game.audio) {
        const sirenTypes = {
          1: 'police_radio_low', 2: 'police_siren',
          3: 'swat_siren', 4: 'military_alarm', 5: 'max_alert',
        };
        this.game.audio.playSiren(sirenTypes[this.level] || 'police_siren');
      }
    } catch (e) { /* audio not available */ }
  }

  // ─── Serialize ──────────────────────────────────────────────────

  getState() {
    return {
      level: this.level,
      heat: this.heat,
      flashIntensity: this.flashIntensity,
      borderFlash: this.borderFlash,
      responseUnits: this.responseUnits.length,
      lastCrimeTime: this.lastCrimeTime,
    };
  }

  // ─── Render HUD Elements ─────────────────────────────────────────

  renderHUD(ctx, w, h) {
    if (this.level <= 0 && this.flashIntensity < 0.05) return;

    // ── Border Flash ──
    if (this.borderFlash > 0.05) {
      const color = WANTED_CONFIG[this.level]?.color || '#ff0000';
      ctx.save();
      ctx.strokeStyle = `rgba(${this._hexToRgb(color)}, ${this.borderFlash * 0.6})`;
      ctx.lineWidth = 4 + this.borderFlash * 6;
      ctx.strokeRect(4, 4, w - 8, h - 8);
      ctx.restore();
    }

    // ── Wanted Stars ──
    if (this.level > 0) {
      const starSize = 18;
      const startX = w / 2 - (this.level * (starSize + 4)) / 2;
      const starY = 40;

      ctx.save();
      for (let i = 0; i < this.level; i++) {
        const sx = startX + i * (starSize + 4);
        const pulse = 0.8 + Math.sin(this.flashPhase + i * 0.5) * 0.2;
        ctx.globalAlpha = pulse;
        ctx.fillStyle = WANTED_CONFIG[this.level]?.color || '#ffaa00';
        ctx.shadowColor = '#ff4400';
        ctx.shadowBlur = 10;
        this._drawStar(ctx, sx, starY, starSize / 2, 5);
        ctx.fill();
        ctx.shadowBlur = 0;
      }
      ctx.restore();
    }

    // ── Wanted Label ──
    if (this.level >= 3) {
      ctx.save();
      ctx.fillStyle = `rgba(255, 50, 50, ${0.5 + Math.sin(this.flashPhase * 2) * 0.3})`;
      ctx.font = 'bold 16px "Orbitron", sans-serif';
      ctx.textAlign = 'center';
      ctx.fillText(`WANTED • LEVEL ${this.level}`, w / 2, 68);
      ctx.restore();
    }

    // ── Response Units on Minimap ──
    // (Rendered separately through minimap system)
  }

  _drawStar(ctx, cx, cy, outerR, points) {
    ctx.beginPath();
    for (let i = 0; i < points * 2; i++) {
      const r = i % 2 === 0 ? outerR : outerR * 0.45;
      const angle = (i * Math.PI) / points - Math.PI / 2;
      const x = cx + Math.cos(angle) * r;
      const y = cy + Math.sin(angle) * r;
      if (i === 0) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
    }
    ctx.closePath();
  }

  _hexToRgb(hex) {
    const c = hex.replace('#', '');
    return `${parseInt(c.substring(0, 2), 16)},${parseInt(c.substring(2, 4), 16)},${parseInt(c.substring(4, 6), 16)}`;
  }
}
