/**
 * ════════════════════════════════════════════════════════════════════════
 * FRONTLINE COMMANDO — 3D WEAPON PREVIEW (Arsenal)
 * ════════════════════════════════════════════════════════════════════════
 * CSS 3D rotating weapon card with mouse-tracking parallax tilt.
 * Adds a weapon showcase card with floating animation, depth-layered
 * stats, and rarity glow effects to the Arsenal detail panel.
 *
 * Usage:
 *   import { Weapon3D } from "./weapon-3d.js";
 *   const w3d = new Weapon3D();
 *   w3d.show(weaponData, containerEl);
 *   w3d.hide();
 * ════════════════════════════════════════════════════════════════════════
 */

export class Weapon3D {
  constructor() {
    this._card = null;
    this._frameId = null;
    this._mouseX = 0;
    this._mouseY = 0;
    this._currentRotX = 0;
    this._currentRotY = 0;
    this._targetRotX = 0;
    this._targetRotY = 0;
    this._floatPhase = 0;

    this._onMouseMove = this._onMouseMove.bind(this);
    this._animate = this._animate.bind(this);
  }

  /**
   * Create and show a 3D weapon card inside the given container.
   * @param {Object} weapon - Weapon data with name, type, stats, rarity, etc.
   * @param {HTMLElement} container - Element to render the card into
   */
  show(weapon, container) {
    if (!container) return;

    // Clean up any existing card
    this.hide();

    this._card = document.createElement('div');
    this._card.className = 'weapon-3d-container';
    this._card.innerHTML = this._buildHTML(weapon);

    container.appendChild(this._card);
    container.style.position = 'relative';

    // Start mouse tracking
    document.addEventListener('mousemove', this._onMouseMove);
    this._startAnimation();
  }

  /**
   * Remove the 3D card and stop tracking.
   */
  hide() {
    if (this._card) {
      this._card.remove();
      this._card = null;
    }
    document.removeEventListener('mousemove', this._onMouseMove);
    if (this._frameId) {
      cancelAnimationFrame(this._frameId);
      this._frameId = null;
    }
  }

  _onMouseMove(e) {
    if (!this._card) return;
    const rect = this._card.getBoundingClientRect();
    const centerX = rect.left + rect.width / 2;
    const centerY = rect.top + rect.height / 2;

    // Normalize mouse position relative to card center (-1 to 1)
    this._mouseX = (e.clientX - centerX) / (rect.width / 2);
    this._mouseY = (e.clientY - centerY) / (rect.height / 2);

    // Target rotation: max ±15 degrees
    this._targetRotY = this._mouseX * 15;
    this._targetRotX = -this._mouseY * 15;
  }

  _startAnimation() {
    const animate = () => {
      this._animate();
      this._frameId = requestAnimationFrame(animate);
    };
    animate();
  }

  _animate() {
    if (!this._card) return;

    // Smooth interpolation (lerp) for fluid rotation feel
    this._currentRotX += (this._targetRotX - this._currentRotX) * 0.08;
    this._currentRotY += (this._targetRotY - this._currentRotY) * 0.08;

    // Floating animation
    this._floatPhase += 0.02;
    const floatY = Math.sin(this._floatPhase) * 4;

    // Apply transform to the inner card
    const inner = this._card.querySelector('.weapon-3d-inner');
    if (inner) {
      inner.style.transform = `
        perspective(800px)
        rotateX(${this._currentRotX}deg)
        rotateY(${this._currentRotY}deg)
        translateY(${floatY}px)
      `;
    }

    // Dynamic highlight reflection based on mouse position
    const reflection = this._card.querySelector('.weapon-3d-reflection');
    if (reflection) {
      const rx = 50 + this._mouseX * 30;
      const ry = 50 + this._mouseY * 30;
      reflection.style.background = `
        radial-gradient(
          circle at ${rx}% ${ry}%,
          rgba(255,255,255,0.06) 0%,
          transparent 60%
        )
      `;
    }

    // Glow intensity follows mouse proximity to center
    const glow = this._card.querySelector('.weapon-3d-glow');
    if (glow) {
      const dist = Math.sqrt(this._mouseX * this._mouseX + this._mouseY * this._mouseY);
      const intensity = Math.max(0.3, 1 - dist * 0.3);
      glow.style.opacity = intensity;
    }
  }

  _buildHTML(weapon) {
    const name = weapon.name || weapon.id || 'Unknown';
    const type = weapon.type || 'assault_rifle';
    const rarity = weapon.rarity || 'common';
    const damage = weapon.damage || 0;
    const range = weapon.range || 0;
    const accuracy = weapon.accuracy || 0;
    const fireRate = weapon.fire_rate || weapon.fireRate || 600;
    const magSize = weapon.mag_size || weapon.magSize || 30;
    const icon = this._weaponIcon(type);

    // Rarity configuration
    const rarityConfig = {
      common:    { label: 'COMMON',    color: '#9aa0b0', glow: 'rgba(154,160,176,0.15)' },
      uncommon:  { label: 'UNCOMMON',  color: '#4caf7d', glow: 'rgba(76,175,125,0.2)' },
      rare:      { label: 'RARE',      color: '#4a9eff', glow: 'rgba(74,158,255,0.25)' },
      epic:      { label: 'EPIC',      color: '#a855f7', glow: 'rgba(168,85,247,0.3)' },
      legendary: { label: 'LEGENDARY', color: '#d4a844', glow: 'rgba(212,168,68,0.35)' },
      exotic:    { label: 'EXOTIC',    color: '#ff4477', glow: 'rgba(255,68,119,0.4)' },
      mythic:    { label: 'MYTHIC',    color: '#ff66ff', glow: 'rgba(255,102,255,0.4)' },
    };
    const rc = rarityConfig[rarity] || rarityConfig.common;

    // Ratings (1-5 laser bars)
    const dmgRating = Math.min(5, Math.ceil(damage / 20));
    const rangeRating = Math.min(5, Math.ceil(range / 80));
    const accRating = Math.min(5, Math.ceil(accuracy * 5));
    const rpmRating = Math.min(5, Math.ceil(fireRate / 200));
    const dangerRating = Math.min(5, Math.ceil((damage / 30 + accuracy * 3) / 2));

    const bar = (val) => '█'.repeat(val) + '░'.repeat(5 - val);

    return `
      <div class="weapon-3d-inner" data-rarity="${rarity}" style="--rarity-color:${rc.color};--rarity-glow:${rc.glow};">
        <!-- Glass background -->
        <div class="weapon-3d-bg"></div>

        <!-- Rarity glow -->
        <div class="weapon-3d-glow" style="background:${rc.glow};"></div>

        <!-- Dynamic reflection -->
        <div class="weapon-3d-reflection"></div>

        <!-- Weapon icon (3D layer) -->
        <div class="weapon-3d-icon parallax-deep" style="font-size:72px;">${icon}</div>

        <!-- Weapon name & type -->
        <div class="weapon-3d-header">
          <div class="weapon-3d-name" style="color:${rc.color};">${name}</div>
          <div class="weapon-3d-type">${type.replace(/_/g, ' ').toUpperCase()}</div>
          <div class="weapon-3d-rarity" style="color:${rc.color};">${rc.label}</div>
        </div>

        <!-- Stats grid -->
        <div class="weapon-3d-stats">
          <div class="ws-row">
            <span class="ws-label">DMG</span>
            <span class="ws-bars" style="color:${damage > 50 ? '#e0563a' : '#4a9eff'};">${bar(dmgRating)}</span>
            <span class="ws-val">${damage}</span>
          </div>
          <div class="ws-row">
            <span class="ws-label">RNG</span>
            <span class="ws-bars" style="color:${range > 200 ? '#e0563a' : '#4a9eff'};">${bar(rangeRating)}</span>
            <span class="ws-val">${range}m</span>
          </div>
          <div class="ws-row">
            <span class="ws-label">ACC</span>
            <span class="ws-bars" style="color:${accuracy > 0.7 ? '#4caf7d' : '#4a9eff'};">${bar(accRating)}</span>
            <span class="ws-val">${Math.round(accuracy * 100)}%</span>
          </div>
          <div class="ws-row">
            <span class="ws-label">RPM</span>
            <span class="ws-bars" style="color:${fireRate > 700 ? '#e0563a' : '#4a9eff'};">${bar(rpmRating)}</span>
            <span class="ws-val">${fireRate}</span>
          </div>
          <div class="ws-row">
            <span class="ws-label">MAG</span>
            <span class="ws-bars" style="color:#d4a844;">${bar(Math.min(5, Math.ceil(magSize / 10)))}</span>
            <span class="ws-val">${magSize}</span>
          </div>
        </div>

        <!-- Danger rating -->
        <div class="weapon-3d-danger" style="color:${dangerRating >= 4 ? '#e03a3a' : dangerRating >= 3 ? '#d4a844' : '#4caf7d'};">
          ⚠ DANGER RATING: ${'★'.repeat(dangerRating)}${'☆'.repeat(5 - dangerRating)}
        </div>

        <!-- Stats footer -->
        <div class="weapon-3d-footer">
          <span class="wf-label">AR$ENAL REF: ${name.toUpperCase().replace(/ /g, '_')}</span>
          <span class="wf-cal">CAL: ${type === 'sniper' ? '7.62×51mm' : type === 'pistol' ? '9×19mm' : '5.56×45mm'}</span>
        </div>
      </div>
    `;
  }

  _weaponIcon(type) {
    const icons = {
      pistol: '🔫', smg: '🔫', assault_rifle: '🔫', shotgun: '💥',
      sniper: '🎯', rpg: '🚀', lmg: '⚙️', dmr: '🎯',
      melee: '🔪', launcher: '🚀', special: '⚡',
      laser: '🔦', cryo: '❄️', incin: '🔥', burst: '💢', zap: '⚡',
      premium: '👑',
    };
    return icons[type] || '🔫';
  }
}
