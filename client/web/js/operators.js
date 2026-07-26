// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — OPERATOR / GADGET SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Rainbow Six Siege-style operator system:
//   — Unique operator classes with signature gadgets
//   — Attacker gadgets: breaching charges, thermite charges, drones
//   — Defender gadgets: reinforcements, traps, cameras
//   — Gadget cooldowns, charges, interactions
//   — Drone/Camera observation mode
//   — Operator selection screen logic
// ═════════════════════════════════════════════════════════════════════

export const OperatorClass = {
  ATTACKER: 'attacker',
  DEFENDER: 'defender',
};

// ─── Operator Definitions ──────────────────────────────────────────

export const OPERATORS = {
  // ─── ATTACKERS ─────────────────────────────────────────────────
  breach_thermite: {
    id: 'breach_thermite', name: 'Thermite', class: OperatorClass.ATTACKER,
    gadget: { id: 'exo_charge', name: 'Exothermic Charge', icon: '🔥',
      description: 'Breaches reinforced walls', charges: 2, cooldown: 0,
      type: 'hard_breach', deployTime: 3000, range: 2 },
    ability: { name: 'Hard Breach Expert', description: 'Can breach reinforced surfaces' },
    weapon: 'ar_m4', speed: 2, armor: 2,
  },
  breach_hibana: {
    id: 'breach_hibana', name: 'Hibana', class: OperatorClass.ATTACKER,
    gadget: { id: 'x_kairos', name: 'X-Kairos Launcher', icon: '🎯',
      description: 'Fires 6 pellets that breach reinforced hatches', charges: 18, cooldown: 0,
      type: 'hard_breach_remote', deployTime: 1000, range: 25 },
    ability: { name: 'Remote Breach', description: 'Breach from distance' },
    weapon: 'ar_hk416', speed: 3, armor: 1,
  },
  breach_sledge: {
    id: 'breach_sledge', name: 'Sledge', class: OperatorClass.ATTACKER,
    gadget: { id: 'tactical_breach_hammer', name: 'Tactical Breaching Hammer', icon: '🔨',
      description: 'Breaches soft walls in 1 hit', charges: 20, cooldown: 0,
      type: 'soft_breach_melee', deployTime: 500, range: 1 },
    ability: { name: 'Soft Breach', description: 'Instant soft surface breach' },
    weapon: 'shot_mossberg', speed: 2, armor: 2,
  },
  intel_drone: {
    id: 'intel_drone', name: 'Echo', class: OperatorClass.ATTACKER,
    gadget: { id: 'yokai_drone', name: 'Yokai Drone', icon: '🚁',
      description: 'Deployable observation drone with sonic blast', charges: 2, cooldown: 15000,
      type: 'drone', deployTime: 1000, range: 100 },
    ability: { name: 'Drone Operator', description: 'Deploy and control observation drone' },
    weapon: 'smg_mp5', speed: 2, armor: 2,
  },
  intel_twitch: {
    id: 'intel_twitch', name: 'Twitch', class: OperatorClass.ATTACKER,
    gadget: { id: 'shock_drone', name: 'Shock Drone', icon: '⚡',
      description: 'Drone that can destroy defender gadgets', charges: 3, cooldown: 10000,
      type: 'drone_attack', deployTime: 1000, range: 100 },
    ability: { name: 'Gadget Hunter', description: 'Shock drone destroys traps' },
    weapon: 'dmr_mk14', speed: 2, armor: 2,
  },
  support_finka: {
    id: 'support_finka', name: 'Finka', class: OperatorClass.ATTACKER,
    gadget: { id: 'adh_surge', name: 'Adrenal Surge', icon: '💉',
      description: 'Team-wide HP boost + recoil reduction', charges: 3, cooldown: 20000,
      type: 'buff', deployTime: 500, range: 60 },
    ability: { name: 'Field Medic', description: 'Heals and buffs team' },
    weapon: 'lmg_m249', speed: 2, armor: 2,
  },

  // ─── DEFENDERS ─────────────────────────────────────────────────
  anchor_rook: {
    id: 'anchor_rook', name: 'Rook', class: OperatorClass.DEFENDER,
    gadget: { id: 'armor_plate', name: 'Armor Pack', icon: '🛡️',
      description: 'Deployable armor plates for entire team', charges: 5, cooldown: 0,
      type: 'armor', deployTime: 2000, range: 1 },
    ability: { name: 'Heavy Armor', description: '+20 armor for team' },
    weapon: 'lmg_m60', speed: 1, armor: 3,
    reinforcements: 2,
  },
  anchor_mute: {
    id: 'anchor_mute', name: 'Mute', class: OperatorClass.DEFENDER,
    gadget: { id: 'signal_jammer', name: 'Signal Jammer', icon: '📡',
      description: 'Jams drones and breaching gadgets in radius', charges: 4, cooldown: 0,
      type: 'jammer', deployTime: 2000, range: 5 },
    ability: { name: 'Signal Disruption', description: 'Prevents gadget use in area' },
    weapon: 'smg_mp5', speed: 2, armor: 2,
    reinforcements: 2,
  },
  trap_kapkan: {
    id: 'trap_kapkan', name: 'Kapkan', class: OperatorClass.DEFENDER,
    gadget: { id: 'edd_mine', name: 'EDD Mine', icon: '💣',
      description: 'Placeable entry denial device on door/window', charges: 5, cooldown: 0,
      type: 'trap', deployTime: 3000, range: 1 },
    ability: { name: 'Entry Denial', description: 'Traps that damage attackers' },
    weapon: 'smg_vector', speed: 2, armor: 2,
    reinforcements: 2,
  },
  trap_lesion: {
    id: 'trap_lesion', name: 'Lesion', class: OperatorClass.DEFENDER,
    gadget: { id: 'gu_mine', name: 'GU Mine', icon: '☠️',
      description: 'Stealthy poison mine that damages + slows', charges: 7, cooldown: 5000,
      type: 'trap_stealth', deployTime: 1500, range: 1 },
    ability: { name: 'Area Denial', description: 'Stealth traps that punish rushes' },
    weapon: 'smg_mp5', speed: 2, armor: 2,
    reinforcements: 2,
  },
  intel_valkyrie: {
    id: 'intel_valkyrie', name: 'Valkyrie', class: OperatorClass.DEFENDER,
    gadget: { id: 'black_eye', name: 'Black Eye Camera', icon: '📷',
      description: 'Throwable sticky camera that feeds to team', charges: 3, cooldown: 0,
      type: 'camera', deployTime: 1000, range: 20 },
    ability: { name: 'Camera Network', description: 'Extra intel from unique angles' },
    weapon: 'smg_vector', speed: 2, armor: 2,
    reinforcements: 2,
  },
  intel_maestro: {
    id: 'intel_maestro', name: 'Maestro', class: OperatorClass.DEFENDER,
    gadget: { id: 'evil_eye', name: 'Evil Eye', icon: '🔴',
      description: 'Deployable bulletproof camera with laser', charges: 2, cooldown: 0,
      type: 'camera_shoot', deployTime: 3000, range: 1 },
    ability: { name: 'Turret Camera', description: 'Bulletproof camera that fires lasers' },
    weapon: 'lmg_m249', speed: 1, armor: 3,
    reinforcements: 2,
  },
};

// ─── Drone/Observation Mode ────────────────────────────────────────

export class DroneController {
  constructor(game) {
    this.game = game;
    this.active = false;
    this.drones = [];       // deployed drones
    this.activeDrone = null; // currently controlling

    // Observation camera mode
    this.cameras = [];      // deployed cameras
    this.activeCam = null;
    this.cameraMode = false;
  }

  deployDrone(operator, x, y) {
    const drone = {
      id: `drone_${Date.now()}`,
      type: operator.gadget.type,
      operator: operator.id,
      x, y,
      hp: 60,
      maxHp: 60,
      speed: 8,
      alive: true,
      detected: false,
      jumpHeight: 10,
      canJump: true,
    };
    this.drones.push(drone);
    this.activeDrone = drone;
    this.active = true;
    return drone;
  }

  deployCamera(operator, x, y, angle) {
    const cam = {
      id: `cam_${Date.now()}`,
      type: operator.gadget.type,
      operator: operator.id,
      x, y, angle: angle || 0,
      hp: type === 'evil_eye' ? 80 : 30,
      maxHp: type === 'evil_eye' ? 80 : 30,
      alive: true,
      detected: false,
      canShoot: operator.gadget.type === 'camera_shoot',
      laserCooldown: 0,
    };
    this.cameras.push(cam);
    return cam;
  }

  controlDrone(droneId) {
    const drone = this.drones.find(d => d.id === droneId && d.alive);
    if (drone) {
      this.activeDrone = drone;
      this.active = true;
    }
    return drone;
  }

  exitControl() {
    this.activeDrone = null;
    this.active = false;
    this.cameraMode = false;
    this.activeCam = null;
  }

  moveDrone(dx, dy) {
    if (!this.activeDrone) return;
    this.activeDrone.x += dx * this.activeDrone.speed;
    this.activeDrone.y += dy * this.activeDrone.speed;
  }

  droneJump() {
    if (!this.activeDrone || !this.activeDrone.canJump) return;
    this.activeDrone.y -= this.activeDrone.jumpHeight;
  }

  takeDamage(damage) {
    if (this.activeDrone) {
      this.activeDrone.hp -= damage;
      if (this.activeDrone.hp <= 0) {
        this.activeDrone.alive = false;
        this.activeDrone = null;
        this.active = false;
      }
    }
  }

  getActiveView() {
    if (this.activeDrone) {
      return {
        x: this.activeDrone.x,
        y: this.activeDrone.y,
        zoom: 0.5,
        type: 'drone',
        operator: this.activeDrone.operator,
      };
    }
    if (this.activeCam && this.cameraMode) {
      const cam = this.cameras.find(c => c.id === this.activeCam && c.alive);
      if (cam) {
        return {
          x: cam.x, y: cam.y,
          zoom: 0.8, angle: cam.angle,
          type: 'camera',
          canShoot: cam.canShoot,
        };
      }
    }
    return null;
  }
}

// ─── Operator Selection ────────────────────────────────────────────

export class OperatorSelector {
  constructor() {
    this.attackers = Object.values(OPERATORS).filter(o => o.class === OperatorClass.ATTACKER);
    this.defenders = Object.values(OPERATORS).filter(o => o.class === OperatorClass.DEFENDER);
    this.selectedAttacker = null;
    this.selectedDefender = null;
    this.isAttacker = true; // current phase
  }

  setAttacker(id) {
    this.selectedAttacker = OPERATORS[id];
  }

  setDefender(id) {
    this.selectedDefender = OPERATORS[id];
  }

  getCurrent() {
    return this.isAttacker ? this.selectedAttacker : this.selectedDefender;
  }

  getCurrentList() {
    return this.isAttacker ? this.attackers : this.defenders;
  }
}
