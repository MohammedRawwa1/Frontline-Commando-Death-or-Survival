// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — ELITE INPUT MANAGER
// ═════════════════════════════════════════════════════════════════════
// OG player movement system. Every mechanic real operators use.
//
// MOVEMENT: WASD / Arrow keys
//   Shift   = Sprint (increased speed)
//   Double W = Tactical Sprint (burst speed + weapon lowered)
//   Ctrl    = Crouch (slower, smaller hitbox)
//   Z       = Prone (crawl, smallest hitbox)
//   Space   = Jump / Vault
//   C       = Crouch toggle (hold for crouch, tap for toggle)
//
// PEEK / LEAN:
//   Q / E      = Lean left/right (peek corners while ADS)
//   Q+Fire     = Peek fire (lean + shoot)
//   Q+ADS      = Peek scope (lean + ADS + scope)
//   Hold Q or E = Hold lean position
//
// GYRO / REVERSE GYRO:
//   DeviceOrientation-based aim (mobile gyroscope)
//   Reverse Gyro: Invert y-axis for gyro aim (like PUBG Mobile)
//   Toggle with G key or in settings
//
// COMBAT:
//   Left Click = Fire
//   Right Click (hold) = ADS (Aim Down Sights) — zooms + reduces spread
//   Right Click (hold while scoped) = Hold Breath (steady scope)
//   R = Reload
//   1,2,3 = Weapon slots (primary, secondary, melee)
//   4,5,6,7 = Killstreak deployment
//   G = Tactical grenade throw
//   F = Interact / Pick up
//   Tab = Scoreboard
//   M = Minimap toggle
//   C = Toggle control mode (absolute/relative)
//   X = Deploy equipment (sentry/ammo/shield)
//
// ═════════════════════════════════════════════════════════════════════

export class InputManager {
  constructor(game) {
    this.game = game;

    // ─── Key State ──────────────────────────────────────────────
    this.keys = {};
    this.prevKeys = {};
    this._keyJustPressed = {};

    // ─── Movement State ─────────────────────────────────────────
    this.sprinting = false;
    this.tacticalSprinting = false;
    this.crouching = false;
    this.proning = false;
    this.jumping = false;
    this.sliding = false;
    this.ads = false;          // Aim Down Sights
    this.holdBreath = false;   // Sniper breath hold
    this.leaning = 'none';     // 'left', 'right', 'none'
    this.peekMode = false;     // Peek + fire combo
    this.peekScopeMode = false; // Peek + ADS + Scope

    // ─── Gyro State ─────────────────────────────────────────────
    this.gyroEnabled = false;
    this.reverseGyro = false;  // invert y-axis for gyro
    this.gyroSensitivity = 1.0;
    this._gyroAlpha = 0;       // compass heading
    this._gyroBeta = 0;        // front-to-back tilt
    this._gyroGamma = 0;       // left-to-right tilt
    this._gyroInitialized = false;
    this._gyroSupported = false;

    // ─── Timing / Cooldowns ─────────────────────────────────────
    this._lastSpaceTime = 0;
    this._lastWTime = 0;
    this._lastShiftTime = 0;
    this._slideDuration = 600;
    this._slideStartTime = 0;
    this._tactSprintDuration = 800;

    // ─── Key Repeat / Double-Tap ────────────────────────────────
    this._doubleTapWindow = 300;

    // Bind all event handlers
    this._onKeyDown = this._onKeyDown.bind(this);
    this._onKeyUp = this._onKeyUp.bind(this);
    this._onMouseMove = this._onMouseMove.bind(this);
    this._onMouseDown = this._onMouseDown.bind(this);
    this._onMouseUp = this._onMouseUp.bind(this);
    this._onContextMenu = (e) => e.preventDefault();
    this._onResize = this._onResize.bind(this);
    this._onDeviceOrientation = this._onDeviceOrientation.bind(this);
    this._onWheel = this._onWheel.bind(this);

    // Prevent default keys that would interfere
    this._preventedKeys = {
      'arrowup': true, 'arrowdown': true, 'arrowleft': true, 'arrowright': true,
      ' ': true, 'tab': true, 'enter': true,
    };

    // Chat input state — when active, game keys are suppressed
    this._chatActive = false;
    this._chatInputEl = null;
  }

  // ─── Setup / Remove ───────────────────────────────────────────────

  setup() {
    const g = this.game;
    window.addEventListener('keydown', this._onKeyDown);
    window.addEventListener('keyup', this._onKeyUp);
    g.canvas.addEventListener('mousemove', this._onMouseMove);
    g.canvas.addEventListener('mousedown', this._onMouseDown);
    g.canvas.addEventListener('mouseup', this._onMouseUp);
    g.canvas.addEventListener('contextmenu', this._onContextMenu);
    g.canvas.addEventListener('wheel', this._onWheel, { passive: true });
    window.addEventListener('resize', this._onResize);

    // Initialize gyroscope
    this._initGyro();

    this._resizeCanvas();
  }

  remove() {
    const g = this.game;
    window.removeEventListener('keydown', this._onKeyDown);
    window.removeEventListener('keyup', this._onKeyUp);
    g.canvas.removeEventListener('mousemove', this._onMouseMove);
    g.canvas.removeEventListener('mousedown', this._onMouseDown);
    g.canvas.removeEventListener('mouseup', this._onMouseUp);
    g.canvas.removeEventListener('contextmenu', this._onContextMenu);
    g.canvas.removeEventListener('wheel', this._onWheel);
    window.removeEventListener('resize', this._onResize);

    if (this._gyroSupported) {
      window.removeEventListener('deviceorientation', this._onDeviceOrientation);
    }
  }

  // ─── Gyro Initialization ──────────────────────────────────────────

  _initGyro() {
    if (typeof DeviceOrientationEvent !== 'undefined') {
      // iOS 13+ requires permission request
      if (typeof DeviceOrientationEvent.requestPermission === 'function') {
        DeviceOrientationEvent.requestPermission().then(state => {
          if (state === 'granted') {
            window.addEventListener('deviceorientation', this._onDeviceOrientation);
            this._gyroSupported = true;
          }
        }).catch(() => {
          // Fallback: try without permission (Android)
          window.addEventListener('deviceorientation', this._onDeviceOrientation);
          this._gyroSupported = true;
        });
      } else {
        // Android / desktop
        window.addEventListener('deviceorientation', this._onDeviceOrientation);
        this._gyroSupported = true;
      }
    }
  }

  _onDeviceOrientation(e) {
    this._gyroAlpha = e.alpha || 0;  // compass 0-360
    this._gyroBeta = e.beta || 0;    // front-back -180 to 180
    this._gyroGamma = e.gamma || 0;  // left-right -90 to 90
    this._gyroInitialized = true;
  }

  // ─── Toggle Gyro Mode ────────────────────────────────────────────

  toggleGyro() {
    if (!this._gyroSupported) return;
    this.gyroEnabled = !this.gyroEnabled;
    if (this.gyroEnabled) {
      this.game.controlMode = 'relative';
    }
  }

  toggleReverseGyro() {
    this.reverseGyro = !this.reverseGyro;
  }

  // ─── Keyboard ────────────────────────────────────────────────────

  _onKeyDown(e) {
    const key = e.key.toLowerCase();
    this.keys[key] = true;

    // Prevent default for game keys
    if (this._preventedKeys[key]) {
      e.preventDefault();
    }

    const g = this.game;

    // ── Tab: Scoreboard ──
    if (e.key === 'Tab') {
      e.preventDefault();
      g.showScoreboard = true;
    }

    // ── Escape: Exit or close chat ──
    if (e.key === 'Escape') {
      if (this._chatActive) {
        // Close chat instead of exiting game
        this._hideChat();
        return;
      }
      g.stop();
      if (g.onLeave) g.onLeave();
    }

    // ── Enter: Toggle In-Game Chat ──
    if (e.key === 'Enter') {
      e.preventDefault();
      if (this._chatActive) {
        // Send message if input is focused, otherwise close
        const input = document.getElementById('game-chat-input');
        if (input && document.activeElement === input) {
          g._sendGameChat && g._sendGameChat();
        } else {
          this._hideChat();
        }
      } else {
        this._showChat(g);
      }
      return; // Don't process other key handlers while toggling chat
    }

    // ── Suppress game keys when chat is active ──
    if (this._chatActive) {
      // Allow typing in input without triggering game actions
      return;
    }

    // ── Reload ──
    if (key === 'r' && !g.reloading && !this.ads) {
      g._reload();
    }

    // ── Minimap Toggle ──
    // (Garage menu handler is defined later — M key is shared)
    if (key === 'm' && !g._garagePrompt) {
      g.miniMapZoomed = !g.miniMapZoomed;
    }

    // ── Control Mode ──
    if (key === 'c' && !this.ads) {
      g.controlMode = g.controlMode === 'absolute' ? 'relative' : 'absolute';
    }

    // ── Sprint (Shift) ──
    if (e.key === 'Shift') {
      this.sprinting = true;
      this.tacticalSprinting = false;
      this.sliding = false;

      // Tactical sprint detection (double-tap shift)
      const now = performance.now();
      if (now - this._lastShiftTime < this._doubleTapWindow && !this.ads) {
        this.tacticalSprinting = true;
        this.sprinting = true;
        this._tactSprintStart = now;
      }
      this._lastShiftTime = now;
    }

    // ── Crouch (Ctrl) ──
    if (e.key === 'Control') {
      this.crouching = true;
      this.sprinting = false;
    }

    // ── Prone (Z) ──
    if (key === 'z') {
      this.proning = !this.proning;
      if (this.proning) {
        this.crouching = false;
        this.sprinting = false;
      }
    }

    // ── Jump / Vault (Space) ──
    if (e.key === ' ') {
      const now = performance.now();
      if (now - this._lastSpaceTime > 500) {
        this.jumping = true;
      }
      this._lastSpaceTime = now;
    }

    // ── Interact (F) ──
    if (key === 'f') {
      g._interact && g._interact();
    }

    // ── Gyro Toggle ──
    if (key === 'y') {
      this.toggleGyro();
    }

    // ── Vehicle Horn / Reverse Gyro (H key) ──
    // In vehicle: honk horn. On foot: toggle reverse gyro.
    if (key === 'h') {
      if (g._inVehicle) {
        const v = g.vehicleManager?.findVehicleForPlayer(g.playerId);
        if (v) v.honk();
      } else {
        this.toggleReverseGyro();
      }
    }

    // ── Vehicle Headlights (L key - only when in vehicle) ──
    if (key === 'l' && g._inVehicle) {
      const v = g.vehicleManager?.findVehicleForPlayer(g.playerId);
      if (v) v.toggleHeadlights();
    }

    // ── Gyro Toggle (Y key) ──
    if (key === 'y') {
      this.toggleGyro();
    }

    // ── Garage Menu (M key - near garage POI) ──
    if (key === 'm' && !g._inVehicle && g._garagePrompt && !g.showGarageMenu) {
      // Populate garage with available vehicles for this district
      g.showGarageMenu = true;
      g.garagePoi = g._garagePrompt.poi;
      g.garageVehicles = ['sedan_standard', 'sport_muscle', 'suv_armored', 'jeep_military', 'motorcycle_sport'];
      g._garageKeyHandled = false;
    }

    // ── Scoreboard Report (R key while scoreboard is shown) ──
    if (key === 'r' && g.showScoreboard && window.showReportModal) {
      // Find the first player on the scoreboard that isn't us
      if (g.state?.players) {
        const targets = Object.values(g.state.players)
          .filter(p => p.player_id !== g.playerId && p.username);
        if (targets.length > 0) {
          const target = targets[g._scoreboardSelectedIndex || 0];
          window.showReportModal(target.player_id, target.username, g.sessionId, g.sessionId);
        }
      }
    }

    // ── Scoreboard Navigation (scroll through player list) ──
    // Track selected index for reporting
    if (g.showScoreboard) {
      if (key === 'arrowup') {
        e.preventDefault();
        g._scoreboardSelectedIndex = Math.max(0, (g._scoreboardSelectedIndex || 0) - 1);
      }
      if (key === 'arrowdown') {
        e.preventDefault();
        const players = Object.values(g.state?.players || {}).filter(p => p.player_id !== g.playerId);
        g._scoreboardSelectedIndex = Math.min(players.length - 1, (g._scoreboardSelectedIndex || 0) + 1);
      }
    }

    // ── Close Garage Menu (Escape / M again) ──
    if (key === 'm' && g.showGarageMenu) {
      g.showGarageMenu = false;
      g.garageVehicles = [];
      g.garagePoi = null;
    }

    // ── Toggle Camera Mode (V key) ──
    if (key === 'v') {
      g.dynamicCamera && g.dynamicCamera.toggle();
    }

    // ── Weapon Slots ──
    if (key === '1') g._switchToSlot('primary');
    if (key === '2') g._switchToSlot('secondary');
    if (key === '3') g._switchToSlot('melee');

    // ── Killstreaks ──
    if (key === '4') g._activateKillstreak('ks_uav');
    if (key === '5') g._activateKillstreak('ks_airstrike');
    if (key === '6') g._activateKillstreak('ks_chopper');
    if (key === '7') g._activateKillstreak('ks_nuke');

    // ── Tactical Grenade (G) ──
    if (key === 'g') {
      g._throwTactical();
    }

    // ── Repair / Refuel / Deploy Equipment (X) ──
    if (key === 'x') {
      // First try to repair or refuel — returns true if an action was taken
      const didRepairRefuel = g._repairOrRefuel ? g._repairOrRefuel() : false;
      if (!didRepairRefuel) {
        g._deployEquipment && g._deployEquipment();
      }
    }

    // ── Use Equipment (T) ──
    if (key === 't') {
      g._useEquipment && g._useEquipment();
    }

    // ── Operator Gadget / Ability (B key) ──
    if (key === 'b') {
      g._useOperatorAbility && g._useOperatorAbility();
    }

    // ── Hold Breath while scoped (Shift) ──
    if (e.key === 'Shift' && this.ads) {
      this.holdBreath = true;
    }
  }

  // ─── Chat Toggle Helpers ─────────────────────────────────────────

  _showChat(g) {
    const overlay = document.getElementById('game-chat-overlay');
    const input = document.getElementById('game-chat-input');
    if (!overlay || !input) return;

    this._chatActive = true;
    this._chatInputEl = input;
    overlay.style.display = 'block';
    input.focus();
    // Remove any pending hide timer
    clearTimeout(overlay._hideTimer);
  }

  _hideChat() {
    const overlay = document.getElementById('game-chat-overlay');
    const input = document.getElementById('game-chat-input');
    if (!overlay || !input) return;

    this._chatActive = false;
    this._chatInputEl = null;
    input.blur();
    overlay.style.display = 'none';
  }

  _onKeyUp(e) {
    const key = e.key.toLowerCase();
    this.keys[key] = false;
    const g = this.game;

    // Tab release — reset scoreboard selected index
    if (e.key === 'Tab') {
      g.showScoreboard = false;
      g._scoreboardSelectedIndex = 0;
    }

    // Sprint release
    if (e.key === 'Shift') {
      this.sprinting = false;
      this.tacticalSprinting = false;
      this.holdBreath = false;
    }

    // Crouch release
    if (e.key === 'Control') {
      this.crouching = false;
    }

    // Lean release (Q/E)
    if (key === 'q' && this.leaning === 'left') {
      this.leaning = 'none';
      this.peekMode = false;
      this.peekScopeMode = false;
    }
    if (key === 'e' && this.leaning === 'right') {
      this.leaning = 'none';
      this.peekMode = false;
      this.peekScopeMode = false;
    }
  }

  // ─── Mouse ───────────────────────────────────────────────────────

  _onMouseMove(e) {
    const g = this.game;
    const rect = g.canvas.getBoundingClientRect();
    g.mouse.x = e.clientX - rect.left;
    g.mouse.y = e.clientY - rect.top;
    g.mouse.worldX = g.mouse.x / g.camera.zoom + g.camera.x;
    g.mouse.worldY = g.mouse.y / g.camera.zoom + g.camera.y;

    // Apply gyro drift compensation if enabled
    if (this.gyroEnabled && this._gyroInitialized) {
      // Gyro aim overrides mouse in relative mode
      // Beta (front-back) controls y-axis aim
      // Gamma (left-right) controls x-axis aim
      const gyroSens = this.gyroSensitivity * 0.005;
      const gyroDx = this._gyroGamma * gyroSens;
      const gyroDy = (this.reverseGyro ? -1 : 1) * this._gyroBeta * gyroSens;
      g.aimAngle += gyroDx;
      g.aimDirection = {
        x: Math.cos(g.aimAngle),
        y: Math.sin(g.aimAngle),
      };
    }
  }

  _onMouseDown(e) {
    const g = this.game;
    if (e.button === 0) {
      // Left click: Fire (or Peek Fire if leaning)
      g.mouse.down = true;
      g._shoot();
    }
    if (e.button === 2) {
      // Right click: ADS (Aim Down Sights)
      this.ads = true;
      g.adsZoom = 1.0; // Will interpolate in game loop
    }
  }

  _onMouseUp(e) {
    const g = this.game;
    if (e.button === 0) {
      g.mouse.down = false;
    }
    if (e.button === 2) {
      this.ads = false;
      this.holdBreath = false;
      g.adsZoom = 0;
    }
  }

  // ─── Mouse Wheel (Weapon Switch) ─────────────────────────────────

  _onWheel(e) {
    const g = this.game;
    const slots = ['primary', 'secondary', 'melee'];
    const currentIdx = slots.indexOf(g.activeSlot);
    if (e.deltaY > 0) {
      // Scroll down → next weapon
      const nextIdx = (currentIdx + 1) % slots.length;
      g._switchToSlot(slots[nextIdx]);
    } else {
      // Scroll up → previous weapon
      const prevIdx = (currentIdx - 1 + slots.length) % slots.length;
      g._switchToSlot(slots[prevIdx]);
    }
  }

  // ─── Canvas Resize ────────────────────────────────────────────────

  _onResize() {
    this._resizeCanvas();
  }

  _resizeCanvas() {
    const g = this.game;
    const container = g.canvas.parentElement;
    g.canvas.width = container ? container.clientWidth : window.innerWidth;
    g.canvas.height = container ? container.clientHeight : window.innerHeight;
  }

  // ─── Per-Frame Update ─────────────────────────────────────────────
  // Called from game loop to handle movement state transitions

  update(dt) {
    const g = this.game;
    const me = g._getMyPlayer();
    if (!me || !me.alive) {
      this.sprinting = false;
      this.tacticalSprinting = false;
      this.crouching = false;
      this.sliding = false;
      return;
    }

    // ── Tactical Sprint timer ──
    if (this.tacticalSprinting && this._tactSprintStart) {
      if (performance.now() - this._tactSprintStart > this._tactSprintDuration) {
        this.tacticalSprinting = false;
        this.sprinting = true; // Fall back to normal sprint
      }
    }

    // ── Slide detection ──
    if (this.sprinting && this.crouching && !this.sliding) {
      this.sliding = true;
      this._slideStartTime = performance.now();
    }
    if (this.sliding) {
      if (performance.now() - this._slideStartTime > this._slideDuration) {
        this.sliding = false;
        this.crouching = false;
      }
    }

    // ── Peek fire / Peek scope ──
    this.peekMode = (this.leaning !== 'none') && g.mouse.down;
    this.peekScopeMode = (this.leaning !== 'none') && this.ads;

    // ── Lean via Q/E keys ──
    if (this.keys['q'] && !this.ads) {
      this.leaning = 'left';
    } else if (this.keys['e'] && !this.ads) {
      this.leaning = 'right';
    } else if (!this.keys['q'] && !this.keys['e']) {
      // Don't reset lean if ADS — allow ADS+lean
      if (!this.ads) {
        this.leaning = 'none';
      }
    }

    // ── Jump flag auto-reset ──
    if (this.jumping) {
      this.jumping = false;
    }

    // ── Compute movement speed modifier ──
    let speedMult = 1.0;
    if (this.sliding) speedMult = 1.5;   // Slide is fast
    else if (this.tacticalSprinting) speedMult = 1.8; // Tactical sprint
    else if (this.sprinting) speedMult = 1.4;  // Sprint
    else if (this.crouching) speedMult = 0.5;   // Crouch
    else if (this.proning) speedMult = 0.2;    // Prone
    else if (this.ads) speedMult = 0.6;         // ADS movement slow

    // Store movement state for game loop to use
    g.movementState = {
      sprinting: this.sprinting,
      tacticalSprinting: this.tacticalSprinting,
      crouching: this.crouching,
      proning: this.proning,
      sliding: this.sliding,
      jumping: this.jumping,
      ads: this.ads,
      holdBreath: this.holdBreath,
      leaning: this.leaning,
      peekMode: this.peekMode,
      peekScopeMode: this.peekScopeMode,
      gyroEnabled: this.gyroEnabled,
      reverseGyro: this.reverseGyro,
      speedMultiplier: speedMult,
    };
  }
}
