// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — ACHIEVEMENTS + DAILY LOGIN + CLAN WARS UI
// ═════════════════════════════════════════════════════════════════════
// Panel init/refresh functions for the 3 new feature systems.
// Imported by index.html alongside app.js.
// ═════════════════════════════════════════════════════════════════════

import { ApiClient, ApiError } from "./api.js";
import { refreshClanPanel } from "./social.js";

const api = window.__api || new ApiClient(window.FRONTLINE_API_URL || "/api");

const $ = (id) => document.getElementById(id);
const $$ = (sel) => document.querySelectorAll(sel);

// ─── Nav Item Creation ─────────────────────────────────────────────
// Adds the 3 new nav items to the sidebar. Called once after login.

export function initNewFeaturesNav() {
  const navSidebar = document.querySelector(".nav-sidebar");
  if (!navSidebar) return;

  // Avoid duplicates
  if (document.querySelector('.nav-item[data-panel="achievements"]')) return;

  const footer = navSidebar.querySelector(".nav-footer");
  const items = [
    { panel: "achievements", icon: "🏆", label: "Achievements" },
    { panel: "daily-login", icon: "📅", label: "Daily Login" },
    { panel: "clanwars", icon: "⚔️", label: "Clan Wars" },
    { panel: "zombie", icon: "🧟", label: "Zombies" },
  ];

  for (const item of items) {
    const navItem = document.createElement("div");
    navItem.className = "nav-item";
    navItem.setAttribute("data-panel", item.panel);
    navItem.innerHTML = `<span class="icon">${item.icon}</span><span>${item.label}</span>`;
    if (footer) {
      navSidebar.insertBefore(navItem, footer);
    } else {
      navSidebar.appendChild(navItem);
    }
  }
}

function log(msg, cls = "") {
  const el = $("console-log");
  if (!el) return;
  const line = document.createElement("div");
  line.className = `entry ${cls}`;
  line.textContent = `> ${msg}`;
  el.prepend(line);
  while (el.children.length > 50) el.removeChild(el.lastChild);
}

// ═════════════════════════════════════════════════════════════════════
// ACHIEVEMENTS PANEL
// ═════════════════════════════════════════════════════════════════════

let _achievementsPanelInited = false;

export function initAchievementsPanel() {
  if ($("panel-achievements")) return;
  const mainContent = document.querySelector(".main-content");
  if (!mainContent) return;

  const panel = document.createElement("div");
  panel.id = "panel-achievements";
  panel.className = "panel";
  panel.innerHTML = `
    <div class="panel-header">
      <h2>🏆 ACHIEVEMENTS</h2>
      <div class="subtitle">Battle honors, commendations &amp; career milestones</div>
    </div>
    <div style="display:flex;gap:12px;margin-bottom:16px;flex-wrap:wrap;">
      <div class="campaign-stat" style="flex:1;min-width:80px;">
        <span class="cs-value" id="ach-total">0</span>
        <span class="cs-label">Total</span>
      </div>
      <div class="campaign-stat" style="flex:1;min-width:80px;">
        <span class="cs-value" id="ach-unlocked" style="color:var(--gold);">0</span>
        <span class="cs-label">Unlocked</span>
      </div>
      <div class="campaign-stat" style="flex:1;min-width:80px;">
        <span class="cs-value" id="ach-pct" style="color:var(--cyan);">0%</span>
        <span class="cs-label">Complete</span>
      </div>
    </div>
    <div class="campaign-progress-bar">
      <div class="campaign-progress-fill" id="ach-progress-bar" style="width:0%;"></div>
    </div>
    <div class="tab-bar" id="ach-tabs">
      <span class="tab active" data-cat="all">All</span>
      <span class="tab" data-cat="combat">⚔️ Combat</span>
      <span class="tab" data-cat="progression">📈 Progress</span>
      <span class="tab" data-cat="social">🤝 Social</span>
      <span class="tab" data-cat="exploration">🗺️ Explore</span>
      <span class="tab" data-cat="special">✨ Special</span>
    </div>
    <div id="achievements-grid" class="weapon-grid" style="grid-template-columns:repeat(auto-fill,minmax(260px,1fr));"></div>
  `;
  mainContent.appendChild(panel);

  // Tab filtering
  const tabs = panel.querySelector("#ach-tabs");
  tabs.addEventListener("click", (e) => {
    const tab = e.target.closest(".tab");
    if (!tab) return;
    tabs.querySelectorAll(".tab").forEach(t => t.classList.remove("active"));
    tab.classList.add("active");
    renderAchievements(tab.dataset.cat);
  });
}

export async function renderAchievements(category = "all") {
  const grid = $("achievements-grid");
  if (!grid) return;

  try {
    const data = await api.getAchievementsMine();
    const achievements = data.achievements || [];
    const stats = data.stats || {};

    // Update stats
    $("ach-total").textContent = stats.total_achievements || 0;
    $("ach-unlocked").textContent = stats.unlocked || 0;
    const pct = (stats.percent_complete || 0).toFixed(1);
    $("ach-pct").textContent = `${pct}%`;
    $("ach-progress-bar").style.width = `${pct}%`;

    // Filter by category
    const filtered = category === "all"
      ? achievements
      : achievements.filter(a => a.category === category);

    // Rarity config
    const tierConfig = {
      bronze:    { color: "#cd7f32", icon: "🥉", label: "BRONZE" },
      silver:    { color: "#c0c0c0", icon: "🥈", label: "SILVER" },
      gold:      { color: "#d4a844", icon: "🥇", label: "GOLD" },
      platinum:  { color: "#e5e4e2", icon: "💎", label: "PLATINUM" },
      master:    { color: "#ff4477", icon: "🌟", label: "MASTER" },
    };

    if (filtered.length === 0) {
      grid.innerHTML = '<div style="grid-column:1/-1;text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No achievements in this category.</div>';
      return;
    }

    grid.innerHTML = filtered.map(a => {
      const tier = tierConfig[a.tier] || tierConfig.bronze;
      const pct = a.max_progress > 0 ? Math.min(100, Math.round((a.progress / a.max_progress) * 100)) : 0;
      const hiddenText = a.hidden && !a.unlocked ? "🔒 Hidden" : a.name;
      const rewardText = [];
      if (a.reward_coins > 0) rewardText.push(`🪙${a.reward_coins}`);
      if (a.reward_diamonds > 0) rewardText.push(`💎${a.reward_diamonds}`);
      if (a.reward_title) rewardText.push(`📛${a.reward_title}`);

      return `<div class="weapon-card" style="text-align:left;${a.unlocked ? 'border-color:' + tier.color + ';box-shadow:0 0 10px ' + tier.color + '44;' : ''}opacity:${a.hidden && !a.unlocked ? 0.5 : 1};">
        <div style="display:flex;align-items:center;gap:10px;margin-bottom:8px;">
          <span style="font-size:28px;">${a.icon || "🏅"}</span>
          <div style="flex:1;">
            <div style="font-size:13px;font-weight:700;color:var(--text-bright);letter-spacing:1px;">${hiddenText}</div>
            <div style="font-size:9px;color:${tier.color};text-transform:uppercase;letter-spacing:2px;font-weight:600;">${tier.icon} ${tier.label}</div>
          </div>
          ${a.unlocked ? '<span style="font-size:18px;">✅</span>' : ''}
        </div>
        <div style="font-size:10px;color:var(--text-dim);margin-bottom:6px;line-height:1.4;">${a.hidden && !a.unlocked ? 'Complete the requirements to reveal this achievement.' : a.description || ''}</div>
        ${!a.unlocked && !a.hidden ? `
          <div style="height:4px;background:var(--bg-primary);border-radius:2px;overflow:hidden;margin-bottom:4px;">
            <div style="height:100%;width:${pct}%;background:${tier.color};border-radius:2px;transition:width 0.5s;"></div>
          </div>
          <div style="font-size:9px;color:var(--text-dim);font-family:'Share Tech Mono',monospace;">${a.progress} / ${a.max_progress}</div>
        ` : ''}
        ${a.unlocked && rewardText.length > 0 ? `<div style="font-size:10px;color:var(--gold);margin-top:4px;">Rewards: ${rewardText.join(" · ")}</div>` : ''}
      </div>`;
    }).join("");
  } catch (e) {
    grid.innerHTML = '<div style="grid-column:1/-1;text-align:center;padding:40px;color:var(--red);font-size:13px;">Failed to load achievements.</div>';
  }
}

// ═════════════════════════════════════════════════════════════════════
// DAILY LOGIN CALENDAR PANEL
// ═════════════════════════════════════════════════════════════════════

export function initDailyLoginPanel() {
  if ($("panel-daily")) return;
  const mainContent = document.querySelector(".main-content");
  if (!mainContent) return;

  const panel = document.createElement("div");
  panel.id = "panel-daily";
  panel.className = "panel";
  panel.innerHTML = `
    <div class="panel-header">
      <h2>📅 DAILY LOGIN</h2>
      <div class="subtitle">Come back every day for escalating rewards</div>
    </div>
    <div style="display:flex;gap:12px;margin-bottom:16px;flex-wrap:wrap;">
      <div class="campaign-stat" style="flex:1;min-width:100px;">
        <span class="cs-value" id="daily-streak" style="color:var(--gold);">0</span>
        <span class="cs-label">Current Streak</span>
      </div>
      <div class="campaign-stat" style="flex:1;min-width:100px;">
        <span class="cs-value" id="daily-best" style="color:var(--cyan);">0</span>
        <span class="cs-label">Best Streak</span>
      </div>
      <div class="campaign-stat" style="flex:1;min-width:100px;">
        <span class="cs-value" id="daily-total">0</span>
        <span class="cs-label">Total Logins</span>
      </div>
      <div class="campaign-stat" style="flex:1;min-width:100px;">
        <span class="cs-value" id="daily-mult" style="color:var(--green);font-size:18px;">1.0×</span>
        <span class="cs-label">Streak Multiplier</span>
      </div>
    </div>
    <div style="text-align:center;margin-bottom:16px;">
      <button class="btn btn-gold" id="daily-claim-btn" style="font-size:16px;padding:14px 40px;">📦 CLAIM DAILY REWARD</button>
    </div>
    <div id="daily-reward-result" style="text-align:center;margin-bottom:16px;min-height:30px;"></div>
    <div id="daily-calendar" style="display:grid;grid-template-columns:repeat(10,1fr);gap:6px;"></div>
  `;
  mainContent.appendChild(panel);

  $("daily-claim-btn").addEventListener("click", async () => {
    const btn = $("daily-claim-btn");
    btn.disabled = true;
    btn.textContent = "CLAIMING...";
    try {
      const result = await api.claimDailyReward();
      if (result.claimed) {
        $("daily-reward-result").innerHTML = `<div style="color:var(--green);font-size:14px;padding:8px;background:rgba(76,175,125,0.1);border:1px solid rgba(76,175,125,0.3);border-radius:var(--radius-sm);">
          ✅ Claimed! ${result.base_reward ? `🪙+${result.base_reward.coins}` : ''}${result.premium_reward ? ` 💎+${result.premium_reward.diamonds}` : ''}
        </div>`;
        log("Daily reward claimed!", "ok");
        await refreshDailyLogin();
        if (window.refreshProfile) await window.refreshProfile();
      }
    } catch (err) {
      $("daily-reward-result").innerHTML = `<div style="color:var(--red);font-size:12px;">${err.message || "Already claimed today"}</div>`;
    }
    btn.disabled = false;
    btn.textContent = "📦 CLAIM DAILY REWARD";
  });
}

export async function refreshDailyLogin() {
  try {
    const data = await api.getDailyStatus();
    if (!data) return;

    $("daily-streak").textContent = data.current_streak || 0;
    $("daily-best").textContent = data.best_streak || 0;
    $("daily-total").textContent = data.total_logins || 0;
    $("daily-mult").textContent = `${(data.streak_multiplier || 1).toFixed(1)}×`;

    const calendar = data.calendar || [];
    const calGrid = $("daily-calendar");
    calGrid.innerHTML = calendar.map(entry => {
      const isClaimed = entry.claimed;
      const isToday = entry.day === data.calendar_day && !isClaimed;
      const hasSpecial = entry.special ? true : false;
      let bg = "var(--bg-card)";
      let border = "var(--border)";
      let glow = "";
      if (isClaimed) { bg = "rgba(76,175,125,0.1)"; border = "var(--green)"; }
      if (isToday) { bg = "rgba(212,168,68,0.1)"; border = "var(--gold)"; glow = "0 0 8px var(--gold-glow)"; }

      let label = `Day ${entry.day}`;
      if (entry.coins > 0) label += `<br><span style="color:var(--gold);font-size:10px;">🪙${entry.coins}</span>`;
      if (entry.diamonds > 0) label += `<br><span style="color:var(--cyan);font-size:10px;">💎${entry.diamonds}</span>`;
      if (hasSpecial && isToday) label += `<br><span style="color:var(--purple);font-size:8px;">🎁 SPECIAL</span>`;

      return `<div style="background:${bg};border:1px solid ${border};border-radius:var(--radius-sm);padding:8px 4px;text-align:center;font-size:10px;box-shadow:${glow};">
        <div style="font-weight:700;color:var(--text-bright);margin-bottom:2px;">${entry.day}</div>
        ${label}
        ${isClaimed ? '<div style="font-size:12px;margin-top:2px;">✅</div>' : ''}
      </div>`;
    }).join("");

    // Enable/disable claim button
    const btn = $("daily-claim-btn");
    if (btn) btn.disabled = !data.can_claim;
  } catch { /* daily not available */ }
}

// ═════════════════════════════════════════════════════════════════════
// ZOMBIE SURVIVAL PANEL
// ═════════════════════════════════════════════════════════════════════

export function initZombiePanel() {
  if ($("panel-zombie")) return;
  const mainContent = document.querySelector(".main-content");
  if (!mainContent) return;

  const panel = document.createElement("div");
  panel.id = "panel-zombie";
  panel.className = "panel";
  panel.innerHTML = `
    <div class="panel-header">
      <h2>🧟 ZOMBIE SURVIVAL</h2>
      <div class="subtitle">Fight infinite hordes — survive as long as you can</div>
    </div>
    <div style="display:flex;gap:12px;margin-bottom:16px;flex-wrap:wrap;">
      <div class="campaign-stat" style="flex:1;min-width:80px;">
        <span class="cs-value" id="z-wave" style="color:var(--red);">0</span>
        <span class="cs-label">Current Wave</span>
      </div>
      <div class="campaign-stat" style="flex:1;min-width:80px;">
        <span class="cs-value" id="z-best" style="color:var(--gold);">0</span>
        <span class="cs-label">Best Wave</span>
      </div>
      <div class="campaign-stat" style="flex:1;min-width:80px;">
        <span class="cs-value" id="z-kills">0</span>
        <span class="cs-label">Total Kills</span>
      </div>
      <div class="campaign-stat" style="flex:1;min-width:80px;">
        <span class="cs-value" id="z-special" style="color:var(--purple);">0</span>
        <span class="cs-label">Special Kills</span>
      </div>
    </div>
    <div style="text-align:center;margin-bottom:16px;">
      <div id="zombie-controls">
        <div style="margin-bottom:12px;">
          <select id="z-loadout" style="padding:10px 14px;background:rgba(0,0,0,0.3);border:1px solid var(--border);border-radius:var(--radius-sm);color:var(--text);font-family:'Share Tech Mono',monospace;font-size:13px;outline:none;margin-right:8px;">
            <option value="assault">🔫 Assault</option>
            <option value="stealth">🌙 Stealth</option>
            <option value="demolitions">💥 Demolitions</option>
          </select>
          <button class="btn btn-primary" id="z-start-btn">🧟 START ZOMBIE RUN</button>
        </div>
        <button class="btn btn-gold" id="z-wave-btn" style="display:none;font-size:16px;padding:14px 40px;">⚔️ FIGHT NEXT WAVE</button>
      </div>
    </div>
    <div id="z-wave-result" style="margin-bottom:16px;min-height:30px;"></div>
    <div id="z-wave-composition" style="margin-bottom:16px;"></div>
    <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px;">
      <div style="background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:14px;">
        <h3 style="font-family:Orbitron,monospace;font-size:12px;color:var(--text-dim);letter-spacing:2px;margin-bottom:8px;">🧟 Zombie Types</h3>
        <div id="z-zombie-types"></div>
      </div>
      <div style="background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:14px;">
        <h3 style="font-family:Orbitron,monospace;font-size:12px;color:var(--text-dim);letter-spacing:2px;margin-bottom:8px;">📊 Lifetime Stats</h3>
        <div id="z-lifetime-stats"></div>
      </div>
    </div>
  `;
  mainContent.appendChild(panel);

  // Bind start button
  $("z-start-btn").addEventListener("click", async () => {
    const loadout = $("z-loadout").value;
    const btn = $("z-start-btn");
    btn.disabled = true;
    btn.textContent = "STARTING...";
    try {
      await api.startZombieRun(loadout);
      log("Zombie run started!", "ok");
      $("z-wave-btn").style.display = "inline-block";
      btn.textContent = "✅ RUNNING";
      // Update wave display
      $("z-wave").textContent = "1";
      await refreshZombieStats();
    } catch (err) {
      log(err.message || "Failed to start", "err");
      btn.disabled = false;
      btn.textContent = "🧟 START ZOMBIE RUN";
    }
  });

  // Bind wave button
  $("z-wave-btn").addEventListener("click", async () => {
    const btn = $("z-wave-btn");
    btn.disabled = true;
    btn.textContent = "FIGHTING...";
    try {
      const result = await api.resolveZombieWave();
      await renderZombieWaveResult(result);
      if (result.survived) {
        $("z-wave").textContent = result.wave;
        btn.textContent = `⚔️ FIGHT WAVE ${result.wave + 1}`;
      } else {
        $("z-wave").textContent = `${result.wave} (💀 DIED)`;
        btn.style.display = "none";
        $("z-start-btn").textContent = "🧟 START ZOMBIE RUN";
        $("z-start-btn").disabled = false;
        log(`Survived ${result.wave} waves! Best: ${result.best_wave}`, "info");
      }
      await refreshZombieStats();
    } catch (err) {
      log(err.message || "Wave failed", "err");
    }
    btn.disabled = false;
  });
}

export async function refreshZombiePanel() {
  try {
    const state = await api.getZombieState();
    if (state) {
      $("z-wave").textContent = state.active ? state.wave || "0" : "0";
      $("z-best").textContent = state.best_wave || 0;
      $("z-kills").textContent = state.zombies_killed || 0;
      $("z-special").textContent = state.special_kills || 0;
      if (state.active) {
        $("z-wave-btn").style.display = "inline-block";
        $("z-start-btn").textContent = "✅ RUNNING";
      }
    }
    await refreshZombieStats();
    await refreshZombieTypes();
  } catch { /* zombie not available */ }
}

async function refreshZombieStats() {
  try {
    const stats = await api.getZombieStats();
    if (!stats) return;
    const el = $("z-lifetime-stats");
    el.innerHTML = `
      <div style="font-size:11px;color:var(--text-dim);margin-bottom:4px;">🧟 Waves: <strong style="color:var(--text-bright);">${stats.total_waves || 0}</strong></div>
      <div style="font-size:11px;color:var(--text-dim);margin-bottom:4px;">💀 Runs: <strong style="color:var(--text-bright);">${stats.total_runs || 0}</strong></div>
      <div style="font-size:11px;color:var(--text-dim);margin-bottom:4px;">🏆 Best Wave: <strong style="color:var(--gold);">${stats.best_wave || 0}</strong></div>
      <div style="font-size:11px;color:var(--text-dim);margin-bottom:4px;">🪙 Coins Earned: <strong style="color:var(--text-bright);">${(stats.total_coins_earned || 0).toLocaleString()}</strong></div>
      <div style="font-size:11px;color:var(--text-dim);">💎 Diamonds Earned: <strong style="color:var(--cyan);">${(stats.total_diamonds_earned || 0).toLocaleString()}</strong></div>
    `;
  } catch { /* stats not available */ }
}

async function refreshZombieTypes() {
  try {
    const data = await api.getZombiePresets();
    const zombies = data.zombies || [];
    const el = $("z-zombie-types");
    const icons = {
      walker: "🧟", runner: "🏃", bomber: "💥",
      spitter: "🤮", brute: "🦍", screamer: "📢",
    };
    el.innerHTML = zombies.map(z => `
      <div style="display:flex;align-items:center;gap:8px;padding:6px 0;border-bottom:1px solid var(--border);font-size:11px;">
        <span style="font-size:18px;">${icons[z.type] || "🧟"}</span>
        <div style="flex:1;">
          <strong style="color:var(--text-bright);">${z.name}</strong>
          <span style="color:var(--text-dim);margin-left:4px;">HP:${z.health} DMG:${z.damage}</span>
        </div>
        <span style="color:var(--text-dim);font-size:9px;">${z.special || ''}</span>
      </div>
    `).join("");
  } catch { /* presets not available */ }
}

async function renderZombieWaveResult(result) {
  const el = $("z-wave-result");
  if (!result) return;

  const compEl = $("z-wave-composition");
  if (result.wave_composition) {
    const icons = {
      walker: "🧟", runner: "🏃", bomber: "💥",
      spitter: "🤮", brute: "🦍", screamer: "📢",
    };
    // Count by type
    const counts = {};
    for (const z of result.wave_composition) {
      counts[z.type] = (counts[z.type] || 0) + 1;
    }
    const colors = {
      walker: "var(--text-dim)", runner: "var(--cyan)", bomber: "var(--red)",
      spitter: "var(--green)", brute: "var(--purple)", screamer: "var(--gold)",
    };
    compEl.innerHTML = `
      <h3 style="font-family:Orbitron,monospace;font-size:12px;color:var(--text-dim);letter-spacing:2px;margin-bottom:8px;">🧟 Wave ${result.wave} Composition (${result.zombies_spawned} zombies)</h3>
      <div style="display:flex;flex-wrap:wrap;gap:6px;">
        ${Object.entries(counts).map(([type, count]) => `
          <span style="padding:6px 12px;background:var(--bg-card);border:1px solid ${colors[type] || 'var(--border)'};border-radius:var(--radius-sm);font-size:12px;">
            ${icons[type] || '🧟'} ×${count} <span style="text-transform:capitalize;color:${colors[type] || 'var(--text-dim)'};">${type}</span>
          </span>
        `).join("")}
      </div>
    `;
  }

  // Survival result
  if (result.survived) {
    el.innerHTML = `
      <div style="background:rgba(76,175,125,0.1);border:1px solid rgba(76,175,125,0.3);border-radius:var(--radius);padding:14px;text-align:center;">
        <div style="font-family:Orbitron,monospace;font-size:18px;color:var(--green);letter-spacing:2px;">✅ WAVE ${result.wave} SURVIVED</div>
        <div style="display:flex;justify-content:center;gap:16px;margin-top:8px;font-size:12px;">
          <span>🧟 ${result.zombies_killed} kills</span>
          ${result.special_killed > 0 ? `<span style="color:var(--purple);">✨ ${result.special_killed} special</span>` : ''}
          <span>⭐ +${result.xp_awarded} XP</span>
          ${result.coins_awarded > 0 ? `<span style="color:var(--gold);">🪙 +${result.coins_awarded}</span>` : ''}
          ${result.diamonds_awarded > 0 ? `<span style="color:var(--cyan);">💎 +${result.diamonds_awarded}</span>` : ''}
        </div>
        ${result.mutation ? `
          <div style="margin-top:8px;padding:6px 12px;background:rgba(168,85,247,0.15);border:1px solid rgba(168,85,247,0.3);border-radius:var(--radius-sm);display:inline-block;">
            🧬 <strong style="color:var(--purple);">MUTATION: ${result.mutation.name}</strong>
            <span style="font-size:10px;color:var(--text-dim);margin-left:4px;">${result.mutation.description}</span>
          </div>
        ` : ''}
      </div>
    `;
  } else {
    el.innerHTML = `
      <div style="background:rgba(224,58,58,0.1);border:1px solid rgba(224,58,58,0.3);border-radius:var(--radius);padding:14px;text-align:center;">
        <div style="font-family:Orbitron,monospace;font-size:18px;color:var(--red);letter-spacing:2px;">💀 WAVE ${result.wave} — OVERRUN</div>
        <div style="display:flex;justify-content:center;gap:16px;margin-top:8px;font-size:12px;">
          <span>🧟 ${result.zombies_killed || 0} kills</span>
          <span>💔 Damage taken: ${result.damage_taken || 0}</span>
        </div>
        <div style="margin-top:8px;font-size:11px;color:var(--text-dim);">🏆 Best Wave: ${result.best_wave || 0}</div>
      </div>
    `;
  }

  // Update stats
  if (result.best_wave > 0) $("z-best").textContent = result.best_wave;
}

// ═════════════════════════════════════════════════════════════════════
// CLAN WARS PANEL
// ═════════════════════════════════════════════════════════════════════

export function initClanWarsPanel() {
  if ($("panel-clanwars")) return;
  const mainContent = document.querySelector(".main-content");
  if (!mainContent) return;

  const panel = document.createElement("div");
  panel.id = "panel-clanwars";
  panel.className = "panel";
  panel.innerHTML = `
    <div class="panel-header">
      <h2>⚔️ CLAN WARS</h2>
      <div class="subtitle">Clan vs clan competitive battles — earn glory and rewards</div>
    </div>
    <div id="clanwars-status" style="margin-bottom:16px;"></div>
    <div class="tab-bar" id="cw-tabs">
      <span class="tab active" data-cwtab="status">⚔️ Active War</span>
      <span class="tab" data-cwtab="find">🔍 Find Opponent</span>
      <span class="tab" data-cwtab="history">📜 History</span>
      <span class="tab" data-cwtab="leaderboard">🏆 Leaderboard</span>
    </div>
    <div id="clanwars-content"></div>
  `;
  mainContent.appendChild(panel);

  const tabs = panel.querySelector("#cw-tabs");
  tabs.addEventListener("click", (e) => {
    const tab = e.target.closest(".tab");
    if (!tab) return;
    tabs.querySelectorAll(".tab").forEach(t => t.classList.remove("active"));
    tab.classList.add("active");
    refreshClanWarsTab(tab.dataset.cwtab);
  });
}

async function refreshClanWarsTab(tab) {
  const content = $("clanwars-content");
  if (!content) return;

  content.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">Loading...</div>';

  switch (tab) {
    case "status":
      await renderClanWarStatus(content);
      break;
    case "find":
      await renderFindOpponent(content);
      break;
    case "history":
      await renderWarHistory(content);
      break;
    case "leaderboard":
      await renderWarLeaderboard(content);
      break;
  }
}

export async function refreshClanWars() {
  // Refresh the active tab
  const activeTab = document.querySelector("#cw-tabs .tab.active");
  if (activeTab) {
    await refreshClanWarsTab(activeTab.dataset.cwtab);
  }
  // Update status bar
  await renderClanWarStatusBar();
}

async function renderClanWarStatusBar() {
  const statusEl = $("clanwars-status");
  if (!statusEl) return;
  try {
    const data = await api.getClanWarStatus();
    const war = data.active_war;
    if (war) {
      const tierA = data.tier_a || "";
      const tierB = data.tier_b || "";
      statusEl.innerHTML = `
        <div style="background:rgba(224,86,58,0.08);border:1px solid rgba(224,86,58,0.3);border-radius:var(--radius);padding:14px;display:flex;align-items:center;justify-content:space-between;">
          <div><strong style="color:var(--accent);">⚔️ ${war.clan_a_name}</strong> (${tierA})</div>
          <div style="font-family:'Orbitron',monospace;font-size:20px;color:var(--text-bright);">${war.score_a} : ${war.score_b}</div>
          <div><strong style="color:var(--cyan);">${war.clan_b_name}</strong> (${tierB})</div>
        </div>`;
    } else {
      statusEl.innerHTML = '<div style="background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:14px;text-align:center;color:var(--text-dim);font-size:12px;">⏳ No active war. Find an opponent to start one!</div>';
    }
  } catch { /* no clan or not in war */ }
}

async function renderClanWarStatus(content) {
  try {
    const data = await api.getClanWarStatus();
    const war = data.active_war;
    if (!war) {
      content.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:14px;">⚔️ No active war.<br><br>Go to the <strong>Find Opponent</strong> tab to declare war!</div>';
      return;
    }

    const participants = data.participants || [];
    const partHtml = participants.length > 0
      ? participants.map(p => `<div style="display:flex;justify-content:space-between;padding:6px 10px;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius-sm);font-size:12px;margin-bottom:4px;">
          <span style="color:var(--text-bright);">${p.username}</span>
          <span style="color:var(--text-dim);font-family:Share Tech Mono,monospace;">K:${p.kills} D:${p.deaths} S:${p.score}</span>
        </div>`).join("")
      : '<div style="color:var(--text-dim);font-size:12px;padding:12px;">No participants recorded yet. Fight in matches to contribute!</div>';

    const isActive = war.status === "active";
    const actionBtn = isActive
      ? `<button class="btn btn-primary" id="cw-complete-btn">🏁 Complete War</button>`
      : war.status === "pending"
        ? `<button class="btn btn-gold" id="cw-accept-btn">✅ Accept War</button>`
        : '';

    content.innerHTML = `
      <div style="background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:20px;margin-bottom:12px;text-align:center;">
        <div style="font-family:'Orbitron',monospace;font-size:32px;color:var(--text-bright);margin-bottom:8px;">${war.score_a} : ${war.score_b}</div>
        <div style="display:flex;justify-content:space-between;font-size:14px;">
          <span style="color:var(--accent);font-weight:700;">${war.clan_a_name}</span>
          <span style="color:var(--text-dim);">VS</span>
          <span style="color:var(--cyan);font-weight:700;">${war.clan_b_name}</span>
        </div>
        <div style="font-size:11px;color:var(--text-dim);margin-top:4px;">Status: <strong>${war.status.toUpperCase()}</strong></div>
      </div>
      <div style="margin-bottom:12px;">
        <h3 style="font-family:Orbitron,monospace;font-size:12px;color:var(--text-dim);letter-spacing:2px;margin-bottom:8px;">👥 Participants</h3>
        ${partHtml}
      </div>
      ${actionBtn}
    `;

    // Bind buttons
    if (isActive) {
      $("cw-complete-btn")?.addEventListener("click", async () => {
        try {
          const result = await api.completeClanWar(war.id);
          log(`War completed! Winner: ${result.winner_id}`, "ok");
          await refreshClanWars();
        } catch (e) { log(e.message, "err"); }
      });
    }
    if (war.status === "pending") {
      $("cw-accept-btn")?.addEventListener("click", async () => {
        try {
          const result = await api.acceptClanWar(war.id);
          log("War accepted! Fight!", "ok");
          await refreshClanWars();
        } catch (e) { log(e.message, "err"); }
      });
    }
  } catch (e) {
    content.innerHTML = `<div style="color:var(--red);padding:20px;text-align:center;">${e.message}</div>`;
  }
}

async function renderFindOpponent(content) {
  try {
    const data = await api.getClanWarOpponent();
    const opponent = data.opponent;
    const yourClan = data.your_clan;

    if (!opponent) {
      content.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:14px;">🔍 No suitable opponents found right now. Try again later!<br><br><button class="btn btn-primary" id="cw-retry-btn">🔄 Search Again</button></div>';
      $("cw-retry-btn")?.addEventListener("click", () => renderFindOpponent(content));
      return;
    }

    content.innerHTML = `
      <div style="background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:20px;margin-bottom:12px;">
        <div style="display:flex;justify-content:space-between;align-items:center;">
          <div>
            <div style="font-size:12px;color:var(--text-dim);text-transform:uppercase;letter-spacing:2px;">Your Clan</div>
            <div style="font-size:18px;font-weight:700;color:var(--accent);">${yourClan?.name || "??"}</div>
            <div style="font-size:11px;color:var(--text-dim);">Level ${yourClan?.level || "?"} · ${yourClan?.member_count || 0} members</div>
          </div>
          <div style="font-family:Orbitron,monospace;font-size:24px;color:var(--text-dim);">VS</div>
          <div style="text-align:right;">
            <div style="font-size:12px;color:var(--text-dim);text-transform:uppercase;letter-spacing:2px;">Opponent</div>
            <div style="font-size:18px;font-weight:700;color:var(--cyan);">${opponent.name}</div>
            <div style="font-size:11px;color:var(--text-dim);">Level ${opponent.level} · ${opponent.member_count} members</div>
          </div>
        </div>
      </div>
      <div style="text-align:center;">
        <button class="btn btn-primary" id="cw-declare-btn" style="font-size:16px;padding:14px 40px;">⚔️ DECLARE WAR</button>
        <button class="btn btn-secondary" id="cw-search-again-btn" style="margin-left:8px;">🔄 Search Again</button>
      </div>
    `;

    $("cw-declare-btn")?.addEventListener("click", async () => {
      try {
        const result = await api.declareClanWar(opponent.id);
        log(`War declared against ${opponent.name}!`, "ok");
        await refreshClanWarsTab("status");
      } catch (e) { log(e.message, "err"); }
    });
    $("cw-search-again-btn")?.addEventListener("click", () => renderFindOpponent(content));
  } catch (e) {
    content.innerHTML = `<div style="text-align:center;padding:40px;font-size:14px;color:var(--red);">${e.message}<br><br><button class="btn btn-primary" id="cw-retry-btn">🔄 Try Again</button></div>`;
    $("cw-retry-btn")?.addEventListener("click", () => renderFindOpponent(content));
  }
}

async function renderWarHistory(content) {
  try {
    const data = await api.getClanWarHistory();
    const wars = data.wars || [];
    const rating = data.rating;
    const tier = data.tier || "Unranked";

    let ratingHtml = '';
    if (rating) {
      ratingHtml = `<div style="background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:14px;margin-bottom:12px;display:flex;justify-content:space-between;align-items:center;">
        <div><span style="color:var(--text-dim);font-size:11px;text-transform:uppercase;letter-spacing:2px;">War Rating</span><br><span style="font-family:Orbitron,monospace;font-size:24px;color:var(--gold);">${rating.rating}</span></div>
        <div><span style="color:var(--text-dim);font-size:11px;text-transform:uppercase;letter-spacing:2px;">Tier</span><br><span style="font-family:Orbitron,monospace;font-size:18px;color:var(--cyan);">${tier}</span></div>
        <div><span style="color:var(--text-dim);font-size:11px;text-transform:uppercase;letter-spacing:2px;">Record</span><br><span style="font-size:16px;color:var(--text-bright);">${rating.wins}W / ${rating.losses}L / ${rating.draws}D</span></div>
        <div><span style="color:var(--text-dim);font-size:11px;text-transform:uppercase;letter-spacing:2px;">Streak</span><br><span style="font-size:16px;color:${rating.current_streak >= 0 ? 'var(--green)' : 'var(--red)'};">${rating.current_streak >= 0 ? '🔥' : '💔'} ${Math.abs(rating.current_streak)}</span></div>
      </div>`;
    }

    if (wars.length === 0) {
      content.innerHTML = `${ratingHtml}<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:14px;">No war history yet. Declare war to start!</div>`;
      return;
    }

    content.innerHTML = ratingHtml + wars.map(w => {
      const won = (w.score_a > w.score_b && w.clan_a_id === rating?.clan_id) || (w.score_b > w.score_a && w.clan_b_id === rating?.clan_id);
      return `<div style="display:flex;justify-content:space-between;align-items:center;padding:10px 14px;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius-sm);margin-bottom:6px;">
        <div style="flex:1;">
          <span style="font-weight:700;color:${won ? 'var(--green)' : 'var(--red)'};">${won ? '🏆 WON' : '💀 LOST'}</span>
          <span style="color:var(--text-dim);font-size:11px;margin-left:8px;">${w.clan_a_name} vs ${w.clan_b_name}</span>
        </div>
        <div style="font-family:Orbitron,monospace;font-size:16px;color:var(--text-bright);margin:0 12px;">${w.score_a} : ${w.score_b}</div>
        <div style="font-size:10px;color:var(--text-dim);font-family:Share Tech Mono,monospace;">±${Math.abs(w.rating_delta_a || 0)}</div>
      </div>`;
    }).join("");
  } catch (e) {
    content.innerHTML = `<div style="text-align:center;padding:40px;color:var(--red);">${e.message}</div>`;
  }
}

async function renderWarLeaderboard(content) {
  try {
    const data = await api.getClanWarLeaderboard();
    const entries = data.leaderboard || [];
    const season = data.season;

    if (entries.length === 0) {
      content.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:14px;">No clan war data yet. Wars must be completed to appear here.</div>';
      return;
    }

    const seasonInfo = season ? `<div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:2px;margin-bottom:8px;">${season.name} · Season ${season.season_num}</div>` : '';

    content.innerHTML = seasonInfo +
      entries.map(e => `<div style="display:flex;align-items:center;gap:10px;padding:8px 12px;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius-sm);margin-bottom:4px;">
        <span style="font-family:Orbitron,monospace;font-size:14px;font-weight:700;color:${e.rank <= 3 ? 'var(--gold)' : 'var(--text-dim)'};min-width:28px;">#${e.rank}</span>
        <span style="font-size:16px;">${e.rank === 1 ? '👑' : e.rank === 2 ? '🥈' : e.rank === 3 ? '🥉' : '🏴'}</span>
        <div style="flex:1;">
          <span style="font-size:13px;font-weight:600;color:var(--text-bright);">[${e.clan_tag}] ${e.clan_name}</span>
        </div>
        <div style="text-align:right;">
          <span style="font-family:Orbitron,monospace;font-size:14px;color:var(--gold);">${e.rating}</span>
          <span style="font-size:9px;color:var(--cyan);display:block;">${e.tier}</span>
        </div>
        <div style="text-align:right;font-size:10px;color:var(--text-dim);">
          ${e.wins}W / ${e.losses}L<br>
          <span style="color:${e.current_streak >= 0 ? 'var(--green)' : 'var(--red)'};">${e.current_streak >= 0 ? '🔥' : '💔'}${Math.abs(e.current_streak)}</span>
        </div>
      </div>`).join("");
  } catch (e) {
    content.innerHTML = `<div style="text-align:center;padding:40px;color:var(--red);">${e.message}</div>`;
  }
}
