// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — HUD OVERLAY
// ═════════════════════════════════════════════════════════════════════
// All HUD overlay rendering: crosshair, minimap, health bar, weapon
// info, kill feed, reload bar, scoreboard, death cam, damage flash.
// Receives the GameClient instance for full state access via this.game.
// ═════════════════════════════════════════════════════════════════════

export class HUD {
  constructor(game) {
    this.game = game;
    this._radarAngle = 0;
  }

  // ─── Render All HUD ────────────────────────────────────────────────

  render(ctx, w, h) {
    this._drawTacticalCompass(ctx, w, h);
    this._drawCrosshair(ctx, w, h);
    this._drawMinimap(ctx, w, h);
    this._drawHealthBar(ctx, w, h);
    this._drawWeaponHUD(ctx, w, h);
    this._drawKillFeed(ctx, w, h);

    if (this.game.reloading) this._drawReloadBar(ctx, w, h);
    if (this.game.showScoreboard) this._drawScoreboard(ctx, w, h);

    this._drawKillstreakHUD(ctx, w, h);
    this._drawEncounterWarning(ctx, w, h);
    this._drawHitIndicator(ctx, w, h);
    this._drawDeathCam(ctx, w, h);
    this._drawLowHealthWarning(ctx, w, h);
    this._drawDamageFlash(ctx, w, h);
    this._drawWeaponSlots(ctx, w, h);
    this._drawTacticalThrow(ctx, w, h);
    this._drawVehicleHUD(ctx, w, h);
    this._drawProximityAlerts(ctx, w, h);
    this._drawEquipmentHUD(ctx, w, h);
    this._drawMovementStateIndicators(ctx, w, h);
    this._drawOperatorAbilityCooldown(ctx, w, h);
    this._drawWeaponWheel(ctx, w, h);
    this._drawGarageMenu(ctx, w, h);
    this._drawGarageUpgradePanel(ctx, w, h);
    this._drawGaragePrompt(ctx, w, h);
    this._drawFuelGauge(ctx, w, h);
    this._drawRepairPrompt(ctx, w, h);

    // Status line
    if (this.game.state) {
      ctx.fillStyle = "rgba(200,212,227,0.3)";
      ctx.font = "9px Share Tech Mono, monospace";
      ctx.textAlign = "left";

      const ms = this.game.movementState || {};
      let statusStr = `TICK ${this.game.state.tick || 0}  ${this.game.controlMode === 'relative' ? 'TWIN' : 'ABS'}`;
      if (ms.gyroEnabled) statusStr += '  GYRO';
      if (ms.reverseGyro) statusStr += ' REV';
      if (ms.sliding) statusStr += ' SLIDE';
      if (ms.proning) statusStr += ' PRONE';
      ctx.fillText(statusStr, 10, h - 8);
    }
  }

  // ─── Crosshair ────────────────────────────────────────────────────

  _drawCrosshair(ctx, w, h) {
    const g = this.game;
    const cx = w / 2, cy = h / 2, size = 12, gap = 4;

    if (g.controlMode === 'relative') {
      ctx.strokeStyle = "rgba(255,255,255,0.5)"; ctx.lineWidth = 1.5;
      ctx.beginPath(); ctx.arc(cx, cy, size, 0, Math.PI * 2); ctx.stroke();
      ctx.fillStyle = "rgba(255,255,255,0.6)";
      ctx.beginPath(); ctx.arc(cx, cy, 2, 0, Math.PI * 2); ctx.fill();
      ctx.strokeStyle = "rgba(255,200,50,0.6)"; ctx.lineWidth = 2;
      ctx.beginPath(); ctx.moveTo(cx, cy - size + 2); ctx.lineTo(cx, cy - size - 4); ctx.stroke();
    } else {
      ctx.strokeStyle = "rgba(255,255,255,0.8)"; ctx.lineWidth = 2;
      ctx.beginPath(); ctx.moveTo(cx, cy - size); ctx.lineTo(cx, cy - gap); ctx.stroke();
      ctx.beginPath(); ctx.moveTo(cx, cy + gap); ctx.lineTo(cx, cy + size); ctx.stroke();
      ctx.beginPath(); ctx.moveTo(cx - size, cy); ctx.lineTo(cx - gap, cy); ctx.stroke();
      ctx.beginPath(); ctx.moveTo(cx + gap, cy); ctx.lineTo(cx + size, cy); ctx.stroke();
      ctx.fillStyle = "rgba(255,255,255,0.5)";
      ctx.beginPath(); ctx.arc(cx, cy, 1.5, 0, Math.PI * 2); ctx.fill();
    }

    ctx.fillStyle = "rgba(200,212,227,0.2)"; ctx.font = "8px Consolas, monospace"; ctx.textAlign = "center";
    ctx.fillText(g.controlMode === 'relative' ? '[C] TWIN-STICK' : '[C] ABSOLUTE', cx, cy + size + 16);
  }

  // ─── Minimap ──────────────────────────────────────────────────────

  _drawMinimap(ctx, w, h) {
    const g = this.game;
    const mmSize = g.miniMapZoomed ? 250 : 160;
    const mmX = w - mmSize - 12, mmY = 12;
    const scale = mmSize / 1000;

    // ── Holographic minimap background ──
    ctx.fillStyle = "rgba(0,10,20,0.75)";
    ctx.fillRect(mmX, mmY, mmSize, mmSize);

    // Glow border
    ctx.shadowColor = "rgba(74,158,255,0.15)";
    ctx.shadowBlur = 12;
    ctx.strokeStyle = "rgba(74,158,255,0.2)"; ctx.lineWidth = 1;
    ctx.strokeRect(mmX, mmY, mmSize, mmSize);
    ctx.shadowBlur = 0;

    // ── Grid lines (tactical) ──
    ctx.strokeStyle = "rgba(74,158,255,0.04)"; ctx.lineWidth = 0.5;
    for (let i = 0; i < 4; i++) {
      const p = mmSize / 4 * (i + 1);
      ctx.beginPath(); ctx.moveTo(mmX + p, mmY); ctx.lineTo(mmX + p, mmY + mmSize); ctx.stroke();
      ctx.beginPath(); ctx.moveTo(mmX, mmY + p); ctx.lineTo(mmX + mmSize, mmY + p); ctx.stroke();
    }

    // ── Radar sweep ──
    this._radarAngle += 0.015;
    if (this._radarAngle > Math.PI * 2) this._radarAngle -= Math.PI * 2;

    const sweepCenterX = mmX + mmSize / 2;
    const sweepCenterY = mmY + mmSize / 2;

    ctx.save();
    ctx.translate(sweepCenterX, sweepCenterY);
    ctx.rotate(this._radarAngle);

    // Sweep gradient
    const sweepGrad = ctx.createRadialGradient(0, 0, 0, 0, 0, mmSize * 0.7);
    sweepGrad.addColorStop(0, 'rgba(74,158,255,0)')
    sweepGrad.addColorStop(0.7, 'rgba(74,158,255,0)')
    sweepGrad.addColorStop(0.95, 'rgba(74,158,255,0.06)')
    sweepGrad.addColorStop(1, 'rgba(74,158,255,0)')
    ctx.fillStyle = sweepGrad;
    ctx.beginPath();
    ctx.moveTo(0, 0);
    ctx.arc(0, 0, mmSize * 0.7, -0.1, 0.6);
    ctx.closePath();
    ctx.fill();

    // Sweep line
    ctx.strokeStyle = 'rgba(74,158,255,0.12)';
    ctx.lineWidth = 1;
    ctx.beginPath(); ctx.moveTo(0, 0); ctx.lineTo(mmSize * 0.7, 0); ctx.stroke();

    ctx.restore();

    // ── Map center (your position) ──
    ctx.fillStyle = "rgba(74,158,255,0.05)";
    ctx.beginPath(); ctx.arc(sweepCenterX, sweepCenterY, 3, 0, Math.PI * 2); ctx.fill();

    // ── Encounter enemies ──
    if (g.state?.encounters && Array.isArray(g.state.encounters)) {
      for (const enc of g.state.encounters) {
        if (!enc.enemies) continue;
        for (const enemy of enc.enemies) {
          if (!enemy.alive || !enemy.position) continue;
          const ex = mmX + enemy.position[0] * scale;
          const ey = mmY + enemy.position[1] * scale;
          const etype = enemy.type || "grunt";
          let eColor, eSize;
          switch (etype) {
            case "tank":       eColor = "#88aa44"; eSize = 6; break;
            case "helicopter": eColor = "#66aacc"; eSize = 7; break;
            case "boss":       eColor = "#ff4477"; eSize = 8; break;
            case "elite_guard": eColor = "#aa66dd"; eSize = 4; break;
            default:           eColor = "#ff6644"; eSize = 3;
          }
          ctx.shadowColor = eColor;
          ctx.shadowBlur = 4;
          ctx.fillStyle = eColor;
          ctx.strokeStyle = "rgba(0,0,0,0.5)";
          ctx.lineWidth = 1;
          ctx.beginPath(); ctx.arc(ex, ey, eSize, 0, Math.PI * 2); ctx.fill(); ctx.stroke();
          ctx.shadowBlur = 0;
        }
      }
    }

    // ── Players ──
    if (g.state?.players) {
      for (const [, p] of Object.entries(g.state.players)) {
        if (!p.alive) continue;
        const colors = g.teamColors[p.team] || g.teamColors[0];
        const isMe = p.player_id === g.playerId;
        ctx.fillStyle = isMe ? "#ffffff" : colors.primary;
        const dotSize = isMe ? 4 : 3;
        ctx.beginPath(); ctx.arc(mmX + p.position[0] * scale, mmY + p.position[1] * scale, dotSize, 0, Math.PI * 2); ctx.fill();
        if (isMe || g.miniMapZoomed) {
          ctx.fillStyle = isMe ? "#ffffff" : "rgba(200,212,227,0.6)"; ctx.font = "7px Consolas, monospace"; ctx.textAlign = "center";
          ctx.fillText(isMe ? "YOU" : (p.username || ""), mmX + p.position[0] * scale, mmY + p.position[1] * scale - dotSize - 2);
        }
      }
    }

    // ── Gas Station Markers ──
    if (g.world?.poiList) {
      for (const poi of g.world.poiList) {
        if (poi.type !== 'gas_station') continue;
        if (!poi.discovered) continue;
        // Divide by 12 to convert world coords (12000-scale) to game coords (1000-scale)
        const gx = mmX + (poi.x / 12) * scale;
        const gy = mmY + (poi.y / 12) * scale;
        if (gx < mmX || gx > mmX + mmSize || gy < mmY || gy > mmY + mmSize) continue;
        const pulse = 0.6 + Math.sin(performance.now() * 0.003 + poi.id.length) * 0.4;
        ctx.globalAlpha = pulse;
        ctx.font = '14px serif';
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.fillText('⛽', gx, gy);
        ctx.globalAlpha = 1;
      }
    }

    // ── Border and label ──
    ctx.strokeStyle = "rgba(74,158,255,0.15)"; ctx.lineWidth = 1;
    ctx.strokeRect(mmX, mmY, mmSize, mmSize);
    ctx.fillStyle = "rgba(200,212,227,0.3)"; ctx.font = "7px Share Tech Mono, monospace"; ctx.textAlign = "left";
    ctx.fillText(g.miniMapZoomed ? "TACMAP [M]" : "RADAR [M]", mmX + 4, mmY + 10);
  }

  // ─── Health Bar ───────────────────────────────────────────────────

  _drawHealthBar(ctx, w, h) {
    const g = this.game;
    const me = g._getMyPlayer();
    if (!me) return;

    const barW = 220, barH = 18, barX = 12, barY = h - barH - 60;
    const hpct = me.health / me.max_health;
    const isCritical = hpct <= 0.25;
    const isLow = hpct <= 0.5 && !isCritical;

    // ── Dynamic glow behind health bar ──
    const now = performance.now();
    const pulse = Math.sin(now / (isCritical ? 300 : 600)) * 0.15 + 0.85;

    ctx.shadowColor = isCritical ? 'rgba(224,58,58,0.4)' : isLow ? 'rgba(212,168,68,0.2)' : 'transparent';
    ctx.shadowBlur = isCritical ? 20 + pulse * 10 : isLow ? 10 : 0;
    ctx.fillStyle = "rgba(0,0,0,0.7)";
    ctx.fillRect(barX - 4, barY - 4, barW + 8, barH + 8);
    ctx.shadowBlur = 0;

    // ── HP color with dynamic pulse ──
    const hColor = hpct > 0.5 ? "#4caf7d" : hpct > 0.25 ? "#d4a844" : "#e03a3a";

    // Background
    const grad = ctx.createLinearGradient(barX, barY, barX, barY + barH);
    grad.addColorStop(0, 'rgba(20,30,50,0.8)');
    grad.addColorStop(1, 'rgba(10,15,25,0.8)');
    ctx.fillStyle = grad;
    ctx.fillRect(barX, barY, barW, barH);

    // Health bar with animated shimmer
    const hpGrad = ctx.createLinearGradient(barX, barY, barX, barY + barH);
    hpGrad.addColorStop(0, hColor);
    hpGrad.addColorStop(0.5, isCritical ? `rgba(255,${Math.round(50 + pulse * 50)},50,0.9)` : hColor);
    hpGrad.addColorStop(1, isCritical ? '#aa0000' : hColor);
    ctx.fillStyle = hpGrad;
    ctx.fillRect(barX, barY, barW * hpct * pulse, barH);

    // Shimmer line
    ctx.fillStyle = `rgba(255,255,255,${0.05 + (isCritical ? pulse * 0.1 : 0)})`;
    ctx.fillRect(barX, barY, barW * hpct, 2);

    // ── Health text ──
    ctx.shadowColor = isCritical ? 'rgba(224,58,58,0.5)' : 'transparent';
    ctx.shadowBlur = isCritical ? 10 + pulse * 5 : 0;
    ctx.fillStyle = isCritical ? '#ff4444' : '#ffffff';
    ctx.font = `bold ${isCritical ? 12 : 11}px Consolas, monospace`;
    ctx.textAlign = "center";
    ctx.fillText(`${me.health}/${me.max_health || me.maxHealth} ♥`, barX + barW / 2, barY + 13);
    ctx.shadowBlur = 0;

    // ── Shield bar ──
    const maxShield = me.max_shield || me.maxShield || 0;
    if (me.shield > 0 && maxShield > 0) {
      const shieldY = barY + barH + 5;
      ctx.fillStyle = "rgba(0,0,0,0.5)";
      ctx.fillRect(barX - 2, shieldY - 1, barW + 4, 6);
      const shGrad = ctx.createLinearGradient(barX, shieldY, barX + barW, shieldY);
      shGrad.addColorStop(0, '#4488dd');
      shGrad.addColorStop(1, '#66aaff');
      ctx.fillStyle = shGrad;
      ctx.fillRect(barX, shieldY, barW * (me.shield / maxShield), 4);
    }

    // ── Player name + K/D ──
    ctx.fillStyle = "#c9d4e3"; ctx.font = "9px Share Tech Mono, monospace"; ctx.textAlign = "left";
    ctx.fillText(`${me.username || "YOU"}`, barX, barY - 8);
    ctx.textAlign = "right";
    ctx.fillStyle = isCritical ? '#ff4444' : '#667788';
    ctx.fillText(`${me.kills}K / ${me.deaths}D`, barX + barW, barY - 8);

    // ── Critical warning text ──
    if (isCritical) {
      ctx.textAlign = 'left';
      ctx.fillStyle = `rgba(255,${Math.round(40 + pulse * 80)},40,${0.5 + pulse * 0.4})`;
      ctx.font = `bold ${9 + pulse * 2}px Consolas, monospace`;
      ctx.fillText('⚠ CRITICAL', barX + 8, barY + 40);
    }
  }

  // ─── Weapon HUD ───────────────────────────────────────────────────

  _drawWeaponHUD(ctx, w, h) {
    const g = this.game;
    const me = g._getMyPlayer();
    if (!me) return;

    let wp = g.modifiedWeaponStats || g.weaponPresets[me.weapon];
    if (!wp) return;

    const hasMods = !!g.modifiedWeaponStats && !!g.attachmentStats;
    const panelX = 12, panelY = h - 38, panelW = hasMods ? 280 : 240;
    ctx.fillStyle = "rgba(0,0,0,0.6)"; ctx.fillRect(panelX - 4, panelY - 4, panelW + 8, 36);

    const baseWp = g.weaponPresets[me.weapon] || wp;
    const icon = this._weaponIcon(baseWp.type || "assault_rifle");
    const name = wp.name || baseWp.name || me.weapon;
    ctx.fillStyle = "#ffffff"; ctx.font = "bold 12px Consolas, monospace"; ctx.textAlign = "left";
    ctx.fillText(`${icon} ${name}${hasMods ? ' \u2699' : ''}`, panelX, panelY + 14);

    let damage = wp.damage || baseWp.damage;
    let range = wp.range || baseWp.range;
    let acc = wp.accuracy || baseWp.accuracy || 0;
    let rpm = wp.fire_rate || baseWp.fireRate || 600;

    ctx.fillStyle = "#8899aa"; ctx.font = "9px Consolas, monospace";
    ctx.fillText(`DMG:${damage}  |  RNG:${range}  |  ACC:${Math.round(acc * 100)}%  |  RPM:${rpm}`, panelX, panelY + 28);

    ctx.textAlign = "right"; ctx.fillStyle = "#d4a844";
    const magText = (wp.mag_size || baseWp.magSize || 30) > 0 ? `[${wp.mag_size || baseWp.magSize || 30}]` : "\u221e";
    ctx.fillText(magText, panelX + panelW, panelY + 14);

    if (hasMods && g.attachmentStats) {
      ctx.fillStyle = "rgba(200,212,227,0.4)"; ctx.font = "8px Consolas, monospace"; ctx.textAlign = "left";
      ctx.fillText("MODS ACTIVE", panelX, panelY + 40);
    }
  }

  _weaponIcon(type) {
    const icons = { pistol: "🔫", smg: "🔫", assault_rifle: "🔫", shotgun: "💥", sniper: "🎯", rpg: "🚀", melee: "🔪" };
    return icons[type] || "🔫";
  }

  // ─── Reload Bar ────────────────────────────────────────────────────

  _drawReloadBar(ctx, w, h) {
    const g = this.game;
    const barW = 120, barH = 6, barX = w / 2 - barW / 2, barY = h / 2 + 40;
    ctx.fillStyle = "rgba(0,0,0,0.7)"; ctx.fillRect(barX - 2, barY - 2, barW + 4, barH + 4);
    ctx.fillStyle = "#d4a844"; ctx.fillRect(barX, barY, barW * g.reloadProgress, barH);
    ctx.fillStyle = "#ffffff"; ctx.font = "9px Consolas, monospace"; ctx.textAlign = "center";
    ctx.fillText("RELOADING", w / 2, barY - 6);
  }

  // ─── Kill Feed ─────────────────────────────────────────────────────

  _drawKillFeed(ctx, w, h) {
    const g = this.game;
    if (g.killFeed.length === 0) return;

    const startX = 12;
    let startY = h - 130;
    ctx.textAlign = "left";

    for (let i = g.killFeed.length - 1; i >= 0; i--) {
      const entry = g.killFeed[i];
      const age = (performance.now() - entry.time) / 1000;
      const alpha = Math.max(0, 1 - age / 5);
      if (alpha <= 0) continue;

      ctx.globalAlpha = alpha;

      // ── Holographic card background ──
      ctx.fillStyle = "rgba(10,14,24,0.7)";
      const cardW = Math.min(280, ctx.measureText(`${entry.killer} ${entry.icon} ${entry.victim}`).width + 20);
      ctx.fillRect(startX - 4, startY - 2, cardW, 20);
      ctx.strokeStyle = `rgba(255,255,255,${0.03 + alpha * 0.05})`;
      ctx.lineWidth = 0.5;
      ctx.strokeRect(startX - 4, startY - 2, cardW, 20);

      // Left accent bar
      ctx.fillStyle = entry.isMe ? '#e0563a' : '#4a9eff';
      ctx.fillRect(startX - 4, startY - 2, 3, 20);

      // ── Kill text ──
      ctx.fillStyle = entry.isMe ? '#ff6666' : '#ff4a4a';
      ctx.font = "bold 10px Share Tech Mono, monospace";
      ctx.fillText(entry.killer, startX + 6, startY + 13);

      ctx.fillStyle = "#ffffff";
      const killerW = ctx.measureText(entry.killer).width;
      ctx.fillText(` ${entry.icon || '🔫'} `, startX + killerW + 6, startY + 13);

      ctx.fillStyle = entry.victimIsMe ? '#ff6666' : '#8899aa';
      const iconW = ctx.measureText(` ${entry.icon || '🔫'} `).width;
      ctx.fillText(entry.victim, startX + killerW + iconW + 6, startY + 13);

      // ── Headshot indicator ──
      if (entry.headshot) {
        ctx.fillStyle = `rgba(255,200,50,${alpha * 0.7})`;
        ctx.font = "8px Consolas, monospace";
        ctx.fillText('🎯 HEADSHOT', startX + cardW - 4, startY + 12);
      }

      startY -= 24;
    }
    ctx.globalAlpha = 1;
  }

  // ─── Scoreboard ──────────────────────────────────────────────────

  _drawScoreboard(ctx, w, h) {
    const g = this.game;
    ctx.fillStyle = "rgba(0,0,0,0.82)"; ctx.fillRect(0, 0, w, h);

    const boardW = 520, boardH = 360, boardX = w / 2 - boardW / 2, boardY = h / 2 - boardH / 2;

    // ── Premium glass panel ──
    ctx.fillStyle = "rgba(10,14,24,0.88)";
    ctx.strokeStyle = "rgba(255,255,255,0.06)";
    ctx.lineWidth = 1;
    ctx.fillRect(boardX, boardY, boardW, boardH);
    ctx.strokeRect(boardX, boardY, boardW, boardH);

    // Top accent line
    const grad = ctx.createLinearGradient(boardX, boardY, boardX + boardW, boardY);
    grad.addColorStop(0, 'rgba(224,86,58,0.3)');
    grad.addColorStop(0.5, 'rgba(74,158,255,0.3)');
    grad.addColorStop(1, 'rgba(224,86,58,0.3)');
    ctx.fillStyle = grad;
    ctx.fillRect(boardX, boardY, boardW, 2);

    ctx.shadowColor = 'rgba(224,86,58,0.3)';
    ctx.shadowBlur = 10;
    ctx.fillStyle = "#e0563a"; ctx.font = "bold 14px Orbitron, monospace"; ctx.textAlign = "center";
    ctx.fillText("SCOREBOARD", w / 2, boardY + 30);
    ctx.shadowBlur = 0;

    // ── Column headers ──
    ctx.fillStyle = "rgba(200,212,227,0.4)"; ctx.font = "9px Orbitron, monospace";
    ctx.textAlign = "left";
    ctx.fillText("OPERATIVE", boardX + 20, boardY + 55);
    ctx.textAlign = "center";
    ctx.fillText("DIVISION", boardX + 160, boardY + 55);
    ctx.fillText("KILLS", boardX + 230, boardY + 55);
    ctx.fillText("DEATHS", boardX + 290, boardY + 55);
    ctx.fillText("ASSISTS", boardX + 350, boardY + 55);
    ctx.fillText("SCORE", boardX + 410, boardY + 55);

    ctx.strokeStyle = "rgba(255,255,255,0.04)";
    ctx.beginPath(); ctx.moveTo(boardX + 10, boardY + 62); ctx.lineTo(boardX + boardW - 10, boardY + 62); ctx.stroke();

    // ── Players ──
    if (g.state?.players) {
      let y = boardY + 80;
      const sorted = Object.values(g.state.players).sort((a, b) => (b.score || 0) - (a.score || 0));
      for (const p of sorted) {
        if (y > boardY + boardH - 20) break;
        const colors = g.teamColors[p.team] || g.teamColors[0];
        const isMe = p.player_id === g.playerId;
        if (isMe) {
          ctx.fillStyle = "rgba(224,86,58,0.08)";
          ctx.fillRect(boardX + 5, y - 14, boardW - 10, 20);
        }
        ctx.fillStyle = isMe ? "#ffffff" : "#c9d4e3";
        ctx.font = "10px Share Tech Mono, monospace"; ctx.textAlign = "left";
        ctx.fillText(isMe ? `${p.username || "YOU"} ★` : (p.username || `P${p.player_id}`), boardX + 20, y);

        ctx.textAlign = "center";
        ctx.fillStyle = colors.primary;
        ctx.font = "9px Share Tech Mono, monospace";
        ctx.fillText(colors.name, boardX + 160, y);

        ctx.fillStyle = isMe ? "#ffffff" : "#c9d4e3";
        ctx.font = "10px Share Tech Mono, monospace";
        ctx.fillText(String(p.kills || 0), boardX + 230, y);
        ctx.fillText(String(p.deaths || 0), boardX + 290, y);
        ctx.fillText(String(p.assists || 0), boardX + 350, y);

        ctx.fillStyle = "#d4a844";
        ctx.font = "bold 10px Share Tech Mono, monospace";
        ctx.fillText(String(p.score || 0), boardX + 410, y);
        y += 24;
      }
    }

    // ── Footer ──
    ctx.fillStyle = "rgba(200,212,227,0.3)";
    ctx.font = "9px Share Tech Mono, monospace";
    ctx.textAlign = "center";
    ctx.fillText("TAB to close  •  ESC to deploy", w / 2, boardY + boardH - 10);
  }

  // ─── Death Cam ──────────────────────────────────────────────────────

  _drawDeathCam(ctx, w, h) {
    const g = this.game;
    if (!g._deathCam) return;
    const dc = g._deathCam;
    const elapsed = performance.now() - dc.startTime;
    const remaining = Math.max(0, dc.duration - elapsed);

    const now = performance.now();
    const pulse = Math.sin(now / 400) * 0.3 + 0.7;

    const overlayAlpha = elapsed < 200 ? 0.6 : Math.min(0.4, 0.4 * (remaining / 1000));
    ctx.fillStyle = `rgba(0,0,0,${overlayAlpha})`; ctx.fillRect(0, 0, w, h);

    // Red edge pulse
    ctx.fillStyle = `rgba(60,0,0,${0.1 + pulse * 0.05})`;
    ctx.fillRect(0, 0, 8, h);
    ctx.fillRect(w - 8, 0, 8, h);

    const bannerY = h / 2 - 80;
    ctx.fillStyle = "rgba(30,0,0,0.85)";
    ctx.strokeStyle = `rgba(200,30,30,${0.3 + pulse * 0.2})`;
    ctx.lineWidth = 1;
    ctx.fillRect(0, bannerY, w, 60);
    ctx.strokeRect(0, bannerY, w, 60);

    ctx.shadowColor = 'rgba(224,58,58,0.5)';
    ctx.shadowBlur = 20 + pulse * 10;
    ctx.fillStyle = "#e03a3a"; ctx.font = "bold 14px Share Tech Mono, monospace"; ctx.textAlign = "center";
    ctx.fillText("☠  KILLED IN ACTION  ☠", w / 2, bannerY + 22);
    ctx.shadowBlur = 0;

    ctx.shadowColor = 'rgba(255,170,68,0.3)';
    ctx.shadowBlur = 10;
    ctx.fillStyle = "#ffaa44"; ctx.font = "bold 18px Share Tech Mono, monospace";
    ctx.fillText(`${dc.killerName}`, w / 2, bannerY + 50);
    ctx.shadowBlur = 0;

    // ── Death weapon icon ──
    if (dc.weaponIcon) {
      ctx.font = '24px Consolas, monospace';
      ctx.fillText(dc.weaponIcon, w / 2 + ctx.measureText(dc.killerName).width / 2 + 20, bannerY + 48);
    }

    // ── Respawn timer ──
    const barW = 200, barH = 6, barX = w / 2 - barW / 2, barY = h / 2 + 20;
    ctx.fillStyle = "rgba(0,0,0,0.6)"; ctx.fillRect(barX - 2, barY - 2, barW + 4, barH + 4);
    ctx.fillStyle = `rgba(200,${Math.round(30 + pulse * 50)},30,${0.7 + pulse * 0.3})`;
    ctx.fillRect(barX, barY, barW * Math.min(elapsed / dc.duration, 1), barH);

    ctx.fillStyle = "rgba(200,212,227,0.6)"; ctx.font = "10px Share Tech Mono, monospace"; ctx.textAlign = "center";
    ctx.fillText(`RESPAWN IN ${Math.ceil(remaining / 1000)}s`, w / 2, barY - 8);

    if (elapsed >= dc.duration && dc.phase === 'watching') dc.phase = 'respawn_ready';

    if (dc.phase === 'respawn_ready') {
      ctx.shadowColor = 'rgba(76,175,125,0.5)';
      ctx.shadowBlur = 15;
      ctx.fillStyle = "#4caf7d"; ctx.font = "bold 12px Share Tech Mono, monospace"; ctx.textAlign = "center";
      ctx.fillText("[ PRESS R TO RESPAWN ]", w / 2, h / 2 + 60);
      ctx.shadowBlur = 0;
      if (!dc._boundRespawn) {
        dc._boundRespawn = (e) => { if (e.key.toLowerCase() === 'r') g._handleRespawn(); };
        window.addEventListener('keydown', dc._boundRespawn);
      }
    } else if (dc._boundRespawn) {
      window.removeEventListener('keydown', dc._boundRespawn);
      dc._boundRespawn = null;
    }
  }

  // ─── Killstreak HUD ────────────────────────────────────────────────
  // Displays the player's killstreak score progress, available killstreaks
  // ready to deploy (with hotkey hints), and any active effects (UAV, Chopper).
  // Positioned above the weapon slots on the right side of the screen.

  _drawKillstreakHUD(ctx, w, h) {
    const g = this.game;
    const me = g._getMyPlayer();
    if (!me || !me.alive) return;

    const ksScore = g.killstreakScore || 0;
    const ksAvailable = g.availableKillstreaks || [];
    const activeEffects = g.activeEffects || [];

    // ── Streak Score Progress Bar ──
    // Show progress toward the next available killstreak threshold
    const thresholds = [500, 1000, 2000, 5000];
    let nextThreshold = thresholds.find(t => t > ksScore) || 5000;
    let prevThreshold = 0;
    for (let i = thresholds.length - 1; i >= 0; i--) {
      if (thresholds[i] <= ksScore) { prevThreshold = thresholds[i]; break; }
    }
    const progress = Math.min(1, (ksScore - prevThreshold) / (nextThreshold - prevThreshold));

    // Bar positioned at the top-right below the encounter warning
    const barW = 180, barH = 6;
    const barX = w - barW - 16;
    const barY = 10;

    // Background
    ctx.fillStyle = "rgba(0,0,0,0.5)";
    ctx.fillRect(barX - 2, barY - 2, barW + 4, barH + 4);

    // Fill gradient (gold to red based on progress)
    const grad = ctx.createLinearGradient(barX, barY, barX + barW, barY);
    grad.addColorStop(0, "#667788");
    grad.addColorStop(0.5, "#d4a844");
    grad.addColorStop(1, "#ff4444");
    ctx.fillStyle = grad;
    ctx.fillRect(barX, barY, barW * progress, barH);

    // Score text
    ctx.fillStyle = "#ffffff";
    ctx.font = "bold 9px Consolas, monospace";
    ctx.textAlign = "right";
    ctx.fillText(`⚡ ${ksScore} / ${nextThreshold}`, w - 16, barY + 20);

    // ── Active Effects ──
    if (activeEffects.length > 0) {
      const effectStartY = barY + 28;
      ctx.font = "9px Consolas, monospace";
      ctx.textAlign = "right";

      // Filter to our team's effects
      const ourEffects = activeEffects.filter(e => e.team === me.team);

      for (let i = 0; i < ourEffects.length; i++) {
        const e = ourEffects[i];
        const remaining = Math.ceil((e.remaining_ms || 0) / 1000);
        const pulse = Math.sin(performance.now() / 400 + i) * 0.3 + 0.7;

        let icon, color;
        switch (e.type) {
          case "reveal": icon = "📡"; color = "#4a9eff"; break;
          case "chopper": icon = "🚁"; color = "#ff6600"; break;
          default: icon = "⚡"; color = "#d4a844";
        }

        ctx.fillStyle = `rgba(0,0,0,${0.4 + pulse * 0.3})`;
        ctx.fillRect(w - 150, effectStartY + i * 18, 134, 16);

        ctx.fillStyle = `rgba(255,255,255,${0.6 + pulse * 0.4})`;
        ctx.fillText(`${icon} ${e.type.toUpperCase()} ${remaining}s`, w - 16, effectStartY + i * 18 + 12);

        // Small timer bar
        if (e.remaining_ms > 0 && e.remaining_ms < 15000) {
          const timerPct = e.remaining_ms / 15000;
          ctx.fillStyle = color;
          ctx.fillRect(w - 150, effectStartY + i * 18 + 14, 134 * timerPct, 2);
        }
      }
    }

    // ── Available Killstreaks ──
    if (ksAvailable.length > 0) {
      const ksStartY = 10 + (activeEffects.length > 0 ? activeEffects.length * 18 + 36 : 36);
      const ksHeaderY = ksStartY;

      ctx.fillStyle = "#667788";
      ctx.font = "8px Consolas, monospace";
      ctx.textAlign = "right";
      ctx.fillText("STREAKS", w - 16, ksHeaderY);

      const hotkeyMap = { 'ks_uav': 4, 'ks_airstrike': 5, 'ks_chopper': 6, 'ks_nuke': 7 };

      for (let i = 0; i < ksAvailable.length; i++) {
        const ks = ksAvailable[i];
        const key = hotkeyMap[ks.id] || (i + 4);
        const y = ksHeaderY + 16 + i * 20;

        // Card background
        ctx.fillStyle = "rgba(0,0,0,0.4)";
        ctx.fillRect(w - 190, y, 174, 18);

        // Left accent bar
        let accentColor;
        switch (ks.type) {
          case "intel": accentColor = "#4a9eff"; break;
          case "offensive": accentColor = "#ff4a4a"; break;
          case "defensive": accentColor = "#4caf7d"; break;
          case "special": accentColor = "#ff00ff"; break;
          default: accentColor = "#667788";
        }
        ctx.fillStyle = accentColor;
        ctx.fillRect(w - 190, y, 3, 18);

        // Hotkey
        ctx.fillStyle = "#d4a844";
        ctx.font = "bold 9px Consolas, monospace";
        ctx.textAlign = "left";
        ctx.fillText(`[${key}]`, w - 182, y + 13);

        // Name
        ctx.fillStyle = "#ffffff";
        ctx.font = "9px Consolas, monospace";
        ctx.textAlign = "left";
        const name = ks.name || ks.id || "STREAK";
        ctx.fillText(name.substring(0, 16), w - 150, y + 13);

        // Score required
        ctx.fillStyle = "#667788";
        ctx.font = "8px Consolas, monospace";
        ctx.textAlign = "right";
        ctx.fillText(`${ks.score_required}pt`, w - 20, y + 13);
      }
    }

    ctx.textAlign = "left";
  }

  // ─── Encounter Warning (Vehicle/Boss Banner) ─────────────────────
  // Renders a full-width pulsing banner at the top of the screen
  // when a survival boss encounter (tank, helicopter, armored column,
  // elite boss, nightmare wave) is active.
  //
  // Reads from this.game.encounterWarning, which is set externally
  // by the survival mode handler or via WebSocket data.

  _drawEncounterWarning(ctx, w, h) {
    const g = this.game;
    const ew = g.encounterWarning;
    if (!ew || !ew.active || ew.resolved) return;

    // Look up preset for styling, or fall back to defaults
    const preset = g.encounterPresets?.[ew.encounter_preset];
    const primaryColor = preset?.primaryColor || "#ff4444";
    const secondaryColor = preset?.secondaryColor || "#882222";
    const icon = preset?.icon || ew.icon || "⚠️";
    const title = preset?.title || ew.title || "BOSS ENCOUNTER";
    const subtitle = preset?.subtitle || ew.subtitle || "";

    const now = performance.now();
    const pulse = Math.sin(now / 400) * 0.3 + 0.7; // 0.4 → 1.0 pulsing
    const warnPulse = Math.sin(now / 200) * 0.5 + 0.5; // 0 → 1 faster pulse

    // ── Top Banner Background ──
    const bannerH = 80;
    const bannerAlpha = 0.75 + pulse * 0.15;
    ctx.fillStyle = `rgba(30,0,0,${bannerAlpha})`;
    ctx.fillRect(0, 0, w, bannerH);

    // ── Glowing border at bottom of banner ──
    const borderColor = `rgba(255,${Math.round(60 * pulse)},0,${0.5 + pulse * 0.4})`;
    ctx.fillStyle = borderColor;
    ctx.fillRect(0, bannerH - 2, w, 2);
    ctx.shadowColor = primaryColor;
    ctx.shadowBlur = 15 + pulse * 10;
    ctx.fillRect(0, bannerH - 2, w, 2);
    ctx.shadowBlur = 0;

    // ── Danger Stripes (sides) ──
    ctx.fillStyle = `rgba(200,30,30,${0.15 + warnPulse * 0.2})`;
    for (let x = 0; x < w; x += 40) {
      ctx.fillRect(x, 0, 20, 4);
      ctx.fillRect(x, bannerH - 6, 20, 4);
    }

    // ── Icon ──
    ctx.font = "32px Consolas, monospace";
    ctx.textAlign = "left";
    ctx.textBaseline = "middle";
    const iconX = 24;
    const iconY = bannerH / 2;

    // Glow behind icon
    ctx.shadowColor = primaryColor;
    ctx.shadowBlur = 25 + pulse * 15;
    ctx.fillStyle = `rgba(255,255,255,${0.7 + pulse * 0.3})`;
    ctx.fillText(icon, iconX, iconY);
    ctx.shadowBlur = 0;
    ctx.fillStyle = "#ffffff";
    ctx.fillText(icon, iconX, iconY);

    // ── Title ──
    ctx.textAlign = "left";
    ctx.textBaseline = "middle";
    ctx.fillStyle = `rgba(255,255,255,${0.85 + pulse * 0.15})`;
    ctx.font = "bold 20px Consolas, monospace";
    ctx.fillText(title, iconX + 48, iconY - 10);

    // ── Subtitle ──
    if (subtitle) {
      ctx.fillStyle = `rgba(200,212,227,${0.6 + pulse * 0.3})`;
      ctx.font = "11px Consolas, monospace";
      ctx.fillText(subtitle, iconX + 48, iconY + 18);
    }

    // ── Pulsing "ACTIVE" indicator (right side) ──
    const indicatorX = w - 20;
    ctx.textAlign = "right";
    ctx.fillStyle = `rgba(255,${Math.round(60 + pulse * 100)},0,${0.6 + warnPulse * 0.4})`;
    ctx.font = `bold ${10 + pulse * 2}px Consolas, monospace`;
    ctx.fillText("● ACTIVE", indicatorX, iconY - 14);
    ctx.fillStyle = `rgba(200,212,227,${0.4 + pulse * 0.2})`;
    ctx.font = "9px Consolas, monospace";
    ctx.fillText(`WAVE ${ew.wave || "?"}`, indicatorX, iconY + 12);

    // ── Boss Health Bar (if we have a boss player to track) ──
    if (ew.boss_health !== undefined && ew.boss_max_health > 0) {
      const bossBarW = Math.min(400, w - 100);
      const bossBarH = 10;
      const bossBarX = w / 2 - bossBarW / 2;
      const bossBarY = bannerH + 12;
      const hpct = Math.max(0, ew.boss_health / ew.boss_max_health);

      // Background
      ctx.fillStyle = "rgba(0,0,0,0.7)";
      ctx.fillRect(bossBarX - 2, bossBarY - 2, bossBarW + 4, bossBarH + 4);

      // Health fill with gradient
      const grad = ctx.createLinearGradient(bossBarX, bossBarY, bossBarX + bossBarW, bossBarY);
      const hColor = hpct > 0.5 ? primaryColor : hpct > 0.25 ? "#ff8800" : "#ff0000";
      grad.addColorStop(0, hColor);
      grad.addColorStop(1, secondaryColor);
      ctx.fillStyle = grad;
      ctx.fillRect(bossBarX, bossBarY, bossBarW * hpct, bossBarH);

      // Pulsing glow on edge
      ctx.shadowColor = hColor;
      ctx.shadowBlur = 8 + warnPulse * 6;
      ctx.fillRect(bossBarX + bossBarW * hpct - 2, bossBarY, 4, bossBarH);
      ctx.shadowBlur = 0;

      // Health text
      ctx.fillStyle = "#ffffff";
      ctx.font = "bold 8px Consolas, monospace";
      ctx.textAlign = "center";
      ctx.fillText(`${ew.boss_label || "BOSS"}  ${ew.boss_health}/${ew.boss_max_health}`, w / 2, bossBarY + 8);
    }

    // ── Screen Shake subtle effect (side red flares) ──
    if (warnPulse > 0.7) {
      const flareAlpha = (warnPulse - 0.7) * 0.4;
      ctx.fillStyle = `rgba(255,0,0,${flareAlpha})`;
      ctx.fillRect(0, 0, 6, h);
      ctx.fillRect(w - 6, 0, 6, h);
    }

    ctx.textBaseline = "alphabetic";
  }

  // ─── Directional Hit Indicator ───────────────────────────────────
  // Classic Call of Duty-style red arc on the screen edge pointing
  // toward the attacker. Rendered as a sector from the screen center
  // outward, with nested arcs for a crisp edge indicator.

  _drawHitIndicator(ctx, w, h) {
    const g = this.game;
    if (!g._hitIndicatorActive || g._hitIndicatorIntensity <= 0.01) return;
    const me = g._getMyPlayer();
    if (!me || !me.alive) return;

    const intensity = g._hitIndicatorIntensity;
    const angle = g._hitIndicatorAngle;
    const cx = w / 2, cy = h / 2;

    // Arc spans ~30 degrees (0.26 radians each side = ~15 degrees each way)
    const spread = 0.26;
    const innerR = Math.min(w, h) * 0.35;  // start of arc from center
    const outerR = Math.min(w, h) * 0.44;   // end of arc near edge

    ctx.save();

    const drawSector = (r1, r2, a1, a2, alpha, color, blur) => {
      ctx.globalAlpha = alpha * intensity;
      ctx.fillStyle = color;
      if (blur) { ctx.shadowColor = color; ctx.shadowBlur = blur; }
      ctx.beginPath();
      // Outer arc (counter-clockwise)
      ctx.arc(cx, cy, r2, a2, a1, true);
      // Inner arc (clockwise) closes the sector
      ctx.arc(cx, cy, r1, a1, a2, false);
      ctx.closePath();
      ctx.fill();
      ctx.shadowBlur = 0;
    };

    // Layer 1: outer glow (wide, blurred)
    drawSector(innerR - 8, outerR + 12, angle - spread - 0.05, angle + spread + 0.05,
      0.25, "#ff2222", 30);

    // Layer 2: main red wedge
    drawSector(innerR, outerR, angle - spread, angle + spread,
      0.75, "#dc3030", 0);

    // Layer 3: bright inner chevron (narrower, brighter)
    drawSector(innerR + 6, outerR - 2, angle - spread * 0.55, angle + spread * 0.55,
      0.9, "#ff6666", 0);

    // Layer 4: thin white edge highlight on the inner arc
    ctx.globalAlpha = intensity * 0.35;
    ctx.strokeStyle = "#ffffff";
    ctx.lineWidth = 1.5;
    ctx.beginPath();
    ctx.arc(cx, cy, innerR + 3, angle - spread, angle + spread, false);
    ctx.stroke();

    ctx.restore();
  }

  // ─── Low Health Warning ──────────────────────────────────────────
  // Pulsing red vignette + heartbeat icon when health < 25%.
  // Persists until health recovers above the threshold.

  _drawLowHealthWarning(ctx, w, h) {
    const g = this.game;
    if (!g._lowHealthWarning) return;

    const now = performance.now();

    // Heartbeat rhythm: fast double-pulse every ~900ms
    // Using a sine with exponential curve for sharp spike + slow decay
    const phase = (now % 900) / 900;           // 0→1 repeat
    let pulse = Math.sin(phase * Math.PI * 2); // 0→1→0→-1→0
    pulse = Math.max(0, pulse * 1.5 - 0.3);    // clip negative, sharpen
    if (pulse < 0) pulse = 0;
    if (pulse > 1) pulse = 1;

    const intensity = 0.4 + pulse * 0.35; // base 0.4, peaks at 0.75

    // ── Vignette (pulsing red edges) ──
    const gradient = ctx.createRadialGradient(w / 2, h / 2, 0, w / 2, h / 2, Math.max(w, h) * 0.6);
    gradient.addColorStop(0, "transparent");
    gradient.addColorStop(0.5, `rgba(150,10,10,${intensity * 0.12})`);
    gradient.addColorStop(0.75, `rgba(180,10,10,${intensity * 0.35})`);
    gradient.addColorStop(1, `rgba(150,10,10,${intensity * 0.65})`);
    ctx.fillStyle = gradient;
    ctx.fillRect(0, 0, w, h);

    // ── Top/Bottom edge bars (thicker, pulsing) ──
    const edgeH = Math.round(6 + pulse * 10);
    ctx.fillStyle = `rgba(180,8,8,${intensity * 0.5})`;
    ctx.fillRect(0, 0, w, edgeH);
    ctx.fillRect(0, h - edgeH, w, edgeH);

    // ── Pulsing heart icon near health bar ──
    const heartScale = 1 + pulse * 0.3;
    ctx.save();
    ctx.translate(28, h - 86);
    ctx.scale(heartScale, heartScale);
    ctx.font = "22px Consolas, monospace";
    ctx.textAlign = "center";
    ctx.textBaseline = "middle";

    // Glow behind heart
    ctx.shadowColor = `rgba(255,50,50,${0.6 + pulse * 0.4})`;
    ctx.shadowBlur = 20 + pulse * 15;
    ctx.fillStyle = `rgba(220,40,40,${0.7 + pulse * 0.3})`;
    ctx.fillText("❤️", 0, 0);

    ctx.shadowBlur = 0;
    ctx.fillText("❤️", 0, 0);
    ctx.restore();

    // ── "CRITICAL" warning text ──
    ctx.save();
    ctx.globalAlpha = 0.5 + pulse * 0.4;
    ctx.fillStyle = pulse > 0.5 ? "#ff3333" : "#aa2222";
    ctx.font = "bold 10px Consolas, monospace";
    ctx.textAlign = "left";
    ctx.fillText("⚠ CRITICAL", 48, h - 85);
    ctx.restore();
  }

  // ─── Damage Flash ─────────────────────────────────────────────────

  _drawDamageFlash(ctx, w, h) {
    const g = this.game;
    if (g._damageFlashIntensity <= 0) return;
    const intensity = g._damageFlashIntensity;

    const gradient = ctx.createRadialGradient(w / 2, h / 2, 0, w / 2, h / 2, Math.max(w, h) * 0.7);
    gradient.addColorStop(0, "transparent");
    gradient.addColorStop(0.5, `rgba(200,20,20,${intensity * 0.15})`);
    gradient.addColorStop(0.8, `rgba(220,30,30,${intensity * 0.4})`);
    gradient.addColorStop(1, `rgba(200,20,20,${intensity * 0.7})`);
    ctx.fillStyle = gradient; ctx.fillRect(0, 0, w, h);

    const edgeAlpha = intensity * 0.6;
    const edgeThick = Math.round(4 + intensity * 12);
    ctx.fillStyle = `rgba(180,10,10,${edgeAlpha})`;
    ctx.fillRect(0, 0, w, edgeThick); ctx.fillRect(0, h - edgeThick, w, edgeThick);
    ctx.fillRect(0, 0, edgeThick, h); ctx.fillRect(w - edgeThick, 0, edgeThick, h);
  }

  // ─── Weapon Slot Indicators ────────────────────────────────────────

  _drawWeaponSlots(ctx, w, h) {
    const g = this.game;
    const slots = g.weaponSlots || {};
    const active = g.activeSlot || 'primary';
    const slotKeys = ['primary', 'secondary', 'melee'];

    const totalW = slotKeys.length * 120;
    const startX = w / 2 - totalW / 2;
    const slotY = h - 85; // higher than weapon panel (h-38) to avoid overlap

    slotKeys.forEach((key, i) => {
      const slot = slots[key];
      if (!slot) return;
      const x = startX + i * 120;
      const isActive = key === active;

      ctx.fillStyle = isActive ? 'rgba(224,86,58,0.2)' : 'rgba(0,0,0,0.5)';
      ctx.fillRect(x, slotY, 110, 26);
      ctx.strokeStyle = isActive ? '#e0563a' : 'rgba(255,255,255,0.15)';
      ctx.lineWidth = isActive ? 1.5 : 1;
      ctx.strokeRect(x, slotY, 110, 26);

      ctx.font = '10px Consolas, monospace';
      ctx.textAlign = 'left';
      ctx.textBaseline = 'middle';
      ctx.fillStyle = isActive ? '#d4a844' : 'rgba(200,212,227,0.4)';
      ctx.fillText(`[${i + 1}]`, x + 6, slotY + 13);

      ctx.fillStyle = isActive ? '#ffffff' : 'rgba(200,212,227,0.5)';
      const name = slot.name || slot.id || '';
      ctx.fillText(name.substring(0, 12), x + 22, slotY + 13);

      if (isActive) {
        ctx.fillStyle = '#e0563a';
        ctx.fillRect(x, slotY - 2, 110, 2);
      }
    });
    ctx.textBaseline = 'alphabetic';
  }

  // ─── Tactical Compass ──────────────────────────────────────────────
  // PUBG/CoD Mobile-style top-of-screen compass showing cardinal directions
  // and enemy/objective markers relative to player heading.

  _drawTacticalCompass(ctx, w, h) {
    const g = this.game;
    const me = g._getMyPlayer();
    if (!me || !me.alive) return;

    const compassW = 280;
    const compassH = 20;
    const compassX = w / 2 - compassW / 2;
    const compassY = 48;

    // ── Background ──
    ctx.fillStyle = "rgba(0,0,0,0.5)";
    ctx.fillRect(compassX, compassY, compassW, compassH);
    ctx.strokeStyle = "rgba(255,255,255,0.06)";
    ctx.lineWidth = 1;
    ctx.strokeRect(compassX, compassY, compassW, compassH);

    // ── Tick marks ──
    const playerAngle = me.angle || 0;
    const tickCount = 12;
    const tickSpacing = compassW / tickCount;

    for (let i = 0; i <= tickCount; i++) {
      const tx = compassX + i * tickSpacing;
      const angle = playerAngle - 60 + (i / tickCount) * 120;

      // Normalize angle
      let normAngle = ((angle % 360) + 360) % 360;

      // Major tick at cardinals
      const isCardinal = Math.abs(normAngle % 90) < 2 || Math.abs(normAngle % 90) > 88;
      const tickH = isCardinal ? 10 : 5;
      const tickY = compassY + compassH - tickH;

      ctx.fillStyle = isCardinal ? 'rgba(255,255,255,0.3)' : 'rgba(255,255,255,0.1)';
      ctx.fillRect(tx, tickY, isCardinal ? 2 : 1, tickH);

      // Cardinal labels
      if (isCardinal) {
        let label = '';
        if (Math.abs(normAngle) < 2 || Math.abs(normAngle - 360) < 2) label = 'N';
        else if (Math.abs(normAngle - 90) < 2) label = 'E';
        else if (Math.abs(normAngle - 180) < 2) label = 'S';
        else if (Math.abs(normAngle - 270) < 2) label = 'W';

        if (label) {
          ctx.fillStyle = label === 'N' ? '#e03a3a' : 'rgba(200,212,227,0.5)';
          ctx.font = 'bold 8px Share Tech Mono, monospace';
          ctx.textAlign = 'center';
          ctx.fillText(label, tx, compassY + 8);
        }
      }
    }

    // ── Center indicator (triangle) ──
    ctx.fillStyle = '#ffffff';
    ctx.beginPath();
    ctx.moveTo(compassX + compassW / 2, compassY + compassH);
    ctx.lineTo(compassX + compassW / 2 - 4, compassY + compassH - 6);
    ctx.lineTo(compassX + compassW / 2 + 4, compassY + compassH - 6);
    ctx.closePath();
    ctx.fill();

    // ── Enemy markers on compass ──
    if (g.state?.players) {
      for (const [, p] of Object.entries(g.state.players)) {
        if (!p.alive || p.player_id === g.playerId || !p.position || !me.position) continue;
        const dx = p.position[0] - me.position[0];
        const dy = p.position[1] - me.position[1];
        const angleToEnemy = (Math.atan2(dy, dx) * 180 / Math.PI + 360) % 360;
        const relAngle = ((angleToEnemy - playerAngle + 360) % 360);

        // Only show if within compass range (-60 to +60 degrees)
        if (relAngle > 60 && relAngle < 300) continue;
        let compassPos;
        if (relAngle <= 60) {
          compassPos = compassX + (relAngle / 120) * compassW;
        } else {
          compassPos = compassX + ((relAngle - 360) / 120) * compassW + compassW;
        }

        const isEnemy = p.team !== me.team;
        ctx.fillStyle = isEnemy ? 'rgba(224,58,58,0.6)' : 'rgba(74,158,255,0.4)';
        ctx.fillRect(compassPos - 1, compassY + 2, 2, compassH - 4);
      }
    }
  }

  // ─── Proximity Alerts ──────────────────────────────────────────────
  // Screen-edge visual indicators when enemies are close but off-screen.
  // Shows a pulsing red arc on the screen edge pointing toward nearby threats.

  _drawProximityAlerts(ctx, w, h) {
    const g = this.game;
    const me = g._getMyPlayer();
    if (!me || !me.alive || !g.state?.players) return;

    const radius = Math.min(w, h) * 0.43;
    const cx = w / 2, cy = h / 2;
    const now = performance.now();

    for (const [, p] of Object.entries(g.state.players)) {
      if (!p.alive || p.player_id === g.playerId || !p.position || !me.position) continue;

      const dx = p.position[0] - me.position[0];
      const dy = p.position[1] - me.position[1];
      const dist = Math.sqrt(dx * dx + dy * dy);

      // Only show proximity alerts for enemies within 300 units but off-screen
      if (dist > 300 || dist < 50) continue;

      // Check if enemy is actually off camera
      const camW = g.canvas.width / g.camera.zoom;
      const camH = g.canvas.height / g.camera.zoom;
      const camX = g.camera.x;
      const camY = g.camera.y;

      if (p.position[0] > camX && p.position[0] < camX + camW &&
          p.position[1] > camY && p.position[1] < camY + camH) {
        continue; // On screen, no proximity alert needed
      }

      // Angle to enemy
      const angle = Math.atan2(dy, dx);
      const pulse = Math.sin(now / 300 + dist * 0.01) * 0.4 + 0.6;

      // Screen edge indicator
      const edgeX = cx + Math.cos(angle) * radius;
      const edgeY = cy + Math.sin(angle) * radius;

      // Clamp to screen edges
      const clampedX = Math.max(20, Math.min(w - 20, edgeX));
      const clampedY = Math.max(20, Math.min(h - 20, edgeY));

      // Only show if on the actual screen edge
      const onEdge = clampedX <= 25 || clampedX >= w - 25 || clampedY <= 25 || clampedY >= h - 25;
      if (!onEdge) continue;

      // ── Draw indicator ──
      const isEnemy = p.team !== me.team;
      const color = isEnemy ? `rgba(224,58,58,${0.4 + pulse * 0.4})` : `rgba(74,158,255,${0.2 + pulse * 0.2})`;

      // Outer glow
      ctx.shadowColor = isEnemy ? 'rgba(224,58,58,0.3)' : 'rgba(74,158,255,0.15)';
      ctx.shadowBlur = 15 + pulse * 8;
      ctx.fillStyle = color;

      // Arrow pointing in the enemy direction
      const arrowSize = 8 + pulse * 3;
      ctx.save();
      ctx.translate(clampedX, clampedY);
      ctx.rotate(angle + Math.PI / 2);

      ctx.beginPath();
      ctx.moveTo(0, -arrowSize);
      ctx.lineTo(-arrowSize * 0.5, arrowSize * 0.5);
      ctx.lineTo(arrowSize * 0.5, arrowSize * 0.5);
      ctx.closePath();
      ctx.fill();

      ctx.restore();
      ctx.shadowBlur = 0;

      // Distance text for close enemies
      if (dist < 150) {
        ctx.fillStyle = `rgba(255,${Math.round(50 + pulse * 100)},50,${0.5 + pulse * 0.3})`;
        ctx.font = 'bold 9px Consolas, monospace';
        ctx.textAlign = 'center';
        ctx.fillText(`${Math.round(dist)}m`, clampedX, clampedY - 14);
      }
    }
  }

  // ─── Vehicle HUD ───────────────────────────────────────────────────
  // GTA V-style speedometer + RPM + gear + vehicle health + altimeter
  // Rendered when the player is driving a vehicle.

  _drawVehicleHUD(ctx, w, h) {
    const g = this.game;
    if (!g._inVehicle) return;
    const v = g.vehicleManager.findVehicleForPlayer(g.playerId);
    if (!v) return;

    const speed = Math.round(Math.abs(v.speed || 0));
    const rpm = v.rpm || 0;
    const gear = v.gear || 1;
    const hpPct = (v.hp || v.maxHp) / (v.maxHp || 1);

    // Speedometer panel (bottom center)
    const pw = 220, ph = 72, px = w / 2 - pw / 2, py = h - ph - 12;
    ctx.fillStyle = "rgba(0,0,0,0.75)";
    ctx.strokeStyle = "rgba(74,158,255,0.25)";
    ctx.lineWidth = 1;
    ctx.fillRect(px, py, pw, ph);
    ctx.strokeRect(px, py, pw, ph);

    // Speed
    ctx.shadowColor = "rgba(74,158,255,0.3)";
    ctx.shadowBlur = 8;
    ctx.fillStyle = "#ffffff";
    ctx.font = "bold 26px Share Tech Mono, monospace";
    ctx.textAlign = "center";
    ctx.fillText(`${speed}`, px + pw / 2, py + 32);
    ctx.shadowBlur = 0;

    // Unit
    ctx.fillStyle = "rgba(200,212,227,0.5)";
    ctx.font = "9px Share Tech Mono, monospace";
    ctx.fillText(v.isHelicopter ? "ALT" : v.isTank ? "SPD" : "MPH", px + pw / 2, py + 48);

    // Gear
    ctx.fillStyle = "#d4a844";
    ctx.font = "bold 13px Orbitron, monospace";
    ctx.textAlign = "right";
    ctx.fillText(v.isHelicopter ? "RTR" : v.isTank ? "TRD" : `G${gear}`, px + pw - 10, py + 28);

    // RPM bar
    const rbw = pw - 24, rbh = 4, rbx = px + 12, rby = py + ph - 10;
    ctx.fillStyle = "rgba(0,0,0,0.5)";
    ctx.fillRect(rbx, rby, rbw, rbh);
    ctx.fillStyle = rpm > 0.8 ? "#ff4444" : rpm > 0.5 ? "#d4a844" : "#4caf7d";
    ctx.fillRect(rbx, rby, rbw * Math.min(1, rpm), rbh);

    // Vehicle name + HP (right of speedo)
    ctx.textAlign = "left";
    ctx.fillStyle = "#ffffff";
    ctx.font = "bold 10px Consolas, monospace";
    ctx.fillText(v.name || "VEHICLE", px + pw + 10, py + 14);

    const hbx = px + pw + 10, hby = py + 20, hbw = 100, hbh = 6;
    ctx.fillStyle = "rgba(0,0,0,0.6)";
    ctx.fillRect(hbx, hby, hbw, hbh);
    ctx.fillStyle = hpPct > 0.5 ? "#4caf7d" : hpPct > 0.25 ? "#d4a844" : "#e03a3a";
    ctx.fillRect(hbx, hby, hbw * hpPct, hbh);

    if (v.engineHealth < 50) {
      ctx.fillStyle = "#ff4444";
      ctx.font = "8px Consolas, monospace";
      ctx.fillText(`⚠ ENGINE ${Math.round(v.engineHealth)}%`, hbx, hby + 18);
    }

    // Heli altimeter
    if (v.isHelicopter) {
      ctx.fillStyle = "rgba(0,0,0,0.5)";
      ctx.fillRect(hbx + 110, py, 8, ph - 12);
      const altPct = Math.min(1, v.altitude / (v.maxAltitude || 200));
      ctx.fillStyle = "#4a9eff";
      ctx.fillRect(hbx + 111, py + (ph - 14) - (ph - 16) * altPct, 6, (ph - 14) * altPct);
      ctx.fillStyle = "rgba(200,212,227,0.4)";
      ctx.font = "7px Consolas, monospace";
      ctx.textAlign = "center";
      ctx.fillText(`${Math.round(v.altitude)}m`, hbx + 114, py + ph);
    }

    // Tank cannon cooldown
    if (v.isTank && v.cannonCooldown > 0) {
      ctx.fillStyle = "#d4a844";
      ctx.font = "8px Consolas, monospace";
      ctx.textAlign = "left";
      ctx.fillText(`CANNON ${Math.round(v.cannonCooldown / 100) / 10}s`, hbx, hby + 34);
    }

    // Exit prompt
    const pulse = Math.sin(performance.now() / 500) * 0.3 + 0.7;
    ctx.globalAlpha = pulse;
    ctx.fillStyle = "rgba(200,212,227,0.5)";
    ctx.font = "9px Share Tech Mono, monospace";
    ctx.textAlign = "center";
    ctx.fillText("[F] EXIT VEHICLE", w / 2, h - 4);
    ctx.globalAlpha = 1;
    ctx.textAlign = "left";
  }

  // ─── Operator Ability Cooldown ─────────────────────────────────────
  // Shows the selected operator's gadget icon + cooldown bar near
  // the equipment HUD panel (bottom-right area).

  _drawOperatorAbilityCooldown(ctx, w, h) {
    const g = this.game;
    const op = g.selectedOperator || g.operatorSelector?.getCurrent();
    if (!op || !op.gadget || !g._operatorAbilityCooldownMax) return;

    const cooldown = g._operatorAbilityCooldown || 0;
    const maxCd = g._operatorAbilityCooldownMax || 15000;
    const pct = cooldown > 0 ? cooldown / maxCd : 0;
    const isReady = cooldown <= 0;

    // Panel position: right side, above equipment HUD
    const panelX = w - 130;
    const panelY = h - 160;
    const barW = 80;
    const barH = 6;

    // ── Background ──
    ctx.fillStyle = "rgba(0,0,0,0.6)";
    ctx.strokeStyle = isReady ? "rgba(74,200,120,0.3)" : "rgba(200,212,227,0.08)";
    ctx.lineWidth = 1;
    ctx.fillRect(panelX - 4, panelY - 4, 118, 50);
    ctx.strokeRect(panelX - 4, panelY - 4, 118, 50);

    // ── Operator icon + name ──
    ctx.textAlign = "left";
    ctx.fillStyle = "#c9d4e3";
    ctx.font = "bold 9px Share Tech Mono, monospace";
    ctx.fillText(`${op.icon || '🎯'} ${op.name || "OPERATOR"}`, panelX, panelY + 12);

    // ── Gadget icon + name ──
    ctx.fillStyle = isReady ? "#4cc878" : "#667788";
    ctx.font = "8px Share Tech Mono, monospace";
    ctx.fillText(`${op.gadget.icon || '⚡'} ${op.gadget.name || "GADGET"}`, panelX, panelY + 24);

    // ── Cooldown bar ──
    if (!isReady) {
      // Background
      ctx.fillStyle = "rgba(200,212,227,0.1)";
      ctx.fillRect(panelX, panelY + 30, barW, barH);

      // Cooldown fill (shrinks as cooldown decays)
      const cdGrad = ctx.createLinearGradient(panelX, 0, panelX + barW * (1 - pct), 0);
      cdGrad.addColorStop(0, "#4488dd");
      cdGrad.addColorStop(1, "#66aaff");
      ctx.fillStyle = cdGrad;
      ctx.fillRect(panelX, panelY + 30, barW * (1 - pct), barH);

      // Time remaining text
      ctx.fillStyle = "#667788";
      ctx.font = "7px Consolas, monospace";
      ctx.textAlign = "right";
      ctx.fillText(`${(cooldown / 1000).toFixed(1)}s`, panelX + barW, panelY + 36);
    } else {
      // Ready indicator - green glow
      const pulse = 0.6 + Math.sin(performance.now() * 0.006) * 0.4;
      ctx.shadowColor = "rgba(74,200,120,0.5)";
      ctx.shadowBlur = 10 * pulse;
      ctx.fillStyle = `rgba(74,200,120,${0.1 + pulse * 0.15})`;
      ctx.fillRect(panelX, panelY + 30, barW, barH);
      ctx.shadowBlur = 0;

      ctx.fillStyle = "rgba(74,200,120,0.8)";
      ctx.font = "7px Consolas, monospace";
      ctx.textAlign = "right";
      ctx.fillText("READY [B]", panelX + barW, panelY + 36);
    }
  }

  // ─── Weapon Wheel / Radial Menu ─────────────────────────────────────
  // Radial weapon selection overlay shown when Tab is held while driving.
  // Displays vehicle weapons, equipment slots, and tactical items.

  _drawWeaponWheel(ctx, w, h) {
    const g = this.game;
    if (!g.showWeaponWheel) return;

    const cx = w / 2;
    const cy = h / 2;
    const radius = g.weaponWheelRadius || 80;
    const now = performance.now();

    // ── Background circle ──
    ctx.save();
    ctx.shadowColor = 'rgba(74,158,255,0.2)';
    ctx.shadowBlur = 20;
    ctx.fillStyle = 'rgba(0,8,16,0.75)';
    ctx.strokeStyle = 'rgba(74,158,255,0.15)';
    ctx.lineWidth = 1;
    ctx.beginPath(); ctx.arc(cx, cy, radius + 10, 0, Math.PI * 2); ctx.fill(); ctx.stroke();
    ctx.shadowBlur = 0;

    // Inner circle (center hub)
    ctx.fillStyle = 'rgba(74,158,255,0.08)';
    ctx.beginPath(); ctx.arc(cx, cy, 24, 0, Math.PI * 2); ctx.fill();
    ctx.fillStyle = '#4a9eff';
    ctx.font = 'bold 9px Orbitron, monospace';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    ctx.fillText('WHEEL', cx, cy);

    // ── Gather wheel items ──
    const items = [];

    // Vehicle weapons
    const v = g.vehicleManager?.findVehicleForPlayer(g.playerId);
    if (v && v.weapons) {
      for (let i = 0; i < v.weapons.length; i++) {
        const w = v.weapons[i];
        const icons = { cannon: '💥', minigun: '🔫', rocket: '🚀' };
        items.push({
          id: 'vw_' + i,
          name: w.type.toUpperCase(),
          icon: icons[w.type] || '🔫',
          active: i === g._vehicleWeaponIndex,
          desc: `DMG:${w.damage} ROF:${w.fireRate}`,
        });
      }
    }

    // Equipment slots
    for (let i = 0; i < g.equipmentSlots.length; i++) {
      const e = g.equipmentSlots[i];
      items.push({
        id: 'eq_' + i,
        name: e.name,
        icon: e.icon,
        active: i === g.activeEquipmentIndex,
        desc: e.cooldown > 0 ? `${(e.cooldown / 1000).toFixed(0)}s` : 'READY',
      });
    }

    // Tactical slot
    items.push({
      id: 'tactical',
      name: g.tacticalSlot?.name || 'GRENADE',
      icon: g.tacticalSlot?.icon || '💣',
      active: false,
      desc: g.tacticalCooldown > 0 ? `${(g.tacticalCooldown / 1000).toFixed(1)}s` : 'G',
    });

    if (items.length === 0) {
      ctx.restore();
      return;
    }

    // ── Render items around the wheel ──
    const sliceAngle = (Math.PI * 2) / items.length;
    const startAngle = -Math.PI / 2; // start from top

    for (let i = 0; i < items.length; i++) {
      const item = items[i];
      const angle = startAngle + sliceAngle * i + sliceAngle / 2;
      const itemX = cx + Math.cos(angle) * radius;
      const itemY = cy + Math.sin(angle) * radius;

      const isActive = item.active;
      const pulse = 0.85 + Math.sin(now * 0.005 + i) * 0.15;

      // Outer ring segment highlight
      if (isActive) {
        ctx.strokeStyle = `rgba(74,200,120,${0.3 * pulse})`;
        ctx.lineWidth = 2;
        ctx.beginPath();
        ctx.arc(cx, cy, radius + 4, startAngle + sliceAngle * i - 0.05, startAngle + sliceAngle * (i + 1) + 0.05);
        ctx.stroke();
      }

      // Item background
      ctx.fillStyle = isActive ? 'rgba(74,200,120,0.15)' : 'rgba(20,30,50,0.6)';
      ctx.beginPath();
      ctx.arc(itemX, itemY, 22, 0, Math.PI * 2);
      ctx.fill();

      // Border
      ctx.strokeStyle = isActive ? 'rgba(74,200,120,0.4)' : 'rgba(200,212,227,0.08)';
      ctx.lineWidth = 1;
      ctx.beginPath();
      ctx.arc(itemX, itemY, 22, 0, Math.PI * 2);
      ctx.stroke();

      // Item icon
      ctx.font = '20px sans-serif';
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillStyle = isActive ? '#4cc878' : '#c9d4e3';
      ctx.fillText(item.icon, itemX, itemY - 4);

      // Item label
      ctx.font = '7px Share Tech Mono, monospace';
      ctx.fillStyle = isActive ? '#4cc878' : '#667788';
      ctx.fillText(item.name, itemX, itemY + 16);

      // Description (below label)
      if (item.desc) {
        ctx.font = '6px Consolas, monospace';
        ctx.fillStyle = '#556677';
        ctx.fillText(item.desc, itemX, itemY + 26);
      }
    }

    // ── Instruction text ──
    ctx.fillStyle = 'rgba(200,212,227,0.3)';
    ctx.font = '8px Share Tech Mono, monospace';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'bottom';
    ctx.fillText('1-3 Select Weapon  |  Tab to close', cx, cy + radius + 40);

    ctx.restore();
  }

  // ─── Garage Menu ───────────────────────────────────────────────────
  // Full-screen vehicle selection overlay when near a garage POI.

  _drawGarageMenu(ctx, w, h) {
    const g = this.game;
    if (!g.showGarageMenu || !g.garageVehicles) return;

    const panelW = 420;
    const panelH = Math.min(400, 80 + g.garageVehicles.length * 70);
    const px = w / 2 - panelW / 2;
    const py = h / 2 - panelH / 2;

    // Dark overlay
    ctx.fillStyle = 'rgba(0,0,0,0.7)';
    ctx.fillRect(0, 0, w, h);

    // Panel background
    ctx.fillStyle = 'rgba(10,14,24,0.92)';
    ctx.strokeStyle = 'rgba(74,158,255,0.15)';
    ctx.lineWidth = 1;
    ctx.fillRect(px, py, panelW, panelH);
    ctx.strokeRect(px, py, panelW, panelH);

    // Top accent
    const grad = ctx.createLinearGradient(px, py, px + panelW, py);
    grad.addColorStop(0, 'rgba(74,158,255,0.2)');
    grad.addColorStop(0.5, 'rgba(74,158,255,0.4)');
    grad.addColorStop(1, 'rgba(74,158,255,0.2)');
    ctx.fillStyle = grad;
    ctx.fillRect(px, py, panelW, 2);

    // Title
    ctx.fillStyle = '#c9d4e3';
    ctx.font = 'bold 14px Orbitron, monospace';
    ctx.textAlign = 'center';
    ctx.fillText('🔧 VEHICLE GARAGE', w / 2, py + 30);

    // Subtitle
    ctx.fillStyle = '#667788';
    ctx.font = '9px Share Tech Mono, monospace';
    ctx.fillText('Select a vehicle to deploy. Press M to close.', w / 2, py + 46);

    // Vehicle list
    const startY = py + 65;
    const vehicleData = {
      sedan_standard:    { name: 'Vapid Sedan', icon: '🚗', type: 'Standard' },
      sport_muscle:      { name: 'Declasse Muscle', icon: '🏎️', type: 'Sport' },
      suv_armored:       { name: 'Armored SUV', icon: '🚙', type: 'Armored' },
      jeep_military:     { name: 'HVY Jeep', icon: '🚙', type: 'Off-road' },
      motorcycle_sport:  { name: 'Sport Bike', icon: '🏍️', type: 'Motorcycle' },
      truck_civilian:    { name: 'Box Truck', icon: '🚛', type: 'Utility' },
      helicopter_civ:    { name: 'Maverick', icon: '🚁', type: 'Helicopter' },
    };

    for (let i = 0; i < g.garageVehicles.length; i++) {
      const defId = g.garageVehicles[i];
      const data = vehicleData[defId] || { name: defId, icon: '🚗', type: 'Unknown' };
      const vy = startY + i * 65;

      // Card bg
      ctx.fillStyle = 'rgba(20,26,38,0.7)';
      ctx.strokeStyle = 'rgba(74,158,255,0.08)';
      ctx.lineWidth = 1;
      ctx.fillRect(px + 15, vy, panelW - 30, 55);
      ctx.strokeRect(px + 15, vy, panelW - 30, 55);

      // Number key
      ctx.fillStyle = '#4a9eff';
      ctx.font = 'bold 14px Consolas, monospace';
      ctx.textAlign = 'left';
      ctx.fillText(`[${i + 1}]`, px + 28, vy + 32);

      // Vehicle icon
      ctx.font = '24px sans-serif';
      ctx.fillText(data.icon, px + 56, vy + 32);

      // Vehicle name
      ctx.fillStyle = '#c9d4e3';
      ctx.font = 'bold 12px Share Tech Mono, monospace';
      ctx.fillText(data.name, px + 90, vy + 25);

      // Vehicle type
      ctx.fillStyle = '#667788';
      ctx.font = '9px Share Tech Mono, monospace';
      ctx.fillText(data.type, px + 90, vy + 40);

      // Deploy button hint
      ctx.fillStyle = '#4a9eff';
      ctx.font = '8px Consolas, monospace';
      ctx.textAlign = 'right';
      ctx.fillText('PRESS TO DEPLOY', px + panelW - 22, vy + 32);
    }
  }

  // ─── Garage Upgrade Panel ───────────────────────────────────────────
  // Renders vehicle upgrade options (engine, armor, tires) inside the
  // garage menu when the player owns a nearby vehicle. Shows current
  // level, stat modifiers, and purchase cost. Press U/I/O to upgrade.

  _drawGarageUpgradePanel(ctx, w, h) {
    const g = this.game;
    if (!g.showGarageMenu) return;

    // Find the player's nearest friendly (non-wreck) vehicle within range
    const me = g._getMyPlayer();
    if (!me || !me.alive || !g.vehicleManager) return;
    const v = g.vehicleManager.findNearest(me.position[0], me.position[1], 50);
    if (!v || v.isWreck || v._destroyed) return;

    const panelW = 320;
    const panelH = 260;
    const px = w / 2 + 220; // right side of garage menu
    const py = h / 2 - panelH / 2;

    // Panel background
    ctx.fillStyle = 'rgba(10,14,24,0.92)';
    ctx.strokeStyle = 'rgba(212,168,68,0.2)';
    ctx.lineWidth = 1;
    ctx.fillRect(px, py, panelW, panelH);
    ctx.strokeRect(px, py, panelW, panelH);

    // Top accent (gold)
    const grad = ctx.createLinearGradient(px, py, px + panelW, py);
    grad.addColorStop(0, 'rgba(212,168,68,0.4)');
    grad.addColorStop(0.5, 'rgba(212,168,68,0.7)');
    grad.addColorStop(1, 'rgba(212,168,68,0.4)');
    ctx.fillStyle = grad;
    ctx.fillRect(px, py, panelW, 2);

    // Title
    ctx.fillStyle = '#d4a844';
    ctx.font = 'bold 12px Orbitron, monospace';
    ctx.textAlign = 'center';
    ctx.fillText('⚙ VEHICLE UPGRADES', px + panelW / 2, py + 22);

    // Vehicle name
    ctx.fillStyle = '#c9d4e3';
    ctx.font = '10px Share Tech Mono, monospace';
    ctx.fillText(v.name || v.defId || 'Vehicle', px + panelW / 2, py + 38);

    // Stats bar
    ctx.fillStyle = '#667788';
    ctx.font = '8px Consolas, monospace';
    ctx.textAlign = 'left';
    ctx.fillText(`SPD:${v._maxSpeed || v.speed || 0}  ACC:${v.acceleration || 0}  ARM:${v.armor || 0}  HDG:${v.handling || 0}`, px + 14, py + 54);

    // Separator
    ctx.fillStyle = 'rgba(255,255,255,0.05)';
    ctx.fillRect(px + 10, py + 60, panelW - 20, 1);

    // ── Upgrade Rows ──
    const upgrades = [
      { type: 'engine', label: 'ENGINE', icon: '⚡', desc: 'Speed +8%, Accel +10%, Fuel -8%/lvl' },
      { type: 'armor',  label: 'ARMOR',  icon: '🛡️', desc: 'HP +20%, Armor +1/lvl' },
      { type: 'tires',  label: 'TIRES',  icon: '🔧', desc: 'Handling +1, Braking +1/lvl' },
    ];
    const hotkeys = ['u', 'i', 'o'];

    for (let i = 0; i < upgrades.length; i++) {
      const up = upgrades[i];
      const level = v.upgrades?.[up.type] || 0;
      const maxed = level >= (v._upgradeMax || 3);
      const cost = maxed ? 0 : v.getUpgradeCost(up.type);
      const ry = py + 68 + i * 62;

      // Card bg
      ctx.fillStyle = 'rgba(20,26,38,0.6)';
      ctx.strokeStyle = maxed ? 'rgba(76,175,125,0.15)' : 'rgba(74,158,255,0.08)';
      ctx.lineWidth = 1;
      ctx.fillRect(px + 12, ry, panelW - 24, 54);
      ctx.strokeRect(px + 12, ry, panelW - 24, 54);

      // Icon + label
      ctx.font = '16px sans-serif';
      ctx.textAlign = 'left';
      ctx.fillStyle = maxed ? '#4caf7d' : '#c9d4e3';
      ctx.fillText(`${up.icon} ${up.label}`, px + 22, ry + 20);

      // Level indicators (filled/unfilled dots)
      const maxLvl = v._upgradeMax || 3;
      for (let d = 0; d < maxLvl; d++) {
        const dx = px + 180 + d * 16;
        ctx.fillStyle = d < level ? '#d4a844' : 'rgba(255,255,255,0.1)';
        ctx.beginPath();
        ctx.arc(dx, ry + 15, 5, 0, Math.PI * 2);
        ctx.fill();
        // Glow on filled dots
        if (d < level) {
          ctx.shadowColor = '#d4a844';
          ctx.shadowBlur = 6;
          ctx.fill();
          ctx.shadowBlur = 0;
        }
      }

      // Description
      ctx.fillStyle = '#667788';
      ctx.font = '7px Consolas, monospace';
      ctx.textAlign = 'left';
      ctx.fillText(up.desc, px + 22, ry + 34);

      // Cost / MAXED badge
      if (maxed) {
        ctx.fillStyle = '#4caf7d';
        ctx.font = 'bold 9px Consolas, monospace';
        ctx.textAlign = 'right';
        ctx.fillText('★ MAXED', px + panelW - 18, ry + 20);
      } else {
        ctx.fillStyle = '#d4a844';
        ctx.font = 'bold 9px Consolas, monospace';
        ctx.textAlign = 'right';
        ctx.fillText(`${cost} ₡`, px + panelW - 18, ry + 16);

        // Check if player can afford it — red if insufficient
        const balanceEl = document.getElementById('coin-balance');
        const balance = balanceEl ? parseInt(balanceEl.textContent.replace(/[^0-9-]/g,''), 10) || 0 : 0;
        const canAfford = balance >= cost;

        // Cost in gold if affordable, red if not
        ctx.fillStyle = canAfford ? '#d4a844' : '#e03a3a';
        ctx.font = 'bold 9px Consolas, monospace';
        ctx.textAlign = 'right';
        ctx.fillText(`${cost} ₡`, px + panelW - 18, ry + 16);

        // Buy hint (grayed out if can't afford)
        ctx.fillStyle = canAfford ? '#4a9eff' : 'rgba(224,58,58,0.4)';
        ctx.font = '8px Consolas, monospace';
        ctx.fillText(canAfford ? `[${hotkeys[i].toUpperCase()}]` : '⛔ NEED ₡', px + panelW - 18, ry + 32);
      }
    }

    // Wallet hint
    ctx.fillStyle = '#667788';
    ctx.font = '8px Consolas, monospace';
    ctx.textAlign = 'center';
    ctx.fillText('Coins deducted from wallet on purchase', px + panelW / 2, py + panelH - 10);
  }

  // ─── Garage Proximity Prompt ───────────────────────────────────────
  // Shows a "Press M to open garage" hint when near a garage POI.

  _drawGaragePrompt(ctx, w, h) {
    const g = this.game;
    if (g.showGarageMenu || !g._garagePrompt) return;

    const poi = g._garagePrompt;
    const screenPos = g._worldToScreen(poi.x, poi.y);
    if (!screenPos) return;

    const now = performance.now();
    const pulse = 0.6 + Math.sin(now * 0.004) * 0.4;

    ctx.save();
    ctx.globalAlpha = pulse;

    // POI marker
    ctx.fillStyle = '#4a9eff';
    ctx.font = '22px sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText('🔧', screenPos.x, screenPos.y - 20);

    // Label
    ctx.fillStyle = '#c9d4e3';
    ctx.font = 'bold 10px Share Tech Mono, monospace';
    ctx.fillText('GARAGE', screenPos.x, screenPos.y - 36);

    // Press M prompt
    ctx.fillStyle = `rgba(74,158,255,${0.5 + pulse * 0.5})`;
    ctx.font = 'bold 9px Consolas, monospace';
    ctx.fillText('[M] OPEN GARAGE', screenPos.x, screenPos.y - 48);

    ctx.restore();
  }

  // ─── Tactical Throw Indicator ───────────────────────────────────────

  _drawTacticalThrow(ctx, w, h) {
    const g = this.game;
    const tact = g.tacticalSlot;
    if (!tact) return;

    const x = w - 120;
    const y = h - 85; // aligned with weapon slot indicators

    ctx.fillStyle = 'rgba(0,0,0,0.5)';
    ctx.fillRect(x, y, 110, 26);
    ctx.strokeStyle = 'rgba(255,255,255,0.15)';
    ctx.lineWidth = 1;
    ctx.strokeRect(x, y, 110, 26);

    ctx.font = '10px Consolas, monospace';
    ctx.textAlign = 'left';
    ctx.textBaseline = 'middle';
    ctx.fillStyle = '#d4a844';
    ctx.fillText('[G]', x + 6, y + 13);

    ctx.fillStyle = 'rgba(200,212,227,0.7)';
    const name = tact.name || 'Throwable';
    ctx.fillText(name.substring(0, 12), x + 24, y + 13);

    if (g.tacticalCooldown > 0) {
      const cdPct = g.tacticalCooldown / 2000;
      ctx.fillStyle = `rgba(0,0,0,${0.3 + cdPct * 0.5})`;
      ctx.fillRect(x, y, 110 * cdPct, 26);
      ctx.fillStyle = '#e03a3a';
      ctx.font = '8px Consolas, monospace';
      ctx.textAlign = 'center';
      ctx.fillText(`${(g.tacticalCooldown / 1000).toFixed(1)}s`, x + 55, y + 13);
    }
    ctx.textBaseline = 'alphabetic';
  }

  // ─── Equipment HUD ────────────────────────────────────────────────
  // Shows deployable equipment slots (sentry, ammo, shield) with cooldowns

  _drawEquipmentHUD(ctx, w, h) {
    const g = this.game;
    const me = g._getMyPlayer();
    if (!me || !me.alive) return;

    const slots = g.equipmentSlots || [];
    if (slots.length === 0) return;

    const activeIdx = g.activeEquipmentIndex || 0;
    const slotH = 22;
    const slotW = 90;
    const startX = 12;
    const startY = h - slotH * slots.length - 70;

    for (let i = 0; i < slots.length; i++) {
      const slot = slots[i];
      const isActive = i === activeIdx;
      const y = startY + i * (slotH + 2);

      ctx.fillStyle = isActive ? 'rgba(224,86,58,0.15)' : 'rgba(0,0,0,0.4)';
      ctx.fillRect(startX, y, slotW, slotH);
      ctx.strokeStyle = isActive ? '#e0563a' : 'rgba(255,255,255,0.1)';
      ctx.lineWidth = isActive ? 1.5 : 0.5;
      ctx.strokeRect(startX, y, slotW, slotH);

      ctx.font = '10px Consolas, monospace';
      ctx.textAlign = 'left';
      ctx.textBaseline = 'middle';
      ctx.fillStyle = slot.cooldown > 0 ? 'rgba(200,212,227,0.3)' : '#c9d4e3';
      ctx.fillText(slot.icon || '🔧', startX + 4, y + slotH / 2);

      if (slot.cooldown > 0) {
        const pct = slot.cooldown / (slot.maxCooldown || 1);
        ctx.fillStyle = 'rgba(0,0,0,0.4)';
        ctx.fillRect(startX + 18, y + slotH - 4, slotW - 22, 3);
        ctx.fillStyle = '#667788';
        ctx.fillRect(startX + 18, y + slotH - 4, (slotW - 22) * pct, 3);
        ctx.fillStyle = 'rgba(200,212,227,0.3)';
        ctx.font = '7px Consolas, monospace';
        ctx.fillText(`${Math.ceil(slot.cooldown / 1000)}s`, startX + slotW - 4, y + slotH / 2);
      } else {
        ctx.fillStyle = 'rgba(200,212,227,0.4)';
        ctx.font = '7px Consolas, monospace';
        ctx.fillText('RDY', startX + slotW - 20, y + slotH / 2);
      }

      ctx.fillStyle = 'rgba(200,212,227,0.2)';
      ctx.font = '7px Consolas, monospace';
      ctx.textAlign = 'right';
      ctx.fillText(`[${i + 1}]`, startX + slotW - 2, y + slotH / 2);

      if (isActive) {
        ctx.fillStyle = '#e0563a';
        ctx.fillRect(startX, y - 1, 3, slotH + 2);
      }
    }
    ctx.textBaseline = 'alphabetic';
  }

  // ─── Movement State Indicators ─────────────────────────────────────
  // Shows sprint/crouch/prone/slide/gyro/peek state in bottom-left

  _drawMovementStateIndicators(ctx, w, h) {
    const g = this.game;
    const me = g._getMyPlayer();
    if (!me || !me.alive) return;
    const ms = g.movementState || {};

    const x = 12;
    let y = h - 50;

    const indicators = [];
    if (ms.tacticalSprinting) indicators.push({ text: '⚡ TACTICAL SPRINT', color: '#ffaa44' });
    else if (ms.sprinting) indicators.push({ text: '🏃 SPRINT', color: '#d4a844' });
    if (ms.sliding) indicators.push({ text: '▶ SLIDE', color: '#44aaff' });
    if (ms.crouching) indicators.push({ text: '▼ CROUCH', color: '#667788' });
    if (ms.proning) indicators.push({ text: '— PRONE', color: '#556677' });
    if (ms.ads) indicators.push({ text: '🎯 ADS', color: '#4a9eff' });
    if (ms.holdBreath) indicators.push({ text: '💨 HOLD BREATH', color: '#aaffff' });
    if (ms.leaning === 'left') indicators.push({ text: '◀ LEAN', color: '#4a9eff' });
    if (ms.leaning === 'right') indicators.push({ text: '▶ LEAN', color: '#4a9eff' });
    if (ms.peekMode) indicators.push({ text: '🔫 PEEK FIRE', color: '#ff4444' });
    if (ms.peekScopeMode) indicators.push({ text: '🎯 PEEK SCOPE', color: '#ff8844' });
    if (ms.gyroEnabled) indicators.push({ text: ms.reverseGyro ? '🔄 GYRO REV' : '🌀 GYRO', color: '#88ff88' });

    for (const ind of indicators) {
      ctx.fillStyle = ind.color;
      ctx.font = 'bold 8px Share Tech Mono, monospace';
      ctx.textAlign = 'left';
      ctx.fillText(ind.text, x, y);
      y -= 14;
    }
  }

  // ─── Fuel Gauge ───────────────────────────────────────────────────
  _drawFuelGauge(ctx, w, h) {
    const g = this.game;
    if (!g._inVehicle) return;
    const vehicle = g.vehicleManager?.findVehicleForPlayer(g.playerId);
    if (!vehicle) return;
    const barW = 80, barH = 6, barX = 12, barY = h - 42 - 4;
    const fuelPct = vehicle.fuel / (vehicle.fuelCapacity || 50);
    const isLow = fuelPct < 0.15, isCut = vehicle._engineCut;
    ctx.fillStyle = "rgba(0,0,0,0.5)";
    ctx.fillRect(barX - 2, barY - 2, barW + 4, barH + 4);
    const clr = isCut ? "#e03a3a" : isLow ? "#d4a844" : "#4488dd";
    ctx.fillStyle = clr;
    ctx.fillRect(barX, barY, barW * fuelPct, barH);
    if (isLow || isCut) {
      const pulse = Math.sin(performance.now() / 300) * 0.4 + 0.6;
      ctx.fillStyle = `rgba(255,200,50,${pulse * 0.3})`;
      ctx.fillRect(barX, barY, barW, barH);
    }
    ctx.fillStyle = isLow || isCut ? "#d4a844" : "#667788";
    ctx.font = "8px Consolas, monospace";
    ctx.textAlign = "left";
    ctx.fillText(isCut ? "⛽ EMPTY" : `⛽ ${Math.round(fuelPct * 100)}%`, barX + barW + 6, barY + 5);
  }

  // ─── Repair / Refuel Prompt ───────────────────────────────────────
  _drawRepairPrompt(ctx, w, h) {
    const g = this.game;
    const me = g._getMyPlayer();
    if (!me || !me.alive || !g.vehicleManager) return;
    const wrk = g.vehicleManager.findNearestWreck(me.position[0], me.position[1], 35);
    if (wrk) {
      const cost = wrk.getRepairCost();
      const sp = g._worldToScreen(wrk.x, wrk.y);
      if (sp.x > -50 && sp.x < g.canvas.width + 50 && sp.y > -50 && sp.y < g.canvas.height + 50) {
        const pulse = 0.7 + Math.sin(performance.now() / 500) * 0.3;
        ctx.save(); ctx.globalAlpha = pulse;
        ctx.font = "bold 11px Share Tech Mono, monospace";
        ctx.textAlign = "center";
        ctx.fillStyle = "#d4a844";
        ctx.fillText(`🔧 [X] REPAIR (${cost} war_cn)`, sp.x, sp.y - 12);
        ctx.font = "9px Share Tech Mono, monospace";
        ctx.fillStyle = "rgba(200,212,227,0.5)";
        ctx.fillText("WRECKED VEHICLE", sp.x, sp.y + 4);
        ctx.restore();
      }
    }
    if (g._inVehicle) {
      const v = g.vehicleManager.findVehicleForPlayer(g.playerId);
      if (v && v.fuel < v.fuelCapacity) {
        const px = me.position[0] * 12, py = me.position[1] * 12;
        const gas = g.world?.getNearestPOI(px, py, "gas_station");
        if (gas) {
          const sp = g._worldToScreen(gas.x / 12, gas.y / 12);
          if (sp.x > -50 && sp.x < g.canvas.width + 50 && sp.y > -50 && sp.y < g.canvas.height + 50) {
            const pulse = 0.7 + Math.sin(performance.now() / 500 + 1) * 0.3;
            ctx.save(); ctx.globalAlpha = pulse;
            ctx.font = "bold 11px Share Tech Mono, monospace";
            ctx.textAlign = "center";
            ctx.fillStyle = "#4488dd";
            ctx.fillText("⛽ [X] REFUEL", sp.x, sp.y - 18);
            ctx.restore();
          }
        }
      }
    }
  }
}
