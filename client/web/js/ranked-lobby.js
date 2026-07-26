/**
 * ════════════════════════════════════════════════════════════════════════
 * FRONTLINE COMMANDO — RANKED SEASON LOBBY
 * ════════════════════════════════════════════════════════════════════════
 * Animated tier progression from Bronze → Legend, placement match tracker,
 * SR gain/loss predictions, and seasonal rewards display.
 *
 * Inspired by Call of Duty: Mobile Ranked Series and Apex Legends Mobile.
 * ════════════════════════════════════════════════════════════════════════
 */

export class RankedLobby {
  constructor(api) {
    this.api = api;
    this._data = null;
    this._animFrame = null;
  }

  /**
   * Fetch ranked status and render the lobby.
   */
  async refresh() {
    try {
      const data = await this.api.request("GET", "/ranked/status");
      if (!data) return;
      this._data = data;
      this._render();
    } catch {
      const container = document.getElementById("ranked-content");
      if (container) {
        container.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">Ranked status unavailable. Deploy to begin your season.</div>';
      }
    }
  }

  _render() {
    const container = document.getElementById("ranked-content");
    if (!container || !this._data) return;

    const d = this._data;
    const activeSeason = d.active_season || {};
    const player = d.player || {};
    const tier = player.tier_label || "UNRANKED";
    const sr = player.sr || 0;
    const peakSR = player.peak_sr || 0;
    const winRate = player.win_rate || 0;
    const tierIndex = d.tier_index || 0; // 0-8
    const placement = d.placement || {};

    // Build tier ladder
    const tiers = [
      { label: "BRONZE", icon: "🥉", minSR: 0, color: "#cd7f32" },
      { label: "SILVER", icon: "🥈", minSR: 1000, color: "#c0c0c0" },
      { label: "GOLD", icon: "🥇", minSR: 2000, color: "#ffd700" },
      { label: "PLATINUM", icon: "🏅", minSR: 3000, color: "#e5e4e2" },
      { label: "DIAMOND", icon: "💎", minSR: 3500, color: "#4a9eff" },
      { label: "MASTERS", icon: "⭐", minSR: 4000, color: "#a855f7" },
      { label: "GRANDMASTER", icon: "👑", minSR: 4500, color: "#ff4477" },
      { label: "LEGEND", icon: "🔥", minSR: 5000, color: "#ff6600" },
    ];

    // Determine which tier the player is in
    const currentTierIndex = Math.min(tiers.length - 1, Math.max(0, sr >= 5000 ? 7 : sr >= 4500 ? 6 : sr >= 4000 ? 5 : sr >= 3500 ? 4 : sr >= 3000 ? 3 : sr >= 2000 ? 2 : sr >= 1000 ? 1 : 0));
    const nextTierIndex = Math.min(tiers.length - 1, currentTierIndex + 1);

    // SR progress within current tier
    const currentTierMinSR = tiers[currentTierIndex].minSR;
    const nextTierMinSR = nextTierIndex >= 0 && nextTierIndex < tiers.length ? tiers[nextTierIndex].minSR : 5500;
    const srInTier = sr - currentTierMinSR;
    const tierRange = nextTierMinSR - currentTierMinSR;
    const srProgress = tierRange > 0 ? Math.min(1, srInTier / tierRange) : 1;

    // Build estimated SR change display
    const estWin = d.estimated_sr?.win || 0;
    const estLoss = d.estimated_sr?.loss || 0;

    // Placement progress
    const placementPlayed = placement.placement_matches_played || 0;
    const placementRequired = placement.placement_matches_required || 5;
    const placementPct = placementRequired > 0 ? Math.min(100, (placementPlayed / placementRequired) * 100) : 100;

    let html = `
    <div class="panel-header">
      <h2>🔥 Ranked — ${activeSeason.name || "Competitive"}</h2>
      <div class="subtitle">${activeSeason.start_date ? `Season active until ${new Date(activeSeason.end_date).toLocaleDateString()}` : "Compete. Climb. Conquer."}</div>
    </div>

    <div style="display:grid;grid-template-columns:1fr 1fr;gap:16px;">

      <!-- Left: Tier Progression Ladder -->
      <div class="ranked-ladder" style="background:rgba(20,26,38,0.7);backdrop-filter:blur(6px);border:1px solid rgba(255,255,255,0.06);border-radius:12px;padding:20px;">
        <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px;">
          <span style="font-family:'Orbitron',monospace;font-size:12px;letter-spacing:2px;color:var(--text-dim);">CURRENT TIER</span>
          <span style="font-family:'Orbitron',monospace;font-size:20px;font-weight:700;color:${tiers[currentTierIndex].color};">${tier}</span>
        </div>

        <!-- SR Progress Bar -->
        <div style="margin-bottom:16px;">
          <div style="display:flex;justify-content:space-between;font-size:11px;color:var(--text-dim);font-family:'Share Tech Mono',monospace;margin-bottom:4px;">
            <span>${sr} SR</span>
            <span>${nextTierMinSR === 5500 ? "MAX" : nextTierMinSR + " SR"}</span>
          </div>
          <div style="height:8px;background:rgba(0,0,0,0.4);border-radius:4px;overflow:hidden;">
            <div class="sr-progress-fill" style="height:100%;width:${srProgress * 100}%;background:linear-gradient(90deg,${tiers[currentTierIndex].color},${tiers[nextTierIndex]?.color || '#ff6600'});border-radius:4px;transition:width 0.5s;"></div>
          </div>
        </div>

        <!-- Tier Ladder -->
        <div class="tier-ladder" style="display:flex;flex-direction:column;gap:4px;">
          ${[...tiers].reverse().map((t, i) => {
            const idx = tiers.length - 1 - i;
            const isCurrent = idx === currentTierIndex;
            const isUnlocked = idx <= currentTierIndex;
            const pct = idx === currentTierIndex ? srProgress : isUnlocked ? 1 : 0;
            return `
            <div class="tier-row" style="display:flex;align-items:center;gap:12px;padding:8px 12px;border-radius:6px;background:${isCurrent ? 'rgba(255,255,255,0.05)' : 'transparent'};border:1px solid ${isCurrent ? 'rgba(255,255,255,0.1)' : 'transparent'};transition:all 0.3s;">
              <span style="font-size:20px;width:32px;text-align:center;">${t.icon}</span>
              <div style="flex:1;">
                <span style="font-family:'Orbitron',monospace;font-size:11px;letter-spacing:1px;color:${isCurrent ? t.color : 'rgba(200,212,227,0.4)'};">${t.label}</span>
                <div style="height:3px;background:rgba(0,0,0,0.3);border-radius:2px;margin-top:4px;overflow:hidden;">
                  <div style="height:100%;width:${pct * 100}%;background:${t.color};border-radius:2px;transition:width 0.5s;"></div>
                </div>
              </div>
              <span style="font-family:'Share Tech Mono',monospace;font-size:10px;color:var(--text-dim);">${t.minSR}+</span>
            </div>
            `;
          }).join('')}
        </div>

        <!-- Peak SR display -->
        <div style="margin-top:12px;padding-top:12px;border-top:1px solid rgba(255,255,255,0.04);text-align:center;">
          <span style="font-family:'Share Tech Mono',monospace;font-size:11px;color:var(--gold);">🏆 Peak SR: ${peakSR}</span>
        </div>
      </div>

      <!-- Right: Stats & Season Info -->
      <div style="display:flex;flex-direction:column;gap:12px;">
        <!-- Stats Card -->
        <div style="background:rgba(20,26,38,0.7);backdrop-filter:blur(6px);border:1px solid rgba(255,255,255,0.06);border-radius:12px;padding:20px;">
          <div style="font-family:'Orbitron',monospace;font-size:11px;letter-spacing:2px;color:var(--text-dim);margin-bottom:12px;">SEASON STATS</div>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:10px;">
            <div class="ranked-stat"><span class="rs-val stat-gold">${player.wins || 0}</span><span class="rs-label">WINS</span></div>
            <div class="ranked-stat"><span class="rs-val stat-red">${player.losses || 0}</span><span class="rs-label">LOSSES</span></div>
            <div class="ranked-stat"><span class="rs-val stat-cyan">${(player.win_rate || 0).toFixed(1)}%</span><span class="rs-label">WIN RATE</span></div>
            <div class="ranked-stat"><span class="rs-val stat-green">${player.win_streak || 0}</span><span class="rs-label">STREAK</span></div>
            <div class="ranked-stat"><span class="rs-val">${player.matches_played || 0}</span><span class="rs-label">MATCHES</span></div>
            <div class="ranked-stat"><span class="rs-val stat-gold">${player.best_win_streak || 0}</span><span class="rs-label">BEST STREAK</span></div>
          </div>
        </div>

        <!-- Placement Progress -->
        ${!placement.complete ? `
        <div style="background:rgba(20,26,38,0.7);backdrop-filter:blur(6px);border:1px solid rgba(255,255,255,0.06);border-radius:12px;padding:20px;">
          <div style="font-family:'Orbitron',monospace;font-size:11px;letter-spacing:2px;color:var(--cyan);margin-bottom:10px;">🎯 PLACEMENT MATCHES</div>
          <div style="display:flex;justify-content:space-between;font-size:11px;color:var(--text-dim);font-family:'Share Tech Mono',monospace;margin-bottom:4px;">
            <span>${placementPlayed} / ${placementRequired} completed</span>
            <span>${placementPct.toFixed(0)}%</span>
          </div>
          <div style="height:6px;background:rgba(0,0,0,0.4);border-radius:3px;overflow:hidden;">
            <div style="height:100%;width:${placementPct}%;background:linear-gradient(90deg,var(--cyan),var(--gold));border-radius:3px;transition:width 0.5s;"></div>
          </div>
          <div style="margin-top:8px;font-size:11px;color:var(--text-dim);">
            ${placement.remaining > 0 ? `${placement.remaining} more matches to determine your rank` : 'Placement complete!'}
          </div>
        </div>` : ''}

        <!-- Estimated SR Change -->
        <div style="background:rgba(20,26,38,0.7);backdrop-filter:blur(6px);border:1px solid rgba(255,255,255,0.06);border-radius:12px;padding:20px;">
          <div style="font-family:'Orbitron',monospace;font-size:11px;letter-spacing:2px;color:var(--text-dim);margin-bottom:10px;">ESTIMATED SR CHANGE</div>
          <div style="display:flex;gap:16px;justify-content:center;">
            <div style="text-align:center;padding:10px 20px;background:rgba(76,175,125,0.1);border:1px solid rgba(76,175,125,0.2);border-radius:8px;">
              <div style="font-family:'Orbitron',monospace;font-size:24px;font-weight:700;color:var(--green);">+${estWin}</div>
              <div style="font-size:10px;color:var(--text-dim);letter-spacing:1px;">WIN</div>
            </div>
            <div style="display:flex;align-items:center;font-size:20px;color:var(--text-dim);">VS</div>
            <div style="text-align:center;padding:10px 20px;background:rgba(224,58,58,0.1);border:1px solid rgba(224,58,58,0.2);border-radius:8px;">
              <div style="font-family:'Orbitron',monospace;font-size:24px;font-weight:700;color:var(--red);">${estLoss < 0 ? '' : '-'}${Math.abs(estLoss)}</div>
              <div style="font-size:10px;color:var(--text-dim);letter-spacing:1px;">LOSS</div>
            </div>
          </div>
        </div>

        <!-- Season Rewards Preview -->
        <div style="background:rgba(20,26,38,0.7);backdrop-filter:blur(6px);border:1px solid rgba(255,255,255,0.06);border-radius:12px;padding:20px;">
          <div style="font-family:'Orbitron',monospace;font-size:11px;letter-spacing:2px;color:var(--gold);margin-bottom:10px;">🎁 SEASON REWARDS</div>
          <div class="reward-grid" style="display:grid;grid-template-columns:repeat(auto-fill,minmax(100px,1fr));gap:6px;">
            ${tiers.map(t => {
              const earned = tiers.indexOf(t) <= currentTierIndex;
              return `
              <div style="padding:8px;text-align:center;background:${earned ? 'rgba(255,255,255,0.05)' : 'rgba(0,0,0,0.2)'};border:1px solid ${earned ? t.color + '40' : 'rgba(255,255,255,0.04)'};border-radius:6px;opacity:${earned ? 1 : 0.4};">
                <div style="font-size:18px;">${t.icon}</div>
                <div style="font-family:'Share Tech Mono',monospace;font-size:8px;color:${earned ? t.color : 'var(--text-dim)'};margin-top:4px;">${t.label}</div>
                <div style="font-size:10px;color:${earned ? 'var(--green)' : 'var(--text-dim)'};">${earned ? '✓' : '🔒'}</div>
              </div>
              `;
            }).join('')}
          </div>
        </div>

        <!-- Season History Link -->
        <button class="btn btn-tactical" onclick="document.getElementById('ranked-content')?.dispatchEvent(new CustomEvent('show-history'))" style="width:100%;">
          📊 VIEW SEASON HISTORY
        </button>
      </div>
    </div>`;

    container.innerHTML = html;
  }

  destroy() {
    // Cleanup if needed
  }
}
