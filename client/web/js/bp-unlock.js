/**
 * ════════════════════════════════════════════════════════════════════════
 * FRONTLINE COMMANDO — BATTLE PASS UNLOCK ANIMATION
 * ════════════════════════════════════════════════════════════════════════
 * Premium tier unlock celebration with particle burst, reward reveal card,
 * rarity-specific glow effects, and screen flash overlay.
 *
 * Inspired by Fortnite / PUBG Mobile / CoD Mobile BP unlock flows.
 *
 * Usage:
 *   import { BPUnlockAnimation } from "./bp-unlock.js";
 *   const bpAnim = new BPUnlockAnimation();
 *   await bpAnim.play(tierNumber, rewardData);
 *   // rewardData: { name, icon, rarity, description }
 * ════════════════════════════════════════════════════════════════════════
 */

export class BPUnlockAnimation {
  constructor() {
    this._overlay = null;
    this._particles = [];
    this._frameId = null;
  }

  /**
   * Play the battle pass unlock celebration animation.
   * @param {number} tier - The BP tier number that was unlocked
   * @param {Object} reward - { name, icon, rarity, description }
   * @param {Object} [opts]
   * @param {number} [opts.duration=3000] - Total animation duration in ms
   * @returns {Promise<void>} Resolves when animation completes
   */
  play(tier, reward, opts = {}) {
    const { duration = 3000 } = opts;
    return new Promise((resolve) => {
      this._createOverlay(tier, reward);
      this._startParticles(reward.rarity || 'common');

      // Wait for the animation to play, then resolve
      setTimeout(() => {
        this._destroy();
        resolve();
      }, duration);
    });
  }

  _createOverlay(tier, reward) {
    // Remove existing overlay if any
    this._destroy();

    const rarity = reward.rarity || 'common';
    const rarityConfig = {
      common:    { label: 'COMMON',    color: '#9aa0b0', glow: 'rgba(154,160,176,0.3)' },
      uncommon:  { label: 'UNCOMMON',  color: '#4caf7d', glow: 'rgba(76,175,125,0.3)' },
      rare:      { label: 'RARE',      color: '#4a9eff', glow: 'rgba(74,158,255,0.4)' },
      epic:      { label: 'EPIC',      color: '#a855f7', glow: 'rgba(168,85,247,0.5)' },
      legendary: { label: 'LEGENDARY', color: '#d4a844', glow: 'rgba(212,168,68,0.6)' },
      exotic:    { label: 'EXOTIC',    color: '#ff4477', glow: 'rgba(255,68,119,0.6)' },
      mythic:    { label: 'MYTHIC',    color: '#ff66ff', glow: 'rgba(255,102,255,0.7)' },
    };
    const rc = rarityConfig[rarity] || rarityConfig.common;

    // Create overlay
    this._overlay = document.createElement('div');
    this._overlay.id = 'bp-unlock-overlay';
    this._overlay.innerHTML = `
      <style>
        #bp-unlock-overlay {
          position: fixed; top: 0; left: 0; width: 100%; height: 100%;
          z-index: 600; display: flex; align-items: center; justify-content: center;
          background: rgba(0,0,0,0.75);
          backdrop-filter: blur(8px);
          -webkit-backdrop-filter: blur(8px);
          animation: bpFadeIn 0.3s ease-out forwards;
          pointer-events: none;
        }

        @keyframes bpFadeIn {
          from { opacity: 0; }
          to   { opacity: 1; }
        }

        @keyframes bpCardSlide {
          from { transform: translateY(60px) scale(0.8); opacity: 0; }
          to   { transform: translateY(0) scale(1); opacity: 1; }
        }

        @keyframes bpIconBurst {
          0%   { transform: scale(0.3); opacity: 0; }
          30%  { transform: scale(1.3); opacity: 1; }
          60%  { transform: scale(0.95); }
          100% { transform: scale(1); }
        }

        @keyframes bpParticleFloat {
          0%   { transform: translateY(0) scale(1); opacity: 1; }
          100% { transform: translateY(-200px) scale(0); opacity: 0; }
        }

        @keyframes bpTierPulse {
          0%, 100% { text-shadow: 0 0 20px currentColor; }
          50% { text-shadow: 0 0 40px currentColor, 0 0 60px currentColor; }
        }

        @keyframes bpScreenFlash {
          0%   { opacity: 0.6; }
          100% { opacity: 0; }
        }

        .bp-unlock-card {
          position: relative;
          width: 360px;
          padding: 40px 32px 32px;
          background: rgba(14,18,28,0.9);
          backdrop-filter: blur(20px);
          -webkit-backdrop-filter: blur(20px);
          border: 1px solid ${rc.color}40;
          border-radius: 16px;
          text-align: center;
          animation: bpCardSlide 0.5s cubic-bezier(0.34, 1.56, 0.64, 1) forwards;
          box-shadow: 0 20px 60px rgba(0,0,0,0.5), 0 0 30px ${rc.glow};
          overflow: hidden;
        }

        .bp-unlock-card::before {
          content: '';
          position: absolute; top: 0; left: 0; width: 100%; height: 3px;
          background: linear-gradient(90deg, transparent, ${rc.color}, transparent);
        }

        .bp-unlock-tier {
          font-family: 'Orbitron', monospace;
          font-size: 12px;
          letter-spacing: 3px;
          color: ${rc.color};
          margin-bottom: 4px;
          animation: bpTierPulse 1.5s ease-in-out infinite;
        }

        .bp-unlock-tier .tier-num {
          font-size: 36px;
          display: block;
          margin: 4px 0;
        }

        .bp-unlock-label {
          font-family: 'Share Tech Mono', monospace;
          font-size: 10px;
          letter-spacing: 3px;
          color: rgba(200,212,227,0.4);
          text-transform: uppercase;
          margin-bottom: 16px;
        }

        .bp-unlock-icon {
          font-size: 64px;
          margin: 12px auto;
          animation: bpIconBurst 0.8s cubic-bezier(0.34, 1.56, 0.64, 1) forwards;
          filter: drop-shadow(0 0 20px ${rc.glow});
          display: inline-block;
        }

        .bp-unlock-name {
          font-family: 'Orbitron', monospace;
          font-size: 16px;
          font-weight: 700;
          color: #ffffff;
          letter-spacing: 2px;
          margin: 8px 0 4px;
        }

        .bp-unlock-rarity {
          font-family: 'Share Tech Mono', monospace;
          font-size: 11px;
          letter-spacing: 2px;
          color: ${rc.color};
          text-transform: uppercase;
        }

        .bp-unlock-desc {
          font-size: 11px;
          color: rgba(200,212,227,0.5);
          margin-top: 8px;
          line-height: 1.4;
        }

        .bp-unlock-particles {
          position: absolute;
          top: 0; left: 0; width: 100%; height: 100%;
          pointer-events: none;
          overflow: hidden;
        }

        .bp-particle {
          position: absolute;
          border-radius: 50%;
          animation: bpParticleFloat 1.5s ease-out forwards;
          pointer-events: none;
        }

        .bp-screen-flash {
          position: fixed;
          top: 0; left: 0; width: 100%; height: 100%;
          pointer-events: none;
          z-index: 599;
          animation: bpScreenFlash 0.4s ease-out forwards;
        }
      </style>

      <div class="bp-screen-flash" style="background:${rc.color};"></div>

      <div class="bp-unlock-card" data-rarity="${rarity}">
        <div class="bp-unlock-tier">
          TIER <span class="tier-num">${tier}</span>
        </div>
        <div class="bp-unlock-label">UNLOCKED</div>
        <div class="bp-unlock-icon">${reward.icon || '🎖'}</div>
        <div class="bp-unlock-name">${reward.name || 'Reward'}</div>
        <div class="bp-unlock-rarity">${rc.label}</div>
        ${reward.description ? `<div class="bp-unlock-desc">${reward.description}</div>` : ''}
        <div class="bp-unlock-particles" id="bp-particles"></div>
      </div>
    `;

    document.body.appendChild(this._overlay);
  }

  _startParticles(rarity) {
    const container = this._overlay?.querySelector('#bp-particles');
    if (!container) return;

    const rarityColors = {
      common:    ['#9aa0b0', '#667788'],
      uncommon:  ['#4caf7d', '#2d8a5a', '#81c784'],
      rare:      ['#4a9eff', '#2a6fb8', '#90caf9'],
      epic:      ['#a855f7', '#7c3aed', '#c084fc'],
      legendary: ['#d4a844', '#b89330', '#ffd54f', '#ffffff'],
      exotic:    ['#ff4477', '#d81b60', '#ff80ab'],
      mythic:    ['#ff66ff', '#e040fb', '#ea80fc', '#ffffff'],
    };
    const colors = rarityColors[rarity] || rarityColors.common;

    // Spawn particles in bursts
    for (let burst = 0; burst < 3; burst++) {
      setTimeout(() => {
        if (!container) return;
        for (let i = 0; i < 12; i++) {
          const particle = document.createElement('div');
          particle.className = 'bp-particle';

          const size = 3 + Math.random() * 6;
          const color = colors[Math.floor(Math.random() * colors.length)];
          const x = 30 + Math.random() * 40; // % from left
          const delay = Math.random() * 0.5;
          const drift = (Math.random() - 0.5) * 80;

          particle.style.cssText = `
            width:${size}px; height:${size}px;
            background:${color};
            left:calc(${x}% + ${drift}px);
            bottom:40%;
            animation-delay:${delay}s;
            box-shadow: 0 0 6px ${color};
          `;

          container.appendChild(particle);

          // Clean up particle after animation
          setTimeout(() => particle.remove(), 2000 + delay * 1000);
        }
      }, burst * 200);
    }
  }

  _destroy() {
    if (this._overlay) {
      this._overlay.remove();
      this._overlay = null;
    }
    if (this._frameId) {
      cancelAnimationFrame(this._frameId);
      this._frameId = null;
    }
  }
}
