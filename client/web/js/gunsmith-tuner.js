/**
 * ════════════════════════════════════════════════════════════════════════
 * FRONTLINE COMMANDO — GUNSMITH TUNER
 * ════════════════════════════════════════════════════════════════════════
 * Weapon tuning system with stat trade-off sliders: ADS speed vs recoil,
 * bullet velocity vs damage range, and handling vs stability.
 * Real-time stat delta preview showing before/after changes.
 *
 * Inspired by Call of Duty: Mobile Gunsmith system.
 * ════════════════════════════════════════════════════════════════════════
 */

export class GunsmithTuner {
  constructor(api) {
    this.api = api;
    this._currentInvId = null;
    this._currentItemId = null;
    this._tuningState = { ads_speed: 50, recoil_control: 50, bullet_velocity: 50, handling: 50 };
    this._onChange = null;
  }

  /**
   * Open the tuner for a specific weapon.
   * @param {number} invId - Inventory ID
   * @param {string} itemId - Weapon preset ID
   * @param {Object} [baseStats] - Base weapon stats
   * @param {Function} [onChange] - Called when tuning changes
   */
  async open(invId, itemId, baseStats, onChange) {
    this._currentInvId = invId;
    this._currentItemId = itemId;
    this._onChange = onChange;

    // Load current tuning if exists
    try {
      const data = await this.api.request("GET", `/attachments/weapon?inventory_id=${invId}`);
      // Try to load saved tuning
      this._render(baseStats || {});
    } catch {
      this._render(baseStats || {});
    }
  }

  /**
   * Apply current tuning and save to server.
   */
  async apply() {
    if (!this._currentInvId) return { success: false };
    try {
      const result = await this.api.request("POST", "/attachments/tune", {
        json: {
          inventory_id: this._currentInvId,
          tuning: this._tuningState,
        }
      });
      return result;
    } catch {
      return { success: false };
    }
  }

  _render(baseStats) {
    const container = document.getElementById("tuning-panel");
    if (!container) return;

    const t = this._tuningState;

    // Compute stat deltas based on tuning sliders
    const computeDeltas = () => {
      // Sliders are 0-100. 50 = baseline.
      const adsDelta = Math.round((t.ads_speed - 50) * 0.6); // + = slower ADS (bad)
      const recoilDelta = Math.round((t.recoil_control - 50) * 0.5); // + = less recoil (good)
      const velDelta = Math.round((t.bullet_velocity - 50) * 0.4); // + = faster bullets
      const handlingDelta = Math.round((t.handling - 50) * 0.5); // + = better handling

      // Trade-offs: pushing one slider affects others
      const adsRecoilTradeoff = Math.round((t.ads_speed - 50) * -0.3); // Faster ADS = more recoil
      const velRangeTradeoff = Math.round((t.bullet_velocity - 50) * -0.25); // Higher velocity = less range

      return {
        ads_speed_ms: adsDelta,
        recoil_pct: recoilDelta + adsRecoilTradeoff,
        bullet_velocity_pct: velDelta,
        damage_range_pct: velRangeTradeoff,
        handling_pct: handlingDelta,
        sprint_to_fire_ms: Math.round((t.handling - 50) * 0.3),
      };
    };

    const deltas = computeDeltas();

    const slider = (id, label, value, color, icon) => `
      <div class="tuner-slider-row">
        <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:4px;">
          <span class="tuner-label">${icon} ${label}</span>
          <span class="tuner-value" id="tuner-val-${id}">${value}%</span>
        </div>
        <div class="tuner-slider-container">
          <input type="range" class="tuner-slider" id="tuner-${id}" min="0" max="100" value="${value}"
            style="width:100%;height:4px;-webkit-appearance:none;appearance:none;background:linear-gradient(90deg,rgba(224,86,58,0.3),${color},rgba(74,158,255,0.3));border-radius:2px;outline:none;">
        </div>
        <div style="display:flex;justify-content:space-between;font-size:8px;color:var(--text-dim);">
          <span>Min</span>
          <span>Default</span>
          <span>Max</span>
        </div>
      </div>
    `;

    const statRow = (label, value, delta, suffix, higherBetter) => {
      const cls = delta > 0 ? 'stat-green' : delta < 0 ? 'stat-red' : '';
      const sign = delta > 0 ? '+' : '';
      return `
      <div class="tuner-stat-row" style="display:flex;justify-content:space-between;align-items:center;padding:6px 0;border-bottom:1px solid rgba(255,255,255,0.03);">
        <span style="font-size:11px;color:var(--text-dim);">${label}</span>
        <div style="display:flex;align-items:center;gap:8px;">
          <span style="font-family:'Share Tech Mono',monospace;font-size:13px;color:var(--text-bright);">${value}${suffix}</span>
          <span class="tuner-delta ${cls}" style="font-family:'Share Tech Mono',monospace;font-size:11px;min-width:50px;text-align:right;color:${cls === 'stat-green' ? 'var(--green)' : cls === 'stat-red' ? 'var(--red)' : 'var(--text-dim)'};">${delta !== 0 ? `${sign}${delta}${suffix}` : '—'}</span>
        </div>
      </div>`;
    };

    const html = `
    <div class="tuner-container">
      <div style="font-family:'Orbitron',monospace;font-size:12px;letter-spacing:2px;color:var(--accent);margin-bottom:12px;">⚙️ WEAPON TUNING</div>
      <div style="font-size:10px;color:var(--text-dim);margin-bottom:16px;">Fine-tune your weapon's performance. Every adjustment has trade-offs.</div>

      <div style="display:grid;grid-template-columns:1fr 1fr;gap:16px;">

        <!-- Left: Sliders -->
        <div style="background:rgba(0,0,0,0.3);border:1px solid rgba(255,255,255,0.04);border-radius:8px;padding:16px;">
          ${slider('ads_speed', 'ADS SPEED', t.ads_speed, '#4a9eff', '🎯')}
          ${slider('recoil_control', 'RECOIL CONTROL', t.recoil_control, '#4caf7d', '🎯')}
          ${slider('bullet_velocity', 'BULLET VELOCITY', t.bullet_velocity, '#ffd700', '⚡')}
          ${slider('handling', 'HANDLING', t.handling, '#a855f7', '🔄')}
        </div>

        <!-- Right: Stat Delta Preview -->
        <div style="background:rgba(0,0,0,0.3);border:1px solid rgba(255,255,255,0.04);border-radius:8px;padding:16px;">
          <div style="font-family:'Orbitron',monospace;font-size:10px;letter-spacing:2px;color:var(--text-dim);margin-bottom:8px;">STAT DELTA</div>
          ${statRow('ADS Speed', (baseStats.ads_speed_ms || 300), deltas.ads_speed_ms, 'ms', false)}
          ${statRow('Recoil', (baseStats.recoil_pct || 100), deltas.recoil_pct, '%', true)}
          ${statRow('Bullet Velocity', (baseStats.bullet_velocity || 800), deltas.bullet_velocity_pct, '%', true)}
          ${statRow('Damage Range', (baseStats.range || 150), deltas.damage_range_pct, '%', true)}
          ${statRow('Handling', (baseStats.handling_pct || 100), deltas.handling_pct, '%', true)}
          ${statRow('Sprint-to-Fire', (baseStats.sprint_to_fire_ms || 200), deltas.sprint_to_fire_ms, 'ms', false)}
          <div style="margin-top:12px;padding-top:12px;border-top:1px solid rgba(255,255,255,0.04);">
            <div style="font-size:9px;color:var(--text-dim);">Green = buff &nbsp; Red = nerf &nbsp; — = no change</div>
          </div>
        </div>
      </div>

      <!-- Meta info -->
      <div style="margin-top:12px;text-align:center;font-size:10px;color:var(--text-dim);">
        ⚠ Tuning applies per-weapon and persists between deployments.
      </div>
    </div>`;

    container.innerHTML = html;

    // Bind slider events
    ['ads_speed', 'recoil_control', 'bullet_velocity', 'handling'].forEach(id => {
      const slider = document.getElementById(`tuner-${id}`);
      if (!slider) return;
      slider.addEventListener('input', (e) => {
        this._tuningState[id] = parseInt(e.target.value);
        const valEl = document.getElementById(`tuner-val-${id}`);
        if (valEl) valEl.textContent = `${e.target.value}%`;
        // Re-render stat deltas (update in-place)
        this._updateDeltas();
        if (this._onChange) this._onChange(this._tuningState);
      });
    });

    // Add CSS for tuner if not already present
    this._ensureStyles();
  }

  _updateDeltas() {
    // We re-render the stat delta section quickly
    const container = document.getElementById("tuning-panel");
    if (!container) return;
    // Trigger a re-render of just the stat section
    // For now, re-render the whole thing
    this._render({});
  }

  _ensureStyles() {
    if (document.getElementById('gunsmith-tuner-styles')) return;
    const style = document.createElement('style');
    style.id = 'gunsmith-tuner-styles';
    style.textContent = `
      .tuner-slider-row { margin-bottom: 14px; }
      .tuner-label { font-family: 'Share Tech Mono', monospace; font-size: 10px; letter-spacing: 1px; color: var(--text-dim); }
      .tuner-value { font-family: 'Orbitron', monospace; font-size: 12px; color: var(--text-bright); }
      .tuner-slider::-webkit-slider-thumb {
        -webkit-appearance: none; width: 16px; height: 16px;
        border-radius: 50%; background: var(--text-bright);
        border: 2px solid var(--bg-panel); cursor: pointer;
        box-shadow: 0 2px 8px rgba(0,0,0,0.3);
        transition: all 0.15s;
      }
      .tuner-slider::-webkit-slider-thumb:hover { transform: scale(1.2); }
      .tuner-slider::-moz-range-thumb { width: 16px; height: 16px; border-radius: 50%; background: var(--text-bright); border: 2px solid var(--bg-panel); cursor: pointer; }
      .tuner-delta { font-weight: 600; }
      .tuner-stat-row:hover { background: rgba(255,255,255,0.02); }
    `;
    document.head.appendChild(style);
  }

  close() {
    this._currentInvId = null;
    this._currentItemId = null;
    this._onChange = null;
    const container = document.getElementById("tuning-panel");
    if (container) container.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">Select a weapon then tune its performance.</div>';
  }
}
