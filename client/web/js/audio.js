// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — WEB AUDIO ENGINE
// ═════════════════════════════════════════════════════════════════════
// All sounds are procedurally generated using the Web Audio API.
// No external audio files are required.
//
// Usage:
//   const audio = new AudioEngine();
//   await audio.init();              // Initialize (must be called from user gesture)
//   audio.playWeaponFire("ar_m4");   // Play weapon fire sound
//   audio.playHitMarker();           // Play hit marker sound
//   audio.playKillConfirmed();       // Play kill confirm sound
//   audio.playHeadshot();            // Play headshot sound
//   audio.startAmbient();            // Start ambient battlefield loop
//   audio.stopAmbient();             // Stop ambient
//   audio.setMasterVolume(0.5);      // 0.0 - 1.0
//   audio.setSfxVolume(0.7);        // 0.0 - 1.0
// ═════════════════════════════════════════════════════════════════════

export class AudioEngine {
  constructor() {
    this.ctx = null;
    this.masterGain = null;
    this.sfxGain = null;
    this.ambientGain = null;
    this._ambientNodes = [];
    this._initialized = false;
    this._muted = false;

    // Volume levels (0-1) — match HTML slider default (70 = 0.7)
    this._masterVolume = 0.7;
    this._sfxVolume = 0.7;
    this._ambientVolume = 0.15;
    this._musicVolume = 0;

    // Track recently played sounds to prevent spam
    this._lastWeaponTime = {};
    this._weaponCooldown = {
      pistol: 120,
      smg: 60,
      assault_rifle: 70,
      shotgun: 250,
      sniper: 800,
      rpg: 1200,
      melee: 300,
    };

    // Weapon type lookup from weapon ID
    this._weaponTypes = {
      // Pistols
      pist_glock: "pistol",
      pist_desert: "pistol",
      pist_m1911: "pistol",
      // SMGs
      smg_mp5: "smg",
      smg_vector: "smg",
      smg_p90: "smg",
      smg_uzi: "smg",
      // Assault Rifles
      ar_m4: "assault_rifle",
      ar_hk416: "assault_rifle",
      ar_beowulf: "assault_rifle",
      ar_ak47: "assault_rifle",
      ar_scar: "assault_rifle",
      ar_famas: "assault_rifle",
      // Shotguns
      shot_mossberg: "shotgun",
      shot_aa12: "shotgun",
      shot_spas: "shotgun",
      // Snipers
      sniper_l96: "sniper",
      sniper_amr: "sniper",
      sniper_awp: "sniper",
      // RPG
      rpg_rpg7: "rpg",
      rpg_javelin: "rpg",
      rpg_panzer: "rpg",
      // Melee
      melee_combat: "melee",
      melee_knife: "melee",
      melee_axe: "melee",
    };

    // Pre-cached noise buffers (keyed by rounded duration)
    this._noiseCache = {};

    // Default type fallback
    this._defaultType = "assault_rifle";
  }

  // ─── Initialization ──────────────────────────────────────────────

  async init() {
    if (this._initialized) return;

    try {
      this.ctx = new (window.AudioContext || window.webkitAudioContext)();

      // Master gain
      this.masterGain = this.ctx.createGain();
      this.masterGain.gain.value = this._masterVolume;
      this.masterGain.connect(this.ctx.destination);

      // SFX gain
      this.sfxGain = this.ctx.createGain();
      this.sfxGain.gain.value = this._sfxVolume;
      this.sfxGain.connect(this.masterGain);

      // Ambient gain
      this.ambientGain = this.ctx.createGain();
      this.ambientGain.gain.value = this._ambientVolume;
      this.ambientGain.connect(this.masterGain);

      this._initialized = true;
    } catch (e) {
      console.warn("AudioEngine: Web Audio API not available", e);
    }
  }

  // Resume audio context (required after user gesture on some browsers)
  resume() {
    if (this.ctx && this.ctx.state === "suspended") {
      this.ctx.resume();
    }
  }

  // ─── Volume Control ──────────────────────────────────────────────

  setMasterVolume(vol) {
    this._masterVolume = Math.max(0, Math.min(1, vol));
    if (this.masterGain) {
      this.masterGain.gain.setTargetAtTime(this._masterVolume, this.ctx.currentTime, 0.02);
    }
  }

  setSfxVolume(vol) {
    this._sfxVolume = Math.max(0, Math.min(1, vol));
    if (this.sfxGain) {
      this.sfxGain.gain.setTargetAtTime(this._sfxVolume, this.ctx.currentTime, 0.02);
    }
  }

  setAmbientVolume(vol) {
    this._ambientVolume = Math.max(0, Math.min(1, vol));
    if (this.ambientGain) {
      this.ambientGain.gain.setTargetAtTime(this._ambientVolume, this.ctx.currentTime, 0.02);
    }
  }

  toggleMute() {
    this._muted = !this._muted;
    const vol = this._muted ? 0 : this._masterVolume;
    if (this.masterGain) {
      this.masterGain.gain.setTargetAtTime(vol, this.ctx.currentTime, 0.02);
    }
    return this._muted;
  }

  isMuted() { return this._muted; }

  // ─── Helper: Get weapon type ────────────────────────────────────

  _getWeaponType(weaponId) {
    return this._weaponTypes[weaponId] || this._defaultType;
  }

  // ─── Helper: Check cooldown ─────────────────────────────────────

  _canPlayWeapon(weaponId) {
    const now = performance.now();
    const last = this._lastWeaponTime[weaponId] || 0;
    const type = this._getWeaponType(weaponId);
    const cooldown = this._weaponCooldown[type] || 100;
    if (now - last < cooldown) return false;
    this._lastWeaponTime[weaponId] = now;
    return true;
  }

  // ─── Helper: Create / retrieve cached noise buffer ────────────────

  _getNoiseBuffer(length = 0.1) {
    // Round to nearest 0.01s to maximize cache hits
    const key = Math.round(length * 100) / 100;
    if (this._noiseCache[key]) return this._noiseCache[key];

    const sampleRate = this.ctx.sampleRate;
    const bufferSize = Math.max(Math.floor(sampleRate * length), Math.floor(sampleRate * 0.01));
    const buffer = this.ctx.createBuffer(1, bufferSize, sampleRate);
    const data = buffer.getChannelData(0);
    for (let i = 0; i < bufferSize; i++) {
      data[i] = Math.random() * 2 - 1;
    }
    this._noiseCache[key] = buffer;
    return buffer;
  }

  // ─── Helper: Quick exponential decay ────────────────────────────

  _scheduleDecay(param, duration, startVal = 1, endVal = 0.001) {
    const now = this.ctx.currentTime;
    param.setValueAtTime(startVal, now);
    param.exponentialRampToValueAtTime(endVal, now + duration);
  }

  // ═══════════════════════════════════════════════════════════════════
  // WEAPON FIRE SOUNDS
  // ═══════════════════════════════════════════════════════════════════

  playWeaponFire(weaponId) {
    if (!this._initialized || !this.ctx) return;
    if (!this._canPlayWeapon(weaponId)) return;

    const type = this._getWeaponType(weaponId);
    const now = this.ctx.currentTime;

    switch (type) {
      case "pistol": this._firePistol(now); break;
      case "smg": this._fireSMG(now); break;
      case "assault_rifle": this._fireAssaultRifle(now); break;
      case "shotgun": this._fireShotgun(now); break;
      case "sniper": this._fireSniper(now); break;
      case "rpg": this._fireRPG(now); break;
      case "melee": this._fireMelee(now); break;
      default: this._fireAssaultRifle(now);
    }
  }

  // ─── Pistol: Short, sharp crack ─────────────────────────────────

  _firePistol(t) {
    // Noise burst with high-pass filter
    const noise = this.ctx.createBufferSource();
    noise.buffer = this._getNoiseBuffer(0.08);

    const hpf = this.ctx.createBiquadFilter();
    hpf.type = "highpass";
    hpf.frequency.value = 800;

    const gain = this.ctx.createGain();
    this._scheduleDecay(gain.gain, 0.06, 0.7, 0.001);

    // Low thump
    const osc = this.ctx.createOscillator();
    osc.type = "sawtooth";
    osc.frequency.setValueAtTime(120, t);
    osc.frequency.exponentialRampToValueAtTime(40, t + 0.04);

    const oscGain = this.ctx.createGain();
    this._scheduleDecay(oscGain.gain, 0.04, 0.4, 0.001);

    noise.connect(hpf).connect(gain).connect(this.sfxGain);
    osc.connect(oscGain).connect(this.sfxGain);

    noise.start(t);
    noise.stop(t + 0.08);
    osc.start(t);
    osc.stop(t + 0.05);
  }

  // ─── SMG: Rapid, mid-range snap ────────────────────────────────

  _fireSMG(t) {
    const noise = this.ctx.createBufferSource();
    noise.buffer = this._getNoiseBuffer(0.05);

    const hpf = this.ctx.createBiquadFilter();
    hpf.type = "highpass";
    hpf.frequency.value = 500;

    const gain = this.ctx.createGain();
    this._scheduleDecay(gain.gain, 0.04, 0.4, 0.001);

    // Mid-range buzz
    const osc = this.ctx.createOscillator();
    osc.type = "square";
    osc.frequency.setValueAtTime(250, t);
    osc.frequency.exponentialRampToValueAtTime(100, t + 0.03);

    const oscGain = this.ctx.createGain();
    this._scheduleDecay(oscGain.gain, 0.03, 0.2, 0.001);

    noise.connect(hpf).connect(gain).connect(this.sfxGain);
    osc.connect(oscGain).connect(this.sfxGain);

    noise.start(t);
    noise.stop(t + 0.05);
    osc.start(t);
    osc.stop(t + 0.04);
  }

  // ─── Assault Rifle: Medium crack ────────────────────────────────

  _fireAssaultRifle(t) {
    const noise = this.ctx.createBufferSource();
    noise.buffer = this._getNoiseBuffer(0.1);

    const hpf = this.ctx.createBiquadFilter();
    hpf.type = "highpass";
    hpf.frequency.value = 400;

    const gain = this.ctx.createGain();
    this._scheduleDecay(gain.gain, 0.08, 0.6, 0.001);

    // Low-mid punch
    const osc = this.ctx.createOscillator();
    osc.type = "sawtooth";
    osc.frequency.setValueAtTime(180, t);
    osc.frequency.exponentialRampToValueAtTime(60, t + 0.06);

    const oscGain = this.ctx.createGain();
    this._scheduleDecay(oscGain.gain, 0.06, 0.35, 0.001);

    noise.connect(hpf).connect(gain).connect(this.sfxGain);
    osc.connect(oscGain).connect(this.sfxGain);

    noise.start(t);
    noise.stop(t + 0.1);
    osc.start(t);
    osc.stop(t + 0.07);
  }

  // ─── Shotgun: Deep, heavy boom ─────────────────────────────────

  _fireShotgun(t) {
    // Heavy low boom
    const noise = this.ctx.createBufferSource();
    noise.buffer = this._getNoiseBuffer(0.2);

    const lpf = this.ctx.createBiquadFilter();
    lpf.type = "lowpass";
    lpf.frequency.value = 600;

    const gain = this.ctx.createGain();
    this._scheduleDecay(gain.gain, 0.18, 0.9, 0.001);

    // Deep sub-bass
    const osc = this.ctx.createOscillator();
    osc.type = "sine";
    osc.frequency.setValueAtTime(60, t);
    osc.frequency.exponentialRampToValueAtTime(20, t + 0.15);

    const oscGain = this.ctx.createGain();
    this._scheduleDecay(oscGain.gain, 0.15, 0.6, 0.001);

    // Metallic rattle
    const metal = this.ctx.createOscillator();
    metal.type = "triangle";
    metal.frequency.setValueAtTime(800, t);
    metal.frequency.exponentialRampToValueAtTime(200, t + 0.1);

    const metalGain = this.ctx.createGain();
    this._scheduleDecay(metalGain.gain, 0.08, 0.15, 0.001);

    noise.connect(lpf).connect(gain).connect(this.sfxGain);
    osc.connect(oscGain).connect(this.sfxGain);
    metal.connect(metalGain).connect(this.sfxGain);

    noise.start(t);
    noise.stop(t + 0.2);
    osc.start(t);
    osc.stop(t + 0.16);
    metal.start(t);
    metal.stop(t + 0.1);
  }

  // ─── Sniper: Loud, sharp crack with long tail ──────────────────

  _fireSniper(t) {
    // Initial sharp crack
    const noise = this.ctx.createBufferSource();
    noise.buffer = this._getNoiseBuffer(0.15);

    const hpf = this.ctx.createBiquadFilter();
    hpf.type = "highpass";
    hpf.frequency.value = 1200;

    const gain = this.ctx.createGain();
    this._scheduleDecay(gain.gain, 0.12, 1.0, 0.001);

    // Sizzle tail
    const tail = this.ctx.createBufferSource();
    tail.buffer = this._getNoiseBuffer(0.5);

    const tailHpf = this.ctx.createBiquadFilter();
    tailHpf.type = "highpass";
    tailHpf.frequency.value = 2000;

    const tailGain = this.ctx.createGain();
    this._scheduleDecay(tailGain.gain, 0.4, 0.2, 0.001);

    // Low punch
    const osc = this.ctx.createOscillator();
    osc.type = "sine";
    osc.frequency.setValueAtTime(80, t);
    osc.frequency.exponentialRampToValueAtTime(20, t + 0.1);

    const oscGain = this.ctx.createGain();
    this._scheduleDecay(oscGain.gain, 0.1, 0.7, 0.001);

    noise.connect(hpf).connect(gain).connect(this.sfxGain);
    tail.connect(tailHpf).connect(tailGain).connect(this.sfxGain);
    osc.connect(oscGain).connect(this.sfxGain);

    noise.start(t);
    noise.stop(t + 0.15);
    tail.start(t + 0.02);
    tail.stop(t + 0.5);
    osc.start(t);
    osc.stop(t + 0.12);
  }

  // ─── RPG: Deep, long explosive boom ────────────────────────────

  _fireRPG(t) {
    // Launch whoosh
    const whoosh = this.ctx.createOscillator();
    whoosh.type = "sawtooth";
    whoosh.frequency.setValueAtTime(200, t);
    whoosh.frequency.exponentialRampToValueAtTime(400, t + 0.15);

    const whooshGain = this.ctx.createGain();
    this._scheduleDecay(whooshGain.gain, 0.15, 0.5, 0.001);

    // Explosion boom (starts slightly delayed for travel time)
    const exT = t + 0.08;

    const noise = this.ctx.createBufferSource();
    noise.buffer = this._getNoiseBuffer(0.6);

    const lpf = this.ctx.createBiquadFilter();
    lpf.type = "lowpass";
    lpf.frequency.setValueAtTime(300, exT);
    lpf.frequency.exponentialRampToValueAtTime(40, exT + 0.4);

    const expGain = this.ctx.createGain();
    this._scheduleDecay(expGain.gain, 0.5, 0.9, 0.001);

    // Deep rumble
    const rumble = this.ctx.createOscillator();
    rumble.type = "sine";
    rumble.frequency.setValueAtTime(40, exT);
    rumble.frequency.exponentialRampToValueAtTime(10, exT + 0.6);

    const rumbleGain = this.ctx.createGain();
    this._scheduleDecay(rumbleGain.gain, 0.5, 0.6, 0.001);

    whoosh.connect(whooshGain).connect(this.sfxGain);
    noise.connect(lpf).connect(expGain).connect(this.sfxGain);
    rumble.connect(rumbleGain).connect(this.sfxGain);

    whoosh.start(t);
    whoosh.stop(t + 0.15);
    noise.start(exT);
    noise.stop(exT + 0.6);
    rumble.start(exT);
    rumble.stop(exT + 0.6);
  }

  // ─── Melee: Quick swoosh + impact ──────────────────────────────

  _fireMelee(t) {
    // Swoosh
    const swoosh = this.ctx.createBufferSource();
    swoosh.buffer = this._getNoiseBuffer(0.12);

    const bpf = this.ctx.createBiquadFilter();
    bpf.type = "bandpass";
    bpf.frequency.setValueAtTime(800, t);
    bpf.frequency.exponentialRampToValueAtTime(300, t + 0.08);

    const swGain = this.ctx.createGain();
    this._scheduleDecay(swGain.gain, 0.1, 0.3, 0.001);

    // Thwack impact
    const hit = this.ctx.createOscillator();
    hit.type = "square";
    hit.frequency.setValueAtTime(150, t + 0.08);
    hit.frequency.exponentialRampToValueAtTime(30, t + 0.12);

    const hitGain = this.ctx.createGain();
    this._scheduleDecay(hitGain.gain, 0.06, 0.5, 0.001);

    swoosh.connect(bpf).connect(swGain).connect(this.sfxGain);
    hit.connect(hitGain).connect(this.sfxGain);

    swoosh.start(t);
    swoosh.stop(t + 0.12);
    hit.start(t + 0.08);
    hit.stop(t + 0.12);
  }

  // ═══════════════════════════════════════════════════════════════════
  // HIT MARKER
  // ═══════════════════════════════════════════════════════════════════

  playHitMarker() {
    if (!this._initialized || !this.ctx) return;
    const t = this.ctx.currentTime;

    // Crisp metallic "ding" — two harmonics
    const osc1 = this.ctx.createOscillator();
    osc1.type = "sine";
    osc1.frequency.setValueAtTime(1200, t);

    const osc2 = this.ctx.createOscillator();
    osc2.type = "sine";
    osc2.frequency.setValueAtTime(1800, t);
    osc2.frequency.setValueAtTime(1200, t + 0.03);

    const gain1 = this.ctx.createGain();
    this._scheduleDecay(gain1.gain, 0.08, 0.3, 0.001);

    const gain2 = this.ctx.createGain();
    this._scheduleDecay(gain2.gain, 0.06, 0.15, 0.001);

    osc1.connect(gain1).connect(this.sfxGain);
    osc2.connect(gain2).connect(this.sfxGain);

    osc1.start(t);
    osc1.stop(t + 0.1);
    osc2.start(t);
    osc2.stop(t + 0.08);
  }

  // ═══════════════════════════════════════════════════════════════════
  // KILL CONFIRMED
  // ═══════════════════════════════════════════════════════════════════

  playKillConfirmed() {
    if (!this._initialized || !this.ctx) return;
    const t = this.ctx.currentTime;

    // Ascending two-tone chime — satisfying "ding-ding!"
    const osc1 = this.ctx.createOscillator();
    osc1.type = "sine";
    osc1.frequency.setValueAtTime(800, t);

    const osc2 = this.ctx.createOscillator();
    osc2.type = "sine";
    osc2.frequency.setValueAtTime(1200, t + 0.1);

    // Third harmonic for richness
    const osc3 = this.ctx.createOscillator();
    osc3.type = "sine";
    osc3.frequency.setValueAtTime(1600, t + 0.1);
    osc3.frequency.setValueAtTime(800, t);
    osc3.frequency.exponentialRampToValueAtTime(1200, t + 0.1);

    const gain1 = this.ctx.createGain();
    this._scheduleDecay(gain1.gain, 0.25, 0.4, 0.001);

    const gain2 = this.ctx.createGain();
    gain2.gain.setValueAtTime(0, t);
    gain2.gain.setValueAtTime(0.35, t + 0.1);
    this._scheduleDecay(gain2.gain, 0.25, 0.35, 0.001);

    const gain3 = this.ctx.createGain();
    gain3.gain.setValueAtTime(0.15, t);
    gain3.gain.exponentialRampToValueAtTime(0.3, t + 0.1);
    this._scheduleDecay(gain3.gain, 0.27, 0.3, 0.001);

    osc1.connect(gain1).connect(this.sfxGain);
    osc2.connect(gain2).connect(this.sfxGain);
    osc3.connect(gain3).connect(this.sfxGain);

    osc1.start(t);
    osc1.stop(t + 0.3);
    osc2.start(t + 0.1);
    osc2.stop(t + 0.35);
    osc3.start(t);
    osc3.stop(t + 0.3);
  }

  // ═══════════════════════════════════════════════════════════════════
  // HEADSHOT
  // ═══════════════════════════════════════════════════════════════════

  playHeadshot() {
    if (!this._initialized || !this.ctx) return;
    const t = this.ctx.currentTime;

    // Crunchy crack + satisfying "thwock"
    const noise = this.ctx.createBufferSource();
    noise.buffer = this._getNoiseBuffer(0.08);

    const hpf = this.ctx.createBiquadFilter();
    hpf.type = "highpass";
    hpf.frequency.value = 1500;

    const nGain = this.ctx.createGain();
    this._scheduleDecay(nGain.gain, 0.06, 0.5, 0.001);

    // Low thud
    const thud = this.ctx.createOscillator();
    thud.type = "sine";
    thud.frequency.setValueAtTime(100, t);
    thud.frequency.exponentialRampToValueAtTime(30, t + 0.08);

    const thudGain = this.ctx.createGain();
    this._scheduleDecay(thudGain.gain, 0.08, 0.6, 0.001);

    // Bright ping on top
    const ping = this.ctx.createOscillator();
    ping.type = "triangle";
    ping.frequency.setValueAtTime(2000, t);
    ping.frequency.exponentialRampToValueAtTime(800, t + 0.05);

    const pingGain = this.ctx.createGain();
    this._scheduleDecay(pingGain.gain, 0.04, 0.25, 0.001);

    noise.connect(hpf).connect(nGain).connect(this.sfxGain);
    thud.connect(thudGain).connect(this.sfxGain);
    ping.connect(pingGain).connect(this.sfxGain);

    noise.start(t);
    noise.stop(t + 0.08);
    thud.start(t);
    thud.stop(t + 0.1);
    ping.start(t);
    ping.stop(t + 0.06);
  }

  // ═══════════════════════════════════════════════════════════════════
  // RELOAD
  // ═══════════════════════════════════════════════════════════════════

  playReload() {
    if (!this._initialized || !this.ctx) return;
    const t = this.ctx.currentTime;

    // Magazine release click
    const click1 = this.ctx.createOscillator();
    click1.type = "square";
    click1.frequency.setValueAtTime(800, t);
    click1.frequency.setValueAtTime(100, t + 0.01);

    const cg1 = this.ctx.createGain();
    this._scheduleDecay(cg1.gain, 0.03, 0.2, 0.001);

    // Magazine insert click (slightly delayed)
    const click2 = this.ctx.createOscillator();
    click2.type = "square";
    click2.frequency.setValueAtTime(600, t + 0.6);
    click2.frequency.setValueAtTime(150, t + 0.61);

    const cg2 = this.ctx.createGain();
    cg2.gain.setValueAtTime(0, t);
    cg2.gain.setValueAtTime(0.2, t + 0.6);
    this._scheduleDecay(cg2.gain, 0.03, 0.2, 0.001);

    // Slide rack
    const slide = this.ctx.createBufferSource();
    slide.buffer = this._getNoiseBuffer(0.08);

    const slideBpf = this.ctx.createBiquadFilter();
    slideBpf.type = "bandpass";
    slideBpf.frequency.value = 1200;

    const slideGain = this.ctx.createGain();
    slideGain.gain.setValueAtTime(0, t);
    slideGain.gain.setValueAtTime(0.3, t + 0.3);
    this._scheduleDecay(slideGain.gain, 0.06, 0.3, 0.001);

    click1.connect(cg1).connect(this.sfxGain);
    click2.connect(cg2).connect(this.sfxGain);
    slide.connect(slideBpf).connect(slideGain).connect(this.sfxGain);

    click1.start(t);
    click1.stop(t + 0.04);
    click2.start(t + 0.6);
    click2.stop(t + 0.64);
    slide.start(t + 0.3);
    slide.stop(t + 0.38);
  }

  // ═══════════════════════════════════════════════════════════════════
  // FRIENDLY FIRE WARNING
  // ═══════════════════════════════════════════════════════════════════

  playFriendlyFire() {
    if (!this._initialized || !this.ctx) return;
    const t = this.ctx.currentTime;

    // Low warning buzz
    const osc = this.ctx.createOscillator();
    osc.type = "sawtooth";
    osc.frequency.setValueAtTime(80, t);
    osc.frequency.setValueAtTime(120, t + 0.05);
    osc.frequency.setValueAtTime(80, t + 0.1);

    const gain = this.ctx.createGain();
    this._scheduleDecay(gain.gain, 0.15, 0.25, 0.001);

    const lpf = this.ctx.createBiquadFilter();
    lpf.type = "lowpass";
    lpf.frequency.value = 300;

    osc.connect(lpf).connect(gain).connect(this.sfxGain);
    osc.start(t);
    osc.stop(t + 0.15);
  }

  // ═══════════════════════════════════════════════════════════════════
  // AMBIENT BATTLEFIELD NOISE
  // ═══════════════════════════════════════════════════════════════════

  startAmbient() {
    if (!this._initialized || !this.ctx) return;
    this.stopAmbient();

    // ─── Wind layer ──────────────────────────────────────────────
    const wind = this.ctx.createBufferSource();
    wind.buffer = this._getNoiseBuffer(2);
    wind.loop = true;

    const windBpf = this.ctx.createBiquadFilter();
    windBpf.type = "bandpass";
    windBpf.frequency.value = 200;
    windBpf.Q.value = 0.5;

    const windGain = this.ctx.createGain();
    windGain.gain.value = 0.15;
    // Slow volume modulation for wind gusts
    const windLFO = this.ctx.createOscillator();
    windLFO.type = "sine";
    windLFO.frequency.value = 0.1; // Slow modulation
    const lfoGain = this.ctx.createGain();
    lfoGain.gain.value = 0.08;
    windLFO.connect(lfoGain).connect(windGain.gain);

    wind.connect(windBpf).connect(windGain).connect(this.ambientGain);

    // ─── Distant explosions ──────────────────────────────────────
    const explGain = this.ctx.createGain();
    explGain.gain.value = 0.12;
    explGain.connect(this.ambientGain);

    // Schedule random distant explosions
    const scheduleExpl = () => {
      if (!this._ambientRunning) return;
      const t = this.ctx.currentTime + 3 + Math.random() * 8;

      const noise = this.ctx.createBufferSource();
      noise.buffer = this._getNoiseBuffer(0.3);

      const lpf = this.ctx.createBiquadFilter();
      lpf.type = "lowpass";
      lpf.frequency.setValueAtTime(100, t);
      lpf.frequency.exponentialRampToValueAtTime(30, t + 0.25);

      const g = this.ctx.createGain();
      g.gain.setValueAtTime(0, t);
      g.gain.linearRampToValueAtTime(0.3, t + 0.02);
      this._scheduleDecay(g.gain, 0.25, 0.3, 0.001);

      noise.connect(lpf).connect(g).connect(explGain);
      noise.start(t);
      noise.stop(t + 0.3);

      const tid = setTimeout(scheduleExpl, (3 + Math.random() * 8) * 1000);
      if (this._ambientTimeouts) this._ambientTimeouts.push(tid);
    };

    // ─── Radio static / comms chatter ────────────────────────────
    const radio = this.ctx.createBufferSource();
    radio.buffer = this._getNoiseBuffer(1);
    radio.loop = true;

    const radioBpf = this.ctx.createBiquadFilter();
    radioBpf.type = "bandpass";
    radioBpf.frequency.value = 1000;
    radioBpf.Q.value = 3;

    const radioGain = this.ctx.createGain();
    radioGain.gain.value = 0.04;

    radio.connect(radioBpf).connect(radioGain).connect(this.ambientGain);

    // ─── Distant gunfire (random crackles) ───────────────────────
    const gunfireGain = this.ctx.createGain();
    gunfireGain.gain.value = 0.08;
    gunfireGain.connect(this.ambientGain);

    const scheduleGunfire = () => {
      if (!this._ambientRunning) return;
      const t = this.ctx.currentTime + 1 + Math.random() * 4;

      const noise = this.ctx.createBufferSource();
      noise.buffer = this._getNoiseBuffer(0.06);

      const hpf = this.ctx.createBiquadFilter();
      hpf.type = "highpass";
      hpf.frequency.value = 600;

      const g = this.ctx.createGain();
      g.gain.setValueAtTime(0.15, t);
      this._scheduleDecay(g.gain, 0.05, 0.15, 0.001);

      noise.connect(hpf).connect(g).connect(gunfireGain);
      noise.start(t);
      noise.stop(t + 0.06);

      const tid = setTimeout(scheduleGunfire, (1 + Math.random() * 4) * 1000);
      if (this._ambientTimeouts) this._ambientTimeouts.push(tid);
    };

    // Store nodes for cleanup
    this._ambientNodes = [wind, windLFO, radio];
    this._ambientRunning = true;
    this._ambientTimeouts = [];

    // Start
    wind.start();
    windLFO.start();
    radio.start();
    const explTimeout = setTimeout(scheduleExpl, 3000);
    const gunfireTimeout = setTimeout(scheduleGunfire, 1000);
    this._ambientTimeouts.push(explTimeout, gunfireTimeout);
  }

  stopAmbient() {
    this._ambientRunning = false;
    for (const node of this._ambientNodes) {
      try { node.stop(); } catch (e) { /* already stopped */ }
    }
    this._ambientNodes = [];

    if (this._ambientTimeouts) {
      for (const t of this._ambientTimeouts) clearTimeout(t);
      this._ambientTimeouts = [];
    }
  }

  // ═══════════════════════════════════════════════════════════════════
  // CRATE OPENING SOUNDS
  // ═══════════════════════════════════════════════════════════════════

  // Rarity rank mapping for tier comparisons (mirrors server-side rank)
  static RARITY_RANK = {
    common: 0, uncommon: 1, rare: 2, epic: 3,
    legendary: 4, exotic: 5, mythic: 6, heirloom: 7,
  };

  // ─── Crate Rattle (spinning phase) ────────────────────────────────
  // Continuous metallic rattle sound that plays during the spinning animation.
  // Returns a stop function so the caller can end it when spinning stops.

  playCrateSpin() {
    if (!this._initialized || !this.ctx) return null;
    const t = this.ctx.currentTime;

    // Noise-based rattle with rapid amplitude modulation
    const noise = this.ctx.createBufferSource();
    noise.buffer = this._getNoiseBuffer(0.6);
    noise.loop = true;

    const bpf = this.ctx.createBiquadFilter();
    bpf.type = "bandpass";
    bpf.frequency.setValueAtTime(1800, t);
    bpf.frequency.exponentialRampToValueAtTime(800, t + 2.0); // descends as spin progresses
    bpf.Q.value = 0.8;

    // Tremolo (rapid volume modulation) for rattling effect
    const lfo = this.ctx.createOscillator();
    lfo.type = "sine";
    lfo.frequency.setValueAtTime(45, t);
    lfo.frequency.linearRampToValueAtTime(30, t + 2.0); // slow down near end

    const lfoGain = this.ctx.createGain();
    lfoGain.gain.value = 0.25;

    const mainGain = this.ctx.createGain();
    mainGain.gain.setValueAtTime(0, t);
    mainGain.gain.linearRampToValueAtTime(0.35, t + 0.15);
    mainGain.gain.linearRampToValueAtTime(0.2, t + 0.5);
    mainGain.gain.linearRampToValueAtTime(0.4, t + 1.0);
    mainGain.gain.linearRampToValueAtTime(0.25, t + 2.0);

    // Metallic layer: high-frequency ringing
    const ring = this.ctx.createOscillator();
    ring.type = "triangle";
    ring.frequency.setValueAtTime(2100, t);
    ring.frequency.linearRampToValueAtTime(1600, t + 2.0);

    const ringGain = this.ctx.createGain();
    ringGain.gain.setValueAtTime(0, t);
    ringGain.gain.linearRampToValueAtTime(0.06, t + 0.5);
    ringGain.gain.linearRampToValueAtTime(0.04, t + 2.0);

    noise.connect(bpf).connect(mainGain);
    lfo.connect(lfoGain).connect(mainGain.gain);
    ring.connect(ringGain);

    mainGain.connect(this.sfxGain);
    ringGain.connect(this.sfxGain);

    noise.start(t);
    lfo.start(t);
    ring.start(t);

    return () => {
      try {
        noise.stop();
        lfo.stop();
        ring.stop();
        noise.disconnect();
        lfo.disconnect();
        ring.disconnect();
        lfoGain.disconnect();
        mainGain.disconnect();
        ringGain.disconnect();
        bpf.disconnect();
      } catch (e) { /* already stopped */ }
    };
  }

  // ─── Crate Burst (reveal impact) ──────────────────────────────────
  // Explosive burst sound for the moment the crate breaks open.

  playCrateBurst() {
    if (!this._initialized || !this.ctx) return;
    const t = this.ctx.currentTime;

    // Initial sharp crack
    const crack = this.ctx.createBufferSource();
    crack.buffer = this._getNoiseBuffer(0.12);

    const crackHpf = this.ctx.createBiquadFilter();
    crackHpf.type = "highpass";
    crackHpf.frequency.value = 1500;

    const crackGain = this.ctx.createGain();
    crackGain.gain.setValueAtTime(0.7, t);
    this._scheduleDecay(crackGain.gain, 0.1, 0.7, 0.001);

    // Deep boom
    const boom = this.ctx.createBufferSource();
    boom.buffer = this._getNoiseBuffer(0.5);

    const boomLpf = this.ctx.createBiquadFilter();
    boomLpf.type = "lowpass";
    boomLpf.frequency.setValueAtTime(400, t);
    boomLpf.frequency.exponentialRampToValueAtTime(60, t + 0.4);

    const boomGain = this.ctx.createGain();
    boomGain.gain.setValueAtTime(0, t);
    boomGain.gain.setValueAtTime(0.8, t + 0.02);
    this._scheduleDecay(boomGain.gain, 0.35, 0.8, 0.001);

    // Sub-bass rumble
    const sub = this.ctx.createOscillator();
    sub.type = "sine";
    sub.frequency.setValueAtTime(50, t);
    sub.frequency.exponentialRampToValueAtTime(18, t + 0.35);

    const subGain = this.ctx.createGain();
    subGain.gain.setValueAtTime(0.5, t + 0.02);
    this._scheduleDecay(subGain.gain, 0.35, 0.5, 0.001);

    // Shrapnel rattle (short metallic decay)
    const shrapnel = this.ctx.createBufferSource();
    shrapnel.buffer = this._getNoiseBuffer(0.25);

    const shrapnelBpf = this.ctx.createBiquadFilter();
    shrapnelBpf.type = "bandpass";
    shrapnelBpf.frequency.value = 3000;
    shrapnelBpf.Q.value = 2;

    const shrapnelGain = this.ctx.createGain();
    shrapnelGain.gain.setValueAtTime(0, t);
    shrapnelGain.gain.setValueAtTime(0.2, t + 0.03);
    this._scheduleDecay(shrapnelGain.gain, 0.2, 0.2, 0.001);

    crack.connect(crackHpf).connect(crackGain).connect(this.sfxGain);
    boom.connect(boomLpf).connect(boomGain).connect(this.sfxGain);
    sub.connect(subGain).connect(this.sfxGain);
    shrapnel.connect(shrapnelBpf).connect(shrapnelGain).connect(this.sfxGain);

    crack.start(t);
    crack.stop(t + 0.12);
    boom.start(t);
    boom.stop(t + 0.5);
    sub.start(t);
    sub.stop(t + 0.4);
    shrapnel.start(t);
    shrapnel.stop(t + 0.25);
  }

  // ─── Crate Reveal Fanfare (rarity-specific) ───────────────────────
  // Plays when the item is revealed. Common = simple ding,
  // Legendary = grand ascending chord with reverb-like layering.

  playCrateReveal(rarity) {
    if (!this._initialized || !this.ctx) return;
    const r = (rarity || "common").toLowerCase();
    const t = this.ctx.currentTime;

    // Rarity determines pitch, chord structure, and richness
    const rarityConfig = {
      common:    { baseFreq: 523, chord: [],         count: 1, vol: 0.2, decay: 0.15, label: "COMMON" },
      uncommon:  { baseFreq: 659, chord: [],         count: 2, vol: 0.25, decay: 0.2, label: "UNCOMMON" },
      rare:      { baseFreq: 784, chord: [988],      count: 2, vol: 0.3, decay: 0.3, label: "RARE" },
      epic:      { baseFreq: 880, chord: [1109, 1320], count: 3, vol: 0.35, decay: 0.4, label: "EPIC" },
      legendary: { baseFreq: 988, chord: [1245, 1480, 1760], count: 4, vol: 0.4, decay: 0.6, label: "LEGENDARY" },
      exotic:    { baseFreq: 1047, chord: [1319, 1568, 1976], count: 5, vol: 0.45, decay: 0.7, label: "EXOTIC" },
      mythic:    { baseFreq: 1175, chord: [1480, 1760, 2093, 2637], count: 6, vol: 0.5, decay: 0.8, label: "MYTHIC" },
      heirloom:  { baseFreq: 1319, chord: [1661, 1976, 2349, 2794, 3136], count: 7, vol: 0.55, decay: 1.0, label: "HEIRLOOM" },
    };

    const cfg = rarityConfig[r] || rarityConfig.common;

    // ── Main tone ──
    const osc = this.ctx.createOscillator();
    osc.type = "sine";
    osc.frequency.setValueAtTime(cfg.baseFreq, t);

    const gain = this.ctx.createGain();
    gain.gain.setValueAtTime(0, t);
    gain.gain.linearRampToValueAtTime(cfg.vol, t + 0.02);
    this._scheduleDecay(gain.gain, cfg.decay, cfg.vol, 0.001);

    osc.connect(gain).connect(this.sfxGain);
    osc.start(t);
    osc.stop(t + cfg.decay + 0.1);

    // ── Chord tones (if any) ──
    cfg.chord.forEach((freq, i) => {
      const co = this.ctx.createOscillator();
      co.type = "sine";
      co.frequency.setValueAtTime(freq, t);

      const cg = this.ctx.createGain();
      const peakVol = cfg.vol * 0.6;
      cg.gain.setValueAtTime(0, t);
      cg.gain.linearRampToValueAtTime(peakVol, t + 0.025 + i * 0.02);
      // Decay from peak volume (use linear ramp to avoid exponential-from-zero issue)
      cg.gain.linearRampToValueAtTime(0.001, t + 0.025 + i * 0.02 + cfg.decay * 0.85);

      co.connect(cg).connect(this.sfxGain);
      co.start(t + i * 0.02);
      co.stop(t + cfg.decay + 0.1);
    });

    // ── Sparkle (high-frequency shimmer for rare+) ──
    if (AudioEngine.RARITY_RANK[r] >= 3) { // epic+
      const spark = this.ctx.createBufferSource();
      spark.buffer = this._getNoiseBuffer(0.08);

      const sparkHpf = this.ctx.createBiquadFilter();
      sparkHpf.type = "highpass";
      sparkHpf.frequency.value = 4000;

      const sparkGain = this.ctx.createGain();
      sparkGain.gain.setValueAtTime(0, t);
      sparkGain.gain.setValueAtTime(cfg.vol * 0.2, t + 0.03);
      this._scheduleDecay(sparkGain.gain, 0.06, cfg.vol * 0.2, 0.001);

      spark.connect(sparkHpf).connect(sparkGain).connect(this.sfxGain);
      spark.start(t + 0.02);
      spark.stop(t + 0.1);
    }

    // ── Golden shimmer reverb tail (legendary+) ──
    if (AudioEngine.RARITY_RANK[r] >= 4) { // legendary+
      const shimmer = this.ctx.createBufferSource();
      shimmer.buffer = this._getNoiseBuffer(0.4);

      const shimmerHpf = this.ctx.createBiquadFilter();
      shimmerHpf.type = "highpass";
      shimmerHpf.frequency.value = 5000;

      const shimmerGain = this.ctx.createGain();
      shimmerGain.gain.setValueAtTime(0, t + 0.1);
      shimmerGain.gain.setValueAtTime(cfg.vol * 0.12, t + 0.12);
      this._scheduleDecay(shimmerGain.gain, 0.35, cfg.vol * 0.12, 0.001);

      shimmer.connect(shimmerHpf).connect(shimmerGain).connect(this.sfxGain);
      shimmer.start(t + 0.1);
      shimmer.stop(t + 0.5);
    }

    // ── Second strike (ascending harmony, rare+) ──
    if (AudioEngine.RARITY_RANK[r] >= 2) { // rare+
      const strike = this.ctx.createOscillator();
      strike.type = "triangle";
      strike.frequency.setValueAtTime(cfg.baseFreq * 1.5, t + 0.08);
      strike.frequency.linearRampToValueAtTime(cfg.baseFreq * 2, t + 0.15);

      const strikeGain = this.ctx.createGain();
      strikeGain.gain.setValueAtTime(0, t + 0.08);
      strikeGain.gain.setValueAtTime(cfg.vol * 0.4, t + 0.09);
      this._scheduleDecay(strikeGain.gain, 0.12, cfg.vol * 0.4, 0.001);

      strike.connect(strikeGain).connect(this.sfxGain);
      strike.start(t + 0.08);
      strike.stop(t + 0.22);
    }
  }

  // ═══════════════════════════════════════════════════════════════════
  // ENCOUNTER ALARM (Siren)
  // ═══════════════════════════════════════════════════════════════════

  // ─── Boss Wave Siren ──────────────────────────────────────────────
  // Plays a military-style two-tone siren/alarm when a boss encounter
  // activates. Alternates between low (~400Hz) and high (~800Hz) tones
  // with a noise overlay for harshness, creating an air-raid feel.

  playEncounterAlarm() {
    if (!this._initialized || !this.ctx) return;
    const t = this.ctx.currentTime;
    const totalDur = 2.4; // seconds — enough for 4 full cycles

    // ── Siren oscillators: two tones alternating ──
    const lowFreq = 380;
    const highFreq = 780;
    const cycleDur = 0.6; // one low-high pair
    const halfCycle = cycleDur / 2;

    // Use a single oscillator with frequency modulation
    const siren = this.ctx.createOscillator();
    siren.type = "sawtooth";

    // Start on low tone
    siren.frequency.setValueAtTime(lowFreq, t);
    for (let i = 0; i < 4; i++) {
      const cycleStart = t + i * cycleDur;
      // Ramp up to high tone
      siren.frequency.linearRampToValueAtTime(highFreq, cycleStart + 0.05);
      // Hold high
      siren.frequency.setValueAtTime(highFreq, cycleStart + halfCycle);
      // Ramp down to low tone
      siren.frequency.linearRampToValueAtTime(lowFreq, cycleStart + halfCycle + 0.05);
      // Hold low (already set at lowFreq from ramp destination)
    }

    const sirenGain = this.ctx.createGain();
    // Smooth fade-in
    sirenGain.gain.setValueAtTime(0, t);
    sirenGain.gain.linearRampToValueAtTime(0.3, t + 0.1);
    // Hold during siren
    sirenGain.gain.setValueAtTime(0.3, t + totalDur - 0.15);
    // Fade-out
    sirenGain.gain.linearRampToValueAtTime(0.001, t + totalDur);

    // Low-pass filter to take the edge off the sawtooth
    const sirenLpf = this.ctx.createBiquadFilter();
    sirenLpf.type = "lowpass";
    sirenLpf.frequency.value = 1200;

    siren.connect(sirenLpf).connect(sirenGain).connect(this.sfxGain);
    siren.start(t);
    siren.stop(t + totalDur + 0.05);

    // ── Sub-bass pulse (beat with each tone transition) ──
    const pulse = this.ctx.createOscillator();
    pulse.type = "sine";
    pulse.frequency.setValueAtTime(60, t);

    const pulseGain = this.ctx.createGain();
    for (let i = 0; i < 8; i++) {
      const pulseT = t + i * halfCycle;
      pulseGain.gain.setValueAtTime(0, pulseT);
      pulseGain.gain.linearRampToValueAtTime(0.25, pulseT + 0.02);
      pulseGain.gain.linearRampToValueAtTime(0.001, pulseT + 0.08);
    }

    pulse.connect(pulseGain).connect(this.sfxGain);
    pulse.start(t);
    pulse.stop(t + totalDur + 0.05);

    // ── Harsh noise overlay (sizzle for urgency) ──
    const noise = this.ctx.createBufferSource();
    noise.buffer = this._getNoiseBuffer(0.3);
    noise.loop = true;

    const noiseBpf = this.ctx.createBiquadFilter();
    noiseBpf.type = "bandpass";
    noiseBpf.frequency.value = 2500;
    noiseBpf.Q.value = 1.5;

    const noiseGain = this.ctx.createGain();
    noiseGain.gain.setValueAtTime(0, t);
    noiseGain.gain.linearRampToValueAtTime(0.08, t + 0.15);
    // Pulse the noise in sync with the siren for extra urgency
    for (let i = 0; i < 4; i++) {
      const pulseStart = t + i * cycleDur;
      noiseGain.gain.setValueAtTime(0.08, pulseStart);
      noiseGain.gain.linearRampToValueAtTime(0.15, pulseStart + 0.2);
      noiseGain.gain.linearRampToValueAtTime(0.06, pulseStart + halfCycle);
      noiseGain.gain.linearRampToValueAtTime(0.12, pulseStart + halfCycle + 0.2);
      noiseGain.gain.linearRampToValueAtTime(0.08, pulseStart + cycleDur - 0.05);
    }
    noiseGain.gain.linearRampToValueAtTime(0.001, t + totalDur);

    noise.connect(noiseBpf).connect(noiseGain).connect(this.sfxGain);
    noise.start(t);
    noise.stop(t + totalDur + 0.05);
  }

  // ═══════════════════════════════════════════════════════════════════
  // WALLET SOUNDS
  // ═══════════════════════════════════════════════════════════════════

  // ─── Coin Earned (metallic rattle + stacking clinks) ───────────────
  // Plays a satisfying coin-rattle when war-cn (coins) are awarded.
  // Layers: initial metallic impact → scattered clinks → settling ring.

  playCoinEarned() {
    if (!this._initialized || !this.ctx) return;
    const t = this.ctx.currentTime;

    // ── Layer 1: Impact clunk (low-mid thump) ──
    const impact = this.ctx.createOscillator();
    impact.type = "triangle";
    impact.frequency.setValueAtTime(600, t);
    impact.frequency.exponentialRampToValueAtTime(200, t + 0.06);

    const impactGain = this.ctx.createGain();
    impactGain.gain.setValueAtTime(0, t);
    impactGain.gain.linearRampToValueAtTime(0.25, t + 0.005);
    this._scheduleDecay(impactGain.gain, 0.08, 0.25, 0.001);

    impact.connect(impactGain).connect(this.sfxGain);
    impact.start(t);
    impact.stop(t + 0.1);

    // ── Layer 2: Scattered coin clinks (rapid noise bursts) ──
    for (let i = 0; i < 4; i++) {
      const clinkT = t + 0.04 + i * 0.035;
      const clink = this.ctx.createBufferSource();
      clink.buffer = this._getNoiseBuffer(0.02);

      const clinkBpf = this.ctx.createBiquadFilter();
      clinkBpf.type = "bandpass";
      clinkBpf.frequency.setValueAtTime(3000 + i * 400, clinkT);
      clinkBpf.Q.value = 1.5;

      const clinkGain = this.ctx.createGain();
      clinkGain.gain.setValueAtTime(0, clinkT);
      clinkGain.gain.linearRampToValueAtTime(0.15 - i * 0.02, clinkT + 0.005);
      this._scheduleDecay(clinkGain.gain, 0.04, 0.15 - i * 0.02, 0.001);

      clink.connect(clinkBpf).connect(clinkGain).connect(this.sfxGain);
      clink.start(clinkT);
      clink.stop(clinkT + 0.03);
    }

    // ── Layer 3: Settle ring (one metallic ping at the end) ──
    const ring = this.ctx.createOscillator();
    ring.type = "sine";
    ring.frequency.setValueAtTime(1400, t + 0.18);
    ring.frequency.exponentialRampToValueAtTime(800, t + 0.35);

    const ringGain = this.ctx.createGain();
    ringGain.gain.setValueAtTime(0, t + 0.18);
    ringGain.gain.linearRampToValueAtTime(0.1, t + 0.2);
    this._scheduleDecay(ringGain.gain, 0.18, 0.1, 0.001);

    ring.connect(ringGain).connect(this.sfxGain);
    ring.start(t + 0.18);
    ring.stop(t + 0.4);
  }

  // ─── Diamond Earned (crystal chime + shimmer) ────────────────────
  // Plays a bright, resonant chime when war-$$ (diamonds) are awarded.
  // Layers: clear attack → harmonic shimmer → long sparkling tail.

  playDiamondEarned() {
    if (!this._initialized || !this.ctx) return;
    const t = this.ctx.currentTime;

    // ── Layer 1: Main chime (two harmonically-related sines) ──
    const chimeFreqs = [1760, 2200]; // A6 + C#7 — bright, clear

    chimeFreqs.forEach((freq, i) => {
      const osc = this.ctx.createOscillator();
      osc.type = "sine";
      osc.frequency.setValueAtTime(freq, t);
      osc.frequency.exponentialRampToValueAtTime(freq * 0.98, t + 0.6); // slight bend down

      const g = this.ctx.createGain();
      g.gain.setValueAtTime(0, t);
      g.gain.linearRampToValueAtTime(0.35 - i * 0.08, t + 0.008);
      this._scheduleDecay(g.gain, 0.5 - i * 0.1, 0.35 - i * 0.08, 0.001);

      osc.connect(g).connect(this.sfxGain);
      osc.start(t);
      osc.stop(t + 0.6);
    });

    // ── Layer 2: Upper harmonic shimmer (glass-like overtone) ──
    const shimmer = this.ctx.createOscillator();
    shimmer.type = "triangle";
    shimmer.frequency.setValueAtTime(3300, t);
    shimmer.frequency.linearRampToValueAtTime(2800, t + 0.2);

    const shimmerGain = this.ctx.createGain();
    shimmerGain.gain.setValueAtTime(0, t);
    shimmerGain.gain.linearRampToValueAtTime(0.12, t + 0.015);
    this._scheduleDecay(shimmerGain.gain, 0.2, 0.12, 0.001);

    shimmer.connect(shimmerGain).connect(this.sfxGain);
    shimmer.start(t);
    shimmer.stop(t + 0.25);

    // ── Layer 3: Sparkling tail (filtered noise with fast tremolo) ──
    const tail = this.ctx.createBufferSource();
    tail.buffer = this._getNoiseBuffer(0.5);

    const tailBpf = this.ctx.createBiquadFilter();
    tailBpf.type = "highpass";
    tailBpf.frequency.value = 5000;

    const tailGain = this.ctx.createGain();
    tailGain.gain.setValueAtTime(0, t + 0.05);
    tailGain.gain.linearRampToValueAtTime(0.08, t + 0.08);
    this._scheduleDecay(tailGain.gain, 0.35, 0.08, 0.001);

    // Sparkle tremolo on the tail
    const sparkleLfo = this.ctx.createOscillator();
    sparkleLfo.type = "sine";
    sparkleLfo.frequency.value = 60;
    const sparkleMod = this.ctx.createGain();
    sparkleMod.gain.value = 0.04;
    sparkleLfo.connect(sparkleMod).connect(tailGain.gain);

    tail.connect(tailBpf).connect(tailGain).connect(this.sfxGain);
    tail.start(t + 0.05);
    tail.stop(t + 0.5);
    sparkleLfo.start(t + 0.05);
    sparkleLfo.stop(t + 0.5);
  }

  // ═══════════════════════════════════════════════════════════════════
  // CLEANUP
  // ═══════════════════════════════════════════════════════════════════

  destroy() {
    this.stopAmbient();
    if (this.ctx) {
      this.ctx.close();
      this.ctx = null;
    }
    this._initialized = false;
  }
}
