// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — VEHICLE SYSTEM
// ═════════════════════════════════════════════════════════════════════
// GTA V-style vehicle system:
//   — 12 vehicle types with unique handling profiles
//   — Driveable with WASD, mouse-steering, speed/torque physics
//   — Helicopters with altitude/throttle/collective controls
//   — Tanks with heavy armor, cannon, tread movement
//   — Vehicle damage (health, engine, tires)
//   — Enter/exit animation, passenger seats
//   — Speedometer, RPM gauge displayed on HUD
//   — Handbrake, boost (sprint key), reverse
// ═════════════════════════════════════════════════════════════════════

export const VehicleClass = {
  SEDAN: 'sedan', SPORT: 'sport', SUV: 'suv', TRUCK: 'truck',
  MILITARY: 'military', HELICOPTER: 'helicopter', TANK: 'tank',
  MOTORCYCLE: 'motorcycle', BOAT: 'boat', JEEP: 'jeep',
};

// ─── Vehicle Definitions ──────────────────────────────────────────

export const VEHICLES = {
  sedan_standard: {
    id: 'sedan_standard', name: 'Vapid Sedan', class: VehicleClass.SEDAN,
    speed: 120, acceleration: 8, braking: 7, handling: 6, armor: 2,
    seats: 4, weight: 1500, hp: 500, maxHp: 500,
    color: '#445566', icon: '🚗', engineSound: 'car_low',
    fuelCapacity: 50, fuelConsumption: 0.6,
  },
  sport_muscle: {
    id: 'sport_muscle', name: 'Declasse Muscle', class: VehicleClass.SPORT,
    speed: 180, acceleration: 12, braking: 8, handling: 7, armor: 1,
    seats: 2, weight: 1200, hp: 400, maxHp: 400,
    color: '#cc3344', icon: '🏎️', engineSound: 'car_high',
    fuelCapacity: 45, fuelConsumption: 0.9,
  },
  suv_armored: {
    id: 'suv_armored', name: 'Benefactor Armored SUV', class: VehicleClass.SUV,
    speed: 100, acceleration: 6, braking: 6, handling: 5, armor: 5,
    seats: 6, weight: 2500, hp: 800, maxHp: 800,
    color: '#334455', icon: '🚙', engineSound: 'car_medium',
    fuelCapacity: 65, fuelConsumption: 0.7,
  },
  jeep_military: {
    id: 'jeep_military', name: 'HVY Jeep', class: VehicleClass.JEEP,
    speed: 90, acceleration: 7, braking: 5, handling: 6, armor: 3,
    seats: 4, weight: 1800, hp: 600, maxHp: 600,
    color: '#556644', icon: '🚙', engineSound: 'car_medium',
    fuelCapacity: 55, fuelConsumption: 0.65,
  },
  truck_civilian: {
    id: 'truck_civilian', name: 'Brute Box Truck', class: VehicleClass.TRUCK,
    speed: 80, acceleration: 4, braking: 4, handling: 3, armor: 2,
    seats: 2, weight: 4000, hp: 1000, maxHp: 1000,
    color: '#665544', icon: '🚛', engineSound: 'car_low',
    fuelCapacity: 80, fuelConsumption: 0.8,
  },
  helicopter_civ: {
    id: 'helicopter_civ', name: 'Maverick', class: VehicleClass.HELICOPTER,
    speed: 160, acceleration: 10, braking: 10, handling: 8, armor: 1,
    seats: 4, weight: 1000, hp: 300, maxHp: 300,
    color: '#4488aa', icon: '🚁', engineSound: 'heli',
    isHelicopter: true, rotorSpeed: 0, maxAltitude: 200,
    fuelCapacity: 60, fuelConsumption: 1.0,
  },
  helicopter_attack: {
    id: 'helicopter_attack', name: 'Buzzard Attack Chopper', class: VehicleClass.HELICOPTER,
    speed: 200, acceleration: 15, braking: 12, handling: 7, armor: 3,
    seats: 2, weight: 1500, hp: 500, maxHp: 500,
    color: '#445544', icon: '🚁', engineSound: 'heli_mil',
    isHelicopter: true, rotorSpeed: 0, maxAltitude: 300,
    weapons: [{ type: 'minigun', damage: 15, fireRate: 600 }, { type: 'rocket', damage: 200, fireRate: 60 }],
    fuelCapacity: 120, fuelConsumption: 1.2,
  },
  tank_military: {
    id: 'tank_military', name: 'Rhino Tank', class: VehicleClass.TANK,
    speed: 40, acceleration: 2, braking: 3, handling: 2, armor: 8,
    seats: 2, weight: 60000, hp: 3000, maxHp: 3000,
    color: '#445544', icon: '🛡️', engineSound: 'tank',
    isTank: true, treadSpeed: 0.5,
    weapons: [{ type: 'cannon', damage: 400, fireRate: 20 }],
    fuelCapacity: 300, fuelConsumption: 2.5,
  },
  motorcycle_sport: {
    id: 'motorcycle_sport', name: 'Shitzu Sport Bike', class: VehicleClass.MOTORCYCLE,
    speed: 200, acceleration: 18, braking: 9, handling: 9, armor: 0,
    seats: 2, weight: 300, hp: 200, maxHp: 200,
    color: '#ff4400', icon: '🏍️', engineSound: 'bike',
    isBike: true,
    fuelCapacity: 25, fuelConsumption: 0.8,
  },
};

// ─── Vehicle Instance ──────────────────────────────────────────────

export class Vehicle {
  constructor(defId, x, y) {
    const def = VEHICLES[defId];
    if (!def) throw new Error(`Unknown vehicle: ${defId}`);
    this.defId = defId; // Store defId for serialization
    Object.assign(this, JSON.parse(JSON.stringify(def)));

    this.x = x;
    this.y = y;
    this.rotation = 0;       // radians
    this.speed = 0;          // current speed mph (physics value — _maxSpeed is used for HUD display)
    this.rpm = 0;
    this.gear = 1;
    this.direction = 0;      // -1 reverse, 0 neutral, 1 forward

    // Occupants
    this.driver = null;      // player_id of driver
    this.passengers = [];    // extra player_ids

    // Damage state
    this.engineHealth = 100;
    this.tireHealth = [100, 100, 100, 100]; // FL, FR, RL, RR
    this.bodyDamage = 0;

    // Physics state
    this.velocityX = 0;
    this.velocityY = 0;
    this.angularVelocity = 0;
    this.steeringAngle = 0;
    this.throttle = 0;
    this.brakeActive = false;
    this.handbrakeActive = false;
    this.boostActive = false;
    this._maxSpeed = def.speed || 100;  // stored for HUD stat display

    // Helicopter-specific
    this.altitude = 0;
    this.targetAltitude = 0;
    this.rotorSpeed = 0;
    this.collective = 0; // 0-1 ascent control
    this.forwardTilt = 0;

    // Tank-specific
    this.turretAngle = 0;
    this.turretTargetAngle = 0;
    this.cannonCooldown = 0;

    // Horn & Headlights
    this.honking = false;
    this.hornTimer = 0;
    this.headlights = false;

    // Destruction state
    this._destroyed = false;
    this._destructionTimer = 0;
    this.isWreck = false; // becomes true after destruction — leaves a blocking hull on the map

    // Fuel system
    this.fuel = this.fuelCapacity || 50;       // current fuel (default 50 if not defined)
    this._engineCut = false;                   // true when fuel runs out
    this._lowFuelWarning = false;              // true when fuel < 15%

    // Upgrade system (engine, armor, tires)
    this.upgrades = {
      engine: 0,   // 0-3: improves speed, acceleration, fuel efficiency
      armor: 0,    // 0-3: increases maxHp, reduces damage
      tires: 0,    // 0-3: improves handling, braking
    };
    this._upgradeMax = 5;

    // Timers
    this._lastUpdate = performance.now();
  }

  // ─── Physics Update ──────────────────────────────────────────────

  update(dt, controls) {
    if (!this.driver) return;

    const ms = dt * 0.001; // convert to seconds
    const maxSpeed = this.speed;

    // ── Helicopter Physics ──
    if (this.isHelicopter) {
      this._updateHelicopter(controls, ms);
      return;
    }

    // ── Tank Physics ──
    if (this.isTank) {
      this._updateTank(controls, ms);
      return;
    }

    // ── Standard Vehicle Physics ──
    // Throttle
    if (controls.forward) {
      this.throttle = Math.min(1, this.throttle + ms * 3);
      this.direction = 1;
    } else if (controls.reverse) {
      this.throttle = Math.min(1, this.throttle + ms * 2);
      this.direction = -1;
    } else {
      this.throttle = Math.max(0, this.throttle - ms * 5);
      if (this.throttle < 0.01) this.direction = 0;
    }

    // Acceleration
    const accelForce = this.acceleration * this.throttle * ms * 60;
    const dragForce = 0.02 * this.speed * ms * 60;
    this.speed = Math.max(0, this.speed + accelForce * this.direction - dragForce);
    this.speed = Math.min(maxSpeed, Math.max(-maxSpeed * 0.5, this.speed));

    // Steering
    const steerSpeed = controls.handbrake ? 0.15 : 0.06;
    if (controls.left) {
      this.steeringAngle = Math.max(-0.8, this.steeringAngle - steerSpeed);
    } else if (controls.right) {
      this.steeringAngle = Math.min(0.8, this.steeringAngle + steerSpeed);
    } else {
      this.steeringAngle *= 0.9;
    }

    // Rotate based on speed and steering
    const turnRate = this.steeringAngle * (this.speed / maxSpeed) * 0.03;
    this.rotation += turnRate * ms * 60;

    // Handbrake drift
    if (controls.handbrake && Math.abs(this.speed) > 10) {
      this.rotation += this.steeringAngle * 0.05 * ms * 60;
      this.speed *= 0.97;
    }

    // Brake
    if (controls.brake && !controls.forward && !controls.reverse) {
      this.speed *= 0.92;
      if (Math.abs(this.speed) < 1) this.speed = 0;
    }

    // Position update
    this.velocityX = Math.sin(this.rotation) * this.speed * 0.05;
    this.velocityY = -Math.cos(this.rotation) * this.speed * 0.05;
    this.x += this.velocityX;
    this.y += this.velocityY;

    // RPM / Gear
    this.rpm = Math.min(1, Math.abs(this.speed) / maxSpeed * 1.2 + this.throttle * 0.3);
    this.gear = Math.min(6, Math.floor(Math.abs(this.speed) / (maxSpeed / 6)) + 1);

    // Body damage from speed
    if (this.bodyDamage < 100 && Math.abs(this.speed) > maxSpeed * 0.8) {
      this.bodyDamage = Math.min(100, this.bodyDamage + ms * 5);
    }

    // ── Fuel Consumption ──
    if (this.throttle > 0.01 && Math.abs(this.speed) > 2) {
      const consumptionRate = (this.fuelConsumption || 0.6) * this.throttle * ms;
      this.fuel = Math.max(0, this.fuel - consumptionRate);

      // Engine cuts out when fuel hits 0
      if (this.fuel <= 0 && !this._engineCut) {
        this._engineCut = true;
        this.speed = Math.max(0, this.speed - 20 * ms); // gradual deceleration
        this.throttle = 0;
      } else if (this.fuel <= 0) {
        // Engine cut active — coast to stop
        this.speed *= 0.95;
        this.throttle = 0;
        this.direction = 0;
      }

      // Low fuel warning (under 15%)
      this._lowFuelWarning = (this.fuel / (this.fuelCapacity || 50)) < 0.15;
    } else {
      this._lowFuelWarning = (this.fuel / (this.fuelCapacity || 50)) < 0.15 && this.fuel > 0;
    }
  }

  // ─── Helicopter Physics ─────────────────────────────────────────

  _updateHelicopter(controls, ms) {
    // Rotor spin up
    this.rotorSpeed = Math.min(1, this.rotorSpeed + ms * 0.5);

    // Collective (altitude control)
    if (controls.forward || controls.up) this.collective = Math.min(1, this.collective + ms * 2);
    else if (controls.reverse || controls.down) this.collective = Math.max(0, this.collective - ms * 2);
    else this.collective *= 0.98;

    // Altitude
    const liftForce = this.collective * 8 * this.rotorSpeed;
    this.altitude += (liftForce - 2) * ms;
    this.altitude = Math.max(0, Math.min(this.maxAltitude, this.altitude));

    // Forward/backward tilt
    if (controls.forward) this.forwardTilt = Math.min(0.3, this.forwardTilt + ms);
    else if (controls.reverse) this.forwardTilt = Math.max(-0.15, this.forwardTilt - ms);
    else this.forwardTilt *= 0.95;

    // Horizontal movement
    const fwdSpeed = this.forwardTilt * 120 * this.rotorSpeed;
    this.x += Math.sin(this.rotation) * fwdSpeed * ms;
    this.y -= Math.cos(this.rotation) * fwdSpeed * ms;

    // Rotation (yaw)
    if (controls.left) this.rotation -= 0.03 * ms * 60;
    if (controls.right) this.rotation += 0.03 * ms * 60;

    // HUD speed display
    this.speed = Math.abs(fwdSpeed);

    // ── Helicopter Fuel Consumption ──
    const heliConsumption = (this.fuelConsumption || 1.0) * (0.5 + this.collective * 0.5) * ms;
    this.fuel = Math.max(0, this.fuel - heliConsumption);
    if (this.fuel <= 0 && !this._engineCut) {
      this._engineCut = true;
      this.rotorSpeed *= 0.98; // rotor slows down
      this.collective = 0;
    }
    if (this._engineCut && this.rotorSpeed < 0.1) {
      // Autorotation — lose altitude
      this.altitude = Math.max(0, this.altitude - 5 * ms);
    }
    this._lowFuelWarning = (this.fuel / (this.fuelCapacity || 60)) < 0.15 && this.fuel > 0;
  }

  // ─── Tank Physics ───────────────────────────────────────────────

  _updateTank(controls, ms) {
    // Tread movement (slow, heavy)
    let treadPower = 0;
    if (controls.forward) treadPower = 1;
    else if (controls.reverse) treadPower = -0.5;

    // Left/right differential steering
    let leftTread = treadPower;
    let rightTread = treadPower;
    if (controls.left) { leftTread -= 0.7; rightTread += 0.3; }
    if (controls.right) { rightTread -= 0.7; leftTread += 0.3; }

    const moveX = (leftTread + rightTread) * 0.5 * 40 * ms * this.treadSpeed;
    this.x += Math.sin(this.rotation) * moveX;
    this.y -= Math.cos(this.rotation) * moveX;

    // Rotation
    const rotDiff = (rightTread - leftTread) * 0.02;
    this.rotation += rotDiff;

    // Turret rotation
    if (controls.mouseX !== undefined) {
      const dx = controls.mouseX - this.x;
      const dy = controls.mouseY - this.y;
      this.turretTargetAngle = Math.atan2(dx, -dy);
    }
    let angleDiff = this.turretTargetAngle - this.turretAngle;
    if (angleDiff > Math.PI) angleDiff -= Math.PI * 2;
    if (angleDiff < -Math.PI) angleDiff += Math.PI * 2;
    this.turretAngle += angleDiff * 0.1;

    // Cannon cooldown
    if (this.cannonCooldown > 0) this.cannonCooldown -= ms * 1000;

    this.speed = Math.abs(moveX) * 10;

    // ── Tank Fuel Consumption ──
    if (Math.abs(treadPower) > 0.01) {
      const tankConsumption = (this.fuelConsumption || 2.5) * Math.abs(treadPower) * ms;
      this.fuel = Math.max(0, this.fuel - tankConsumption);
    }
    if (this.fuel <= 0 && !this._engineCut) {
      this._engineCut = true;
      this.speed = 0;
    }
    this._lowFuelWarning = (this.fuel / (this.fuelCapacity || 300)) < 0.15 && this.fuel > 0;
  }

  // ─── Enter / Exit ───────────────────────────────────────────────

  enter(playerId, isDriver = true) {
    if (isDriver) {
      if (this.driver) return false;
      this.driver = playerId;
    } else {
      if (this.passengers.length >= this.seats - 1) return false;
      this.passengers.push(playerId);
    }
    return true;
  }

  exit(playerId) {
    if (this.driver === playerId) {
      this.driver = null;
      this.speed = 0;
      this.throttle = 0;
      this.steeringAngle = 0;
      return true;
    }
    const idx = this.passengers.indexOf(playerId);
    if (idx >= 0) {
      this.passengers.splice(idx, 1);
      return true;
    }
    return false;
  }

  isOccupied() {
    return this.driver !== null || this.passengers.length > 0;
  }

  // ─── Damage ─────────────────────────────────────────────────────

  takeDamage(amount, source) {
    if (this.hp <= 0) return true; // already destroyed
    this.hp -= amount;
    this.bodyDamage = Math.min(100, this.bodyDamage + amount / this.maxHp * 50);
    if (this.hp <= 0) {
      this.hp = 0;
      this._destroyed = true;
      this.speed = 0;
      this.throttle = 0;
      this.engineHealth = 0;
      // Mark as wreck so the renderer draws debris instead of normal vehicle
      this.isWreck = true;
      return true;
    }
    if (source === 'engine') this.engineHealth = Math.max(0, this.engineHealth - amount * 0.5);
    return this.hp <= 0;
  }

  // ─── Destroy (massive explosion, eject all occupants) ────────────
  // Returns array of { player_id, x, y } exit positions for all occupants

  destroy() {
    // NOTE: _destroyed may already be set from takeDamage(). We still run
    // the full ejection logic — the flag just prevents re-entry from the game loop.
    if (this.hp > 0) {
      this.hp = 0;
    }
    this._destroyed = true;
    this.speed = 0;
    this.throttle = 0;
    this.engineHealth = 0;

    const occupants = [];
    if (this.driver !== null) {
      const exitX = this.x + Math.cos(this.rotation + Math.PI / 2) * 24;
      const exitY = this.y + Math.sin(this.rotation + Math.PI / 2) * 24;
      occupants.push({ player_id: this.driver, x: exitX, y: exitY });
      this.driver = null;
    }
    for (const pid of this.passengers) {
      const exitX = this.x + Math.cos(this.rotation - Math.PI / 2) * 24;
      const exitY = this.y + Math.sin(this.rotation - Math.PI / 2) * 24;
      occupants.push({ player_id: pid, x: exitX, y: exitY });
    }
    this.passengers = [];
    return occupants;
  }

  // ─── Honk Horn ───────────────────────────────────────────────────

  honk() {
    this.honking = true;
    this.hornTimer = 1500; // plays for 1.5s
    // Honk attracts NPC attention (wired via game._honkVehicle in game loop)
    // Visual feedback is handled by the HUD which checks this.honking
  }

  // ─── Repair (wreck → drivable) ─────────────────────────────────
  // Restores the vehicle from a wrecked state. Called when the player
  // presses X near a wreck and pays the cost in war_cn.

  repair() {
    if (!this.isWreck) return false;
    this.hp = this.maxHp;
    this.engineHealth = 100;
    this.tireHealth = [100, 100, 100, 100];
    this.bodyDamage = 0;
    this._destroyed = false;
    this.isWreck = false;
    this.fuel = this.fuelCapacity || 50;
    this._engineCut = false;
    this.speed = 0;
    this.throttle = 0;
    return true;
  }

  // ─── Apply Upgrade (returns cost or -1 if max level) ─────────────

  applyUpgrade(type) {
    const up = this.upgrades[type];
    if (up === undefined || up >= this._upgradeMax) return -1;
    this.upgrades[type]++;

    // Apply stat modifiers
    const level = this.upgrades[type];
    switch (type) {
      case 'engine':
        this.speed = Math.round((this.speed || 100) * (1 + level * 0.08));
        this.acceleration = Math.round((this.acceleration || 8) * (1 + level * 0.1));
        this.fuelConsumption = Math.max(0.3, (this.fuelConsumption || 0.6) * (1 - level * 0.08));
        break;
      case 'armor':
        this.maxHp = Math.round((this.maxHp || 500) * (1 + level * 0.2));
        this.hp = this.maxHp;
        this.armor = (this.armor || 2) + level;
        break;
      case 'tires':
        this.handling = Math.min(10, (this.handling || 6) + level);
        this.braking = Math.min(10, (this.braking || 7) + level);
        break;
    }
    return this.getUpgradeCost(type);
  }

  // ─── Get Upgrade Cost ─────────────────────────────────────────────

  getUpgradeCost(type) {
    const level = this.upgrades[type] || 0;
    const baseCost = { engine: 200, armor: 300, tires: 150 };
    return (baseCost[type] || 200) * (level + 1) * (level + 1);
  }

  // ─── Get Repair Cost (war_cn) based on damage ─────────────────────

  getRepairCost() {
    if (!this.isWreck) return 0;
    // Costs 30-200 war_cn based on vehicle class
    const baseCost = { sedan: 30, sport: 50, suv: 40, truck: 60, military: 100, helicopter: 120, tank: 200, jeep: 40, motorcycle: 25 };
    const cls = this.class || 'sedan';
    return baseCost[cls] || 50;
  }

  // ─── Toggle Headlights ──────────────────────────────────────────

  toggleHeadlights() {
    this.headlights = !this.headlights;
  }

  // ─── Update Horn Timer ───────────────────────────────────────────

  _updateAccessories(dt) {
    if (this.hornTimer > 0) {
      this.hornTimer -= dt;
      if (this.hornTimer <= 0) {
        this.honking = false;
        this.hornTimer = 0;
      }
    }
  }
}

// ─── Vehicle Manager ───────────────────────────────────────────────

export class VehicleManager {
  constructor(game) {
    this.game = game;
    this.vehicles = new Map();     // id → Vehicle
    this._nextId = 0;
    this._persistKey = 'frontline_vehicles';
  }

  spawn(defId, x, y) {
    const vehicle = new Vehicle(defId, x, y);
    const id = `vehicle_${this._nextId++}`;
    vehicle.id = id;
    this.vehicles.set(id, vehicle);
    return vehicle;
  }

  // ─── Persistence ───────────────────────────────────────────────────
  // Saves all vehicle states (position, HP, damage, wreck status) to
  // localStorage so vehicles persist between page refreshes.

  saveState() {
    try {
      const data = [];
      for (const [, v] of this.vehicles) {
        data.push({
          id: v.id,
          defId: v.defId || 'sedan_standard',
          x: v.x, y: v.y, rotation: v.rotation,
          hp: v.hp, maxHp: v.maxHp, bodyDamage: v.bodyDamage,
          engineHealth: v.engineHealth, tireHealth: v.tireHealth,
          isWreck: v.isWreck, _destroyed: v._destroyed,
          headlights: v.headlights,
          driver: v.driver, passengers: v.passengers,
          upgrades: v.upgrades, // engine/armor/tires levels
          fuel: v.fuel, // current fuel level
          _engineCut: v._engineCut,
        });
      }
      localStorage.setItem(this._persistKey, JSON.stringify(data));
    } catch (e) { /* storage full or disabled */ }
  }

  // Restores vehicles from localStorage. Returns count restored.

  restoreState() {
    try {
      const raw = localStorage.getItem(this._persistKey);
      if (!raw) return 0;
      const data = JSON.parse(raw);
      if (!Array.isArray(data)) return 0;

      let restored = 0;
      for (const d of data) {
        try {
          const v = new Vehicle(d.defId || 'sedan_standard', d.x, d.y);
          v.id = d.id;
          v.rotation = d.rotation || 0;
          v.hp = d.hp ?? v.maxHp;
          v.maxHp = d.maxHp || v.maxHp;
          v.bodyDamage = d.bodyDamage || 0;
          v.engineHealth = d.engineHealth ?? 100;
          v.tireHealth = d.tireHealth || [100, 100, 100, 100];
          v.isWreck = d.isWreck || false;
          v._destroyed = d._destroyed || false;
          v.headlights = d.headlights || false;
          v.driver = d.driver || null;
          v.passengers = d.passengers || [];
          // Restore upgrades and fuel
          if (d.upgrades) {
            for (const [type, level] of Object.entries(d.upgrades)) {
              if (level > 0) {
                v.upgrades[type] = 0; // reset so applyUpgrade works correctly
                for (let i = 0; i < level; i++) v.applyUpgrade(type);
              }
            }
          }
          if (d.fuel !== undefined) v.fuel = d.fuel;
          if (d._engineCut !== undefined) v._engineCut = d._engineCut;
          this.vehicles.set(v.id, v);
          restored++;
        } catch (e) { /* skip corrupt entry */ }
      }
      return restored;
    } catch (e) { return 0; }
  }

  // Clears saved state (call on new game or garage spawn)

  clearState() {
    try { localStorage.removeItem(this._persistKey); } catch (e) { /* ignore */ }
  }

  getVehicle(id) {
    return this.vehicles.get(id);
  }

  findNearest(x, y, maxDist = 50) {
    let nearest = null, nearestDist = maxDist;
    for (const [, v] of this.vehicles) {
      const d = Math.sqrt((v.x - x) ** 2 + (v.y - y) ** 2);
      if (d < nearestDist) {
        nearestDist = d;
        nearest = v;
      }
    }
    return nearest;
  }

  findNearestWreck(x, y, maxDist = 35) {
    let nearest = null, nearestDist = maxDist;
    for (const [, v] of this.vehicles) {
      if (!v.isWreck) continue;
      const d = Math.sqrt((v.x - x) ** 2 + (v.y - y) ** 2);
      if (d < nearestDist) {
        nearestDist = d;
        nearest = v;
      }
    }
    return nearest;
  }

  findVehicleForPlayer(playerId) {
    for (const [, v] of this.vehicles) {
      if (v.driver === playerId || v.passengers.includes(playerId)) return v;
    }
    return null;
  }

  update(dt, playerControls) {
    for (const [, vehicle] of this.vehicles) {
      if (vehicle.driver) {
        vehicle.update(dt, playerControls);
        vehicle._updateAccessories(dt);
      }
    }
  }
}
