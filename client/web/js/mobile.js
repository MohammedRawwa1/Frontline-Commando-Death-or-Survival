// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — MOBILE TOUCH CONTROLS
// ═════════════════════════════════════════════════════════════════════
// PUBG/COD Mobile-style touch overlay.
// Left virtual joystick for movement, right drag for aim,
// tap-to-shoot, hold-to-ADS, gyro integration.
//
// Architecture:
//   MobileControls class manages all touch state and emits commands
//   to the GameClient via the same interface the InputManager uses.
//   It creates DOM elements for touch buttons and handles touch events
//   with proper multi-touch tracking.
// ═════════════════════════════════════════════════════════════════════

export class MobileControls {
  constructor(game) {
    this.game = game;
    this._enabled = false;

    // ─── Touch State ────────────────────────────────────────────
    this._touches = {};          // identifier → { id, x, y, type, startX, startY }
    this._joystick = { active: false, id: -1, x: 0, y: 0, dx: 0, dy: 0, startX: 0, startY: 0 };
    this._aiming = { active: false, id: -1, x: 0, y: 0, startX: 0, startY: 0, dx: 0, dy: 0 };
    this._firing = false;
    this._adsHeld = false;

    // Touch identification zones (normalised)
    this._joystickZone = { x: 0, y: 0.5, w: 0.25, h: 0.35 }; // bottom-left quadrant
    this._aimZone = { x: 0.4, y: 0, w: 0.6, h: 1.0 };       // right 60% of screen
    this._fireZone = { x: 0.75, y: 0.65, w: 0.25, h: 0.35 }; // bottom-right for fire

    // Sensitivity
    this.aimSensitivity = 1.2;
    this.joystickDeadzone = 0.15; // percentage of joystick radius

    // ─── DOM References (set by createDOM) ──────────────────────
    this._overlay = null;
    this._joystickEl = null;
    this._knobEl = null;
    this._fireBtn = null;
    this._adsBtn = null;
    this._reloadBtn = null;
    this._interactBtn = null;
    this._jumpBtn = null;
    this._tacticalBtn = null;
    this._gyroBtn = null;

    // ─── Bound Events ───────────────────────────────────────────
    this._onTouchStart = this._onTouchStart.bind(this);
    this._onTouchMove = this._onTouchMove.bind(this);
    this._onTouchEnd = this._onTouchEnd.bind(this);
    this._onTouchCancel = this._onTouchCancel.bind(this);
  }

  // ─── Create DOM Elements ──────────────────────────────────────────

  createDOM() {
    if (document.getElementById("mobile-controls-overlay")) return;

    const overlay = document.createElement("div");
    overlay.id = "mobile-controls-overlay";

    overlay.innerHTML = `
      <div class="joystick-zone" id="mobile-joystick-zone">
        <div class="joystick-knob" id="mobile-joystick-knob"></div>
      </div>
      <div class="fire-btn" id="mobile-fire-btn">⚔</div>
      <div class="ads-btn" id="mobile-ads-btn">🔍</div>
      <div class="reload-btn" id="mobile-reload-btn">↻</div>
      <div class="weapon-switch" id="mobile-weapon-switch">
        <button data-slot="primary">🔫</button>
        <button data-slot="secondary">🔫</button>
        <button data-slot="melee">🔪</button>
      </div>
      <div class="interact-btn" id="mobile-interact-btn">✋</div>
      <div class="jump-btn" id="mobile-jump-btn">⬆</div>
      <div class="tactical-btn" id="mobile-tactical-btn">💣</div>
      <div class="gyro-btn" id="mobile-gyro-btn">🔄</div>
      <div class="stance-btns" id="mobile-stance-btns">
        <button data-stance="crouch">⬇</button>
        <button data-stance="prone">⬇</button>
      </div>
      <div class="mobile-hint" id="mobile-hint">Touch to play</div>
    `;

    document.body.appendChild(overlay);

    // Store DOM refs
    this._overlay = overlay;
    this._joystickEl = document.getElementById("mobile-joystick-zone");
    this._knobEl = document.getElementById("mobile-joystick-knob");
    this._fireBtn = document.getElementById("mobile-fire-btn");
    this._adsBtn = document.getElementById("mobile-ads-btn");
    this._reloadBtn = document.getElementById("mobile-reload-btn");
    this._interactBtn = document.getElementById("mobile-interact-btn");
    this._jumpBtn = document.getElementById("mobile-jump-btn");
    this._tacticalBtn = document.getElementById("mobile-tactical-btn");
    this._gyroBtn = document.getElementById("mobile-gyro-btn");

    // Register button click handlers
    this._registerButtonEvents();
  }

  _registerButtonEvents() {
    const g = this.game;

    const stop = (e) => { e.preventDefault(); e.stopPropagation(); };

    // Fire button
    if (this._fireBtn) {
      this._fireBtn.addEventListener("touchstart", (e) => {
        stop(e); this._firing = true;
        this._fireBtn.classList.add("pressed");
        g.mouse.down = true; g._shoot();
      }, { passive: false });
      this._fireBtn.addEventListener("touchend", (e) => {
        stop(e); this._firing = false;
        this._fireBtn.classList.remove("pressed");
        g.mouse.down = false;
      }, { passive: false });
      this._fireBtn.addEventListener("touchcancel", () => {
        this._firing = false;
        this._fireBtn.classList.remove("pressed");
        g.mouse.down = false;
      });
    }

    // ADS button
    if (this._adsBtn) {
      this._adsBtn.addEventListener("touchstart", (e) => {
        stop(e); this._adsHeld = true;
        this._adsBtn.classList.add("pressed");
        g.input.ads = true;
      }, { passive: false });
      this._adsBtn.addEventListener("touchend", (e) => {
        stop(e); this._adsHeld = false;
        this._adsBtn.classList.remove("pressed");
        g.input.ads = false;
      }, { passive: false });
    }

    // Reload
    if (this._reloadBtn) {
      this._reloadBtn.addEventListener("touchstart", (e) => {
        stop(e); g._reload();
      }, { passive: false });
    }

    // Interact
    if (this._interactBtn) {
      this._interactBtn.addEventListener("touchstart", (e) => {
        stop(e); g._interact();
      }, { passive: false });
    }

    // Jump
    if (this._jumpBtn) {
      this._jumpBtn.addEventListener("touchstart", (e) => {
        stop(e); g.keys[" "] = true;
        setTimeout(() => { g.keys[" "] = false; }, 100);
      }, { passive: false });
    }

    // Tactical
    if (this._tacticalBtn) {
      this._tacticalBtn.addEventListener("touchstart", (e) => {
        stop(e); g._throwTactical();
      }, { passive: false });
    }

    // Gyro toggle
    if (this._gyroBtn) {
      this._gyroBtn.addEventListener("touchstart", (e) => {
        stop(e); g.input.toggleGyro();
        this._gyroBtn.classList.toggle("active");
      }, { passive: false });
    }

    // Weapon switch
    const wpnBtns = document.querySelectorAll("#mobile-weapon-switch button");
    wpnBtns.forEach((btn) => {
      btn.addEventListener("touchstart", (e) => {
        stop(e); const slot = btn.dataset.slot;
        g._switchToSlot(slot);
        wpnBtns.forEach((b) => b.classList.remove("active"));
        btn.classList.add("active");
      }, { passive: false });
    });

    // Stance buttons
    const stanceBtns = document.querySelectorAll("#mobile-stance-btns button");
    stanceBtns.forEach((btn) => {
      btn.addEventListener("touchstart", (e) => {
        stop(e); const stance = btn.dataset.stance;
        if (stance === "crouch") {
          g.input.crouching = !g.input.crouching;
          btn.classList.toggle("active");
        } else if (stance === "prone") {
          g.input.proning = true; g.input.crouching = false;
          document.querySelector('[data-stance="crouch"]').classList.remove("active");
          btn.classList.toggle("active");
        }
      }, { passive: false });
    });
  }

  // ─── Enable / Disable ────────────────────────────────────────────

  enable() {
    if (this._enabled) return;
    this._enabled = true;

    // Create DOM if not already done
    this.createDOM();

    // Show overlay
    if (this._overlay) this._overlay.classList.add("active");

    // Register touch events on the document
    document.addEventListener("touchstart", this._onTouchStart, { passive: false });
    document.addEventListener("touchmove", this._onTouchMove, { passive: false });
    document.addEventListener("touchend", this._onTouchEnd, { passive: false });
    document.addEventListener("touchcancel", this._onTouchCancel, { passive: false });

    // Show hint briefly
    const hint = document.getElementById("mobile-hint");
    if (hint) {
      hint.classList.add("visible");
      setTimeout(() => hint.classList.remove("visible"), 3000);
    }
  }

  disable() {
    if (!this._enabled) return;
    this._enabled = false;

    // Hide overlay
    if (this._overlay) this._overlay.classList.remove("active");

    // Remove touch events
    document.removeEventListener("touchstart", this._onTouchStart);
    document.removeEventListener("touchmove", this._onTouchMove);
    document.removeEventListener("touchend", this._onTouchEnd);
    document.removeEventListener("touchcancel", this._onTouchCancel);

    // Reset state
    this._resetAll();
  }

  get enabled() { return this._enabled; }

  // ─── Touch Event Handlers ──────────────────────────────────────

  _onTouchStart(e) {
    e.preventDefault();
    const g = this.game;
    const rect = g.canvas.getBoundingClientRect();

    for (let i = 0; i < e.changedTouches.length; i++) {
      const touch = e.changedTouches[i];
      const touchX = touch.clientX - rect.left;
      const touchY = touch.clientY - rect.top;
      const normX = touchX / rect.width;
      const normY = touchY / rect.height;

      // Determine touch zone
      const zone = this._classifyTouch(normX, normY);

      if (zone === "joystick" && !this._joystick.active) {
        // Start joystick
        this._joystick.active = true;
        this._joystick.id = touch.identifier;
        this._joystick.startX = touchX;
        this._joystick.startY = touchY;
        this._joystick.x = touchX;
        this._joystick.y = touchY;

        // Move joystick zone to touch position
        if (this._joystickEl) {
          this._joystickEl.style.left = (touchX - 70) + "px";
          this._joystickEl.style.bottom = (rect.height - touchY - 70) + "px";
          this._joystickEl.style.opacity = "1";
        }
      } else if (zone === "aim" && !this._aiming.active) {
        // Start aim drag
        this._aiming.active = true;
        this._aiming.id = touch.identifier;
        this._aiming.startX = touchX;
        this._aiming.startY = touchY;
        this._aiming.x = touchX;
        this._aiming.y = touchY;
      }
    }
  }

  _onTouchMove(e) {
    e.preventDefault();
    const g = this.game;
    const rect = g.canvas.getBoundingClientRect();

    for (let i = 0; i < e.changedTouches.length; i++) {
      const touch = e.changedTouches[i];
      const touchX = touch.clientX - rect.left;
      const touchY = touch.clientY - rect.top;

      // Joystick update
      if (touch.identifier === this._joystick.id && this._joystick.active) {
        const dx = touchX - this._joystick.startX;
        const dy = touchY - this._joystick.startY;
        const maxDist = 60; // max joystick deflection in px
        const dist = Math.sqrt(dx * dx + dy * dy);
        const clampedDist = Math.min(dist, maxDist);
        const angle = Math.atan2(dy, dx);

        this._joystick.dx = (clampedDist / maxDist) * Math.cos(angle);
        this._joystick.dy = (clampedDist / maxDist) * Math.sin(angle);

        // Apply deadzone
        if (dist < maxDist * this.joystickDeadzone) {
          this._joystick.dx = 0;
          this._joystick.dy = 0;
        }

        // Move knob visual
        if (this._knobEl) {
          this._knobEl.style.transform = `translate(${this._joystick.dx * 60}px, ${this._joystick.dy * 60}px)`;
        }

        // Apply movement to game
        const speed = 15;
        const moveX = this._joystick.dx * speed;
        const moveY = this._joystick.dy * speed;
        const me = g._getMyPlayer();
        if (me && me.alive && !g._inVehicle) {
          // Update local position immediately for responsive feel
          me.position[0] = Math.max(0, Math.min(1000, me.position[0] + moveX));
          me.position[1] = Math.max(0, Math.min(1000, me.position[1] + moveY));
          // Also send via WebSocket for server sync
          g._move(me.position[0], me.position[1]);
        }

        // Handle vehicle driving via joystick
        if (g._inVehicle) {
          const v = g.vehicleManager?.findVehicleForPlayer(g.playerId);
          if (v) {
            v.throttle = Math.max(0, -this._joystick.dy); // forward
            v.steer = this._joystick.dx; // left/right
          }
        }
      }

      // Aim drag update
      if (touch.identifier === this._aiming.id && this._aiming.active) {
        const dx = (touchX - this._aiming.x) * this.aimSensitivity;
        const dy = (touchY - this._aiming.y) * this.aimSensitivity;
        this._aiming.x = touchX;
        this._aiming.y = touchY;

        // Apply to game aim
        const me = g._getMyPlayer();
        if (me && me.alive) {
          g.aimAngle += dx * 0.01;
          g.aimDirection = {
            x: Math.cos(g.aimAngle),
            y: Math.sin(g.aimAngle),
          };
          g.controlMode = 'relative';
        }

        // Also update mouse position for screen-space calculations
        g.mouse.x = touchX;
        g.mouse.y = touchY;
        g.mouse.worldX = touchX / g.camera.zoom + g.camera.x;
        g.mouse.worldY = touchY / g.camera.zoom + g.camera.y;
      }
    }
  }

  _onTouchEnd(e) {
    e.preventDefault();
    const g = this.game;

    for (let i = 0; i < e.changedTouches.length; i++) {
      const touch = e.changedTouches[i];

      // Release joystick
      if (touch.identifier === this._joystick.id) {
        this._joystick.active = false;
        this._joystick.id = -1;
        this._joystick.dx = 0;
        this._joystick.dy = 0;

        if (this._knobEl) {
          this._knobEl.style.transform = "translate(0px, 0px)";
        }
        if (this._joystickEl) {
          this._joystickEl.style.opacity = "0.6";
        }

        // Stop vehicle
        if (g._inVehicle) {
          const v = g.vehicleManager?.findVehicleForPlayer(g.playerId);
          if (v) { v.throttle = 0; v.steer = 0; }
        }
      }

      // Release aim
      if (touch.identifier === this._aiming.id) {
        this._aiming.active = false;
        this._aiming.id = -1;
      }

      // Release fire (in case touch ended on fire zone)
      if (this._firing) {
        this._firing = false;
        g.mouse.down = false;
      }
    }
  }

  _onTouchCancel(e) {
    this._resetAll();
    this.game.mouse.down = false;
    this.game.input.ads = false;
  }

  // ─── Zone Classification ─────────────────────────────────────────

  _classifyTouch(normX, normY) {
    // Joystick zone: left side
    if (normX < 0.3 && normY > 0.4) return "joystick";
    // Default: aim zone (right side, including bottom-right fire button area)
    return "aim";
  }

  // ─── Reset ────────────────────────────────────────────────────────

  _resetAll() {
    this._joystick.active = false;
    this._joystick.id = -1;
    this._joystick.dx = 0;
    this._joystick.dy = 0;
    this._aiming.active = false;
    this._aiming.id = -1;
    this._firing = false;
    this._adsHeld = false;

    if (this._knobEl) this._knobEl.style.transform = "translate(0px, 0px)";
    if (this._joystickEl) this._joystickEl.style.opacity = "0.6";
  }
}
