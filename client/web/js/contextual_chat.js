// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — CONTEXTUAL CHAT & ANNOUNCEMENT SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Generates live contextual chat messages based on actual game state:
//   — Kill feed with weapon icons, headshot indication, multi-kills
//   — Squad callouts ("Enemy spotted B site", "Cover me, reloading")
//   — Game state announcements (match start, bomb plant, overtime)
//   — Proximity-aware enemy callouts (directional)
//   — Killstreak announcements
//   — Encounter phase updates (boss health, reinforcements)
// ═════════════════════════════════════════════════════════════════════

export class ContextualChat {
  constructor(game) {
    this.game = game;
    this.messages = [];       // { text, type, time, icon, color, isLocal }
    this.maxMessages = 20;
    this._lastAnnounce = {};
    this._lastKillCount = {};
    this._lastMultiKillTrack = {};
    this._lastMultiKillTime = {};
    this._calloutCooldown = 0;

    // Tracking maps (initialized to prevent lazy init issues)
    this._lastDeathCount = {};
    this._lastEnemyHealth = {};
    this._lastEncounterPhase = {};
    this._lastBossHealth = {};

    // Contextual callout messages by event type
    this.callouts = {
      enemy_spotted: [
        "Enemy spotted! Sector {sector}",
        "Contact! {direction}",
        "Hostile at {sector}, need backup!",
        "Man down! Enemy at {sector}",
      ],
      reloading: [
        "Reloading! Cover me!",
        "Swapping mags!",
        "I'm dry! Need cover!",
      ],
      pushing: [
        "Pushing {sector}!",
        "Moving up! Cover me!",
        "Advancing on {sector}!",
        "Breaching! Stay close!",
      ],
      falling_back: [
        "Falling back!",
        "Retreating! Cover fire!",
        "Backing off! Need cover!",
      ],
      need_help: [
        "Need backup at {sector}!",
        "Help! {sector}!",
        "Requesting support at {sector}!",
        "Taking fire! Need assistance!",
      ],
      enemy_eliminated: [
        "Hostile down! ({weapon})",
        "Target eliminated!",
        "Cleared! ({weapon})",
        "One down!",
      ],
      alert: [
        "Contact! Engaging!",
        "Enemy spotted! Watch your sectors!",
        "Hostile contact! React!",
      ],
    };

    // Sector names for contextual callouts
    this.sectors = [
      "Alpha", "Bravo", "Charlie", "Delta",
      "East Wing", "West Wing", "Courtyard",
      "Rooftop", "Basement", "Perimeter",
      "LZ", "Extract Point", "Bunker",
      "Ridge", "Valley", "Crossroads",
    ];

    // Directional callouts
    this.directions = ["North", "Northeast", "East", "Southeast", "South", "Southwest", "West", "Northwest"];
  }

  // ─── Update (called every tick by game loop) ──────────────────────

  update(dt) {
    if (this._calloutCooldown > 0) {
      this._calloutCooldown -= dt;
    }

    // Process kill feed events from game state
    this._detectKills();
    this._detectMultiKills();
    this._detectEncounterEvents();

    // Clean old messages
    const now = performance.now();
    this.messages = this.messages.filter(m => now - m.time < 8000);
  }

  // ─── Detect Kill Events ──────────────────────────────────────────

  _detectKills() {
    const g = this.game;
    if (!g.state?.players) return;

    const me = g._getMyPlayer();
    if (!me) return;

    for (const [, p] of Object.entries(g.state.players)) {
      if (p.player_id >= 1000000) continue; // skip bots

      const prevKills = this._lastKillCount[p.player_id] || 0;
      if (p.kills > prevKills) {
        // This player got a kill
        const diff = p.kills - prevKills;
        for (let i = 0; i < diff; i++) {
          // Find the victim (who just died)
          const victim = this._findVictim(p.player_id);
          if (victim) {
            const isMe = p.player_id === g.playerId;
            const victimIsMe = victim.player_id === g.playerId;
            const weapon = g.weaponPresets[p.weapon] || g.weaponPresets["pist_glock"];
            const weaponInfo = weapon.name || p.weapon;

            // Build dynamic kill message
            const icons = {
              pistol: "🔫", smg: "⚡", assault_rifle: "🔫", lmg: "🔥",
              shotgun: "💥", sniper: "🎯", rpg: "🚀", dmr: "🎯",
              grenade: "💣", melee: "🔪", flamethrower: "🔥", launcher: "🚀",
            };
            const icon = icons[weapon.type] || "🔫";

            // Check for headshot (health dropped from high to 0 instantly)
            const isHeadshot = victim.health <= 0 && (this._lastEnemyHealth?.[victim.player_id] || 100) > 50;

            // Random weapon-specific flavor
            const flavorText = this._getKillFlavor(weapon.type, isHeadshot);

            const msg = `${isMe ? "★" : ""} ${p.username || "Player"} ${icon} ${victim.username || "Player"}${flavorText ? " • " + flavorText : ""}`;
            const color = isMe ? "#ff6666" : victimIsMe ? "#ff4444" : "#c9d4e3";

            this.addMessage(msg, "kill", icon, color, isMe || victimIsMe);

            // Squad callout for elimination
            if (me.team === p.team && p.player_id !== g.playerId && p.player_id < 1000000) {
              this._squadCallout("enemy_eliminated", { weapon: weaponInfo });
            }

            // Track multikill for this player
            this._lastMultiKillTrack[p.player_id] = (this._lastMultiKillTrack[p.player_id] || 0) + 1;
            this._lastMultiKillTime[p.player_id] = performance.now();
          }
        }
      }
      this._lastKillCount[p.player_id] = p.kills;
    }
  }

  // ─── Find Victim ─────────────────────────────────────────────────

  _findVictim(killerId) {
    const g = this.game;
    if (!g.state?.players) return null;

    for (const [, p] of Object.entries(g.state.players)) {
      if (p.player_id === killerId) continue;
      const prev = this._lastKillCount[p.player_id] || 0;
      const prevDeaths = this._lastDeathCount?.[p.player_id] || 0;
      if (p.deaths > prevDeaths) {
        if (!this._lastDeathCount) this._lastDeathCount = {};
        this._lastDeathCount[p.player_id] = p.deaths;
        return p;
      }
      if (!this._lastDeathCount) this._lastDeathCount = {};
      this._lastDeathCount[p.player_id] = p.deaths || 0;
    }
    return null;
  }

  // ─── Multi-Kill Detection ────────────────────────────────────────

  _detectMultiKills() {
    const now = performance.now();
    for (const [playerId, kills] of Object.entries(this._lastMultiKillTrack)) {
      if (kills >= 2 && now - (this._lastMultiKillTime[playerId] || 0) < 4000) {
        // Player has gotten 2+ kills within 4 seconds
        const labels = ["", "DOUBLE KILL", "TRIPLE KILL", "QUAD KILL", "PENTA KILL", "LEGENDARY"];
        const label = labels[Math.min(kills, 5)];
        const colors = ["", "#ffdd44", "#ff8800", "#ff3300", "#ff00ff", "#ff0000"];

        const g = this.game;
        const me = g._getMyPlayer();
        if (me && parseInt(playerId) === g.playerId) {
          this.addMessage(`🔥 ${label}!`, "multikill", "🔥", colors[Math.min(kills, 5)], true);
          // Clear multikill track for this player after announcement
          if (kills >= 6) {
            this._lastMultiKillTrack[playerId] = 0;
          }
        } else {
          // Enemy multikill
          const killer = g.state?.players?.[playerId];
          if (killer) {
            this.addMessage(
              `⚠ ${killer.username || "Enemy"} ${label}!`,
              "multikill", "⚠", colors[Math.min(kills, 5)], false
            );
          }
        }
      }
    }
  }

  // ─── Encounter Event Detection ───────────────────────────────────

  _detectEncounterEvents() {
    const g = this.game;
    if (!g.state?.encounters) return;

    for (const enc of g.state.encounters) {
      if (!enc.enemies) continue;

      // Phase transitions
      if (enc.phase && enc.phase !== this._lastEncounterPhase?.[enc.id]) {
        const prevPhase = this._lastEncounterPhase?.[enc.id] || "";
        this._lastEncounterPhase = this._lastEncounterPhase || {};
        this._lastEncounterPhase[enc.id] = enc.phase;

        // Only announce transitions
        if (prevPhase !== "" && enc.phase !== prevPhase) {
          const phaseText = this._getPhaseAnnouncement(enc.phase);
          if (phaseText) {
            this.addMessage(`⚠ ${phaseText}`, "encounter", "⚠", "#ff4444", true);
          }
        }
      }

      // Boss health thresholds
      for (const enemy of enc.enemies) {
        if (!enemy.alive) continue;
        const hpct = enemy.health / enemy.max_health;
        const prevPct = this._lastBossHealth?.[enemy.id] || 1;

        if (hpct <= 0.75 && prevPct > 0.75) {
          this.addMessage(`🛡 ${enemy.name || "Boss"} health at 75%`, "encounter", "🛡", "#ffaa00", true);
        } else if (hpct <= 0.5 && prevPct > 0.5) {
          this.addMessage(`🔥 ${enemy.name || "Boss"} is half health! Push!`, "encounter", "🔥", "#ff6600", true);
        } else if (hpct <= 0.25 && prevPct > 0.25) {
          this.addMessage(`💀 ${enemy.name || "Boss"} is almost down! Finish it!`, "encounter", "💀", "#ff2200", true);
        } else if (hpct <= 0.1 && prevPct > 0.1) {
          this.addMessage(`⚡ ${enemy.name || "Boss"} is ONE SHOT!`, "encounter", "⚡", "#ff0000", true);
        }

        this._lastBossHealth = this._lastBossHealth || {};
        this._lastBossHealth[enemy.id] = hpct;
      }
    }
  }

  // ─── Phase Announcements ─────────────────────────────────────────

  _getPhaseAnnouncement(phase) {
    switch (phase) {
      case "patrol": return "Patrol phase — stay stealthy";
      case "sighting": return "Suspicious activity detected!";
      case "alarm": return "🚨 ALARM! Reinforcements incoming!";
      case "combat": return "🔴 COMBAT — All units engage!";
      case "resolved": return "✅ Area secure. Well done.";
      default: return `Phase: ${phase}`;
    }
  }

  // ─── Kill Flavor Text ────────────────────────────────────────────

  _getKillFlavor(weaponType, headshot) {
    if (headshot) return "HEADSHOT";
    switch (weaponType) {
      case "sniper":   return "One shot, one kill";
      case "shotgun":  return "Devastating";
      case "smg":      return "Close quarters";
      case "rpg":      return "Explosive!";
      case "launcher": return "Direct hit!";
      case "melee":    return "Knife kill!";
      case "grenade":  return "Frag out!";
      case "flamethrower": return "Burned!";
      case "lmg":      return "Suppressive fire";
      default:         return "";
    }
  }

  // ─── Squad Callout ───────────────────────────────────────────────

  _squadCallout(type, vars = {}) {
    if (this._calloutCooldown > 0) return;
    const callouts = this.callouts[type];
    if (!callouts) return;

    const g = this.game;
    const me = g._getMyPlayer();
    if (!me) return;

    // Determine sector from player position
    const sector = this._getSector(me.position[0], me.position[1]);

    // Determine direction from movement/aim
    const dir = this._getDirection(g.aimDirection);

    // Pick a random callout
    const templates = callouts;
    const template = templates[Math.floor(Math.random() * templates.length)];

    let text = template
      .replace("{sector}", sector)
      .replace("{direction}", dir)
      .replace("{weapon}", vars.weapon || "");

    this.addMessage(`📡 ${text}`, "callout", "📡", "#4a9eff", true);
    this._calloutCooldown = 3000; // 3s between squad callouts
  }

  // ─── Get Sector from Position ────────────────────────────────────

  _getSector(x, y) {
    // Divide 1000x1000 map into sectors
    const gridX = Math.min(3, Math.floor(x / 333));
    const gridY = Math.min(3, Math.floor(y / 333));
    const idx = gridY * 4 + gridX;
    if (idx < this.sectors.length) {
      return this.sectors[idx];
    }
    return "Unknown";
  }

  // ─── Get Direction from Vector ───────────────────────────────────

  _getDirection(vec) {
    if (!vec) return "";
    const angle = Math.atan2(vec.y, vec.x) * (180 / Math.PI);
    const idx = Math.round(((angle + 90 + 360) % 360) / 45) % 8;
    return this.directions[idx] || "";
  }

  // ─── Add Message ─────────────────────────────────────────────────

  addMessage(text, type, icon, color, isLocal = false) {
    this.messages.push({
      text,
      type,       // "kill", "callout", "encounter", "multikill", "alert"
      icon,       // emoji icon
      color,      // text color
      isLocal,    // true if this directly involves the local player
      time: performance.now(),
    });

    if (this.messages.length > this.maxMessages) {
      this.messages.shift();
    }
  }

  // ─── Render Chat Messages (on HUD) ───────────────────────────────

  render(ctx, w, h) {
    const now = performance.now();
    const active = this.messages.filter(m => now - m.time < 6000);
    if (active.length === 0) return;

    // Align to bottom-right of HUD
    const startX = w - 320;
    let startY = h - 40;

    ctx.textAlign = "left";
    ctx.textBaseline = "bottom";

    // Show from newest to oldest
    for (let i = active.length - 1; i >= 0; i--) {
      const m = active[i];
      const age = (now - m.time) / 1000;
      const alpha = Math.min(1, Math.max(0, 1 - age / 6));
      if (alpha <= 0) continue;

      const opacity = Math.min(1, alpha * 1.5);

      ctx.save();
      ctx.globalAlpha = opacity;

      // Message background card
      ctx.fillStyle = `rgba(0,0,0,${0.4 + (m.isLocal ? 0.1 : 0)})`;
      const textWidth = ctx.measureText(`${m.icon || ""} ${m.text}`).width + 16;
      ctx.fillRect(startX - 8, startY - 20, Math.min(textWidth, 310), 20);

      // Left accent bar for kills
      if (m.type === "kill") {
        ctx.fillStyle = m.isLocal ? "#ff4444" : "#4a9eff";
        ctx.fillRect(startX - 8, startY - 20, 3, 20);
      }

      // Icon
      ctx.font = "11px monospace";
      ctx.fillText(m.icon || "", startX, startY);

      // Text
      const iconWidth = ctx.measureText(m.icon || "").width;
      ctx.fillStyle = m.color || "#c9d4e3";
      ctx.font = `bold ${m.isLocal ? 11 : 10}px Share Tech Mono, monospace`;
      ctx.fillText(m.text, startX + iconWidth + 4, startY);

      // Special styling for multikill
      if (m.type === "multikill") {
        ctx.shadowColor = m.color;
        ctx.shadowBlur = 8;
        ctx.fillText(m.text, startX + iconWidth + 4, startY);
        ctx.shadowBlur = 0;
      }

      ctx.restore();
      startY -= 22;
    }
  }
}
