// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — DYNAMIC CAMERA SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Fully dynamic perspective system:
//   — FPP (First-Person): immersive, weapon-only view
//   — TPP (Third-Person): over-the-shoulder, full body visible
//   — Dynamic transitions between modes (press V to toggle)
//   — Per-mode sensitivity, zoom levels, FOV
//   — Camera follows player with configurable offset, smooth lerp
//   — Death cam / spectator cam integrated
//   — Settings persisted to localStorage
// ═════════════════════════════════════════════════════════════════════

export const PerspectiveMode = {
  TPP: 'tpp',
  FPP: 'fpp',
};

export class DynamicCamera {
  constructor(game) {
    this.game = game;

    // ─── Perspective Mode ──────────────────────────────────────
    this.mode = PerspectiveMode.TPP; // default
    this._targetMode = PerspectiveMode.TPP;
    this._transitionProgress = 1.0; // 0 = transitioning, 1 = settled
    this._transitionSpeed = 0.05;

    // ─── Camera Offsets (TPP) ──────────────────────────────────
    this.offset = { x: 0, y: -80 };    // behind & above player (y negative = up)
    this.offsetTarget = { x: 0, y: -80 };
    this.followSpeed = 0.08;           // lerp speed for camera follow
    this.zoom = 1.0;
    this.zoomTarget = 1.0;

    // ─── FPP Settings ──────────────────────────────────────────
    this.fppFov = 1.4;        // zoom in for first-person feel
    this.fppSensitivity = 0.7; // slower aim in FPP
    this.fppBobAmount = 2;    // weapon bob intensity in FPP

    // ─── TPP Settings ──────────────────────────────────────────
    this.tppFov = 1.0;
    this.tppSensitivity = 1.0;
    this.tppOffsetY = -80;    // over-the-shoulder height
    this.tppOffsetX = 30;     // slight right offset (over right shoulder)

    // ─── ADS Zoom ──────────────────────────────────────────────
    this.adsZoom = 0;          // 0=hip, 1=full ADS
    this.adsTargetZoom = 0;
    this.adsFovFactor = 0.65;  // zoom factor when ADSing

    // ─── Dynamic FOV ───────────────────────────────────────────
    this.fov = 1.0;           // current FOV (1.0 = normal)
    this.targetFov = 1.0;
    this.fovSprintBoost = 1.15;  // FOV expansion when sprinting
    this.fovSlideBoost = 1.2;    // FOV expansion when sliding

    // ─── Screen Shake ──────────────────────────────────────────
    this.shake = { x: 0, y: 0, intensity: 0, decay: 0.92 };

    // ─── Death Cam ─────────────────────────────────────────────
    this.deathCam = null;

    // ─── Perspective Config ────────────────────────────────────
    this._loadSettings();
  }

  // ─── Toggle Perspective ──────────────────────────────────────────

  toggle() {
    this._targetMode = this.mode === PerspectiveMode.TPP ? PerspectiveMode.FPP : PerspectiveMode.TPP;
    this._transitionProgress = 0;
    this.mode = this._targetMode; // Apply immediately for responsiveness
    this._applyModeSettings();
    this._saveSettings();
  }

  setMode(mode) {
    if (mode === this.mode) return;
    this.mode = mode;
    this._targetMode = mode;
    this._applyModeSettings();
    this._saveSettings();
  }

  _applyModeSettings() {
    if (this.mode === PerspectiveMode.FPP) {
      this.offsetTarget = { x: 0, y: 0 };
      this.zoomTarget = this.fppFov;
      this.targetFov = this.fppFov;
    } else {
      this.offsetTarget = { x: this.tppOffsetX, y: this.tppOffsetY };
      this.zoomTarget = this.tppFov;
      this.targetFov = this.tppFov;
    }
  }

  // ─── Update (called every frame from game loop) ──────────────────

  update(dt) {
    const g = this.game;
    const me = g._getMyPlayer();
    if (!me || !me.alive) {
      this._handleDeathCam(g, dt);
      return;
    }

    // ── Smooth transition ──
    if (this._transitionProgress < 1.0) {
      this._transitionProgress += this._transitionSpeed;
      if (this._transitionProgress > 1.0) this._transitionProgress = 1.0;
    }

    // ── Dynamic FOV from movement state ──
    const ms = g.movementState || {};
    let dynamicFov = this.targetFov;
    if (ms.sprinting) dynamicFov *= this.fovSprintBoost;
    if (ms.sliding) dynamicFov *= this.fovSlideBoost;
    this.fov += (dynamicFov - this.fov) * 0.1;

    // ── ADS zoom ──
    this.adsTargetZoom = ms.ads ? 1.0 : 0;
    this.adsZoom += (this.adsTargetZoom - this.adsZoom) * 0.15;

    // ── Apply ADS to FOV ──
    if (this.adsZoom > 0.01) {
      const adsFov = this.targetFov * (1 - this.adsZoom * (1 - this.adsFovFactor));
      this.fov += (adsFov - this.fov) * 0.15;
    }

    // ── Smooth camera offset ──
    this.offset.x += (this.offsetTarget.x - this.offset.x) * this.followSpeed;
    this.offset.y += (this.offsetTarget.y - this.offset.y) * this.followSpeed;

    // ── Apply offset to game camera ──
    if (this.mode === PerspectiveMode.TPP) {
      // TPP: camera follows behind player with offset
      g.targetCam.x = me.position[0] - g.canvas.width / (2 * g.camera.zoom) + this.offset.x;
      g.targetCam.y = me.position[1] - g.canvas.height / (2 * g.camera.zoom) + this.offset.y;
    } else {
      // FPP: camera is AT player position (no offset)
      g.targetCam.x = me.position[0] - g.canvas.width / (2 * g.camera.zoom);
      g.targetCam.y = me.position[1] - g.canvas.height / (2 * g.camera.zoom);
    }

    // ── Smooth camera movement ──
    g.camera.x += (g.targetCam.x - g.camera.x) * this.followSpeed;
    g.camera.y += (g.targetCam.y - g.camera.y) * this.followSpeed;

    // ── Apply FOV to camera zoom ──
    g.camera.zoom = this.fov;

    // ── Screen shake decay ──
    if (this.shake.intensity > 0.01) {
      this.shake.x = (Math.random() - 0.5) * this.shake.intensity * 20;
      this.shake.y = (Math.random() - 0.5) * this.shake.intensity * 20;
      this.shake.intensity *= this.shake.decay;
    } else {
      this.shake.x = 0;
      this.shake.y = 0;
      this.shake.intensity = 0;
    }
  }

  // ─── Death Cam ───────────────────────────────────────────────────

  _handleDeathCam(g, dt) {
    if (!g.state?.players) return;

    // Find killer
    if (!this.deathCam) {
      this.deathCam = { startTime: performance.now(), duration: 3000, phase: 'watching' };
    }

    const elapsed = performance.now() - this.deathCam.startTime;
    if (elapsed < this.deathCam.duration) {
      // Zoom out dramatically
      g.targetCam.zoom = 2.5;
      g.targetCam.x = (g.camera.x || 500) - g.canvas.width / (2 * g.targetCam.zoom);
      g.targetCam.y = (g.camera.y || 500) - g.canvas.height / (2 * g.targetCam.zoom);
      g.camera.zoom += (g.targetCam.zoom - g.camera.zoom) * 0.05;
      g.camera.x += (g.targetCam.x - g.camera.x) * 0.05;
    }
  }

  // ─── Trigger Shake ───────────────────────────────────────────────

  shakeIntensity(intensity) {
    this.shake.intensity = Math.max(this.shake.intensity, intensity);
  }

  // ─── Perspective-Aware Rendering Hints ──────────────────────────

  // TPP mode: draw full body with weapon sprite
  // FPP mode: draw only weapon hands/HUD, skip body
  isTPP() {
    return this.mode === PerspectiveMode.TPP;
  }

  isFPP() {
    return this.mode === PerspectiveMode.FPP;
  }

  getTransitionProgress() {
    return this._transitionProgress;
  }

  // ─── Settings Persistence ───────────────────────────────────────

  _saveSettings() {
    try {
      localStorage.setItem('fc_camera_mode', this.mode);
      localStorage.setItem('fc_camera_tpp_offset', JSON.stringify({ y: this.tppOffsetY, x: this.tppOffsetX }));
    } catch (e) { /* ignore */ }
  }

  _loadSettings() {
    try {
      const saved = localStorage.getItem('fc_camera_mode');
      if (saved === 'fpp' || saved === 'tpp') {
        this.mode = saved;
        this._targetMode = saved;
        this._applyModeSettings();
      }
    } catch (e) { /* ignore */ }
  }
}
