import { AudioEngine } from "./audio.js";
import { Renderer } from "./renderer.js";
import { HUD } from "./hud.js";
import { InputManager } from "./input.js";
import { DestructionManager } from "./destruction.js";
import { OperatorSelector } from "./operators.js";
import { VehicleManager } from "./vehicles.js";
import { WantedController } from "./wanted.js";
import { WorldManager } from "./world.js";
import { UILayoutEditor } from "./ui_layout.js";
import { DynamicCamera } from "./camera_system.js";
import { MobileControls } from "./mobile.js";

// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — WEB GAME CLIENT (Core)
// ═════════════════════════════════════════════════════════════════════
// Orchestrates the game loop, WebSocket, state management, and player
// actions. Rendering, HUD, and input are delegated to Renderer, HUD,
// and InputManager modules.
// ═════════════════════════════════════════════════════════════════════

export class GameClient {
  constructor(api, canvasElement) {
    this.api = api;
    this.canvas = canvasElement;
    this.ctx = canvasElement.getContext("2d");
    this.ws = null;
    this.sessionId = null;
    this.playerId = null;
    this.state = null;
    this.connected = false;
    this.running = false;

    // ─── Viewport ──────────────────────────────────────────────
    this.camera = { x: 0, y: 0, zoom: 1.0 };
    this.targetCam = { x: 0, y: 0, zoom: 1.0 };

    // ─── Input State ───────────────────────────────────────────
    this.keys = {};
    this.mouse = { x: 0, y: 0, down: false, worldX: 0, worldY: 0 };
    this.lastClick = 0;

    // ─── Loadout Slots ───────────────────────────────────────────
    // Track which weapon is active: 'primary', 'secondary', 'melee'
    this.activeSlot = 'primary';
    this.weaponSlots = {
      primary:   { id: 'ar_m4',  name: 'M4 Carbine',      icon: '🔫' },
      secondary: { id: 'pist_glock', name: 'Glock 17',    icon: '🔫' },
      melee:     { id: 'melee_combat', name: 'Combat Knife', icon: '🔪' },
    };
    // Tactical grenade slot — press G to throw
    this.tacticalSlot = { id: 'grenade_frag', name: 'M67 Frag', icon: '💣' };
    this.tacticalCooldown = 0;

    // ─── In-Game Chat ──────────────────────────────────────────
    this._chatInputActive = false;
    this._initGameChat();

    // ─── Control Mode ──────────────────────────────────────────
    this.controlMode = 'absolute';
    this.aimAngle = 0;
    this.aimDirection = { x: 0, y: 1 };

    // ─── HUD State ─────────────────────────────────────────────
    this.killFeed = [];
    this.killFeedTimer = null;
    this.showScoreboard = false;
    this.miniMapZoomed = false;
    this.reloading = false;
    this.reloadTimer = null;
    this.weaponData = null;
    this.shootCooldown = 0;

    // ─── Weapon Presets ────────────────────────────────────────
    this.weaponPresets = { ...WEAPON_PRESETS };

    // ─── Bullet Trails ─────────────────────────────────────────
    this.bulletTrails = [];
    this.tracerColors = {
      pistol: "#ffdd88", smg: "#ffcc44", assault_rifle: "#ff9933",
      shotgun: "#ff6622", sniper: "#ff3333", rpg: "#ff2200", melee: "#ffffff",
      lmg: "#ffaa44", dmr: "#44ddff", grenade: "#ff6600", flamethrower: "#ff4400",
      laser: "#ff1144", // red laser beam
    };

    // ─── Encounter Warning Config ──────────────────────────────
    // Preset boss encounter data for display when encounterWarning is active.
    this.encounterPresets = {
      tank_assault: {
        title: "⚠️ TANK INCOMING", subtitle: "M1A2 Abrams — Main Battle Tank",
        icon: "🛡️", primaryColor: "#ff4444", secondaryColor: "#882222",
        bossHealthPct: 1.0, bossMaxHealth: 5000,
      },
      chopper_assault: {
        title: "🚁 HOSTILE HELICOPTER", subtitle: "AH-64 Apache — Attack Helicopter",
        icon: "🚁", primaryColor: "#ff6600", secondaryColor: "#993300",
        bossHealthPct: 1.0, bossMaxHealth: 3500,
      },
      armored_column: {
        title: "⚠️ ARMORED COLUMN", subtitle: "Bradley IFVs + Elite Infantry",
        icon: "⚙️", primaryColor: "#ffaa00", secondaryColor: "#886600",
        bossHealthPct: 1.0, bossMaxHealth: 8000,
      },
      boss_arena: {
        title: "🔴 BOSS ENCOUNTER", subtitle: "Elite Commander — Extreme Threat",
        icon: "👑", primaryColor: "#ff00ff", secondaryColor: "#880088",
        bossHealthPct: 1.0, bossMaxHealth: 10000,
      },
      nightmare_gauntlet: {
        title: "👹 NIGHTMARE WAVE", subtitle: "Infinite Gauntlet — No Retreat",
        icon: "💀", primaryColor: "#ff0000", secondaryColor: "#660000",
        bossHealthPct: 1.0, bossMaxHealth: 20000,
      },
    };

    // ─── Colors ────────────────────────────────────────────────
    this.teamColors = {
      0: { primary: "#4a9eff", secondary: "#2a6fb8", glow: "rgba(74,158,255,0.3)", name: "BLUE" },
      1: { primary: "#ff4a4a", secondary: "#b82a2a", glow: "rgba(255,74,74,0.3)", name: "RED" },
    };

    // ─── Wallet Update Callback ────────────────────────────────────
    // Public callback: set this.onWalletUpdate = (walletPayload) => { ... }
    // to receive real-time wallet push events (war_cn, war_$$, coins_delta, diamonds_delta, reason).
    // The top bar and reward popup are updated automatically — use this for custom logic.
    this.onWalletUpdate = null;

    // ─── Audio ─────────────────────────────────────────────────
    this.audio = new AudioEngine();
    this._lastEnemyHealth = {};
    this._lastPlayerKills = 0;
    this._lastShootTime = 0;
    this._lastPlayerHealth = 0;
    this._damageFlashIntensity = 0;
    this._audioInitialized = false;

    // ─── Hit Indicator ────────────────────────────────────────
    this._lastHitPos = null;         // { x, y, time } — attacker's last known position
    this._hitIndicatorAngle = 0;     // radians — angle from player toward attacker
    this._hitIndicatorIntensity = 0; // 0..1 — decays over time
    this._hitIndicatorActive = false;

    // ─── Low Health Warning ───────────────────────────────────
    this._lowHealthWarning = false;  // true when health < 25% of max

    // ─── Scoreboard Selection Index ────────────────────────────
    this._scoreboardSelectedIndex = 0;

    // ─── Death Cam ─────────────────────────────────────────────
    this._deathCam = null;
    this._wasAlive = true;

    // ─── Campaign Mode Flag ─────────────────────────────────
    // When true, the game loop detects encounter resolution from
    // WebSocket state and auto-returns to the story modal.
    this.isCampaignMode = false;

    // ─── Encounter Resolution Callback ───────────────────────
    // Set by startCampaignCombat in app.js. Called when all
    // campaign encounter enemies are eliminated (phase == resolved).
    this.onCampaignEncounterResolved = null;

    // ─── Encounter Warnings (Survival Boss Waves) ────────────
    // Set externally by the survival handler or from WebSocket data.
    // Shape: { wave, active, title, subtitle, icon, boss_label, encounter_preset, resolved }
    this.encounterWarning = null;

    // Track whether we've already played the siren alarm for the current encounter.
    // Reset to false when the encounter is resolved or a new one starts.
    this._encounterAlarmPlayed = false;

    // ─── ADS Zoom ────────────────────────────────────────────
    this.adsZoom = 0;            // 0=hip, 1=full ADS
    this.adsTargetZoom = 0;
    this.leanOffset = 0;          // -1 (left) to 1 (right)
    this.leanTargetOffset = 0;

    // ─── Movement State (set by InputManager.update) ──────────
    this.movementState = {
      sprinting: false,
      tacticalSprinting: false,
      crouching: false,
      proning: false,
      sliding: false,
      jumping: false,
      ads: false,
      holdBreath: false,
      leaning: 'none',
      peekMode: false,
      peekScopeMode: false,
      gyroEnabled: false,
      reverseGyro: false,
      speedMultiplier: 1.0,
    };

    // ─── Deployable Equipment Slots ───────────────────────────
    this.equipmentSlots = [
      { id: 'sentry_turret', name: 'Sentry Turret', icon: '🔫', cooldown: 0, maxCooldown: 30000 },
      { id: 'ammo_box', name: 'Ammo Box', icon: '📦', cooldown: 0, maxCooldown: 20000 },
      { id: 'portable_shield', name: 'Portable Shield', icon: '🛡️', cooldown: 0, maxCooldown: 25000 },
    ];
    this.activeEquipmentIndex = 0;
    this.deployCooldown = 0;

    // ─── Deployables + Tactical State (synced from server) ───
    this.deployables = [];
    this.tacticalZones = [];
    this.explosiveBarrels = [];
    this.breachingCharges = [];

    // ─── R6 Siege: Destructible Environment ────────────────
    this.destruction = new DestructionManager();

    // ─── R6 Siege: Operator System ──────────────────────────
    this.operatorSelector = new OperatorSelector();

    // ─── GTA V: Vehicle System (MUST be before World for vehicle spawns) ─
    this.vehicleManager = new VehicleManager(this);

    // ─── GTA V: Open World Map ────────────────────────────────
    // Note: WorldManager._spawnInitialVehicles() needs vehicleManager to exist
    this.world = new WorldManager(this);

    // ─── GTA V: Wanted / Heat System ────────────────────────
    this.wanted = new WantedController(this);

    // ─── Dynamic Camera System ────────────────────────────────
    this.dynamicCamera = new DynamicCamera(this);

    // ─── UI Layout Editor ──────────────────────────────────────
    this.uiLayout = new UILayoutEditor();

    // ─── Equipped Camos (loaded on connect for rendering) ───
    this._equippedCamos = {}; // { weapon_id: camo_id }

    // ─── Vehicle State ────────────────────────────────────────
    this._inVehicle = false;
    this._currentVehicleId = null;
    this._vehicleWeaponIndex = 0; // which weapon slot to use when firing from vehicle
    this._vehicleFiring = false;  // true while mouse is held during vehicle mode
    this._vehicleDamageVFX = { smoke: 0, fire: 0, lastSparks: 0 }; // thresholds for VFX
    this._lastVehicleDestroyed = null;

    // ─── Vehicle Enter/Exit Animation ────────────────────────
    this._vehicleAnimating = false;
    this._vehicleAnimStart = 0;
    this._vehicleAnimDuration = 300; // ms
    this._vehicleAnimFrom = null;      // { x, y }
    this._vehicleAnimTo = null;       // { x, y }
    this._vehicleAnimEntering = true; // true=enter, false=exit // tracks which vehicle exploded to prevent re-fire

    // ─── Garage System ────────────────────────────────────────
    this.showGarageMenu = false;   // true when near a garage POI and M is pressed
    this.garageVehicles = [];      // list of available vehicles at current garage
    this.garagePoi = null;         // the garage POI being interacted with
    this._garagePrompt = null;     // { x, y, label } — HUD prompt to press M

    // ─── Weapon Wheel / Radial Menu ───────────────────────────
    this.showWeaponWheel = false;  // true when Tab is held in vehicle mode
    this.weaponWheelRadius = 80;

    // ─── Operator Ability Cooldown (B key) ────────────────────
    this._operatorAbilityCooldown = 0;         // ms remaining
    this._operatorAbilityCooldownMax = 15000;   // default 15s between uses

    // ─── Operator State (selected from lobby) ─────────────────
    this.selectedOperator = null;

    // ─── Contextual Chat ─────────────────────────────────────
    this.contextualChat = null;

    // ─── Mobile Controls (auto-enabled on touch devices) ────
    this.mobileControls = new MobileControls(this);
    this._isMobile = 'ontouchstart' in window || navigator.maxTouchPoints > 0;
    if (this._isMobile) {
      this.mobileControls.enable();
    }

    // ─── Killstreak State ────────────────────────────────────────────
    this.killstreakScore = 0;
    this.availableKillstreaks = [];
    this.activeEffects = [];  // { type, team, remaining_ms }

    // ─── Auto-save Timer (vehicles persist every 60s) ────────
    this._autoSaveTimer = 0;
    this._autoSaveInterval = 60000;

    // ─── Sub-Modules ───────────────────────────────────────────
    this.renderer = new Renderer(this);
    this.hud = new HUD(this);
    this.input = new InputManager(this);

    // Loop bind
    this._loop = this._loop.bind(this);
    this._resize = this._resize.bind(this);

    // Set canvas buffer size to match display size
    this._resize();
    window.addEventListener('resize', this._resize);
  }

  // ─── Canvas Resize ────────────────────────────────────────────────
  // Keeps the canvas drawing buffer in sync with the viewport.
  // Uses window.innerWidth/Height directly (layout-independent) since
  // the game container always fills 100% of the viewport.
  _resize() {
    if (!this.canvas) return;
    const w = window.innerWidth;
    const h = window.innerHeight;
    if (this.canvas.width !== w || this.canvas.height !== h) {
      this.canvas.width = w;
      this.canvas.height = h;
    }
  }

  // ─── WebSocket ────────────────────────────────────────────────────

  async connect(sessionId) {
    if (this.ws) this.disconnect();

    this.sessionId = sessionId;
    const token = this.api.token;
    if (!token) throw new Error("Not authenticated");

    // Use absolute path for WebSocket (nginx proxies /ws to Go backend)
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const url = `${protocol}//${window.location.host}/ws?token=${encodeURIComponent(token)}`;

    return new Promise((resolve, reject) => {
      this.ws = new WebSocket(url);
      this.ws.binaryType = "arraybuffer";
      this.ws.onopen = () => {
        this.audio.init().then(() => { this._audioInitialized = true; this.audio.resume(); });
        // Restore vehicle state from localStorage on connect
        if (this.vehicleManager) {
          const restored = this.vehicleManager.restoreState();
          if (restored > 0) {
            console.log(`Restored ${restored} vehicles from saved state`);
          }
        }
        this._send({ type: "join_session", session_id: sessionId });
      };
      this.ws.onmessage = (event) => {
        try {
          const msg = JSON.parse(event.data);
          if (msg.error) { reject(new Error(msg.error)); return; }
          if (msg.type === "wallet_update" && msg.payload) {
            // ─── Real-time wallet push from server ─────────────
            const w = msg.payload;
            if (this.onWalletUpdate) {
              this.onWalletUpdate(w);
            }
            // Play sound effects for earned rewards
            if (w.coins_delta > 0) {
              this.audio.playCoinEarned();
            }
            if (w.diamonds_delta > 0) {
              this.audio.playDiamondEarned();
            }

            // Update DOM with flash animation via instance method (_flashEl handles classes, reflow, and timeout)
            const coinEl = document.getElementById("coin-balance");
            const diamondEl = document.getElementById("diamond-balance");
            if (coinEl && w.war_cn !== undefined) {
              this._flashEl(coinEl, Number(w.war_cn), w.coins_delta || 0);
            }
            if (diamondEl && w.war_$$ !== undefined) {
              this._flashEl(diamondEl, Number(w.war_$$), w.diamonds_delta || 0);
            }

            // Show reward notification popup
            if (w.coins_delta > 0 || w.diamonds_delta > 0) {
              this._showRewardNotification(w);
            }
            return;
          }

          // ─── Incoming Chat Message ──────────────────────────────
          if (msg.type === "chat_message" && msg.payload) {
            this._onGameChatMessage(
              msg.payload.sender || "SYSTEM",
              msg.payload.content || "",
              msg.payload.is_system || msg.payload.sender === "SYSTEM"
            );
            return;
          }

          if (msg.type === "game_state" && msg.payload) {
            this.state = msg.payload;
            if (!this.playerId && msg.payload.players) {
              const tokenData = JSON.parse(atob(token.split(".")[1]));
              this.playerId = parseInt(tokenData.sub, 10);
            }
            if (!this.connected) {
              this.connected = true;
              this._lastKillCheck = {};
              this._lastEnemyHealth = {};
              if (msg.payload.players) {
                for (const [, p] of Object.entries(msg.payload.players)) {
                  this._lastKillCheck[p.player_id] = p.deaths || 0;
                  this._lastEnemyHealth[p.player_id] = p.health || 0;
                }
              }
              const me = this._getMyPlayer();
              if (me) {
                this._lastPlayerKills = me.kills || 0;
                this._lastPlayerHealth = me.health || me.maxHealth || 100;
                this._wasAlive = me.alive;
                this._lowHealthWarning = (me.health / (me.maxHealth || 100)) < 0.25;
              }
              this._fetchModifiedWeaponStats();
              this._loadEquippedCamos();
              this._start();
              this.audio.startAmbient();
              resolve();
            }

            // ─── Real-time encounter health from WebSocket ───
            // Updates encounterWarning.boss_health / boss_max_health / boss_label
            // on every tick so the HUD health bar reflects live damage.
            // ─── Real-time killstreak data from WebSocket ───
            // Updates killstreakScore, availableKillstreaks, and activeEffects
            // so the HUD can display streak progress, deployable streaks,
            // and active effect indicators (UAV, Chopper).
            if (msg.payload.players) {
              for (const [id, p] of Object.entries(msg.payload.players)) {
                if (parseInt(id) === this.playerId) {
                  if (p.ks_score !== undefined) this.killstreakScore = p.ks_score;
                  if (p.ks_available) this.availableKillstreaks = p.ks_available;
                  break;
                }
              }
            }
            if (msg.payload.active_effects) {
              this.activeEffects = msg.payload.active_effects;
            }

            if (msg.payload.encounters) {
              this._updateEncounterFromState(msg.payload.encounters);
            }
          }
        } catch (e) { /* ignore parse errors */ }
      };
      this.ws.onerror = () => reject(new Error("WebSocket connection failed"));
      this.ws.onclose = () => {
        const cb = this.onDisconnect;
        this.connected = false; this.running = false;
        this.onDisconnect = null; this.onLeave = null;
        if (cb) cb();
      };
    });
  }

  disconnect() {
    if (this.ws) { this._send({ type: "leave" }); this.ws.close(); this.ws = null; }
    this.connected = false; this.running = false;
    // Save vehicle state on disconnect for persistence across sessions
    if (this.vehicleManager) this.vehicleManager.saveState();
  }

  // ─── Weapon Slot Switch ───────────────────────────────────────────

  _switchToSlot(slot) {
    if (!this.weaponSlots[slot]) return;
    this.activeSlot = slot;
    const wp = this.weaponSlots[slot];
    // Update our weapon in the session
    this._send({ type: "switch_weapon", payload: { slot: slot, weapon_id: wp.id } });
    this.reloading = false;
    this.reloadProgress = 0;
    this.shootCooldown = 0;
    this.muzzleFlash = null;
    // Update HUD weapon display
    if (this.state && this.state.players && this.playerId) {
      const me = this.state.players[this.playerId];
      if (me) me.weapon = wp.id;
    }
    this.audio.playReload(); // equipment switch sound
  }

  // ─── Killstreak Activation ───────────────────────────────────────

  _activateKillstreak(ksId) {
    const ks = this.availableKillstreaks.find(k => k.id === ksId);
    if (!ks) return;
    const me = this._getMyPlayer();
    if (!me || !me.alive) return;

    // For airstrike, target the current mouse position
    let targetX = me.position[0];
    let targetY = me.position[1];
    if (ksId === 'ks_airstrike') {
      if (this.controlMode === 'relative') {
        targetX += this.aimDirection.x * 200;
        targetY += this.aimDirection.y * 200;
      } else {
        const wp = this._screenToWorld(this.mouse.x, this.mouse.y);
        targetX = wp.x;
        targetY = wp.y;
      }
    }

    this._send({ type: "activate_killstreak", payload: { killstreak_id: ksId, target_x: targetX, target_y: targetY } });

    // Remove from local available list immediately for responsive UI
    this.availableKillstreaks = this.availableKillstreaks.filter(k => k.id !== ksId);
  }

  _throwTactical() {
    if (this.tacticalCooldown > 0) return;
    const me = this._getMyPlayer();
    if (!me || !me.alive) return;

    const tact = this.tacticalSlot;
    // Find a target position in front of the player
    let targetX = me.position[0];
    let targetY = me.position[1];
    if (this.controlMode === 'relative') {
      targetX += this.aimDirection.x * 120;
      targetY += this.aimDirection.y * 120;
    } else {
      const wp = this._screenToWorld(this.mouse.x, this.mouse.y);
      const dx = wp.x - me.position[0];
      const dy = wp.y - me.position[1];
      const dist = Math.sqrt(dx * dx + dy * dy);
      if (dist > 0) {
        targetX = me.position[0] + (dx / dist) * 120;
        targetY = me.position[1] + (dy / dist) * 120;
      }
    }

    this._send({ type: "throw_tactical", payload: { item_id: tact.id, target_x: targetX, target_y: targetY } });
    this.tacticalCooldown = 2000; // 2s cooldown

    // Visual feedback: brief shield icon
    this._tacticalThrown = { time: performance.now(), id: tact.id, icon: tact.icon };
  }

  // ─── Deploy Equipment ─────────────────────────────────────────────

  _deployEquipment() {
    if (this.deployCooldown > 0) return;
    const me = this._getMyPlayer();
    if (!me || !me.alive) return;

    const equip = this.equipmentSlots[this.activeEquipmentIndex];
    if (!equip || equip.cooldown > 0) return;

    // Target position: in front of the player
    let targetX = me.position[0];
    let targetY = me.position[1];
    if (this.controlMode === 'relative') {
      targetX += this.aimDirection.x * 50;
      targetY += this.aimDirection.y * 50;
    } else {
      const wp = this._screenToWorld(this.mouse.x, this.mouse.y);
      const dx = wp.x - me.position[0];
      const dy = wp.y - me.position[1];
      const dist = Math.sqrt(dx * dx + dy * dy);
      if (dist > 0) {
        targetX = me.position[0] + (dx / dist) * 50;
        targetY = me.position[1] + (dy / dist) * 50;
      }
    }

    this._send({ type: "deploy", payload: { equipment_type: equip.id, target_x: targetX, target_y: targetY } });
    equip.cooldown = equip.maxCooldown;
    this.deployCooldown = 2000;

    // Visual feedback
    this._deployVisual = { time: performance.now(), icon: equip.icon };
  }

  // ─── Cycle Equipment ───────────────────────────────────────────────

  _cycleEquipment(forward = true) {
    if (forward) {
      this.activeEquipmentIndex = (this.activeEquipmentIndex + 1) % this.equipmentSlots.length;
    } else {
      this.activeEquipmentIndex = (this.activeEquipmentIndex - 1 + this.equipmentSlots.length) % this.equipmentSlots.length;
    }
  }    // ─── Interact (F key) ─────────────────────────────────────────────
    // GTA V-style vehicle enter/exit + item pickup + door interaction

  _interact() {
    const me = this._getMyPlayer();
    if (!me || !me.alive) return;
    // Prevent stacking animations
    if (this._vehicleAnimating) return;

    // ── Check if currently in a vehicle → exit ──
    const currentVehicle = this.vehicleManager.findVehicleForPlayer(this.playerId);
    if (currentVehicle) {
      // Exit vehicle with smooth animation
      const exitX = currentVehicle.x + Math.cos(currentVehicle.rotation + Math.PI/2) * 20;
      const exitY = currentVehicle.y + Math.sin(currentVehicle.rotation + Math.PI/2) * 20;

      this._vehicleAnimating = true;
      this._vehicleAnimStart = performance.now();
      this._vehicleAnimDuration = 300;
      this._vehicleAnimFrom = { x: me.position[0], y: me.position[1] };
      this._vehicleAnimTo = { x: exitX, y: exitY };
      this._vehicleAnimEntering = false;

      // Complete exit after animation duration
      setTimeout(() => {
        currentVehicle.exit(this.playerId);
        this._inVehicle = false;
        this._currentVehicleId = null;
        me.position = [exitX, exitY];
        this._send({ type: "vehicle_exit", payload: { vehicle_id: currentVehicle.id } });
        this._vehicleAnimating = false;
      }, this._vehicleAnimDuration);
      return;
    }

    // ── Try passenger seat (occupied vehicle) ──
    const nearestVehicle = this.vehicleManager.findNearest(me.position[0], me.position[1], 40);
    if (nearestVehicle && nearestVehicle.isOccupied() && !nearestVehicle._destroyed) {
      // Enter as passenger
      const doorX = nearestVehicle.x + Math.cos(nearestVehicle.rotation + Math.PI/2) * 14;
      const doorY = nearestVehicle.y + Math.sin(nearestVehicle.rotation + Math.PI/2) * 14;
      this._vehicleAnimating = true;
      this._vehicleAnimStart = performance.now();
      this._vehicleAnimDuration = 250;
      this._vehicleAnimFrom = { x: me.position[0], y: me.position[1] };
      this._vehicleAnimTo = { x: doorX, y: doorY };
      this._vehicleAnimEntering = true;
      setTimeout(() => {
        nearestVehicle.enter(this.playerId, false);
        this._inVehicle = true;
        this._currentVehicleId = nearestVehicle.id;
        me.position = [doorX, doorY];
        this._send({ type: "vehicle_enter", payload: { vehicle_id: nearestVehicle.id, as_driver: false } });
        this._vehicleAnimating = false;
      }, this._vehicleAnimDuration);
      return;
    }

    // ── Find nearest empty vehicle to enter as driver ──
    const nearest = this.vehicleManager.findNearest(me.position[0], me.position[1], 40);
    if (nearest && !nearest.isOccupied()) {
      // Enter vehicle with smooth animation
      const doorX = nearest.x + Math.cos(nearest.rotation + Math.PI/2) * 14;
      const doorY = nearest.y + Math.sin(nearest.rotation + Math.PI/2) * 14;

      this._vehicleAnimating = true;
      this._vehicleAnimStart = performance.now();
      this._vehicleAnimDuration = 250;
      this._vehicleAnimFrom = { x: me.position[0], y: me.position[1] };
      this._vehicleAnimTo = { x: doorX, y: doorY };
      this._vehicleAnimEntering = true;

      // Complete enter after animation duration
      setTimeout(() => {
        nearest.enter(this.playerId, true);
        this._inVehicle = true;
        this._currentVehicleId = nearest.id;
        me.position = [nearest.x, nearest.y];
        this._send({ type: "vehicle_enter", payload: { vehicle_id: nearest.id } });
        this._vehicleAnimating = false;
      }, this._vehicleAnimDuration);
      return;
    }

    // ── Fallback: generic interact (pick up, open door) ──
    this._send({ type: "interact", payload: { position: [me.position[0], me.position[1]] } });
  }

  // ─── Vehicle Repair (X key near wreck) ──────────────────────────────
  // Press X near a wrecked vehicle to spend war_cn and restore it.
  // Also checks for gas station proximity to refuel the current vehicle.
  // Returns true if an action was taken (repair or refuel), false otherwise.

  _repairOrRefuel() {
    const me = this._getMyPlayer();
    if (!me || !me.alive) return false;

    // ── Option 1: Repair a nearby wreck ──
    const nearestWreck = this.vehicleManager.findNearestWreck(me.position[0], me.position[1], 35);
    if (nearestWreck) {
      const cost = nearestWreck.getRepairCost();
      this._send({ type: "repair_vehicle", payload: { vehicle_id: nearestWreck.id } });
      nearestWreck.repair();
      this.audio.playReload();
      if (this.contextualChat) {
        this.contextualChat.addSystemMessage(`🔧 Vehicle repaired for ${cost} war_cn`);
      }
      if (this.renderer?.effects) {
        this.renderer.effects.spawnExplosion(nearestWreck.x, nearestWreck.y, 10, 0);
      }
      return true;
    }

    // ── Option 2: Refuel current vehicle at gas station ──
    const currentVehicle = this.vehicleManager.findVehicleForPlayer(this.playerId);
    if (currentVehicle && currentVehicle.fuel < currentVehicle.fuelCapacity) {
      const playerWorldX = me.position[0] * 12;
      const playerWorldY = me.position[1] * 12;
      const nearestGas = this.world?.getNearestPOI(playerWorldX, playerWorldY, 'gas_station');
      if (nearestGas) {
        currentVehicle.fuel = currentVehicle.fuelCapacity;
        currentVehicle._engineCut = false;
        this.audio.playCoinEarned();
        if (this.contextualChat) {
          this.contextualChat.addSystemMessage('⛽ Vehicle refueled at gas station');
        }
        return true;
      }
    }

    // ── Option 3: Refuel any nearby vehicle at gas station ──
    const nearestAny = this.vehicleManager.findNearest(me.position[0], me.position[1], 35);
    if (nearestAny && nearestAny.fuel < nearestAny.fuelCapacity) {
      const playerWorldX = me.position[0] * 12;
      const playerWorldY = me.position[1] * 12;
      const nearestGas = this.world?.getNearestPOI(playerWorldX, playerWorldY, 'gas_station');
      if (nearestGas) {
        nearestAny.fuel = nearestAny.fuelCapacity;
        nearestAny._engineCut = false;
        return true;
      }
    }

    return false;
  }

  // ─── Use Equipment Slot (T key) ────────────────────────────────────

  _useEquipment() {
    // Cycle through equipment slots
    this._cycleEquipment(true);
  }

  // ─── Operator Gadget / Ability (B key) ───────────────────────────────
  // Uses the selected operator's signature gadget (breaching charge,
  // drone, armor pack, etc.) based on the operator chosen in the lobby.

  _useOperatorAbility() {
    const me = this._getMyPlayer();
    if (!me || !me.alive) return;

    const op = this.selectedOperator || this.operatorSelector?.getCurrent();
    if (!op || !op.gadget) return;

    const gadget = op.gadget;
    const type = gadget.type;

    // Target position in front of player
    let targetX = me.position[0];
    let targetY = me.position[1];
    if (this.controlMode === 'relative') {
      targetX += this.aimDirection.x * gadget.range * 0.5;
      targetY += this.aimDirection.y * gadget.range * 0.5;
    } else {
      targetX += Math.cos(this.aimAngle) * gadget.range * 0.5;
      targetY += Math.sin(this.aimAngle) * gadget.range * 0.5;
    }

    // Send gadget deployment to server
    this._send({
      type: "operator_gadget",
      payload: {
        operator_id: op.id,
        gadget_id: gadget.id,
        target_x: Math.round(targetX),
        target_y: Math.round(targetY),
      }
    });

    // Set cooldown (default 15s, some gadgets faster)
    this._operatorAbilityCooldown = this._operatorAbilityCooldownMax;
    if (gadget.cooldown) this._operatorAbilityCooldown = gadget.cooldown;

    // Visual feedback
    this._gadgetDeployed = { type, time: performance.now(), icon: gadget.icon };
  }

  // ─── Start / Stop ─────────────────────────────────────────────────

  _start() {
    this.running = true;
    this.input.setup();
    // Re-enable mobile controls on reconnect (disable() was called in stop())
    if (this._isMobile && this.mobileControls && !this.mobileControls.enabled) {
      this.mobileControls.enable();
    }
    // Ensure canvas has proper dimensions now that it's visible
    this._resize();
    this._loop(performance.now());
  }

  stop() {
    this.running = false; this.input.remove(); this.disconnect();
    if (this.mobileControls) this.mobileControls.disable();
  }

  // ─── WebSocket Send ──────────────────────────────────────────────

  _send(msg) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) this.ws.send(JSON.stringify(msg));
  }

  // ─── Player Actions ──────────────────────────────────────────────

  _move(targetX, targetY) {
    this._send({ type: "move", payload: { target_x: targetX, target_y: targetY } });
  }

  _shoot() {
    if (this.shootCooldown > 0 || this.reloading) return;
    const me = this._getMyPlayer();
    if (!me || !me.alive) return;

    // ── Vehicle Weapon Mode ──
    // When driving a vehicle with weapons, fire vehicle-mounted weapons
    // instead of the player's personal weapon.
    if (this._inVehicle) {
      this._vehicleFiring = true;
      this._fireVehicleWeapon(me);
      return;
    }

    let target = null, distance = 0;

    if (this.controlMode === 'relative') {
      const aimRay = this.aimDirection;
      let bestDot = -1, bestDist = Infinity;
      for (const [, p] of Object.entries(this.state?.players || {})) {
        if (p.player_id === this.playerId || !p.alive || p.team === me.team) continue;
        const dx = p.position[0] - me.position[0], dy = p.position[1] - me.position[1];
        const enemyDist = Math.sqrt(dx * dx + dy * dy);
        if (enemyDist === 0) continue;
        const dot = (dx * aimRay.x + dy * aimRay.y) / enemyDist;
        const coneThresh = enemyDist < 200 ? 0.8 : 0.94;
        if (dot > coneThresh && dot > bestDot) { bestDot = dot; bestDist = enemyDist; target = p; distance = Math.round(enemyDist); }
      }
    } else {
      const worldPos = this._screenToWorld(this.mouse.x, this.mouse.y);
      let minDist = 50;
      for (const [, p] of Object.entries(this.state?.players || {})) {
        if (p.player_id === this.playerId || !p.alive || p.team === me.team) continue;
        const sp = this._worldToScreen(p.position[0], p.position[1]);
        const dist = Math.sqrt((sp.x - this.mouse.x) ** 2 + (sp.y - this.mouse.y) ** 2);
        if (dist < minDist) {
          minDist = dist; target = p;
          distance = Math.round(Math.sqrt((me.position[0] - p.position[0]) ** 2 + (me.position[1] - p.position[1]) ** 2));
        }
      }
    }

    if (target) {
      this._send({ type: "shoot", payload: { target_player_id: target.player_id, weapon_id: me.weapon || "pist_glock", distance } });
      this.muzzleFlash = { x: me.position[0], y: me.position[1], time: performance.now() };
      this.audio.playWeaponFire(me.weapon || "pist_glock");
      this._lastShootTime = performance.now();

      // Report crime to wanted system (noise attracts attention)
      const wp = this.weaponPresets[me.weapon];
      const crimeSeverity = wp?.type === 'sniper' || wp?.type === 'rpg' ? 25 : 15;
      this.wanted.reportCrime('shooting', crimeSeverity, me.position);

      const wp2 = this.weaponPresets[me.weapon] || {};
      this.bulletTrails.push({
        ox: me.position[0], oy: me.position[1],
        tx: target.position[0], ty: target.position[1],
        weapon: me.weapon, hit: true,
        color: this.tracerColors[wp2.type] || "#ffdd88", spawnTime: performance.now(), duration: 400,
      });
      if (this.bulletTrails.length > 32) this.bulletTrails.shift();

      // Already have this.weaponPresets[me.weapon] from wp above, reuse it for shootCooldown
      this.shootCooldown = 60000 / (wp?.fireRate || (this.weaponPresets["pist_glock"]?.fireRate || 600));
      this._lastKillCheck = this._lastKillCheck || {};
    }
  }

  // ─── Vehicle Weapon Fire ───────────────────────────────────────────
  // Fires the currently selected vehicle weapon (cannon, minigun, rocket)
  // at the target location determined by the vehicle's turret/aim direction.

  _fireVehicleWeapon(me) {
    const vehicle = this.vehicleManager.findVehicleForPlayer(this.playerId);
    if (!vehicle || !vehicle.weapons || vehicle.weapons.length === 0) return;

    const weapon = vehicle.weapons[this._vehicleWeaponIndex];
    if (!weapon) return;

    // Calculate fire origin (vehicle position, NOT player position)
    const fireX = vehicle.x;
    const fireY = vehicle.y;

    // Calculate aim direction (use turret for tanks, vehicle rotation for others)
    let aimAngle = vehicle.rotation;
    if (vehicle.isTank && vehicle.turretAngle !== undefined) {
      aimAngle = vehicle.turretAngle - Math.PI / 2; // turret angle is relative to north
    }
    const aimX = Math.cos(aimAngle) * 500 + fireX;
    const aimY = Math.sin(aimAngle) * 500 + fireY;

    // Find target near aim point
    let target = null, targetDist = Infinity;
    for (const [, p] of Object.entries(this.state?.players || {})) {
      if (p.player_id === this.playerId || !p.alive || p.team === me.team) continue;
      const dx = p.position[0] - aimX;
      const dy = p.position[1] - aimY;
      const d = Math.sqrt(dx * dx + dy * dy);
      if (d < 200 && d < targetDist) {
        targetDist = d;
        target = p;
      }
    }

    const targetPlayerId = target ? target.player_id : null;
    const weaponType = weapon.type || 'cannon';

    // Send vehicle shoot message
    this._send({
      type: "vehicle_shoot",
      payload: {
        vehicle_id: vehicle.id,
        weapon_type: weaponType,
        target_player_id: targetPlayerId,
        aim_x: Math.round(aimX),
        aim_y: Math.round(aimY),
      }
    });

    // ── Visual & Audio Feedback ──
    const weaponSounds = { cannon: 'tank', minigun: 'minigun', rocket: 'rocket' };
    this.audio.playWeaponFire(weaponSounds[weaponType] || 'tank');

    // Muzzle flash at vehicle position
    this.muzzleFlash = { x: fireX, y: fireY, time: performance.now() };

    // Screen shake based on weapon power
    const shakeIntensities = { cannon: 25, minigun: 5, rocket: 20 };
    if (this.renderer?.effects) {
      this.renderer.effects.shake(shakeIntensities[weaponType] || 10);
    }

    // Bullet trail / projectile visual
    const trailColors = { cannon: '#ff4400', minigun: '#ffdd44', rocket: '#ff2200' };
    const trailDuration = { cannon: 600, minigun: 300, rocket: 800 };
    const trailEndX = target ? target.position[0] : aimX;
    const trailEndY = target ? target.position[1] : aimY;
    this.bulletTrails.push({
      ox: fireX, oy: fireY,
      tx: trailEndX, ty: trailEndY,
      weapon: 'vehicle_' + weaponType, hit: !!target,
      color: trailColors[weaponType] || '#ff6600',
      spawnTime: performance.now(),
      duration: trailDuration[weaponType] || 500,
    });
    if (this.bulletTrails.length > 32) this.bulletTrails.shift();

    // Report noise to wanted system
    this.wanted.reportCrime('shooting', 30, [fireX, fireY]);

    // Set cooldown
    const fireRates = { cannon: 20, minigun: 600, rocket: 60 };
    const fr = weapon.fireRate || fireRates[weaponType] || 100;
    this.shootCooldown = 60000 / fr;

    // Tank cannon visual: spawn area explosion at target on hit
    if (weaponType === 'cannon' && target && this.renderer?.effects) {
      this.renderer.effects.spawnExplosion(trailEndX, trailEndY, 40, weapon.damage || 400);
    }

    // Rocket: spawn trail smoke
    if (weaponType === 'rocket' && this.renderer?.effects) {
      this.renderer.effects.spawnTrail(fireX, fireY, trailEndX, trailEndY);
    }
  }

  _reload() {
    const me = this._getMyPlayer();
    if (!me) return;
    this.audio.playReload();
    const wp = this.weaponPresets[me.weapon] || this.weaponPresets["pist_glock"];
    const reloadMs = _getReloadTime(wp);
    this.reloading = true; this.reloadProgress = 0;
    const startTime = performance.now();
    const tick = () => {
      const elapsed = performance.now() - startTime;
      this.reloadProgress = Math.min(elapsed / reloadMs, 1);
      if (elapsed >= reloadMs) { this.reloading = false; this.reloadProgress = 0; }
      else requestAnimationFrame(tick);
    };
    tick();
  }

  // ─── Coordinate Transforms ───────────────────────────────────────

  _screenToWorld(sx, sy) {
    return { x: sx / this.camera.zoom + this.camera.x, y: sy / this.camera.zoom + this.camera.y };
  }

  _worldToScreen(wx, wy) {
    return { x: (wx - this.camera.x) * this.camera.zoom, y: (wy - this.camera.y) * this.camera.zoom };
  }

  // ─── State Accessors ─────────────────────────────────────────────

  _getMyPlayer() {
    if (!this.state || !this.playerId) return null;
    return this.state.players[this.playerId] || null;
  }

  _getTeammates() {
    const me = this._getMyPlayer();
    if (!me) return [];
    return Object.values(this.state?.players || {}).filter(p => p.team === me.team && p.player_id !== this.playerId);
  }

  _getEnemies() {
    const me = this._getMyPlayer();
    if (!me) return [];
    return Object.values(this.state?.players || {}).filter(p => p.team !== me.team && p.player_id >= 1000000);
  }

  // ─── Bullet Trail Processing ─────────────────────────────────────

  _processShots() {
    if (!this.state?.shots || !Array.isArray(this.state.shots)) return;
    const me = this._getMyPlayer();
    const now = performance.now();

    for (const shot of this.state.shots) {
      const wp = this.weaponPresets[shot.weapon] || {};
      this.bulletTrails.push({
        ox: shot.ox, oy: shot.oy, tx: shot.tx, ty: shot.ty,
        weapon: shot.weapon, hit: shot.hit,
        color: this.tracerColors[wp.type] || "#ffdd88",
        spawnTime: now, duration: 400,
      });
      if (this.bulletTrails.length > 32) this.bulletTrails.shift();

      // Check shots against traffic vehicles (world-space destruction)
      if (shot.hit && this.world?.destroyTrafficAt) {
        this.world.destroyTrafficAt(shot.tx, shot.ty, 30);
      }

      // Track inbound shots for hit indicator
      if (me && me.alive && shot.hit) {
        const dx = shot.tx - me.position[0];
        const dy = shot.ty - me.position[1];
        const distToUs = Math.sqrt(dx * dx + dy * dy);
        if (distToUs < 80) {
          this._lastHitPos = { x: shot.ox, y: shot.oy, time: now };
        }
      }
    }
  }

  _updateBulletTrails() {
    const now = performance.now();
    this.bulletTrails = this.bulletTrails.filter(t => (now - t.spawnTime) < t.duration);
  }

    // ─── Encounter Health Sync (WebSocket) ────────────────────────────
  // Extracts boss/enemy health from the session state's encounters[]
  // array and updates encounterWarning in real-time so the HUD health
  // bar tracks live damage from all players shooting the boss.

  _updateEncounterFromState(encounters) {
    if (!encounters || encounters.length === 0) {
      // No encounters in state — clear warning if it exists
      if (this.encounterWarning) {
        this.encounterWarning.active = false;
        this.encounterWarning.resolved = true;
      }
      // Reset alarm flag so the next encounter plays the siren
      this._encounterAlarmPlayed = false;
      return;
    }

    // ─── Campaign Encounter Resolution Detection ────────────────
    // In campaign mode, check if ALL encounters have resolved phase.
    // If so, fire the callback so app.js can close the game canvas
    // and return to the story modal with unlocked choices.
    if (this.isCampaignMode && this.onCampaignEncounterResolved) {
      const allResolved = encounters.every(e => e.phase === "resolved");
      if (allResolved) {
        // Fire callback once (guard against re-firing via a flag)
        if (!this._campaignResolvedFired) {
          this._campaignResolvedFired = true;
          this.onCampaignEncounterResolved();
        }
        return; // Skip further encounter processing — we're done
      } else {
        // Reset the flag if there's still an active encounter
        this._campaignResolvedFired = false;
      }
    }

    // Find the first unresolved encounter that has enemies defined
    const activeEnc = encounters.find(e => e.phase !== "resolved" && e.enemies && e.enemies.length > 0);

    if (activeEnc) {
      // Sum health across ALL enemies (dead = 0) for accurate encounter progress
      // Dead enemies still contribute their max_health to the denominator so the
      // health bar correctly shows how much of the total encounter is remaining.
      let totalHealth = 0, totalMaxHealth = 0;
      let bossName = "";
      for (const enemy of activeEnc.enemies) {
        totalHealth += Math.max(0, enemy.health);
        totalMaxHealth += enemy.max_health;
        if (!bossName && enemy.alive) bossName = enemy.name;
      }

      if (this.encounterWarning) {
        // Detect transition from inactive→active to play the siren alarm
        const wasInactive = !this.encounterWarning.active || this.encounterWarning.resolved;

        // Update live health data on the existing warning (set by survival handler)
        this.encounterWarning.boss_health = totalHealth;
        this.encounterWarning.boss_max_health = totalMaxHealth;
        this.encounterWarning.boss_label = bossName || this.encounterWarning.boss_label;
        this.encounterWarning.active = true;
        this.encounterWarning.resolved = false;
        // Reset triggerTime so auto-clear doesn't fire while streaming
        this.encounterWarning.triggerTime = performance.now();

        // Play siren alarm on activation transition (once per encounter)
        if (wasInactive && !this._encounterAlarmPlayed) {
          this.audio.playEncounterAlarm();
          this._encounterAlarmPlayed = true;
        }
      } else {
        // Fallback: auto-create encounter warning from WebSocket data
        // (in case the survival handler didn't set one)
        this.encounterWarning = {
          active: true,
          resolved: false,
          encounter_preset: activeEnc.preset || "boss_arena",
          boss_health: totalHealth,
          boss_max_health: totalMaxHealth,
          boss_label: bossName || "HOSTILE",
          triggerTime: performance.now(),
          duration: 10000,
        };

        // Always play alarm for newly created encounter warnings
        if (!this._encounterAlarmPlayed) {
          this.audio.playEncounterAlarm();
          this._encounterAlarmPlayed = true;
        }
      }
    } else {
      // All encounters resolved or no alive enemies left
      if (this.encounterWarning) {
        this.encounterWarning.active = false;
        this.encounterWarning.resolved = true;
      }
      // Reset alarm flag so the siren plays again on the next encounter
      this._encounterAlarmPlayed = false;
    }
  }

  // ─── Death Cam ───────────────────────────────────────────────────

  _triggerDeathCam() {
    let killerId = null, killerName = "Unknown";
    if (this.state?.players) {
      // First try: find a player whose kill count increased (PvP death)
      for (const [, p] of Object.entries(this.state.players)) {
        if (p.player_id === this.playerId) continue;
        if (p.kills > (this._lastKillCheck[p.player_id] || 0)) {
          killerId = p.player_id; killerName = p.username || `P${p.player_id}`;
          break;
        }
      }
      // Second try: PvE death — find nearest alive enemy
      if (!killerId && this.state.encounters) {
        const me = this._getMyPlayer();
        if (me) {
          let nearestDist = Infinity;
          for (const enc of this.state.encounters) {
            if (!enc.enemies) continue;
            for (const enemy of enc.enemies) {
              if (!enemy.alive || !enemy.position) continue;
              const dx = enemy.position[0] - me.position[0];
              const dy = enemy.position[1] - me.position[1];
              const dist = Math.sqrt(dx * dx + dy * dy);
              if (dist < nearestDist) {
                nearestDist = dist;
                killerId = -enemy.id; // negative ID signals PvE killer
                killerName = enemy.name || enemy.type || "HOSTILE";
              }
            }
          }
          if (killerId) {
            this._deathCam = {
              killerId, killerName, startTime: performance.now(), duration: 3000,
              phase: 'watching', isPvE: true,
              pvePosition: this._getMyPlayer()?.position,
            };
            this.muzzleFlash = null; this.reloading = false;
            return;
          }
        }
      }
    }
    this._deathCam = { killerId, killerName, startTime: performance.now(), duration: 3000, phase: 'watching' };
    this.muzzleFlash = null; this.reloading = false;
  }

  _handleRespawn() {
    if (this._deathCam && this._deathCam._boundRespawn) {
      window.removeEventListener('keydown', this._deathCam._boundRespawn);
    }
    this._send({ type: "respawn" });
    this._deathCam = null; this._damageFlashIntensity = 0; this._hitIndicatorActive = false; this._hitIndicatorIntensity = 0; this._lastHitPos = null; this._lowHealthWarning = false; this.muzzleFlash = null;
  }

  // ─── Kill Feed Detection ─────────────────────────────────────────

  _updateKillFeed() {
    if (!this.state?.players) return;
    const me = this._getMyPlayer();
    if (!me) return;

    // Own kill audio
    if (me.kills > this._lastPlayerKills) {
      this.audio.playKillConfirmed();
      if (Math.random() < 0.2) this.audio.playHeadshot();
      this._lastPlayerKills = me.kills;
    }

    // Low health warning
    this._lowHealthWarning = me.alive && (me.health / (me.maxHealth || 100)) < 0.25;

    // Damage flash + hit indicator
    if (me.health < this._lastPlayerHealth) {
      this._damageFlashIntensity = Math.max(this._damageFlashIntensity, Math.min((this._lastPlayerHealth - me.health) / 40, 1));

      // Compute hit indicator angle from last known attacker position
      this._hitIndicatorIntensity = Math.min(1, this._hitIndicatorIntensity + 0.6);
      this._hitIndicatorActive = true;
      if (this._lastHitPos && (performance.now() - this._lastHitPos.time) < 1500) {
        const dx = this._lastHitPos.x - me.position[0];
        const dy = this._lastHitPos.y - me.position[1];
        this._hitIndicatorAngle = Math.atan2(dy, dx);
      } else {
        // Fallback: scan enemies for the closest one with reduced health or recent kills
        let closestDist = Infinity;
        for (const [, p] of Object.entries(this.state.players || {})) {
          if (p.team === me.team || p.player_id === this.playerId || !p.alive) continue;
          const dx = p.position[0] - me.position[0];
          const dy = p.position[1] - me.position[1];
          const dist = Math.sqrt(dx * dx + dy * dy);
          if (dist < closestDist) {
            closestDist = dist;
            this._hitIndicatorAngle = Math.atan2(dy, dx);
          }
        }
      }
    }
    this._lastPlayerHealth = me.health;

    // Death cam trigger
    if (this._wasAlive && !me.alive) this._triggerDeathCam();
    this._wasAlive = me.alive;

    // Hit marker from enemy health changes
    for (const [, p] of Object.entries(this.state.players)) {
      if (p.team !== me.team && p.player_id !== this.playerId) {
        const prev = this._lastEnemyHealth[p.player_id];
        if (prev !== undefined && p.health < prev && performance.now() - this._lastShootTime < 2000) {
          this.audio.playHitMarker();
        }
        this._lastEnemyHealth[p.player_id] = p.health;
      }
    }

    // Kill feed entries
    for (const [, p] of Object.entries(this.state.players)) {
      if (!p.alive && p.deaths > (this._lastKillCheck[p.player_id] || 0)) {
        for (const [, killer] of Object.entries(this.state.players)) {
          const diff = killer.kills - (this._lastKillCheck[killer.player_id] || 0);
          if (diff > 0 && killer.player_id !== p.player_id) {
            this._addKillFeedEntry(killer, p);
            break;
          }
        }
        this._lastKillCheck[p.player_id] = p.deaths;
      }
    }
    for (const [, p] of Object.entries(this.state.players)) {
      this._lastKillCheck[p.player_id] = p.deaths || 0;
    }
  }

  _addKillFeedEntry(killer, victim) {
    const wp = this.weaponPresets[killer.weapon];
    const icons = { pistol: "🔫", smg: "🔫", assault_rifle: "🔫", shotgun: "💥", sniper: "🎯", rpg: "🚀", melee: "🔪" };
    this.killFeed.unshift({
      killer: killer.username || `Player ${killer.player_id}`,
      victim: victim.username || `Player ${victim.player_id}`,
      weapon: killer.weapon || "unknown",
      icon: icons[wp?.type] || "🔫",
      time: performance.now(),
    });
    if (this.killFeed.length > 6) this.killFeed.pop();
    if (this.killFeed.length === 1) this._startKillFeedTimer();
  }

  _startKillFeedTimer() {
    if (this.killFeedTimer) clearInterval(this.killFeedTimer);
    this.killFeedTimer = setInterval(() => {
      const now = performance.now();
      this.killFeed = this.killFeed.filter(e => now - e.time < 5000);
      if (this.killFeed.length === 0 && this.killFeedTimer) {
        clearInterval(this.killFeedTimer); this.killFeedTimer = null;
      }
    }, 1000);
  }

  // ─── Camera ──────────────────────────────────────────────────────

  _updateCamera() {
    const me = this._getMyPlayer();
    if (!me) return;      // Death cam: follow killer (PvP or PvE)
    if (this._deathCam && this._deathCam.phase === 'watching') {
      if (this._deathCam.isPvE) {
        // PvE death: zoom to the death location with a dramatic pull-back
        const pos = this._deathCam.pvePosition;
        if (pos) {
          this.targetCam.zoom = 2.0;
          this.targetCam.x = pos[0] - this.canvas.width / (2 * this.targetCam.zoom);
          this.targetCam.y = pos[1] - this.canvas.height / (2 * this.targetCam.zoom);
          this.camera.zoom += (this.targetCam.zoom - this.camera.zoom) * 0.05;
          this.camera.x += (this.targetCam.x - this.camera.x) * 0.05;
          return;
        }
      } else {
        const killer = this.state?.players?.[this._deathCam.killerId];
        if (killer && killer.alive) {
          this.targetCam.zoom = 2.5;
          this.targetCam.x = killer.position[0] - this.canvas.width / (2 * this.targetCam.zoom);
          this.targetCam.y = killer.position[1] - this.canvas.height / (2 * this.targetCam.zoom);
          this.camera.zoom += (this.targetCam.zoom - this.camera.zoom) * 0.05;
          this.camera.x += (this.targetCam.x - this.camera.x) * 0.05;
          return;
        }
      }
    }

    // Tactical cooldown
    if (this.tacticalCooldown > 0) { this.tacticalCooldown -= 16; if (this.tacticalCooldown < 0) this.tacticalCooldown = 0; }

    // Normal camera
    this.targetCam.zoom = 1.0;
    this.targetCam.x = me.position[0] - this.canvas.width / (2 * this.camera.zoom);
    this.targetCam.y = me.position[1] - this.canvas.height / (2 * this.camera.zoom);
    this.camera.x += (this.targetCam.x - this.camera.x) * 0.1;
    this.camera.y += (this.targetCam.y - this.camera.y) * 0.1;
  }

  // ─── Main Loop ───────────────────────────────────────────────────

  _loop(timestamp) {
    if (!this.running) return;
    try {

    const now = performance.now();
    const dt = 16; // ~60fps delta

    if (this.shootCooldown > 0) { this.shootCooldown -= dt; if (this.shootCooldown < 0) this.shootCooldown = 0; }
    if (this.mouse.down && this.shootCooldown <= 0) this._shoot();
    // Release vehicle fire flag when mouse is up
    if (!this.mouse.down) this._vehicleFiring = false;

    // ── Operator ability cooldown decay ──
    if (this._operatorAbilityCooldown > 0) {
      this._operatorAbilityCooldown -= dt;
      if (this._operatorAbilityCooldown < 0) this._operatorAbilityCooldown = 0;
    }

    // ── Update Input Manager (gyro, movement state, lean, sprint) ──
    this.input.update(dt);
    const ms = this.movementState;

    // ── Movement with speed modifiers (SKIP if driving a vehicle) ──
    const me = this._getMyPlayer();

    // ── Vehicle Enter/Exit Animation (smooth lerp) ──
    if (this._vehicleAnimating && me && this._vehicleAnimFrom && this._vehicleAnimTo) {
      const elapsed = performance.now() - this._vehicleAnimStart;
      const progress = Math.min(elapsed / this._vehicleAnimDuration, 1);
      const eased = progress * progress * (3 - 2 * progress); // smoothstep
      me.position[0] = this._vehicleAnimFrom.x + (this._vehicleAnimTo.x - this._vehicleAnimFrom.x) * eased;
      me.position[1] = this._vehicleAnimFrom.y + (this._vehicleAnimTo.y - this._vehicleAnimFrom.y) * eased;
      return; // Skip WASD movement during animation
    }

    if (me && me.alive && !this._inVehicle) {
      const baseSpeed = 15;
      const speed = baseSpeed * ms.speedMultiplier;
      let dx = 0, dy = 0;
      if (this.keys["w"] || this.keys["arrowup"]) dy -= speed;
      if (this.keys["s"] || this.keys["arrowdown"]) dy += speed;
      if (this.keys["a"] || this.keys["arrowleft"]) dx -= speed;
      if (this.keys["d"] || this.keys["arrowright"]) dx += speed;
      if (dx !== 0 || dy !== 0) {
        const len = Math.sqrt(dx * dx + dy * dy);
        dx = (dx / len) * speed; dy = (dy / len) * speed;
        this._move(Math.max(0, Math.min(1000, me.position[0] + dx)), Math.max(0, Math.min(1000, me.position[1] + dy)));
      }
    }

    // ── Auto-save vehicle state every 60s ──
    this._autoSaveTimer += dt;
    if (this._autoSaveTimer >= this._autoSaveInterval) {
      this._autoSaveTimer = 0;
      if (this.vehicleManager) this.vehicleManager.saveState();
    }

    // ── ADS Zoom Interpolation ──
    this.adsTargetZoom = ms.ads ? 0.75 : 0;
    this.adsZoom += (this.adsTargetZoom - this.adsZoom) * 0.15;

    // ── Lean Offset ──
    this.leanTargetOffset = ms.leaning === 'left' ? -15 : ms.leaning === 'right' ? 15 : 0;
    this.leanOffset += (this.leanTargetOffset - this.leanOffset) * 0.2;

    // ── Camera Update ──
    // Route all camera logic through DynamicCamera (handles TPP/FPP, death cam, encounter zoom)
    if (this.dynamicCamera) {
      this.dynamicCamera.update(dt);
    } else {
      this._updateCamera(); // fallback if DynamicCamera not ready
    }

    // ── Aim direction ──
    if (this.controlMode === 'relative' && me && me.alive) {
      // Gyro aim is handled in input manager; fallback to mouse
      if (!ms.gyroEnabled || !this.input._gyroInitialized) {
        const wp = this._screenToWorld(this.mouse.x, this.mouse.y);
        const dx = wp.x - me.position[0], dy = wp.y - me.position[1];
        const len = Math.sqrt(dx * dx + dy * dy);
        if (len > 0) { this.aimDirection = { x: dx / len, y: dy / len }; this.aimAngle = Math.atan2(dy, dx); }
      }
    }

    this._processShots();
    this._updateKillFeed();
    this._updateBulletTrails();

    // ── R6 Siege Destruction Update ──
    this.destruction.update(dt);

    // ── Vehicle Destruction Detection ──
    // Check all vehicles for newly destroyed ones, trigger explosion + auto-eject
    if (this.vehicleManager) {
      for (const [, v] of this.vehicleManager.vehicles) {
        if (v._destroyed && v.id !== this._lastVehicleDestroyed) {
          this._lastVehicleDestroyed = v.id;

          // Massive explosion at vehicle position
          if (this.renderer?.effects) {
            const explosionRadius = v.isHelicopter || v.isTank ? 80 : 50;
            this.renderer.effects.spawnExplosion(v.x, v.y, explosionRadius, v.maxHp * 0.5);
            this.renderer.effects.shake(25);
          }

          // Auto-eject all occupants
          const occupants = v.destroy();
          for (const occ of occupants) {
            if (occ.player_id === this.playerId) {
              this._inVehicle = false;
              this._currentVehicleId = null;
              const me = this._getMyPlayer();
              if (me) {
                me.position = [occ.x, occ.y];
              }
              this._send({ type: "vehicle_destroyed", payload: { vehicle_id: v.id } });
            }
          }

          // Play explosion audio
          this.audio.playWeaponFire('rpg');
        }
      }
    }

    // ── Weapon Wheel (Tab while in vehicle) ──
    this.showWeaponWheel = this._inVehicle && (this.keys['tab'] || false);

    // ── GTA V Vehicle Update ──
    // Convert raw keys to vehicle control schema
    const vControls = {
      forward: !!this.keys["w"], reverse: !!this.keys["s"],
      left: !!this.keys["a"], right: !!this.keys["d"],
      brake: !!this.keys["shift"], handbrake: !!this.keys["space"],
      up: !!this.keys["arrowup"], down: !!this.keys["arrowdown"],
      mouseX: me?.position[0] + this.aimDirection.x * 200,
      mouseY: me?.position[1] + this.aimDirection.y * 200,
    };
    this.vehicleManager.update(dt, vControls);

    // ── GTA V Wanted/Heat Update ──
    this.wanted.update(dt);

    // ── GTA V Open World Update ──
    const myPlayer = this._getMyPlayer();
    if (myPlayer) {
      this.world.update(dt, myPlayer.position[0], myPlayer.position[1]);
    }

    // ── Deployable/Tactical cooldowns ──
    if (this.deployCooldown > 0) this.deployCooldown -= dt;
    for (const equip of this.equipmentSlots) {
      if (equip.cooldown > 0) equip.cooldown -= dt;
    }

    // ── Auto-clear encounterWarning ──
    if (this.encounterWarning && this.encounterWarning.triggerTime && this.encounterWarning.active) {
      const elapsed = now - this.encounterWarning.triggerTime;
      if (elapsed > (this.encounterWarning.duration || 8000)) {
        this.encounterWarning.active = false;
      }
    }

    // ── Input processed, clear key states that should NOT repeat ──
    // Vehicle weapon cycle (1/2/3 while in vehicle switches weapon slot)
    if (this.keys["1"]) {
      this.keys["1"] = false;
      if (this._inVehicle) {
        const v = this.vehicleManager.findVehicleForPlayer(this.playerId);
        if (v && v.weapons && v.weapons.length > 0) {
          this._vehicleWeaponIndex = 0;
        }
      } else {
        this._switchToSlot('primary');
      }
    }
    if (this.keys["2"]) {
      this.keys["2"] = false;
      if (this._inVehicle) {
        const v = this.vehicleManager.findVehicleForPlayer(this.playerId);
        if (v && v.weapons && v.weapons.length > 1) {
          this._vehicleWeaponIndex = 1 % v.weapons.length;
        }
      } else {
        this._switchToSlot('secondary');
      }
    }
    if (this.keys["3"]) {
      this.keys["3"] = false;
      if (this._inVehicle) {
        const v = this.vehicleManager.findVehicleForPlayer(this.playerId);
        if (v && v.weapons && v.weapons.length > 2) {
          this._vehicleWeaponIndex = 2 % v.weapons.length;
        }
      } else {
        this._switchToSlot('melee');
      }
    }
    if (this.keys["4"]) { this.keys["4"] = false; this._activateKillstreak('ks_uav'); }
    if (this.keys["5"]) { this.keys["5"] = false; this._activateKillstreak('ks_airstrike'); }
    if (this.keys["6"]) { this.keys["6"] = false; this._activateKillstreak('ks_chopper'); }
    if (this.keys["7"]) { this.keys["7"] = false; this._activateKillstreak('ks_nuke'); }
    if (this.keys["g"] || this.keys["G"]) { this.keys["g"] = false; this.keys["G"] = false; this._throwTactical(); }

    // ── Garage POI Proximity Check ──
    // Detect if player is near a garage POI and store a prompt for the HUD
    // NOTE: world.js POI coordinates are at 12000×12000 scale.
    // The game map + camera operate at 1000×1000 scale, so we divide by 12.
    this._garagePrompt = null;
    if (me && me.alive && !this._inVehicle && this.world?.poiList) {
      const playerWorldX = me.position[0] * 12; // convert game coords to world coords
      const playerWorldY = me.position[1] * 12;
      const nearestGarage = this.world.getNearestPOI(playerWorldX, playerWorldY, 'garage');
      if (nearestGarage) {
        // Scale POI world coordinates back to game coordinates for rendering
        const gameX = nearestGarage.x / 12;
        const gameY = nearestGarage.y / 12;
        this._garagePrompt = { x: gameX, y: gameY, label: nearestGarage.label, poi: nearestGarage, poiGameX: gameX, poiGameY: gameY };
      }
    }

    // ── Garage Upgrade Purchases (U/I/O) ──
    if (this.showGarageMenu) {
      const me = this._getMyPlayer();
      if (me && me.alive && this.vehicleManager) {
        const nearest = this.vehicleManager.findNearest(me.position[0], me.position[1], 50);
        if (nearest && !nearest.isWreck && !nearest._destroyed) {
          // Prevent upgrade when already handling a number key
          if (!this._garageKeyHandled) {
            if (this.keys["u"]) {
              this.keys["u"] = false;
              this._garageKeyHandled = true;
              this._purchaseVehicleUpgrade('engine', nearest);
            } else if (this.keys["i"]) {
              this.keys["i"] = false;
              this._garageKeyHandled = true;
              this._purchaseVehicleUpgrade('armor', nearest);
            } else if (this.keys["o"]) {
              this.keys["o"] = false;
              this._garageKeyHandled = true;
              this._purchaseVehicleUpgrade('tires', nearest);
            }
          }
        }
      }
    }

    // ── Garage Menu Selection ──
    if (this.showGarageMenu && this.garageVehicles.length > 0) {
      // Handle number key selection in the game loop
      if (this.keys["1"] && !this._garageKeyHandled) {
        this.keys["1"] = false;
        this._garageKeyHandled = true;
        this._spawnSelectedGarageVehicle(0);
      }
      if (this.keys["2"] && !this._garageKeyHandled) {
        this.keys["2"] = false;
        this._garageKeyHandled = true;
        this._spawnSelectedGarageVehicle(1);
      }
      if (this.keys["3"] && !this._garageKeyHandled) {
        this.keys["3"] = false;
        this._garageKeyHandled = true;
        this._spawnSelectedGarageVehicle(2);
      }
      if (this.keys["4"] && !this._garageKeyHandled) {
        this.keys["4"] = false;
        this._garageKeyHandled = true;
        this._spawnSelectedGarageVehicle(3);
      }
      if (this.keys["5"] && !this._garageKeyHandled) {
        this.keys["5"] = false;
        this._garageKeyHandled = true;
        this._spawnSelectedGarageVehicle(4);
      }
    }

    // Reset garage key handler flag when menu closes
    if (!this.showGarageMenu) {
      this._garageKeyHandled = false;
    }

    // ── Vehicle Damage VFX ──
    // Check vehicle health and spawn visual effects (smoke, fire, sparks)
    if (this._inVehicle) {
      const v = this.vehicleManager.findVehicleForPlayer(this.playerId);
      if (v && this.renderer?.effects) {
        const effects = this.renderer.effects;
        const dmgPct = v.bodyDamage / 100;

        // Light smoke at 30%+ damage
        if (dmgPct > 0.3 && this._vehicleDamageVFX.smoke < performance.now()) {
          effects.spawnVehicleSmoke(v.x, v.y, 1, v.class === 'helicopter' ? 150 : 0);
          this._vehicleDamageVFX.smoke = performance.now() + 2000; // every 2s
        }

        // Heavy fire + black smoke at 60%+ damage
        if (dmgPct > 0.6 && this._vehicleDamageVFX.fire < performance.now()) {
          effects.spawnVehicleFire(v.x, v.y, 2);
          this._vehicleDamageVFX.fire = performance.now() + 1500; // every 1.5s
        }

        // Sparks on rapid damage (engine hit)
        if (v.engineHealth < 50 && v.engineHealth > 0 && this._vehicleDamageVFX.lastSparks < performance.now()) {
          effects.spawnBulletImpact(v.x + (Math.random() - 0.5) * 30, v.y + (Math.random() - 0.5) * 30);
          this._vehicleDamageVFX.lastSparks = performance.now() + 800;
        }
      }
    }

    // ── Damage flash decay ──
    if (this._damageFlashIntensity > 0) { this._damageFlashIntensity -= 0.02; if (this._damageFlashIntensity < 0) this._damageFlashIntensity = 0; }
    if (this._hitIndicatorIntensity > 0) {
      this._hitIndicatorIntensity -= 0.005;
      if (this._hitIndicatorIntensity <= 0) { this._hitIndicatorIntensity = 0; this._hitIndicatorActive = false; }
    }

    // ── Render ──
    const ctx = this.ctx, w = this.canvas.width, h = this.canvas.height;
    ctx.fillStyle = "#1a1f2e"; ctx.fillRect(0, 0, w, h);

    // Show connecting message if no state yet
    if (!this.state || !this.state.players) {
      ctx.save();
      ctx.fillStyle = "#4a9eff";
      ctx.font = "bold 16px Share Tech Mono, monospace";
      ctx.textAlign = "center";
      ctx.textBaseline = "middle";
      const pulse = 0.5 + Math.sin(performance.now() / 500) * 0.3;
      ctx.globalAlpha = pulse;
      ctx.fillText("< CONNECTING TO SERVER >", w / 2, h / 2 - 12);
      ctx.globalAlpha = 0.5;
      ctx.font = "12px Share Tech Mono, monospace";
      ctx.fillText("Awaiting deployment data...", w / 2, h / 2 + 20);
      ctx.restore();
    } else {
      this.renderer.renderWorld(ctx);
      this.hud.render(ctx, w, h);
    }

    requestAnimationFrame(this._loop);
  } catch (e) {
    console.error("[GAME LOOP ERROR]", e);
    requestAnimationFrame(this._loop);
  }
  }

  // ─── Wallet Flash Helper ─────────────────────────────────────────

  _flashEl(el, newValue, delta = 0) {
    if (!el) return;
    const oldText = el.textContent;
    el.textContent = newValue.toLocaleString();
    if (oldText === el.textContent) return;

    el.classList.remove("wallet-gain", "wallet-spend");
    void el.offsetWidth; // reflow

    if (delta > 0) {
      el.classList.add("wallet-gain");
    } else if (delta < 0) {
      el.classList.add("wallet-spend");
    } else {
      const oldNum = parseInt(oldText.replace(/[^0-9]/g, "")) || 0;
      const newNum = parseInt(el.textContent.replace(/[^0-9]/g, "")) || 0;
      if (newNum > oldNum) el.classList.add("wallet-gain");
      else if (newNum < oldNum) el.classList.add("wallet-spend");
    }

    setTimeout(() => el.classList.remove("wallet-gain", "wallet-spend"), 900);
  }

  // ─── Reward Notification ───────────────────────────────────────────

  _showRewardNotification(w) {
    // Remove existing notification if any
    const existing = document.querySelector(".reward-popup");
    if (existing) existing.remove();

    const parts = [];
    if (w.coins_delta > 0) parts.push(`<span style="color:var(--gold);">+${w.coins_delta.toLocaleString()} 🪙</span>`);
    if (w.diamonds_delta > 0) parts.push(`<span style="color:var(--cyan);">+${w.diamonds_delta} 💎</span>`);

    const labels = {
      match_win: "VICTORY REWARD", match_complete: "MATCH REWARD",
      survival_wave: "SURVIVAL WAVE", mission_complete: "MISSION COMPLETE",
      crate_open: "CRATE REWARD", purchase: "TRANSACTION",
    };
    const label = labels[w.reason] || "REWARD EARNED";

    const popup = document.createElement("div");
    popup.className = "reward-popup";
    popup.innerHTML = `
      <div class="reward-label">${label}</div>
      <div class="reward-items">${parts.join(" ")}</div>
    `;
    document.body.appendChild(popup);

    // Animate in, then out after 3s
    requestAnimationFrame(() => popup.classList.add("visible"));
    setTimeout(() => {
      popup.classList.remove("visible");
      setTimeout(() => popup.remove(), 400);
    }, 3000);
  }

  // ─── Garage Vehicle Spawn ─────────────────────────────────────────
  // ─── Purchase Vehicle Upgrade ────────────────────────────────────
  // Handles buying a vehicle upgrade (engine/armor/tires) via U/I/O keys
  // in the garage menu. Deducts war_cn from wallet and applies the upgrade.

  _purchaseVehicleUpgrade(type, vehicle) {
    if (!vehicle || vehicle.isWreck || vehicle._destroyed) return;
    const level = vehicle.upgrades?.[type] || 0;
    if (level >= (vehicle._upgradeMax || 3)) return; // Already maxed

    const cost = vehicle.getUpgradeCost(type);
    this._send({ type: "purchase_upgrade", payload: { vehicle_id: vehicle.id, upgrade_type: type, cost } });

    // Apply upgrade locally
    const result = vehicle.applyUpgrade(type);
    if (result < 0) return; // Failed (already maxed)

    // Visual feedback
    if (this.audio) this.audio.playCoinEarned();
    if (this.renderer?.effects) {
      this.renderer.effects.spawnExplosion(vehicle.x, vehicle.y, 8, 0);
    }

    // Notification
    if (this.contextualChat) {
      const names = { engine: 'Engine', armor: 'Armor', tires: 'Tires' };
      this.contextualChat.addSystemMessage(`🔧 ${names[type] || type} upgraded to level ${level + 1}!`);
    }

    // Save state immediately so upgrades persist on disconnect
    if (this.vehicleManager) this.vehicleManager.saveState();
  }

  // Spawns the selected vehicle from the garage menu at the player's position

  _spawnSelectedGarageVehicle(index) {
    const defId = this.garageVehicles[index];
    if (!defId || !this.vehicleManager || !this._garagePrompt) return;

    const me = this._getMyPlayer();
    if (!me) return;

    // Spawn the vehicle at the garage POI location
    const poiX = this._garagePrompt.poi?.x || me.position[0] + 50;
    const poiY = this._garagePrompt.poi?.y || me.position[1];
    const vehicle = this.vehicleManager.spawn(defId, poiX, poiY);

    // Add to inventory / mark as owned
    this._send({ type: "garage_spawn", payload: { vehicle_def_id: defId, vehicle_id: vehicle.id } });

    // Close garage menu
    this.showGarageMenu = false;
    this.garageVehicles = [];
    this.garagePoi = null;

    // Notification
    const def = this.vehicleManager.vehicles.get(vehicle.id);
    if (this.contextualChat) {
      this.contextualChat.addSystemMessage(`🔧 Vehicle deployed: ${def?.name || defId}`);
    }
  }

  // ─── Fetch Modified Weapon Stats ─────────────────────────────────

  async _fetchModifiedWeaponStats() {
    try {
      const inv = await this.api.getInventory();
      if (!inv || !inv.equipment || !inv.equipment.weapon) return;
      for (const item of inv.items || []) {
        if (item.item_type === 'weapon' && item.item_id === inv.equipment.weapon) {
          const stats = await this.api.getWeaponAttachments(item.id);
          if (stats && stats.modified_weapon) { this.modifiedWeaponStats = stats.modified_weapon; this.attachmentStats = stats.attachment_stats; }
          break;
        }
      }
    } catch { /* fall back to base presets */ }
  }
  // ─── In-Game Chat ───────────────────────────────────────────────
  // Press Enter to toggle chat input, sends to the global channel via API.
  // Incoming messages are added to the game-chat-messages overlay.

  _initGameChat() {
    const input = document.getElementById("game-chat-input");
    const sendBtn = document.getElementById("game-chat-send");
    const overlay = document.getElementById("game-chat-overlay");
    if (!input || !sendBtn) return;

    input.addEventListener("keydown", (e) => {
      if (e.key === "Enter") {
        e.preventDefault();
        this._sendGameChat();
      }
      if (e.key === "Escape") {
        input.blur();
        if (overlay) overlay.style.display = "none";
        this._chatInputActive = false;
      }
    });

    input.addEventListener("focus", () => {
      this._chatInputActive = true;
      if (overlay) overlay.style.display = "block";
    });

    input.addEventListener("blur", () => {
      this._chatInputActive = false;
      if (overlay) {
        overlay._hideTimer = setTimeout(() => {
          if (!this._chatInputActive) overlay.style.display = "none";
        }, 3000);
      }
    });

    sendBtn.addEventListener("click", () => this._sendGameChat());

    // Listen for incoming game chat messages via WebSocket
    // (the onmessage handler checks for chat_message type and calls _onGameChatMessage)
  }

  _sendGameChat() {
    const input = document.getElementById("game-chat-input");
    if (!input) return;
    const content = input.value.trim();
    if (!content) return;

    // Send via REST API
    this.api.request("POST", "/chat/send", {
      json: { channel: "global", content },
    }).catch(() => {});

    input.value = "";
  }

  // Called when a chat_message type is received from WebSocket
  _onGameChatMessage(sender, content, isSystem) {
    if (!sender && !content) return;
    // Append message directly to the game chat overlay
    const container = document.getElementById("game-chat-messages");
    if (!container) return;
    const msgEl = document.createElement("div");
    msgEl.className = `game-chat-msg ${isSystem ? "system" : ""}`;
    msgEl.style.cssText = "padding:2px 0;font-size:11px;color:var(--text);";
    const senderColor = isSystem ? "var(--gold)" : "var(--cyan)";
    const senderName = isSystem ? "SYSTEM" : sender;
    const safe = (s) => { const d = document.createElement('div'); d.textContent = s; return d.innerHTML; };
    msgEl.innerHTML = `<span style="color:${senderColor};font-weight:600;">${safe(senderName)}</span>: ${safe(content)}`;
    container.appendChild(msgEl);
    while (container.children.length > 20) container.removeChild(container.firstChild);
    container.scrollTop = container.scrollHeight;

    // Show the overlay briefly
    const overlay = document.getElementById("game-chat-overlay");
    if (overlay && !this._chatInputActive) {
      overlay.style.display = "block";
      clearTimeout(overlay._hideTimer);
      overlay._hideTimer = setTimeout(() => {
        if (document.activeElement?.id !== "game-chat-input") {
          overlay.style.display = "none";
        }
      }, 5000);
    }  }
}

// ─── Utility (standalone for module access) ─────────────────────────

function _getReloadTime(wp) {
  const reloads = { pistol: 1500, smg: 2000, assault_rifle: 2500, shotgun: 3500, sniper: 4000, rpg: 8000, melee: 0 };
  return reloads[wp.type] || 2000;
}

// ─── Shared Weapon Presets ─────────────────────────────────────────
// Exported separately so the Arsenal panel can reference them.

// ─── Weapon Rating Helpers ─────────────────────────────────────
// Convert raw weapon stats to 1-5 laser-bar ratings for the arsenal display.

export function weaponRating(wp) {
  if (!wp) return {};
  // Damage rating: scale damage normalized by type
  const typeDmgScale = { pistol: 60, smg: 50, assault_rifle: 45, shotgun: 100,
    sniper: 250, rpg: 500, melee: 50, lmg: 40, dmr: 100, grenade: 150,
    flamethrower: 50, laser: 30, launcher: 500, railgun: 350 };
  const maxDmg = typeDmgScale[wp.type] || 50;
  const damageRating = Math.min(5, Math.max(1, Math.round((wp.damage || 10) / maxDmg * 5)));

  // Accuracy rating: 0-1 mapped to 1-5
  const accuracyRating = Math.min(5, Math.max(1, Math.round((wp.accuracy || 0.5) * 5)));

  // Recoil control rating: inverse of (fireRate * damage / 1000), higher = more recoil = lower rating
  const recoilScore = (wp.fireRate || 300) * (wp.damage || 10) / 1000;
  const recoilRating = recoilScore <= 5 ? 5 : recoilScore <= 15 ? 4 : recoilScore <= 35 ? 3 : recoilScore <= 70 ? 2 : 1;

  // Stability rating: based on accuracy + inverse of fireRate spikes
  const stabilityScore = (wp.accuracy || 0.5) * 5 - ((wp.fireRate || 300) / 2000);
  const stabilityRating = Math.min(5, Math.max(1, Math.round(stabilityScore)));

  // Handling rating: based on weapon type, weight proxy, magSize
  const handlingScores = { pistol: 5, smg: 4, assault_rifle: 3, shotgun: 2,
    sniper: 2, rpg: 1, melee: 5, lmg: 1, dmr: 2, grenade: 4,
    flamethrower: 2, laser: 3, launcher: 1, railgun: 1 };
  let handlingRating = handlingScores[wp.type] || 3;
  // Heavier mags reduce handling
  if ((wp.magSize || 0) > 50) handlingRating = Math.max(1, handlingRating - 1);

  // Penetration rating: based on damage and type
  const penScores = { pistol: 1, smg: 1, assault_rifle: 2, shotgun: 1,
    sniper: 4, rpg: 5, melee: 1, lmg: 3, dmr: 3, grenade: 1,
    flamethrower: 1, laser: 2, launcher: 5, railgun: 5 };
  const penetrationRating = (penScores[wp.type] || 2);

  // Danger rating: composite threat level (damage * fireRate / 1000 accuracy-adjusted)
  const threat = (wp.damage || 10) * (wp.fireRate || 300) / 1000 * (wp.accuracy || 0.5);
  const dangerRating = threat <= 5 ? 1 : threat <= 15 ? 2 : threat <= 35 ? 3 : threat <= 70 ? 4 : 5;

  return {
    damage: damageRating,
    accuracy: accuracyRating,
    recoil: recoilRating,
    stability: stabilityRating,
    handling: handlingRating,
    penetration: penetrationRating,
    danger: dangerRating,
  };
}

// ─── Rating Bar HTML ────────────────────────────────────────────────
// Renders 5 filled/empty laser segments for a 1-5 stat rating.

export function ratingBarsHTML(rating, color = "var(--cyan)") {
  const r = Math.min(5, Math.max(0, Math.round(rating || 0)));
  const filled = '━'.repeat(r);
  const empty = '&#x2022;'.repeat(5 - r); // middle-dot for empty
  return `<span class="rating-bars" style="color:${color};">${filled}${empty}</span>`;
}

export const WEAPON_PRESETS = {
  // ── Pistols ────────────────────────────────────────────────
  "pist_glock":    { name: "Glock 17", type: "pistol", damage: 18, fireRate: 400, magSize: 17, range: 100, accuracy: 0.75 },
  "pist_desert":   { name: "Desert Eagle", type: "pistol", damage: 55, fireRate: 200, magSize: 7, range: 150, accuracy: 0.82 },

  // ── Assault Rifles ─────────────────────────────────────────
  "ar_m4":         { name: "M4 Carbine", type: "assault_rifle", damage: 28, fireRate: 700, magSize: 30, range: 400, accuracy: 0.85 },
  "ar_hk416":      { name: "HK416", type: "assault_rifle", damage: 32, fireRate: 750, magSize: 30, range: 450, accuracy: 0.90 },
  "ar_beowulf":    { name: "FN SCAR-H (Mk 17)", type: "assault_rifle", damage: 40, fireRate: 650, magSize: 25, range: 500, accuracy: 0.88 },

  // ── SMGs ───────────────────────────────────────────────────
  "smg_mp5":       { name: "MP5", type: "smg", damage: 22, fireRate: 800, magSize: 30, range: 200, accuracy: 0.80 },
  "smg_vector":    { name: "Vector .45", type: "smg", damage: 26, fireRate: 1200, magSize: 25, range: 250, accuracy: 0.85 },

  // ── Submachine (PDW) ───────────────────────────────────────
  "sub_p90":       { name: "P90", type: "smg", damage: 20, fireRate: 900, magSize: 50, range: 180, accuracy: 0.82 },
  "sub_mp7":       { name: "MP7", type: "smg", damage: 24, fireRate: 950, magSize: 40, range: 220, accuracy: 0.85 },

  // ── LMGs ───────────────────────────────────────────────────
  "lmg_m249":      { name: "M249 SAW", type: "lmg", damage: 26, fireRate: 800, magSize: 200, range: 500, accuracy: 0.65 },
  "lmg_m60":       { name: "M60", type: "lmg", damage: 32, fireRate: 600, magSize: 100, range: 550, accuracy: 0.68 },
  "lmg_negev":     { name: "Negev NG7", type: "lmg", damage: 30, fireRate: 1000, magSize: 150, range: 600, accuracy: 0.60 },

  // ── DMRs ───────────────────────────────────────────────────
  "dmr_svds":      { name: "SVD Dragunov", type: "dmr", damage: 75, fireRate: 80, magSize: 10, range: 600, accuracy: 0.92 },
  "dmr_mk14":      { name: "MK14 EBR", type: "dmr", damage: 85, fireRate: 90, magSize: 15, range: 650, accuracy: 0.94 },
  "dmr_m110":      { name: "M110 SASS", type: "dmr", damage: 95, fireRate: 100, magSize: 20, range: 700, accuracy: 0.96 },

  // ── Shotguns ───────────────────────────────────────────────
  "shot_mossberg": { name: "Mossberg 500", type: "shotgun", damage: 80, fireRate: 60, magSize: 6, range: 50, accuracy: 0.40 },
  "shot_aa12":     { name: "AA-12", type: "shotgun", damage: 68, fireRate: 300, magSize: 20, range: 60, accuracy: 0.35 },
  "shotgun_auto_origin": { name: "Origin-12", type: "shotgun", damage: 70, fireRate: 400, magSize: 12, range: 70, accuracy: 0.38 },

  // ── Snipers ────────────────────────────────────────────────
  "sniper_l96":    { name: "L115A3 Arctic Warfare", type: "sniper", damage: 120, fireRate: 40, magSize: 5, range: 800, accuracy: 0.98 },
  "sniper_amr":    { name: "Barrett M107A1", type: "sniper", damage: 200, fireRate: 30, magSize: 3, range: 1000, accuracy: 0.99 },

  // ── RPGs / Launchers ───────────────────────────────────────
  "rpg_rpg7":      { name: "RPG-7", type: "rpg", damage: 350, fireRate: 5, magSize: 1, range: 300, accuracy: 0.60 },
  "launcher_at4":  { name: "AT4", type: "rpg", damage: 400, fireRate: 3, magSize: 1, range: 400, accuracy: 0.75 },
  "launcher_javelin": { name: "FGM-148 Javelin", type: "rpg", damage: 600, fireRate: 2, magSize: 1, range: 600, accuracy: 0.95 },
  "launcher_stinger": { name: "FIM-92 Stinger", type: "rpg", damage: 450, fireRate: 2, magSize: 1, range: 800, accuracy: 0.85 },

  // ── Railguns ───────────────────────────────────────────────
  "railgun_arc":   { name: "EMRG-1 Railgun", type: "sniper", damage: 300, fireRate: 10, magSize: 3, range: 900, accuracy: 0.99 },
  "railgun_volta": { name: "Mk 1 Mod 0 EMRG", type: "sniper", damage: 200, fireRate: 15, magSize: 5, range: 750, accuracy: 0.97 },

  // ── Flamethrowers ──────────────────────────────────────────
  "flame_m2":      { name: "M2 Flamethrower", type: "flamethrower", damage: 35, fireRate: 300, magSize: 100, range: 40, accuracy: 0.40 },

  // ── Grenades ───────────────────────────────────────────────
  "grenade_frag":  { name: "M67 Frag", type: "grenade", damage: 120, fireRate: 10, magSize: 2, range: 40, accuracy: 0.50 },
  "grenade_flash": { name: "Flashbang", type: "grenade", damage: 0, fireRate: 10, magSize: 2, range: 40, accuracy: 0.50 },
  "grenade_smoke": { name: "Smoke Grenade", type: "grenade", damage: 0, fireRate: 10, magSize: 2, range: 40, accuracy: 0.50 },
  "grenade_molotov": { name: "Molotov", type: "grenade", damage: 40, fireRate: 10, magSize: 2, range: 35, accuracy: 0.45 },

  // ── Explosive Deployables ─────────────────────────────────
  "deployable_c4": { name: "C4 Charge", type: "grenade", damage: 300, fireRate: 2, magSize: 1, range: 20, accuracy: 0.30 },
  "deployable_claymore": { name: "M18 Claymore", type: "grenade", damage: 200, fireRate: 1, magSize: 1, range: 60, accuracy: 0.90 },

  // ── Melee ──────────────────────────────────────────────────
  "melee_combat":  { name: "M9 Bayonet", type: "melee", damage: 40, fireRate: 200, magSize: 0, range: 5, accuracy: 1.0 },

  // ═════════════════════════════════════════════════════════════════
  // LASER WEAPONS — type: laser (red beam tracer)
  // ═════════════════════════════════════════════════════════════════
  "laser_cutter":      { name: "PHASE-1 Cutter Beam", type: "laser", damage: 15, fireRate: 1200, magSize: 80, range: 350, accuracy: 0.92 },
  "laser_pulse":       { name: "MK-7 Pulse Laser", type: "laser", damage: 40, fireRate: 450, magSize: 24, range: 450, accuracy: 0.95 },
  "laser_heavylaser":  { name: "MK-9 Annihilator", type: "laser", damage: 120, fireRate: 60, magSize: 6, range: 700, accuracy: 0.98 },

  // ═════════════════════════════════════════════════════════════════
  // FIRE / INCENDIARY — type: shotgun or flamethrower
  // ═════════════════════════════════════════════════════════════════
  "incin_melta":       { name: "MELTA-1 Thermal Cannon", type: "flamethrower", damage: 55, fireRate: 120, magSize: 30, range: 35, accuracy: 0.35 },
  "incin_dragon":      { name: "Dragon's Breath", type: "shotgun", damage: 60, fireRate: 45, magSize: 5, range: 40, accuracy: 0.30 },
  "incin_hellfire":    { name: "Hellfire Launcher", type: "rpg", damage: 200, fireRate: 8, magSize: 3, range: 250, accuracy: 0.55 },

  // ═════════════════════════════════════════════════════════════════
  // FREEZE / CRYO — type: laser (blue-white beam) or sniper
  // ═════════════════════════════════════════════════════════════════
  "cryo_frost":        { name: "Cryo-1 Frost Beam", type: "laser", damage: 12, fireRate: 900, magSize: 60, range: 300, accuracy: 0.90 },
  "cryo_glacier":      { name: "Glacier Cannon", type: "sniper", damage: 90, fireRate: 25, magSize: 3, range: 600, accuracy: 0.95 },
  "cryo_blizzard":     { name: "Blizzard AR", type: "assault_rifle", damage: 20, fireRate: 650, magSize: 35, range: 350, accuracy: 0.82 },

  // ═════════════════════════════════════════════════════════════════
  // BURST BLASTERS — 3 rounds per trigger pull
  // ═════════════════════════════════════════════════════════════════
  "burst_impaler":     { name: "GR-1 Impaler", type: "assault_rifle", damage: 35, fireRate: 300, magSize: 27, range: 400, accuracy: 0.88 },
  "burst_hammer":      { name: "TH-7 Hammer", type: "dmr", damage: 55, fireRate: 180, magSize: 18, range: 550, accuracy: 0.92 },
  "burst_trinity":     { name: "Trinity PDW", type: "pistol", damage: 30, fireRate: 240, magSize: 15, range: 180, accuracy: 0.80 },

  // ═════════════════════════════════════════════════════════════════
  // ELECTRIC / ZAP — type: smg or assault_rifle
  // ═════════════════════════════════════════════════════════════════
  "zap_shocker":       { name: "TS-3 Shocker", type: "smg", damage: 18, fireRate: 700, magSize: 40, range: 200, accuracy: 0.78 },
  "zap_overload":      { name: "Overcharge Rifle", type: "assault_rifle", damage: 25, fireRate: 550, magSize: 30, range: 350, accuracy: 0.85 },
  "zap_lightning":     { name: "Stormcaller", type: "laser", damage: 35, fireRate: 600, magSize: 50, range: 300, accuracy: 0.88 },

  // ═════════════════════════════════════════════════════════════════
  // PREMIUM / PAID — cost diamonds (war-$$)
  // ═════════════════════════════════════════════════════════════════
  "prem_obsidian":     { name: "Obsidian Void", type: "assault_rifle", damage: 42, fireRate: 680, magSize: 28, range: 480, accuracy: 0.92 },
  "prem_phoenix":      { name: "Phoenix Rising", type: "shotgun", damage: 100, fireRate: 55, magSize: 4, range: 55, accuracy: 0.35 },
  "prem_nightmare":    { name: "Nightmare Launcher", type: "rpg", damage: 400, fireRate: 4, magSize: 2, range: 350, accuracy: 0.65 },
  "prem_valkyrie":     { name: "Valkyrie Twins", type: "smg", damage: 28, fireRate: 1100, magSize: 60, range: 220, accuracy: 0.82 },
  "prem_doombringer":  { name: "Doombringer", type: "shotgun", damage: 85, fireRate: 350, magSize: 10, range: 65, accuracy: 0.32 },
  "prem_sunfury":      { name: "Sunfury Blade", type: "melee", damage: 100, fireRate: 120, magSize: 0, range: 8, accuracy: 1.0 },
};
