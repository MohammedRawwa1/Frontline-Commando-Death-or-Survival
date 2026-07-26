// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — CRATE OPENING ANIMATION
// ═════════════════════════════════════════════════════════════════════
// Spinning crate with particle burst, rarity reveal effects,
// and procedurally generated sound effects via AudioEngine.
// Triggered when a player buys and opens a lootbox/crate.
// ═════════════════════════════════════════════════════════════════════

import { AudioEngine } from "./audio.js";

export class CrateOpeningAnimation {
  constructor() {
    this._overlay = null;
    this._audio = null;
    this._stopSpinSound = null;
    this._canvas = null;
    this._ctx = null;
    this._active = false;
    this._animationId = null;
    this._resolve = null;
    this._particles = [];
    this._stars = [];
    this._sparkles = [];
    this._phase = 'idle'; // idle | spinning | bursting | revealing | done
    this._phaseTimer = 0;
    this._crateAngle = 0;
    this._burstRadius = 0;
    this._screenShake = 0;
    this._itemName = '';
    this._itemRarity = '';
    this._itemIcon = '';
    this._itemType = '';
    this._isPity = false;
  }

  // ─── Rarity Configuration ──────────────────────────────────────

  static RARITY_COLORS = {
    common:    { primary: '#9aa0b0', glow: 'rgba(154,160,176,0.6)', name: 'COMMON',    particles: 20, shake: 0,  burstSize: 80  },
    uncommon:  { primary: '#4caf7d', glow: 'rgba(76,175,125,0.7)',  name: 'UNCOMMON',  particles: 30, shake: 0,  burstSize: 100 },
    rare:      { primary: '#4a9eff', glow: 'rgba(74,158,255,0.7)',  name: 'RARE',      particles: 45, shake: 2,  burstSize: 130 },
    epic:      { primary: '#a855f7', glow: 'rgba(168,85,247,0.7)',  name: 'EPIC',      particles: 60, shake: 4,  burstSize: 160 },
    legendary: { primary: '#d4a844', glow: 'rgba(212,168,68,0.8)',  name: 'LEGENDARY', particles: 80, shake: 8,  burstSize: 200 },
    exotic:    { primary: '#ff4477', glow: 'rgba(255,68,119,0.8)',  name: 'EXOTIC',    particles: 100,shake: 12, burstSize: 240 },
    mythic:    { primary: '#ff66ff', glow: 'rgba(255,102,255,0.8)', name: 'MYTHIC',    particles: 120,shake: 16, burstSize: 280 },
    heirloom:  { primary: '#ffaa00', glow: 'rgba(255,170,0,0.9)',   name: 'HEIRLOOM',  particles: 150,shake: 20, burstSize: 320 },
  };

  static TYPE_ICONS = {
    weapon: '🔫', armor: '🛡️', attachment: '🔧', crate: '📦',
    credits: '🪙', exotic: '💎', consumable: '🧪', bundle: '📦',
    cosmetic: '🎨', blueprint: '📐', camo: '🎨',
  };

  // ─── Open ──────────────────────────────────────────────────────

  /**
   * Show the crate opening animation.
   * @param {object} result - CrateOpenResult from the API
   * @param {object} [opts] - Options
   * @param {string} [opts.crateName] - Name of the crate being opened
   * @returns {Promise<void>} Resolves when the player dismisses the animation
   */
  open(result, opts = {}) {
    return new Promise((resolve) => {
      if (this._active) { resolve(); return; }
      this._resolve = resolve;
      this._active = true;
      this._phase = 'spinning';
      this._phaseTimer = 0;
      this._crateAngle = 0;
      this._burstRadius = 0;
      this._screenShake = 0;
      this._particles = [];
      this._stars = [];
      this._sparkles = [];

      // Determine rarity (check result fields)
      const rarity = (result.rarity || 'common').toLowerCase();
      const cfg = CrateOpeningAnimation.RARITY_COLORS[rarity] || CrateOpeningAnimation.RARITY_COLORS.common;

      this._itemRarity = rarity;
      this._itemName = result.item_id || 'Unknown Item';
      this._itemType = result.item_type || 'item';
      this._itemID = result.item_id || '';
      this._itemIcon = CrateOpeningAnimation.TYPE_ICONS[this._itemType] || '📦';
      this._isPity = result.pity_pull || false;
      this._cfg = cfg;
      this._crateName = opts.crateName || 'SUPPLY CRATE';
      this._camoColor = null;

      // Load camo-specific data if this is a camo drop
      if (this._itemType === 'camo' || this._itemType === 'cosmetic') {
        this._loadCamoColor(this._itemID).then(color => {
          this._camoColor = color;
          // Update swatch if it already exists
          const swatch = document.getElementById('crate-camo-swatch');
          if (swatch && color) {
            swatch.innerHTML = `<svg width="48" height="48" viewBox="0 0 48 48" style="border-radius:8px;">
              <rect width="48" height="48" fill="${color.base}"/>
              <rect y="14" width="48" height="8" fill="${color.accent}" opacity="0.6"/>
              <rect y="28" width="48" height="4" fill="${color.accent}" opacity="0.4"/>
            </svg>`;
          }
          // Update the name if we have a proper name
          if (color && color.name) {
            const nameEl = document.getElementById('crate-item-name');
            if (nameEl) nameEl.textContent = color.name;
          }
        }).catch(() => {});
      }

      // Build or show overlay
      this._ensureOverlay();
      this._overlay.classList.add('active');
      this._overlay.style.setProperty('--rarity-color', cfg.primary);
      this._overlay.style.setProperty('--rarity-glow', cfg.glow);

      // Update crate name / status
      // Initialize audio lazily on first open
    if (!this._audio) {
      this._audio = new AudioEngine();
      this._audio.init().catch(() => {});
    }
    if (this._audio) this._audio.resume();

    this._el('crate-name').textContent = this._crateName;
      this._el('crate-status').textContent = 'UNLOCKING';
      this._el('crate-result').style.display = 'none';
      this._el('crate-pity').style.display = 'none';
      this._el('crate-close-btn').style.display = 'none';
      this._el('crate-click-hint').style.display = 'none';
      this._el('crate-actions').style.display = 'none';
      this._el('crate-eq-camo-btn').style.display = 'none';
      this._el('crate-camo-swatch').innerHTML = '';

      // Reset canvas — use setTransform to avoid cumulative scale on repeated opens
      const rect = this._canvas.getBoundingClientRect();
      this._canvas.width = rect.width * window.devicePixelRatio;
      this._canvas.height = rect.height * window.devicePixelRatio;
      this._ctx.setTransform(window.devicePixelRatio, 0, 0, window.devicePixelRatio, 0, 0);
      this._W = rect.width;
      this._H = rect.height;

      // Background stars
      for (let i = 0; i < 50; i++) {
        this._stars.push({
          x: Math.random() * this._W, y: Math.random() * this._H,
          size: Math.random() * 2 + 0.5, alpha: Math.random() * 0.6 + 0.1,
          speed: Math.random() * 0.5 + 0.1,
        });
      }

      this._animate();
    });
  }

  // ─── DOM helpers ───────────────────────────────────────────────

  _el(id) { return this._overlay?.querySelector(`#${id}`) || document.getElementById(id); }

  _ensureOverlay() {
    if (this._overlay) return;
    // Create overlay dynamically
    const div = document.createElement('div');
    div.id = 'crate-opening-overlay';
    div.innerHTML = `
      <canvas id="crate-canvas"></canvas>
      <div id="crate-content">
        <div id="crate-header">
          <div id="crate-name">SUPPLY CRATE</div>
          <div id="crate-status">UNLOCKING</div>
        </div>
        <div id="crate-spinner">
          <div id="crate-box">
            <div id="crate-box-front">📦</div>
            <div id="crate-box-back">📦</div>
            <div id="crate-box-left">📦</div>
            <div id="crate-box-right">📦</div>
            <div id="crate-box-top">📦</div>
            <div id="crate-box-bottom">📦</div>
          </div>
          <div id="crate-glow-ring"></div>
        </div>
        <div id="crate-result">
          <div id="crate-rarity-badge"></div>
          <div id="crate-item-icon"></div>
          <div id="crate-item-name"></div>
          <div id="crate-item-type"></div>
          <div id="crate-camo-swatch" style="margin-top:8px;display:none;"></div>
          <div id="crate-pity">🎯 PITY PULL</div>
        </div>
        <div id="crate-actions" style="margin-top:16px;display:none;flex-direction:column;gap:8px;align-items:center;">
          <button id="crate-eq-camo-btn" class="btn btn-sm btn-secondary" style="display:none;">🎨 EQUIP TO CURRENT WEAPON</button>
        </div>
        <button id="crate-close-btn" class="btn btn-primary" style="display:none;">CONTINUE</button>
        <div id="crate-click-hint" style="margin-top:8px;display:none;">CLICK TO CONTINUE</div>
      </div>
    `;
    // Append styles
    const style = document.createElement('style');
    style.textContent = `
      #crate-opening-overlay {
        position: fixed; top: 0; left: 0; width: 100%; height: 100%;
        z-index: 500; background: rgba(0,0,0,0.88);
        display: none; align-items: center; justify-content: center;
        flex-direction: column;
        backdrop-filter: blur(4px);
      }
      #crate-opening-overlay.active { display: flex; }

      #crate-canvas {
        position: absolute; top: 0; left: 0;
        width: 100%; height: 100%; pointer-events: none;
      }

      #crate-content {
        position: relative; z-index: 1;
        text-align: center;
        width: 400px;
        transition: all 0.3s;
      }

      #crate-header { margin-bottom: 24px; }
      #crate-name {
        font-family: 'Orbitron', monospace;
        font-size: 16px; letter-spacing: 4px;
        color: var(--text-dim); text-transform: uppercase;
      }
      #crate-status {
        font-family: 'Share Tech Mono', monospace;
        font-size: 12px; letter-spacing: 3px;
        color: var(--rarity-color); margin-top: 4px;
        animation: cratePulse 0.8s ease-in-out infinite alternate;
      }

      #crate-spinner {
        position: relative;
        width: 160px; height: 160px;
        margin: 0 auto 24px;
        perspective: 600px;
      }

      #crate-box {
        width: 120px; height: 120px;
        position: absolute; top: 20px; left: 20px;
        transform-style: preserve-3d;
        animation: crateSpin 2s linear infinite;
      }

      #crate-box > div {
        position: absolute;
        width: 120px; height: 120px;
        display: flex; align-items: center; justify-content: center;
        font-size: 64px;
        background: rgba(20,28,40,0.9);
        border: 2px solid var(--rarity-color, #667788);
        border-radius: 12px;
        box-shadow: inset 0 0 20px rgba(0,0,0,0.5), 0 0 10px var(--rarity-glow, transparent);
        backface-visibility: hidden;
        will-change: transform;
      }

      #crate-box-front  { transform: translateZ(60px); }
      #crate-box-back   { transform: rotateY(180deg) translateZ(60px); }
      #crate-box-left   { transform: rotateY(-90deg) translateZ(60px); }
      #crate-box-right  { transform: rotateY(90deg) translateZ(60px); }
      #crate-box-top    { transform: rotateX(90deg) translateZ(60px); }
      #crate-box-bottom { transform: rotateX(-90deg) translateZ(60px); }

      @keyframes crateSpin {
        0%   { transform: rotateX(-10deg) rotateY(0deg); }
        100% { transform: rotateX(-10deg) rotateY(360deg); }
      }

      #crate-glow-ring {
        position: absolute; top: 10px; left: 10px;
        width: 140px; height: 140px;
        border-radius: 50%;
        border: 2px solid var(--rarity-color, #667788);
        box-shadow: 0 0 30px var(--rarity-glow, transparent),
                    0 0 60px var(--rarity-glow, transparent);
        animation: ringPulse 1.5s ease-in-out infinite alternate;
        opacity: 0.5;
      }

      @keyframes ringPulse {
        0%   { transform: scale(0.9); opacity: 0.3; }
        100% { transform: scale(1.1); opacity: 0.7; }
      }

      @keyframes cratePulse {
        0%   { opacity: 0.5; }
        100% { opacity: 1; }
      }

      #crate-result { display: none; margin-top: 16px; }
      #crate-rarity-badge {
        display: inline-block;
        padding: 4px 16px;
        border-radius: 4px;
        font-family: 'Orbitron', monospace;
        font-size: 12px; letter-spacing: 3px;
        background: var(--rarity-color);
        color: var(--bg-primary);
        margin-bottom: 12px;
      }
      #crate-item-icon { font-size: 72px; margin: 8px 0; }
      #crate-item-name {
        font-family: 'Share Tech Mono', monospace;
        font-size: 20px; letter-spacing: 2px;
        color: var(--text-bright);
      }
      #crate-item-type {
        font-size: 12px; letter-spacing: 2px;
        color: var(--text-dim); text-transform: uppercase;
        margin-top: 4px;
      }
      #crate-pity {
        font-family: 'Share Tech Mono', monospace;
        font-size: 11px; letter-spacing: 2px;
        color: var(--gold); margin-top: 8px;
        display: none;
      }

      #crate-click-hint {
        font-family: 'Share Tech Mono', monospace;
        font-size: 10px; letter-spacing: 2px;
        color: var(--text-dim); margin-top: 16px;
        display: none;
        animation: cratePulse 1s ease-in-out infinite alternate;
      }

      #crate-close-btn { margin-top: 16px; display: none; }

      @keyframes itemReveal {
        0%   { transform: scale(0.3) rotateY(180deg); opacity: 0; }
        60%  { transform: scale(1.2) rotateY(-10deg); opacity: 1; }
        100% { transform: scale(1) rotateY(0deg); opacity: 1; }
      }

      .reveal-anim {
        animation: itemReveal 0.6s cubic-bezier(0.34, 1.56, 0.64, 1) forwards;
      }

      @media (max-width: 480px) {
        #crate-content { width: 90%; }
        #crate-box { width: 90px; height: 90px; top: 35px; left: 35px; }
        #crate-box > div { width: 90px; height: 90px; font-size: 48px; }
        #crate-box-front  { transform: translateZ(45px); }
        #crate-box-back   { transform: rotateY(180deg) translateZ(45px); }
        #crate-box-left   { transform: rotateY(-90deg) translateZ(45px); }
        #crate-box-right  { transform: rotateY(90deg) translateZ(45px); }
        #crate-box-top    { transform: rotateX(90deg) translateZ(45px); }
        #crate-box-bottom { transform: rotateX(-90deg) translateZ(45px); }
        #crate-glow-ring { width: 110px; height: 110px; top: 25px; left: 25px; }
        #crate-spinner { width: 120px; height: 120px; }
      }
    `;
    document.body.appendChild(style);
    document.body.appendChild(div);

    this._overlay = div;
    this._canvas = div.querySelector('#crate-canvas');
    this._ctx = this._canvas.getContext('2d');

    // Close button
    const closeBtn = div.querySelector('#crate-close-btn');
    closeBtn.addEventListener('click', (e) => { e.stopPropagation(); this._dismiss(); });

    // Equip camo button (shown for camo drops)
    const eqBtn = div.querySelector('#crate-eq-camo-btn');
    eqBtn.addEventListener('click', async (e) => {
      e.stopPropagation();
      eqBtn.disabled = true;
      eqBtn.textContent = 'APPLYING...';
      try {
        const api = window.__api;
        if (!api) { throw new Error('API not available'); }
        const inv = await api.getInventory();
        if (!inv || !inv.equipment?.weapon) {
          eqBtn.textContent = '⚠ NO WEAPON EQUIPPED';
          setTimeout(() => { eqBtn.disabled = false; eqBtn.textContent = '🎨 EQUIP TO CURRENT WEAPON'; }, 2000);
          return;
        }
        await api.equipCamo(this._itemID, inv.equipment.weapon);
        eqBtn.textContent = '✓ EQUIPPED!';
        eqBtn.style.borderColor = 'var(--green)';
        eqBtn.style.color = 'var(--green)';
      } catch (err) {
        eqBtn.textContent = '⚠ EQUIP FAILED';
        setTimeout(() => { eqBtn.disabled = false; eqBtn.textContent = '🎨 EQUIP TO CURRENT WEAPON'; }, 2000);
      }
    });

    // Click to skip/continue (only after reveal)
    div.addEventListener('click', () => {
      if (this._phase === 'revealing' || this._phase === 'done') {
        this._dismiss();
      }
    });
  }

  // ─── Camo Color Loader ────────────────────────────────────────
  // Loads camo color data from the camo-renderer module for the reveal.

  async _loadCamoColor(camoId) {
    try {
      const mod = await import("./camo-renderer.js");
      if (mod.getCamoColor) {
        return mod.getCamoColor(camoId);
      }
    } catch { /* fallback */ }
    return null;
  }

  // ─── Particle System ────────────────────────────────────────────

  _emitBurst(count, cx, cy, color, speed, sizeRange) {
    for (let i = 0; i < count; i++) {
      const angle = Math.random() * Math.PI * 2;
      const spd = (Math.random() * 0.5 + 0.2) * (speed || 1);
      const hue = parseInt(color.replace('#', ''), 16) || 200;
      this._particles.push({
        x: cx + (Math.random() - 0.5) * 20,
        y: cy + (Math.random() - 0.5) * 20,
        vx: Math.cos(angle) * spd * (Math.random() * 3 + 1),
        vy: Math.sin(angle) * spd * (Math.random() * 3 + 1),
        size: (Math.random() * (sizeRange?.[0] || 3) + (sizeRange?.[1] || 1)),
        alpha: 1,
        decay: Math.random() * 0.02 + 0.008,
        color: color,
        hue: hue,
        life: 1,
      });
    }
  }

  _emitSparkleBurst(count, cx, cy, color) {
    for (let i = 0; i < count; i++) {
      const angle = Math.random() * Math.PI * 2;
      const spd = Math.random() * 4 + 1;
      this._sparkles.push({
        x: cx, y: cy,
        vx: Math.cos(angle) * spd,
        vy: Math.sin(angle) * spd - 1,
        size: Math.random() * 3 + 1,
        alpha: 1,
        decay: Math.random() * 0.03 + 0.01,
        color: color,
        life: 1,
        rotation: Math.random() * Math.PI * 2,
        rotationSpeed: (Math.random() - 0.5) * 0.2,
      });
    }
  }

  _drawParticles(ctx, w, h) {
    // Update and draw burst particles
    for (let i = this._particles.length - 1; i >= 0; i--) {
      const p = this._particles[i];
      p.x += p.vx;
      p.y += p.vy;
      p.vy += 0.02; // gravity
      p.vx *= 0.99; // drag
      p.vy *= 0.99;
      p.alpha -= p.decay;
      p.life -= p.decay;
      if (p.life <= 0 || p.alpha <= 0) { this._particles.splice(i, 1); continue; }

      ctx.save();
      ctx.globalAlpha = p.alpha;
      ctx.beginPath();
      ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2);
      ctx.fillStyle = p.color;
      ctx.shadowColor = p.color;
      ctx.shadowBlur = 15;
      ctx.fill();
      ctx.restore();
    }

    // Draw sparkle stars
    for (let i = this._sparkles.length - 1; i >= 0; i--) {
      const s = this._sparkles[i];
      s.x += s.vx;
      s.y += s.vy;
      s.vy += 0.05;
      s.alpha -= s.decay;
      s.life -= s.decay;
      s.rotation += s.rotationSpeed;
      if (s.life <= 0 || s.alpha <= 0) { this._sparkles.splice(i, 1); continue; }

      ctx.save();
      ctx.globalAlpha = s.alpha;
      ctx.translate(s.x, s.y);
      ctx.rotate(s.rotation);

      // Star shape
      const size = s.size;
      ctx.beginPath();
      for (let j = 0; j < 4; j++) {
        const a = (j / 4) * Math.PI * 2 - Math.PI / 2;
        const r = j % 2 === 0 ? size : size * 0.4;
        if (j === 0) ctx.moveTo(Math.cos(a) * r, Math.sin(a) * r);
        else ctx.lineTo(Math.cos(a) * r, Math.sin(a) * r);
      }
      ctx.closePath();
      ctx.fillStyle = s.color;
      ctx.shadowColor = s.color;
      ctx.shadowBlur = 20;
      ctx.fill();
      ctx.restore();
    }
  }

  _drawShake() {
    if (this._screenShake > 0) {
      const shakeX = (Math.random() - 0.5) * this._screenShake;
      const shakeY = (Math.random() - 0.5) * this._screenShake;
      this._overlay.style.transform = `translate(${shakeX}px, ${shakeY}px)`;
      this._screenShake *= 0.92;
      if (this._screenShake < 0.5) {
        this._screenShake = 0;
        this._overlay.style.transform = '';
      }
    }
  }

  // ─── Animation Loop ────────────────────────────────────────────

  _animate() {
    if (!this._active) return;
    this._animationId = requestAnimationFrame(() => this._animate());

    const ctx = this._ctx;
    const w = this._W;
    const h = this._H;

    // Clear canvas
    ctx.clearRect(0, 0, w, h);

    // Phase timings (ms)
    const SPIN_DURATION = 2200;
    const BURST_DURATION = 600;
    const REVEAL_DELAY = 300;

    this._phaseTimer += 16;

    switch (this._phase) {
      case 'spinning': {
        // Start spinning sound on first frame of this phase
        if (this._phaseTimer < 32 && this._audio) {
          this._stopSpinSound = this._audio.playCrateSpin();
        }

        // Draw background stars
        for (const st of this._stars) {
          st.y -= st.speed;
          if (st.y < 0) { st.y = h; st.x = Math.random() * w; }
          ctx.beginPath();
          ctx.arc(st.x, st.y, st.size, 0, Math.PI * 2);
          ctx.fillStyle = `rgba(200,212,227,${st.alpha * 0.3})`;
          ctx.fill();
        }

        if (this._phaseTimer >= SPIN_DURATION) {
          this._phase = 'bursting';
          this._phaseTimer = 0;
          // Stop spinning sound
          if (this._stopSpinSound) {
            this._stopSpinSound();
            this._stopSpinSound = null;
          }
          // Play burst sound
          if (this._audio) this._audio.playCrateBurst();
          this._el('crate-status').textContent = 'ACQUIRING';
          // Emit burst from center
          const burstColor = this._cfg.primary;
          this._emitBurst(this._cfg.particles * 2, w / 2, h / 2, burstColor, 2, [6, 2]);
          this._emitSparkleBurst(this._cfg.particles, w / 2, h / 2, '#ffffff');
          // Emit secondary burst with slightly different hue
          this._emitBurst(Math.floor(this._cfg.particles * 0.5), w / 2, h / 2 + 30, '#ffffff', 1.5, [3, 1]);
        }
        break;
      }

      case 'bursting': {
        // Continue drawing stars
        for (const st of this._stars) {
          st.y -= st.speed;
          if (st.y < 0) { st.y = h; st.x = Math.random() * w; }
          ctx.beginPath();
          ctx.arc(st.x, st.y, st.size, 0, Math.PI * 2);
          ctx.fillStyle = `rgba(200,212,227,${st.alpha * 0.3})`;
          ctx.fill();
        }

        // Draw burst particles
        this._drawParticles(ctx, w, h);

        // Screen shake
        if (this._cfg.shake > 0 && this._phaseTimer < 400) {
          this._screenShake = this._cfg.shake * (1 - this._phaseTimer / 400);
        }
        this._drawShake();

        // Crate box fade out speed
        const box = this._el('crate-box');
        if (box && this._phaseTimer < 350) {
          const fadeOut = Math.max(0, 1 - this._phaseTimer / 350);
          box.style.opacity = fadeOut;
          this._el('crate-glow-ring').style.opacity = fadeOut * 0.5;
        }

        if (this._phaseTimer >= BURST_DURATION) {
          this._phase = 'revealing';
          this._phaseTimer = 0;

          // Play rarity reveal fanfare
          if (this._audio) this._audio.playCrateReveal(this._itemRarity);

          // Hide spinner
          this._el('crate-spinner').style.display = 'none';
          this._el('crate-status').textContent = 'ACQUIRED';

          // Show result
          const resultEl = this._el('crate-result');
          resultEl.style.display = 'block';
          resultEl.classList.remove('reveal-anim');
          // Force reflow
          void resultEl.offsetWidth;
          resultEl.classList.add('reveal-anim');

          this._el('crate-rarity-badge').textContent = this._cfg.name;
          this._el('crate-rarity-badge').style.background = this._cfg.primary;
          this._el('crate-rarity-badge').style.color = '#000';
          this._el('crate-item-icon').textContent = this._itemIcon;
          this._el('crate-item-name').textContent = this._itemName;
          this._el('crate-item-type').textContent = this._itemType.toUpperCase();

          if (this._isPity) {
            this._el('crate-pity').style.display = 'block';
          }

          // Show camo-specific UI for camo/weapon skin drops
          if (this._itemType === 'camo' || this._itemType === 'cosmetic') {
            this._el('crate-actions').style.display = 'flex';
            this._el('crate-eq-camo-btn').style.display = 'inline-block';
            // The camo swatch was already loaded via _loadCamoColor in open()
          }

          // Emit a second burst for reveal
          this._emitBurst(this._cfg.particles * 1.5, w / 2, h / 2, this._cfg.primary, 3, [4, 1]);
          this._emitSparkleBurst(Math.floor(this._cfg.particles * 1.2), w / 2, h / 2, '#ffffff');
          this._emitSparkleBurst(Math.floor(this._cfg.particles * 0.6), w / 2, h / 2, this._cfg.primary);
        }
        break;
      }

      case 'revealing': {
        // Draw remaining particles
        this._drawParticles(ctx, w, h);

        // Screen shake decay
        this._screenShake *= 0.95;
        this._drawShake();

        // Add occasional sparkles during reveal
        if (this._phaseTimer % 600 < 16 && this._particles.length < 30) {
          this._emitSparkleBurst(5, w / 2, h / 2, this._cfg.primary);
        }

        if (this._phaseTimer >= REVEAL_DELAY) {
          // Show close button and hint after reveal is done
          if (this._el('crate-close-btn').style.display !== 'block') {
            this._el('crate-close-btn').style.display = 'inline-block';
            this._el('crate-click-hint').style.display = 'block';
            this._phase = 'done';
          }
        }
        break;
      }

      case 'done': {
        // Draw remaining particles slowly
        this._drawParticles(ctx, w, h);
        break;
      }
    }
  }

  // ─── Dismiss ────────────────────────────────────────────────────

  _dismiss() {
    if (!this._active) return;
    this._active = false;
    if (this._animationId) {
      cancelAnimationFrame(this._animationId);
      this._animationId = null;
    }
    this._overlay.classList.remove('active');
    this._overlay.style.transform = '';    // Stop any running spin sound
    if (this._stopSpinSound) {
      this._stopSpinSound();
      this._stopSpinSound = null;
    }

    // Reset spinner for next use
    this._el('crate-spinner').style.display = '';
    const box = this._el('crate-box');
    if (box) box.style.opacity = 1;
    const ring = this._el('crate-glow-ring');
    if (ring) ring.style.opacity = 0.5;
    if (this._resolve) {
      this._resolve();
      this._resolve = null;
    }
  }
}

// Singleton export
export const crateAnimation = new CrateOpeningAnimation();
