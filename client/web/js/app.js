// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — COMMAND CONSOLE CONTROLLER
// ═════════════════════════════════════════════════════════════════════
// Cinematic game UI controller. Manages navigation, panels, game flow,
// and all API interactions for the redesigned web client.
// ═════════════════════════════════════════════════════════════════════

import { ApiClient, ApiError } from "./api.js";
import { initSpecOps, initStory, resumeFromCombat } from "./story.js";
import { GameClient, WEAPON_PRESETS } from "./game.js";
import { OPERATORS } from "./operators.js";

// Expose operators globally for operator selection UI
window.__OPERATORS = OPERATORS;
window.__backToModeSelect = hideOperatorSelection;
import { validPassword, validProgression, validUsername } from "./validation.js";
import { crateAnimation } from "./crate-opening.js";
import { initSocialSystems, refreshClanPanel, refreshEnhancedLeaderboard } from "./social.js";
import { initLobby, lobbyBrowser, cleanupLobby } from "./lobby.js";
import { showReportModal, checkBanStatus } from "./report.js";
import { initFriendNav, initFriendPanel } from "./friend.js";
import { initNewFeaturesNav, initAchievementsPanel, initDailyLoginPanel, initClanWarsPanel, initZombiePanel, renderAchievements, refreshZombiePanel } from "./new_features_ui.js";
// Expose report modal for input.js scoreboard shortcut (window access)
window.showReportModal = showReportModal;
import { Weapon3D as _Weapon3D } from "./weapon-3d.js";
import { BPUnlockAnimation as _BPUnlockAnim } from "./bp-unlock.js";
import { RankedLobby as _RankedLobby } from "./ranked-lobby.js";
import { GunsmithTuner as _GunsmithTuner } from "./gunsmith-tuner.js";

// Expose weapon presets globally for Arsenal panel
window.weaponPresets = WEAPON_PRESETS;

const api = new ApiClient(window.FRONTLINE_API_URL || "/api");
// Expose globally for social.js and other modules that need the authenticated client
window.__api = api;

// ─── DOM Shortcuts ─────────────────────────────────────────────────

const $ = (id) => document.getElementById(id);
const $$ = (sel) => document.querySelectorAll(sel);

let gameClient = null;
let wsConnected = false;

// ─── Console Logger ────────────────────────────────────────────────

function log(msg, cls = "") {
  const el = $("console-log");
  if (!el) return;
  const line = document.createElement("div");
  line.className = `entry ${cls}`;
  line.textContent = `> ${msg}`;
  el.prepend(line);
  // Keep last 50 entries
  while (el.children.length > 50) el.removeChild(el.lastChild);
}

// ─── Wallet Flash Animation ───────────────────────────────────────
// Animates the coin/diamond element with a flash and scale pulse.
// Positive delta = green (+gain), negative delta = red (-spend).

function setWalletText(el, newValue, delta) {
  if (!el) return;
  const oldText = el.textContent;
  el.textContent = newValue.toLocaleString();

  // Skip animation if value didn't change
  if (oldText === el.textContent) return;

  // Remove any existing animation class to restart it
  el.classList.remove("wallet-gain", "wallet-spend");

  // Trigger reflow so the removal + re-add takes effect
  void el.offsetWidth;

  if (delta > 0) {
    el.classList.add("wallet-gain");
  } else if (delta < 0) {
    el.classList.add("wallet-spend");
  } else {
    // No delta info: compare old vs new values if numeric
    const oldNum = parseInt(oldText.replace(/[^0-9]/g, "")) || 0;
    const newNum = parseInt(el.textContent.replace(/[^0-9]/g, "")) || 0;
    if (newNum > oldNum) el.classList.add("wallet-gain");
    else if (newNum < oldNum) el.classList.add("wallet-spend");
  }

  // Clean up animation class after animation completes
  setTimeout(() => {
    el.classList.remove("wallet-gain", "wallet-spend");
  }, 900);
}

// ─── Profile / Wallet Refresh ─────────────────────────────────────

async function refreshProfile() {
  try {
    const p = await api.me();
    $("player-name").textContent = p.username || "OPERATIVE";
    $("lvl-badge").textContent = `LVL ${p.level}`;

    const factionEl = $("player-faction");
    factionEl.innerHTML = `<span class="faction-badge ${p.faction}">${p.faction.replace(/_/g, " ").toUpperCase()}</span>`;

    // Wallet
    try {
      const wallet = await api.request("GET", "/economy/wallet");
      if (wallet.wallet) {
        const coinEl = $("coin-balance");
        const diamondEl = $("diamond-balance");
        // Use setWalletText with 0 delta — it will compare old vs new text
        if (coinEl) setWalletText(coinEl, wallet.wallet.war_cn ?? wallet.wallet.coins ?? 0, 0);
        if (diamondEl) setWalletText(diamondEl, wallet.wallet.war_$$ ?? wallet.wallet.diamonds ?? 0, 0);
      }
    } catch { /* wallet not available yet */ }

    return p;
  } catch {
    log("Failed to refresh profile", "err");
    return null;
  }
}

// ─── Service Record ────────────────────────────────────────────────

async function refreshServiceRecord() {
  try {
    const record = await api.request("GET", "/service-record");
    if (record) {
      $("stat-kills").textContent = record.kills || 0;
      $("stat-deaths").textContent = record.deaths || 0;
      $("stat-wins").textContent = record.wins || 0;
      $("stat-losses").textContent = record.losses || 0;
      const kd = record.deaths > 0 ? (record.kills / record.deaths).toFixed(2) : record.kills > 0 ? "∞" : "0.00";
      $("stat-kd").textContent = kd;
      const total = (record.wins || 0) + (record.losses || 0);
      $("stat-winrate").textContent = total > 0 ? `${Math.round((record.wins / total) * 100)}%` : "0%";
      $("stat-prestige").textContent = record.prestige_level || 0;
      $("stat-best-wave").textContent = record.best_survival_wave || 0;
    }

    // War Chronicle
    const chronicle = await api.request("GET", "/war-chronicle");
    if (chronicle?.chronicle?.length > 0) {
      const recent = chronicle.chronicle.slice(0, 5);
      $("war-chronicle").innerHTML = "<strong style='color:var(--text-dim);font-size:10px;text-transform:uppercase;letter-spacing:2px;'>Recent Activity</strong><br>" +
        recent.map(e => `<div style="padding:2px 0;font-size:11px;color:var(--text-dim);">⚔ ${e.event || e.type} — ${e.date || e.timestamp || ""}</div>`).join("");
    }
  } catch { /* record not available */ }
}

// ─── Commendations ─────────────────────────────────────────────────

async function refreshCommendations() {
  try {
    const data = await api.request("GET", "/commendations");
    if (!data?.commendations) return;
    const grid = $("comms-grid");
    grid.innerHTML = "";
    $("comms-count").textContent = `${data.earned_count || 0} / ${data.total_count || 0} earned`;

    for (const c of data.commendations) {
      const card = document.createElement("div");
      card.className = `comm-card ${c.earned ? "earned" : ""}`;
      card.innerHTML = `
        <div class="comm-icon">${c.icon || "🏅"}</div>
        <div class="comm-name">${c.name || c.id || "??"}</div>
        <div class="comm-desc">${c.description || ""}</div>`;
      grid.appendChild(card);
    }
  } catch { /* commendations not available */ }
}

// ─── Leaderboard ──────────────────────────────────────────────────

async function refreshLeaderboard() {
  try {
    const data = await api.request("GET", "/leaderboard");
    if (!data?.entries) {
      $("leaderboard-content").innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No leaderboard data yet.</div>';
      return;
    }
    let html = '<table style="width:100%;border-collapse:collapse;font-size:13px;">';
    html += '<tr style="border-bottom:1px solid var(--border);color:var(--text-dim);font-size:11px;text-transform:uppercase;letter-spacing:2px;">' +
      '<th style="padding:8px;text-align:left;">#</th><th style="padding:8px;text-align:left;">Operative</th>' +
      '<th style="padding:8px;text-align:center;">Level</th><th style="padding:8px;text-align:center;">Score</th></tr>';
    data.entries.forEach((e, i) => {
      const isMe = e.player_id === (api._myId);
      html += `<tr style="border-bottom:1px solid var(--border);${isMe ? 'color:var(--accent);font-weight:700;' : ''}">
        <td style="padding:8px;">${i + 1}</td>
        <td style="padding:8px;">${e.username || e.name || `P${e.player_id}`}</td>
        <td style="padding:8px;text-align:center;">${e.level || 0}</td>
        <td style="padding:8px;text-align:center;font-family:'Share Tech Mono',monospace;">${e.score || 0}</td></tr>`;
    });
    html += '</table>';
    $("leaderboard-content").innerHTML = html;
  } catch {
    $("leaderboard-content").innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">Leaderboard unavailable.</div>';
  }
}

// ─── Crate History ───────────────────────────────────────────────

async function refreshCrateHistory() {
  try {
    const data = await api.getCrateHistory();
    const cratesData = await api.getCrates().catch(() => ({ crates: [] }));
    const crates = cratesData.crates || [];
    const history = data.history || [];
    const pityMap = data.pity || {};

    // ── Owned Crates from Inventory ──
    const inv = await api.getInventory().catch(() => ({ items: [] }));
    const ownedCrates = (inv.items || []).filter(i => i.item_type === "crate" && i.quantity > 0);
    const ownedGrid = $("owned-crates-grid");
    ownedGrid.innerHTML = "";

    if (ownedCrates.length === 0) {
      ownedGrid.innerHTML = '<div style="grid-column:1/-1;text-align:center;padding:24px;color:var(--text-dim);font-size:13px;">No crates in inventory. Buy one from the shop!</div>';
    } else {
      // Group by crate ID for quantity display
      const grouped = {};
      for (const c of ownedCrates) {
        grouped[c.item_id] = (grouped[c.item_id] || 0) + (c.quantity || 1);
      }

      // Find crate defs for names
      const crateDefMap = {};
      for (const cd of crates) crateDefMap[cd.id] = cd;

      for (const [crateId, qty] of Object.entries(grouped)) {
        const def = crateDefMap[crateId] || {};
        const type = def.type || "standard";
        const typeColors = { standard: "#667788", premium: "#d4a844", seasonal: "#a855f7", event: "#ff4477" };
        const typeColor = typeColors[type] || "#667788";

        const card = document.createElement("div");
        card.style.cssText = `background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:16px;text-align:center;transition:all 0.2s;position:relative;overflow:hidden;`;
        card.innerHTML = `
          <div style="font-size:36px;margin-bottom:8px;">📦</div>
          <div style="font-size:13px;font-weight:700;color:var(--text-bright);letter-spacing:1px;">${def.name || crateId.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase())}</div>
          <div style="font-size:10px;color:${typeColor};text-transform:uppercase;letter-spacing:1px;margin-top:4px;">${type.toUpperCase()}</div>
          <div style="font-size:24px;font-weight:700;color:var(--text);font-family:'Share Tech Mono',monospace;margin:8px 0;">×${qty}</div>
          <button class="btn btn-primary btn-sm open-crate-btn" data-crate-id="${crateId}" data-crate-name="${(def.name || crateId).replace(/"/g, '&quot;')}" style="width:100%;">📂 OPEN</button>
        `;
        ownedGrid.appendChild(card);
      }

      // Bind open buttons
      ownedGrid.querySelectorAll(".open-crate-btn").forEach(btn => {
        btn.addEventListener("click", async (e) => {
          e.stopPropagation();
          const crateId = btn.dataset.crateId;
          const crateName = btn.dataset.crateName || "Supply Crate";
          btn.disabled = true;
          btn.textContent = "OPENING...";
          try {
            const result = await api.request("POST", "/crates/open", { json: { crate_id: crateId } });
            if (result?.result) {
              log(`Crate opened: ${result.result.item_id} (${result.result.rarity})${result.result.pity_pull ? ' 🎯 PITY' : ''}`, "ok");
              await crateAnimation.open(result.result, { crateName });
              // Refresh everything
              await refreshProfile();
              await refreshCrateHistory();
            }
          } catch (err) {
            log(err instanceof ApiError ? err.message : "Failed to open crate", "err");
          }
          btn.disabled = false;
          btn.textContent = "📂 OPEN";
        });
      });
    }

    // ── Pity Counter Cards ──
    const pityContainer = $("crate-pity-cards");
    pityContainer.innerHTML = "";

    for (const crate of crates) {
      if (!crate.is_active && crate.is_active !== undefined) continue;
      const pity = pityMap[crate.id] || { opens_since_rare: 0, opens_since_epic: 0, opens_since_legendary: 0 };
      const rarePct = crate.pity_rare > 0 ? Math.min(100, Math.round((pity.opens_since_rare / crate.pity_rare) * 100)) : 0;
      const epicPct = crate.pity_epic > 0 ? Math.min(100, Math.round((pity.opens_since_epic / crate.pity_epic) * 100)) : 0;
      const legPct = crate.pity_legendary > 0 ? Math.min(100, Math.round((pity.opens_since_legendary / crate.pity_legendary) * 100)) : 0;

      const card = document.createElement("div");
      card.style.cssText = `background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:14px;`;
      card.innerHTML = `
        <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:10px;">
          <span style="font-size:13px;font-weight:700;color:var(--text-bright);letter-spacing:1px;">📦 ${crate.name || crate.id}</span>
          <span style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:1px;background:var(--bg-panel);padding:2px 8px;border-radius:3px;">${crate.type}</span>
        </div>
        <div style="display:flex;flex-direction:column;gap:6px;">
          <div>
            <div style="display:flex;justify-content:space-between;font-size:10px;color:var(--text-dim);margin-bottom:2px;">
              <span>🔵 Rare Pity</span>
              <span>${pity.opens_since_rare}${crate.pity_rare > 0 ? ` / ${crate.pity_rare}` : ''}</span>
            </div>
            ${crate.pity_rare > 0 ? `<div style="height:4px;background:var(--bg-primary);border-radius:2px;overflow:hidden;"><div style="height:100%;width:${rarePct}%;background:var(--cyan);border-radius:2px;transition:width 0.5s;"></div></div>` : ''}
          </div>
          <div>
            <div style="display:flex;justify-content:space-between;font-size:10px;color:var(--text-dim);margin-bottom:2px;">
              <span>🟣 Epic Pity</span>
              <span>${pity.opens_since_epic}${crate.pity_epic > 0 ? ` / ${crate.pity_epic}` : ''}</span>
            </div>
            ${crate.pity_epic > 0 ? `<div style="height:4px;background:var(--bg-primary);border-radius:2px;overflow:hidden;"><div style="height:100%;width:${epicPct}%;background:#a855f7;border-radius:2px;transition:width 0.5s;"></div></div>` : ''}
          </div>
          <div>
            <div style="display:flex;justify-content:space-between;font-size:10px;color:var(--text-dim);margin-bottom:2px;">
              <span>🟡 Legendary Pity</span>
              <span>${pity.opens_since_legendary}${crate.pity_legendary > 0 ? ` / ${crate.pity_legendary}` : ''}</span>
            </div>
            ${crate.pity_legendary > 0 ? `<div style="height:4px;background:var(--bg-primary);border-radius:2px;overflow:hidden;"><div style="height:100%;width:${legPct}%;background:var(--gold);border-radius:2px;transition:width 0.5s;"></div></div>` : ''}
          </div>
        </div>
      `;
      pityContainer.appendChild(card);
    }

    if (crates.length === 0) {
      pityContainer.innerHTML = '<div style="grid-column:1/-1;text-align:center;padding:20px;color:var(--text-dim);font-size:13px;">No crate types available.</div>';
    }

    // ── History Table ──
    const tbody = $("crate-history-body");
    const recent20 = history.slice(0, 20);

    if (recent20.length === 0) {
      tbody.innerHTML = '<tr><td colspan="4" style="padding:40px;text-align:center;color:var(--text-dim);">No openings yet. Buy a crate to get started!</td></tr>';
      return;
    }

    // Rarity color mapping
    const rarColors = {
      common: "#9aa0b0", uncommon: "#4caf7d", rare: "#4a9eff",
      epic: "#a855f7", legendary: "#d4a844", exotic: "#ff4477",
      mythic: "#ff66ff", heirloom: "#ffaa00",
    };
    const rarIcons = {
      common: "⬜", uncommon: "🟢", rare: "🔵",
      epic: "🟣", legendary: "🟡", exotic: "💗",
      mythic: "🌟", heirloom: "👑",
    };

    // Type icons for item display
    const typeIcons = {
      weapon: "🔫", armor: "🛡️", attachment: "🔧", crate: "📦",
      credits: "🪙", exotic: "💎", consumable: "🧪",
      cosmetic: "🎨", blueprint: "📐",
    };

    tbody.innerHTML = recent20.map(h => {
      const color = rarColors[h.rarity] || "#9aa0b0";
      const icon = rarIcons[h.rarity] || "⬜";
      const typeIcon = typeIcons[h.item_type] || "📦";

      // Format timestamp
      let timeAgo = "";
      try {
        const dt = new Date(h.opened_at);
        const diff = Date.now() - dt.getTime();
        if (diff < 60000) timeAgo = "Just now";
        else if (diff < 3600000) timeAgo = `${Math.floor(diff / 60000)}m ago`;
        else if (diff < 86400000) timeAgo = `${Math.floor(diff / 3600000)}h ago`;
        else timeAgo = `${Math.floor(diff / 86400000)}d ago`;
      } catch { timeAgo = h.opened_at || ""; }

      const crateLabel = (h.crate_id || "").replace(/_/g, " ").replace(/\b\w/g, c => c.toUpperCase());

      return `<tr style="border-bottom:1px solid var(--border);transition:background 0.2s;"
        onmouseover="this.style.background='var(--bg-hover)'" onmouseout="this.style.background=''">
        <td style="padding:10px 12px;display:flex;align-items:center;gap:8px;">
          <span style="font-size:16px;">${typeIcon}</span>
          <span style="color:var(--text-bright);font-size:12px;">${h.item_id}</span>
        </td>
        <td style="padding:10px 12px;text-align:center;">
          <span style="color:${color};font-weight:700;font-size:11px;letter-spacing:1px;">${icon} ${(h.rarity || "").toUpperCase()}</span>
        </td>
        <td style="padding:10px 12px;text-align:center;color:var(--text-dim);font-size:11px;">${crateLabel}</td>
        <td style="padding:10px 12px;text-align:right;color:var(--text-dim);font-size:11px;font-family:'Share Tech Mono',monospace;">${timeAgo}</td>
      </tr>`;
    }).join("");
  } catch (e) {
    log("Failed to load crate history", "err");
    $("crate-history-body").innerHTML = `<tr><td colspan="4" style="padding:40px;text-align:center;color:var(--red);">Failed to load. ${e.message}</td></tr>`;
  }
}

// ─── Shop ───────────────────────────────────────────────────────────

async function refreshShop() {
  try {
    const data = await api.request("GET", "/shop/items");
    if (!data?.items) return;
    const grid = $("shop-grid");
    grid.innerHTML = "";
    const activeTab = document.querySelector("#shop-tabs .tab.active");
    const category = activeTab ? activeTab.dataset.tab : "featured";

    const filtered = category === "daily"
      ? data.items.filter(i => i.is_daily)
      : category === "featured"
        ? data.items.filter(i => i.is_featured || !i.category || i.category === "featured")
        : data.items.filter(i => i.category === category || (!i.is_featured && !i.is_daily && !i.is_bundle && !i.category));

    // Also check bundles
    const bundles = data.items.filter(i => i.is_bundle);
    if (category === "bundles") {
      grid.innerHTML = bundles.map(item => shopItemHTML(item)).join("");
      if (bundles.length === 0) grid.innerHTML = '<div style="grid-column:1/-1;text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No bundles available.</div>';
      return;
    }

    if (filtered.length === 0 && category !== "bundles") {
      grid.innerHTML = '<div style="grid-column:1/-1;text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No items in this category.</div>';
      return;
    }
    grid.innerHTML = filtered.map(item => shopItemHTML(item)).join("");

    // Bind buy buttons
    grid.querySelectorAll(".buy-btn").forEach(btn => {
      btn.addEventListener("click", async (e) => {
        e.stopPropagation();
        const itemId = btn.dataset.id;
        const currency = btn.dataset.currency;
        const category = btn.dataset.category || "";

        try {
          // Detect crate purchases — use /crates/buy endpoint with opening animation
          if (category === "crates" || itemId.startsWith("crate_")) {
            const result = await api.request("POST", "/crates/buy", {
              json: { crate_id: itemId },
            });
            if (result?.result) {
              log(`Crate opened: ${result.result.item_id} (${result.result.rarity})${result.result.pity_pull ? ' 🎯 PITY' : ''}`, "ok");
              await crateAnimation.open(result.result, { crateName: btn.dataset.itemName || 'Supply Crate' });
              await refreshProfile();
            }
          } else {
            const result = await api.request("POST", "/shop/buy", {
              json: { shop_item_id: itemId, currency_type: currency },
            });
            log(`Purchased ${result.item_name || itemId} for ${result.price_paid} ${currency}`, "ok");
            await refreshProfile();
          }
        } catch (err) {
          log(err instanceof ApiError ? err.message : "Purchase failed", "err");
        }
      });
    });
  } catch { /* shop not available */ }
}

// ─── Vehicle Upgrades ────────────────────────────────────────────────
// Renders vehicle upgrade cards in the shop panel, showing each vehicle
// type with its 3 upgrade slots (engine, armor, tires) and purchase buttons.
// Purchases are sent via WebSocket (purchase_upgrade) using the game client.

async function refreshVehicleUpgrades() {
  // Lazy-create the vehicle-upgrade-grid container if it doesn't exist
  let container = $("vehicle-upgrade-grid");
  // Also ensure the parent shop grid area exists
  const shopGrid = $("shop-grid");
  const shopTabs = $("shop-tabs");
  if (!container) {
    container = document.createElement("div");
    container.id = "vehicle-upgrade-grid";
    container.style.cssText = "display:grid;grid-template-columns:repeat(auto-fill,minmax(320px,1fr));gap:12px;";
    // Insert after the shop-tabs bar or at the start of the panel content
    const panel = document.querySelector("#panel-shop .panel-content") || shopGrid?.parentNode || document.getElementById("panel-shop");
    if (panel) {
      panel.appendChild(container);
    } else {
      // Fallback: insert into the shop panel header area
      const header = document.querySelector("#panel-shop .panel-header");
      if (header && header.parentNode) {
        header.parentNode.appendChild(container);
      }
    }
  }
  container.innerHTML = "";

  try {
    // Import VEHICLES definitions dynamically
    const { VEHICLES } = await import("./vehicles.js");
    const vehicleDefs = Object.entries(VEHICLES);

    // Get current coin balance from DOM
    const balanceEl = document.getElementById("coin-balance");
    const balance = balanceEl ? parseInt(balanceEl.textContent.replace(/[^0-9-]/g, ""), 10) || 0 : 0;

    // Get player's current upgrade levels from localStorage (saved by vehicleManager)
    let playerUpgradeLevels = {};
    try {
      const saved = localStorage.getItem('fc_vehicle_upgrades');
      if (saved) {
        const parsed = JSON.parse(saved);
        for (const [key, val] of Object.entries(parsed)) {
          // key format: "defId_upgradeType"
          const [vId, uType] = key.split('_');
          if (vId && uType) {
            if (!playerUpgradeLevels[vId]) playerUpgradeLevels[vId] = {};
            playerUpgradeLevels[vId][uType] = val.level || 0;
          }
        }
      }
    } catch { /* ignore */ }

    // Also check the vehicleManager for live upgrades
    if (gameClient && gameClient.vehicleManager) {
      try {
        const saved = gameClient.vehicleManager.serializeUpgrades();
        for (const [key, level] of Object.entries(saved)) {
          const [vId, uType] = key.split('_');
          if (vId && uType) {
            if (!playerUpgradeLevels[vId]) playerUpgradeLevels[vId] = {};
            // Take the highest level from either source
            playerUpgradeLevels[vId][uType] = Math.max(playerUpgradeLevels[vId][uType] || 0, level);
          }
        }
      } catch { /* ignore */ }
    }

    // Fetch server-side upgrade definitions for accurate costs
    let serverUpgradeDefs = [];
    let serverPlayerUpgrades = [];
    try {
      const serverData = await api.getVehicleUpgrades();
      if (serverData?.defs) serverUpgradeDefs = serverData.defs;
      if (serverData?.player_upgrades) serverPlayerUpgrades = serverData.player_upgrades;
      // Override local upgrade levels with server data
      for (const sup of serverPlayerUpgrades) {
        if (!playerUpgradeLevels[sup.vehicle_id]) playerUpgradeLevels[sup.vehicle_id] = {};
        playerUpgradeLevels[sup.vehicle_id][sup.upgrade_type] = Math.max(
          playerUpgradeLevels[sup.vehicle_id][sup.upgrade_type] || 0, sup.current_level
        );
      }
    } catch { /* server unavailable, use local defaults */ }

    for (const [defId, def] of vehicleDefs) {
      // Build upgrade config from server data or fall back to defaults
      const upgradeDefs = {
        engine: { baseCost: 200, costMult: 1.5, maxLevel: 5 },
        armor:  { baseCost: 300, costMult: 1.6, maxLevel: 5 },
        tires:  { baseCost: 150, costMult: 1.4, maxLevel: 5 },
      };

      // Override from server defs
      for (const sd of serverUpgradeDefs) {
        if (sd.vehicle_id === defId && upgradeDefs[sd.upgrade_type]) {
          upgradeDefs[sd.upgrade_type] = {
            baseCost: sd.base_cost,
            costMult: sd.cost_mult,
            maxLevel: sd.max_level,
          };
        }
      }

      const upgradeTypes = [
        { type: "engine", label: "ENGINE", icon: "⚡", desc: "Speed +8-15%/lvl · Accel +10-18%/lvl" },
        { type: "armor",  label: "ARMOR",  icon: "🛡️", desc: "HP +15-30%/lvl · Armor +1-3/lvl" },
        { type: "tires",  label: "TIRES",  icon: "🔧", desc: "Handling +1-2/lvl · Braking +1-2/lvl" },
      ];

      const card = document.createElement("div");
      card.className = "shop-item";
      card.style.cssText = "cursor:default;padding:16px;";

      // Get player's current levels for this vehicle
      const myLevels = playerUpgradeLevels[defId] || {};

      let upgradesHtml = "";
      for (let i = 0; i < upgradeTypes.length; i++) {
        const up = upgradeTypes[i];
        const upDef = upgradeDefs[up.type] || { baseCost: 200, costMult: 1.5, maxLevel: 5 };
        const currentLevel = myLevels[up.type] || 0;
        const nextLevel = currentLevel + 1;
        const isMaxed = currentLevel >= upDef.maxLevel;

        // Calculate cost: baseCost * (costMult ^ (level - 1))
        let levelCost = upDef.baseCost;
        for (let l = 1; l < nextLevel; l++) {
          levelCost = Math.round(levelCost * upDef.costMult);
        }

        const canAfford = balance >= levelCost;
        const levelIndicator = isMaxed
          ? '<span style="color:var(--gold);font-size:11px;font-family:Orbitron,monospace;">★ MAXED</span>'
          : `<span style="color:var(--text-dim);font-size:10px;font-family:Share Tech Mono,monospace;">LVL ${currentLevel}/${upDef.maxLevel}</span>`;

        const costDisplay = isMaxed
          ? '<span style="color:var(--green);font-size:11px;">✓ MAX</span>'
          : `<span style="font-size:12px;font-family:'Share Tech Mono',monospace;${canAfford ? 'color:var(--gold)' : 'color:var(--red)'}">🪙 ${levelCost.toLocaleString()}</span>`;

        const btnHtml = isMaxed
          ? '<button class="btn btn-sm btn-secondary" disabled>✓ OWNED</button>'
          : `<button class="btn btn-sm ${canAfford ? 'btn-primary' : 'btn-secondary'}" data-def-id="${defId}" data-upgrade="${up.type}" data-cost="${levelCost}" ${canAfford ? '' : 'disabled'}>${canAfford ? 'UPGRADE' : '⛔'}</button>`;

        upgradesHtml += `
          <div style="display:flex;align-items:center;justify-content:space-between;padding:4px 0;border-bottom:1px solid var(--border);">
            <div style="display:flex;align-items:center;gap:6px;">
              <span>${up.icon}</span>
              <span style="font-size:11px;font-weight:600;color:var(--text);letter-spacing:1px;">${up.label}</span>
              <span style="font-size:9px;color:var(--text-dim);">${up.desc}</span>
            </div>
            <div style="display:flex;align-items:center;gap:6px;">
              ${levelIndicator}
              ${costDisplay}
              ${btnHtml}
            </div>
          </div>`;
      }

      const classIcons = { sedan: "🚗", sport: "🏎️", suv: "🚙", truck: "🚛", helicopter: "🚁", tank: "🛡️", motorcycle: "🏍️", jeep: "🚙" };
      const classIcon = classIcons[def.class] || "🚗";

      card.innerHTML = `
        <div style="display:flex;align-items:center;gap:12px;margin-bottom:8px;">
          <span style="font-size:28px;">${classIcon}</span>
          <div>
            <div style="font-size:13px;font-weight:700;color:var(--text-bright);letter-spacing:1px;">${def.name || defId}</div>
            <div style="font-size:9px;color:var(--text-dim);text-transform:uppercase;letter-spacing:2px;">${(def.class || "standard").toUpperCase()} · SPD:${def.speed || "?"} · ARM:${def.armor || 0}</div>
          </div>
        </div>
        ${upgradesHtml}
      `;

      container.appendChild(card);

      // Bind upgrade buttons
      card.querySelectorAll("button").forEach(btn => {
        btn.addEventListener("click", async () => {
          const defId = btn.dataset.defId;
          const upgradeType = btn.dataset.upgrade;
          const cost = parseInt(btn.dataset.cost);

          // Find the player's nearest vehicle of this type and send upgrade via WebSocket
          if (gameClient && gameClient.ws && gameClient.ws.readyState === WebSocket.OPEN) {
            gameClient._send({
              type: "purchase_upgrade",
              payload: {
                vehicle_id: defId,
                upgrade_type: upgradeType,
                cost: cost,
              }
            });
            log(`Sent upgrade request: ${def.name || defId} ${upgradeType} (${cost} ₡)`, "info");

            // Also apply locally if the player is near a matching vehicle
            if (gameClient.vehicleManager) {
              const me = gameClient._getMyPlayer();
              if (me && me.alive) {
                const nearest = gameClient.vehicleManager.findNearest(me.position[0], me.position[1], 50);
                if (nearest && nearest.defId === defId) {
                  const result = nearest.applyUpgrade(upgradeType);
                  if (result > 0) {
                    log(`🔧 ${def.name || defId} ${upgradeType} upgraded locally`, "ok");
                    gameClient.vehicleManager.saveState();
                    // Refresh wallet
                    await refreshProfile();
                    await refreshVehicleUpgrades();
                  } else if (result < 0) {
                    log(`${upgradeType} already at max level`, "err");
                  }
                }
              }
            }
          } else {
            log("Must be in a game session to purchase upgrades. Connect first.", "err");
          }
        });
      });
    }

    if (vehicleDefs.length === 0) {
      container.innerHTML = '<div style="grid-column:1/-1;text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No vehicle definitions available.</div>';
    }
  } catch (e) {
    container.innerHTML = `<div style="grid-column:1/-1;text-align:center;padding:40px;color:var(--red);font-size:13px;">Failed to load vehicle upgrades: ${e.message}</div>`;
  }
}

function shopItemHTML(item) {
  const rarityClass = `rarity-${item.rarity || "common"}`;
  const prices = [];
  if (item.price_cn > 0) prices.push(`<span class="price cn">🪙 ${item.price_cn.toLocaleString()}</span>`);
  if (item.price_$$ > 0) prices.push(`<span class="price $$">💎 ${item.price_$$}</span>`);
  const hasDiscount = item.discount_pct > 0;
  const category = item.category || "";

  return `<div class="shop-item" style="position:relative;">
    ${hasDiscount ? `<span class="discount-badge">-${item.discount_pct}%</span>` : ""}
    <div class="item-icon">${item.icon || (category === "crates" ? "📦" : "📦")}</div>
    <div class="item-name">${item.name || item.id}</div>
    <div class="item-desc">${item.description || ""}</div>
    <div class="item-rarity ${rarityClass}">${(item.rarity || "common").toUpperCase()}</div>
    <div class="item-price">
      <div>${prices.length ? prices.join(" · ") : "FREE"}</div>
      ${prices.length ? `<button class="btn btn-primary btn-sm buy-btn" data-id="${item.id}" data-currency="${item.price_cn > 0 ? "war-cn" : "war-$$"}" data-category="${category}" data-item-name="${(item.name || item.id).replace(/"/g, '&quot;')}">BUY</button>` : ""}
    </div>
  </div>`;
}

// ─── Shop Panel Initialization ────────────────────────────────────
// Creates the shop panel DOM structure if it doesn't exist.
// Adds vehicle-upgrade-grid and crate-history-panel.

function initShopPanel() {
  // Check if the shop panel already exists
  if ($("panel-shop")) return;

  const mainContent = document.querySelector(".main-content");
  if (!mainContent) return;

  const panel = document.createElement("div");
  panel.id = "panel-shop";
  panel.className = "panel";
  panel.innerHTML = `
    <div class="panel-header">
      <h2>🔫 ARMORY</h2>
      <div class="subtitle">Weapons, vehicles, crates &amp; gear</div>
    </div>
    <div class="tab-bar" id="shop-tabs">
      <span class="tab active" data-tab="featured">Featured</span>
      <span class="tab" data-tab="daily">Daily Deals</span>
      <span class="tab" data-tab="bundles">Bundles</span>
      <span class="tab" data-tab="crates">Crates</span>
      <span class="tab" data-tab="vehicles">🚗 Upgrades</span>
    </div>
    <div class="panel-content">
      <div class="shop-grid" id="shop-grid"></div>
      <div id="vehicle-upgrade-grid" style="display:none;"></div>
      <div id="crate-history-panel" style="display:none;">
        <div style="margin-bottom:16px;">
          <h3 style="font-family:'Orbitron',monospace;font-size:14px;color:var(--text-bright);letter-spacing:2px;margin-bottom:8px;">📦 Owned Crates</h3>
          <div id="owned-crates-grid" class="shop-grid"></div>
        </div>
        <div style="margin-bottom:16px;">
          <h3 style="font-family:'Orbitron',monospace;font-size:14px;color:var(--text-bright);letter-spacing:2px;margin-bottom:8px;">🎯 Pity Counters</h3>
          <div id="crate-pity-cards" class="shop-grid"></div>
        </div>
        <div>
          <h3 style="font-family:'Orbitron',monospace;font-size:14px;color:var(--text-bright);letter-spacing:2px;margin-bottom:8px;">📜 Recent Openings</h3>
          <table style="width:100%;border-collapse:collapse;font-size:12px;">
            <thead>
              <tr style="border-bottom:1px solid var(--border);color:var(--text-dim);font-size:10px;text-transform:uppercase;letter-spacing:2px;">
                <th style="padding:8px;text-align:left;">Item</th>
                <th style="padding:8px;text-align:center;">Rarity</th>
                <th style="padding:8px;text-align:center;">Crate</th>
                <th style="padding:8px;text-align:right;">Time</th>
              </tr>
            </thead>
            <tbody id="crate-history-body"></tbody>
          </table>
        </div>
      </div>
    </div>
  `;
  mainContent.appendChild(panel);
}

// ─── Tutorial System ────────────────────────────────────────────────

function initTutorial() {
  const overlay = $("tutorial-overlay");
  if (!overlay) return;
  const steps = overlay.querySelectorAll(".tutorial-step");
  const dots = $("tut-dots");
  const prevBtn = $("tut-prev");
  const nextBtn = $("tut-next");
  if (!steps || !dots) return;

  let currentStep = 0;
  const totalSteps = steps.length;

  dots.innerHTML = "";
  for (let i = 0; i < totalSteps; i++) {
    const dot = document.createElement("span");
    dot.className = "dot" + (i === 0 ? " active" : "");
    dot.dataset.index = i;
    dot.addEventListener("click", () => goToStep(i));
    dots.appendChild(dot);
  }

  function goToStep(idx) {
    if (idx < 0 || idx >= totalSteps) return;
    currentStep = idx;
    steps.forEach(s => s.classList.remove("active"));
    steps[currentStep].classList.add("active");
    dots.querySelectorAll(".dot").forEach((d, i) => {
      d.className = "dot" + (i === currentStep ? " active" : i < currentStep ? "done" : "");
    });
    prevBtn.disabled = currentStep === 0;
    nextBtn.textContent = currentStep === totalSteps - 1 ? "✓ DEPLOY" : "Next →";
  }

  prevBtn.addEventListener("click", () => goToStep(currentStep - 1));
  nextBtn.addEventListener("click", () => {
    if (currentStep === totalSteps - 1) {
      overlay.classList.remove("active");
      localStorage.setItem("tutorial_complete", "true");
    } else {
      goToStep(currentStep + 1);
    }
  });

  // Tutorial button in top bar
  $("tutorial-btn")?.addEventListener("click", () => {
    overlay.classList.add("active");
    goToStep(0);
  });

  // Show on first login if not completed
  if (!localStorage.getItem("tutorial_complete")) {
    setTimeout(() => { overlay.classList.add("active"); }, 500);
  }
}

// ─── Arsenal / Inventory ────────────────────────────────────────────

async function refreshArsenal() {
  try {
    const inv = await api.getInventory();
    if (!inv) return;
    const activeCategory = document.querySelector("#weapon-category-tabs .tab.active")?.dataset?.cat || "all";

    // ── Loadout Slots Display ──
    const loadoutDiv = $("loadout-slots");
    if (loadoutDiv) {
      loadoutDiv.style.display = "grid";
      const weapons = (inv.items || []).filter(i => i.item_type === "weapon");
      const equipped = inv.equipment || {};
      const equippedWeapons = weapons.filter(w => w.item_id === equipped.weapon);
      const primaryWp = equippedWeapons[0] || weapons[0];

      const primarySlot = loadoutDiv.querySelector('[data-slot="primary"] .loadout-weapon');
      if (primarySlot && primaryWp) {
        const wp = window.weaponPresets?.[primaryWp.item_id] || {};
        primarySlot.textContent = `${wp.name || primaryWp.item_id}`;
      }

      const secondary = weapons.find(w => {
        const wp = window.weaponPresets?.[w.item_id] || {};
        const type = wp.type || "";
        return type === "pistol" || type === "rpg" || type === "launcher" || type === "railgun";
      });
      const secondarySlot = loadoutDiv.querySelector('[data-slot="secondary"] .loadout-weapon');
      if (secondarySlot) {
        if (secondary) {
          const wp = window.weaponPresets?.[secondary.item_id] || {};
          secondarySlot.textContent = `${wp.name || secondary.item_id}`;
        } else {
          secondarySlot.textContent = "🔫 Glock 17";
        }
      }

      const meleeSlot = loadoutDiv.querySelector('[data-slot="melee"] .loadout-weapon');
      if (meleeSlot) meleeSlot.textContent = "🔪 Combat Knife";

      const tactical = (inv.items || []).find(i => {
        return i.item_type === "grenade" || i.item_id.startsWith("grenade_") || i.item_id.startsWith("deployable_");
      });
      const tacticalSlot = loadoutDiv.querySelector('[data-slot="tactical"] .loadout-weapon');
      if (tacticalSlot) {
        const tacticalNames = {
          grenade_frag: "💣 M67 Frag", grenade_flash: "💡 Flashbang",
          grenade_smoke: "🌫️ Smoke", grenade_molotov: "🔥 Molotov",
          deployable_c4: "🧨 C4", deployable_claymore: "⚙️ Claymore",
        };
        tacticalSlot.textContent = tacticalNames[tactical?.item_id] || "💣 M67 Frag";
      }

      // Loadout slot clicks via delegation (avoid accumulation)
      if (!loadoutDiv._delegated) {
        loadoutDiv._delegated = true;
        loadoutDiv.addEventListener("click", (e) => {
          const slot = e.target.closest(".loadout-slot");
          if (!slot) return;
          log(`Click a weapon in the grid to equip to ${slot.dataset.slot.toUpperCase()} slot`, "info");
        });
      }
    }

    // ── Weapons tab with category filtering ──
    const weapons = (inv.items || []).filter(i => i.item_type === "weapon");
    const grid = $("weapon-grid");
    const iconMap = { pistol: "🔫", smg: "🔫", assault_rifle: "🔫", shotgun: "💥", sniper: "🎯", rpg: "🚀", melee: "🔪", lmg: "⚙️", dmr: "🎯", grenade: "💣", flamethrower: "🔥", launcher: "🚀", railgun: "⚡", laser: "💫", submachine: "🔫" };

    function filterWeapons(cat) {
      const filtered = cat === "all" ? weapons : weapons.filter(w => {
        const wp = window.weaponPresets?.[w.item_id] || {};
        return wp.type === cat;
      });
      if (filtered.length > 0) {
        grid.innerHTML = filtered.map(w => {
          const wp = window.weaponPresets?.[w.item_id] || {};
          const type = wp.type || "assault_rifle";
          const isEquipped = inv.equipment?.weapon === w.item_id;
          return `<div class="weapon-card" style="${isEquipped ? 'border-color:var(--accent);box-shadow:0 0 10px var(--accent-glow);' : ''}" data-inv-id="${w.id}" data-item-id="${w.item_id}">
            <div class="weapon-icon">${iconMap[type] || "🔫"}</div>
            <div class="weapon-name">${wp.name || w.item_id} ${isEquipped ? '★' : ''}</div>
            <div class="weapon-type">${type.replace(/_/g, ' ')}</div>
            <div class="weapon-stats">
              <span class="stat-label">DMG</span><span class="stat-value">${wp.damage || "?"}</span>
              <span class="stat-label">RPM</span><span class="stat-value">${wp.fireRate || "?"}</span>
              <span class="stat-label">RNG</span><span class="stat-value">${wp.range || "?"}</span>
              <span class="stat-label">MAG</span><span class="stat-value">${wp.magSize || "?"}</span>
            </div>
            <div style="margin-top:8px;display:flex;gap:4px;justify-content:center;">
              ${!isEquipped ? `<button class="btn btn-sm btn-secondary equip-btn" data-id="${w.id}">EQUIP</button>` :
                `<button class="btn btn-sm btn-danger unequip-btn" data-slot="weapon">UNEQUIP</button>`}
            </div>
          </div>`;
        }).join("");
      } else {
        grid.innerHTML = `<div style="grid-column:1/-1;text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No ${cat} weapons in arsenal.</div>`;
      }
    }

    // Bind category tabs via event delegation (avoids handler accumulation on every refreshArsenal call)
    const catTabsEl = document.querySelector("#weapon-category-tabs");
    if (catTabsEl && !catTabsEl.dataset.delegated) {
      catTabsEl.dataset.delegated = "1";
      catTabsEl.addEventListener("click", function(e) {
        var tab = e.target.closest(".tab");
        if (!tab) return;
        this.querySelectorAll(".tab").forEach(function(t) { t.classList.remove("active"); });
        tab.classList.add("active");
        filterWeapons(tab.dataset.cat);
      });
    }

    // Initial filter
    filterWeapons(activeCategory);

    // Equip/unequip
    grid.querySelectorAll(".equip-btn").forEach(btn => {
      btn.addEventListener("click", async () => {
        try { await api.request("POST", "/inventory/equip", { json: { inventory_id: parseInt(btn.dataset.id) } }); log("Weapon equipped", "ok"); await refreshArsenal(); } catch (e) { log(e.message, "err"); }
      });
    });
    grid.querySelectorAll(".unequip-btn").forEach(btn => {
      btn.addEventListener("click", async () => {
        try { await api.request("POST", "/inventory/unequip", { json: { slot: btn.dataset.slot } }); log("Unequipped", "ok"); await refreshArsenal(); } catch (e) { log(e.message, "err"); }
      });
    });

    // Click weapon card → detail
    grid.querySelectorAll(".weapon-card").forEach(card => {
      card.addEventListener("click", async (e) => {
        if (e.target.closest("button")) return;
        const invId = parseInt(card.dataset.invId);
        const itemId = card.dataset.itemId;
        if (!invId || !itemId) return;
        await showWeaponDetail(invId, itemId);
      });
    });

    // Attachments tab
    try {
      const att = await api.getAttachments();
      if (att?.grouped) {
        const container = $("attachments-list");
        let html = "";
        const rarityColors = { common: "var(--text-dim)", uncommon: "var(--green)", rare: "var(--cyan)", epic: "#a855f7", legendary: "var(--gold)" };
        for (const [slot, items] of Object.entries(att.grouped)) {
          if (items.length === 0) continue;
          html += `<div style="margin-bottom:12px;"><strong style="font-size:12px;color:var(--text-dim);text-transform:uppercase;letter-spacing:2px;">${slot}</strong>`;
          html += `<div style="display:flex;flex-wrap:wrap;gap:6px;margin-top:6px;">`;
          for (const a of items) {
            const rColor = rarityColors[a.rarity] || "var(--text-dim)";
            html += `<span style="padding:4px 10px;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius-sm);font-size:11px;border-left:3px solid ${rColor};">${a.name || a.id}</span>`;
          }
          html += `</div></div>`;
        }
        container.innerHTML = html || '<div style="color:var(--text-dim);font-size:13px;">No attachments available.</div>';
      }
    } catch { /* attachments not available */ }

    // Inventory tab
    const nonWeapons = (inv.items || []).filter(i => i.item_type !== "weapon");
    $("inventory-list").innerHTML = nonWeapons.length > 0
      ? nonWeapons.map(i => `<div style="padding:6px 0;border-bottom:1px solid var(--border);font-size:12px;">${i.item_type.toUpperCase()} — ${i.item_id} ×${i.quantity}</div>`).join("")
      : '<div style="color:var(--text-dim);font-size:13px;text-align:center;padding:20px;">No other items in inventory.</div>';

    // Tuning tab — initialize gunsmith tuner (memoized)
    if (weapons.length > 0) {
      if (!window._gunsmithTuner) window._gunsmithTuner = new _GunsmithTuner(api);
      const firstWp = weapons.find(w => {
        const wp = window.weaponPresets?.[w.item_id] || {};
        return wp.type !== 'pistol'; // prefer primary weapons
      }) || weapons[0];
      const base = window.weaponPresets?.[firstWp.item_id] || {};
      window._gunsmithTuner.open(firstWp.id, firstWp.item_id, base);
    }

    // ── Camos Tab — inject tab into arsenal tab bar if not present ──
    const arsenalTabs = $("arsenal-tabs");
    if (arsenalTabs && !arsenalTabs.querySelector('[data-tab="camos"]')) {
      const camosTab = document.createElement("span");
      camosTab.className = "tab";
      camosTab.dataset.tab = "camos";
      camosTab.textContent = "🎨 Camos";
      arsenalTabs.appendChild(camosTab);

      // Create camos content div after the last tab-content
      const allContents = arsenalTabs.parentElement.querySelectorAll(".tab-content");
      const lastContent = allContents[allContents.length - 1];
      const camosContent = document.createElement("div");
      camosContent.id = "arsenal-camos";
      camosContent.className = "tab-content";
      camosContent.innerHTML = `
        <div style="margin-bottom:16px;">
          <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:12px;">
            <h3 style="font-family:'Orbitron',monospace;font-size:14px;color:var(--text-bright);letter-spacing:2px;">🎨 Weapon Camos</h3>
            <span id="camos-unlock-count" style="font-size:11px;color:var(--text-dim);font-family:'Share Tech Mono',monospace;"></span>
          </div>
          <div id="camos-grid" class="weapon-grid" style="grid-template-columns:repeat(auto-fill,minmax(240px,1fr));"></div>
        </div>
        <div id="camos-equip-panel" style="border-top:1px solid var(--border);padding-top:16px;margin-top:8px;">
          <h3 style="font-family:'Orbitron',monospace;font-size:12px;color:var(--text-dim);letter-spacing:2px;margin-bottom:8px;">🔧 Equipped Camos</h3>
          <div id="camos-equipped-list" style="display:flex;flex-direction:column;gap:6px;"></div>
        </div>
      `;

      if (lastContent && lastContent.parentNode) {
        lastContent.parentNode.appendChild(camosContent);
      } else if (arsenalTabs.parentElement) {
        arsenalTabs.parentElement.appendChild(camosContent);
      }
    }

    // If camos tab is active, refresh camo data
    if (document.querySelector('#arsenal-tabs .tab.active[data-tab="camos"]')) {
      await refreshCamosTab();
    }

  } catch { /* inventory not available */ }
}

// ─── Camos Tab ───────────────────────────────────────────────────────

async function refreshCamosTab() {
  try {
    const grid = $("camos-grid");
    if (!grid) return;
    grid.innerHTML = '<div style="grid-column:1/-1;text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">Loading camos...</div>';

    // Fetch all camo definitions + progress + equipped
    const [camosData, progressData] = await Promise.all([
      api.getCamos().catch(() => null),
      api.getCamoProgress().catch(() => null),
    ]);

    if (!camosData || !camosData.camos) {
      grid.innerHTML = '<div style="grid-column:1/-1;text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No camo data available.</div>';
      return;
    }

    const camos = camosData.camos;
    const progress = progressData?.progress || {}; // { camo_id: { progress, target, unlocked } }
    const equipped = progressData?.equipped || []; // [{ weapon_id, camo_id }]
    const recent = progressData?.recent_unlocks || [];

    // Build a map of equipped: weapon_id → camo_id
    const equippedMap = {};
    for (const eq of equipped) {
      equippedMap[eq.weapon_id] = eq.camo_id;
    }

    // Rarity configuration
    const rarityConfig = {
      common:    { label: "COMMON",    color: "#9aa0b0", icon: "⬜" },
      uncommon:  { label: "UNCOMMON",  color: "#4caf7d", icon: "🟢" },
      rare:      { label: "RARE",      color: "#4a9eff", icon: "🔵" },
      epic:      { label: "EPIC",      color: "#a855f7", icon: "🟣" },
      legendary: { label: "LEGENDARY", color: "#d4a844", icon: "🟡" },
      exotic:    { label: "EXOTIC",    color: "#ff4477", icon: "💗" },
      mythic:    { label: "MYTHIC",    color: "#ff66ff", icon: "🌟" },
    };

    // Unlock count
    let unlockedCount = 0;
    for (const c of camos) {
      const p = progress[c.id];
      if (p?.unlocked) unlockedCount++;
    }
    $("camos-unlock-count").textContent = `${unlockedCount} / ${camos.length} unlocked`;

    // Pre-load camo color function (once, not per-iteration)
    let camoGetColor = null;
    try {
      const mod = await import("./camo-renderer.js");
      camoGetColor = mod.getCamoColor;
    } catch { /* camo-renderer not loaded */ }

    // Render camo grid
    grid.innerHTML = camos.map(c => {
      const p = progress[c.id] || {};
      const isUnlocked = !!p.unlocked;
      const progVal = p.progress || 0;
      const target = c.challenge_count || 1;
      const pct = Math.min(100, Math.round((progVal / target) * 100));
      const rarity = c.rarity || "common";
      const rCfg = rarityConfig[rarity] || rarityConfig.common;

      // Get camo colors from renderer if available
      let swatchHtml = `<div style="width:24px;height:24px;border-radius:4px;background:#444;border:1px solid rgba(255,255,255,0.1);flex-shrink:0;"></div>`;
      if (camoGetColor) {
        const colors = camoGetColor(c.id);
        if (colors) {
          // Render inline swatch via SVG
          swatchHtml = `<svg width="24" height="24" viewBox="0 0 24 24" style="border-radius:4px;flex-shrink:0;">
            <rect width="24" height="24" fill="${colors.base}"/>
            <rect y="7" width="24" height="4" fill="${colors.accent}" opacity="0.6"/>
            <rect y="14" width="24" height="2" fill="${colors.accent}" opacity="0.4"/>
          </svg>`;
        }
      }

      // Progress bar with challenge description
      const challengeLabel = c.challenge_type
        ? c.challenge_type.replace(/_/g, " ").replace(/\b\w/g, s => s.toUpperCase())
        : "Purchase / Event";

      const challengeDesc = isUnlocked
        ? "✅ UNLOCKED"
        : c.challenge_type
          ? `${challengeLabel}: ${progVal} / ${target}`
          : "🔒 Shop / Event";

      return `<div class="weapon-card" data-camo-id="${c.id}" style="${isUnlocked ? 'border-color:' + rCfg.color + ';box-shadow:0 0 8px ' + rCfg.color + '44;' : ''}opacity:${isUnlocked ? 1 : 0.6};cursor:pointer;text-align:left;">
        <div style="display:flex;align-items:center;gap:10px;margin-bottom:8px;">
          ${swatchHtml}
          <div style="flex:1;">
            <div style="font-size:13px;font-weight:700;color:var(--text-bright);letter-spacing:1px;">${c.name || c.id.replace(/_/g, ' ').replace(/\b\w/g, s => s.toUpperCase())}</div>
            <div style="font-size:9px;color:${rCfg.color};text-transform:uppercase;letter-spacing:2px;font-weight:600;">${rCfg.icon} ${rCfg.label}</div>
          </div>
        </div>
        <div style="font-size:10px;color:var(--text-dim);margin-bottom:6px;font-family:'Share Tech Mono',monospace;">${challengeDesc}</div>
        ${!isUnlocked && c.challenge_type ? `
          <div style="height:4px;background:var(--bg-primary);border-radius:2px;overflow:hidden;margin-bottom:8px;">
            <div style="height:100%;width:${pct}%;background:${rCfg.color};border-radius:2px;transition:width 0.5s;"></div>
          </div>
        ` : ''}
        <div style="display:flex;gap:4px;margin-top:8px;">
          ${isUnlocked
            ? `<button class="btn btn-sm btn-secondary equip-camo-btn" data-camo-id="${c.id}" data-camo-name="${(c.name || c.id).replace(/"/g, '&quot;')}" style="flex:1;">${equippedMap[c.weapon_id || '*'] === c.id ? '✓ EQUIPPED' : 'EQUIP'}</button>`
            : `<button class="btn btn-sm btn-secondary" disabled style="flex:1;opacity:0.4;">🔒 LOCKED</button>`}
        </div>
      </div>`;
    }).join("");

    // Bind equip buttons
    grid.querySelectorAll(".equip-camo-btn").forEach(btn => {
      btn.addEventListener("click", async (e) => {
        e.stopPropagation();
        const camoId = btn.dataset.camoId;
        if (!camoId) return;

        // Find the weapon to equip this camo on
        const inv = await api.getInventory().catch(() => null);
        if (!inv || !inv.equipment?.weapon) {
          log("Equip a weapon first in the Weapons tab", "info");
          return;
        }

        btn.disabled = true;
        btn.textContent = "APPLYING...";
        try {
          await api.equipCamo(camoId, inv.equipment.weapon);
          log(`Camo applied to ${inv.equipment.weapon}`, "ok");
          // Re-render camo tab
          await refreshCamosTab();
          // Refresh game client camo data if connected
          if (gameClient && gameClient._loadEquippedCamos) {
            await gameClient._loadEquippedCamos();
          }
        } catch (err) {
          log(err instanceof ApiError ? err.message : "Failed to equip camo", "err");
        }
        btn.disabled = false;
      });
    });

    // ── Equipped Camos List ──
    const equippedList = $("camos-equipped-list");
    if (equippedList && equipped.length > 0) {
      equippedList.innerHTML = equipped.map(eq => {
        const camo = camos.find(c => c.id === eq.camo_id);
        const name = camo?.name || eq.camo_id.replace(/_/g, ' ').replace(/\b\w/g, s => s.toUpperCase());
        return `<div style="display:flex;align-items:center;justify-content:space-between;padding:8px 12px;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius-sm);font-size:12px;">
          <span style="color:var(--text-bright);">${eq.weapon_id}</span>
          <span style="color:var(--accent);">🎨 ${name}</span>
        </div>`;
      }).join("");
    } else if (equippedList) {
      equippedList.innerHTML = '<div style="text-align:center;padding:20px;color:var(--text-dim);font-size:12px;">No camos equipped. Select a camo above.</div>';
    }

    // ── Recent Unlocks Banner ──
    if (recent.length > 0) {
      const banner = document.createElement("div");
      banner.id = "camos-recent-banner";
      banner.style.cssText = "margin-top:12px;padding:12px;background:rgba(212,168,68,0.08);border:1px solid rgba(212,168,68,0.3);border-radius:var(--radius);";
      banner.innerHTML = `<div style="font-size:11px;color:var(--gold);text-transform:uppercase;letter-spacing:2px;font-weight:600;margin-bottom:6px;">🎉 Recent Unlocks</div>
        ${recent.slice(0, 3).map(r => {
          const camo = camos.find(c => c.id === r.camo_id);
          const name = camo?.name || r.camo_id;
          return `<div style="font-size:12px;color:var(--text);padding:2px 0;">✨ ${name}</div>`;
        }).join('')}
      `;
      // Insert after grid, before equip panel
      const equipPanel = $("camos-equip-panel");
      if (equipPanel && !$("camos-recent-banner")) {
        equipPanel.parentNode.insertBefore(banner, equipPanel);
      }
    }

  } catch (e) {
    const grid = $("camos-grid");
    if (grid) grid.innerHTML = `<div style="grid-column:1/-1;text-align:center;padding:40px;color:var(--red);font-size:13px;">Failed to load camos: ${e.message}</div>`;
  }
}

// ─── Battle Pass ────────────────────────────────────────────────────

async function refreshBattlePass() {
  try {
    const bp = await api.request("GET", "/battle-pass/status");
    if (!bp) return;
    const tier = bp.tier || 0;
    const xp = bp.xp || 0;
    const xpPerTier = bp.xp_per_tier || 1000;
    const progress = Math.min(1, xp / xpPerTier);

    let html = `<div class="bp-progress">
      <div class="bp-tier">
        <span class="bp-label">Battle Pass</span>
        <span class="bp-level">TIER ${tier}</span>
      </div>
      <div class="bp-bar"><div class="bp-bar-fill" style="width:${progress * 100}%"></div></div>
      <div style="margin-top:4px;font-size:11px;color:var(--text-dim);font-family:'Share Tech Mono',monospace;">${xp} / ${xpPerTier} XP to next tier</div>
    </div>`;

    html += '<div class="bp-tiers">';
    for (let i = 1; i <= 20; i++) {
      const unlocked = i <= tier;
      const canClaim = i <= tier && !bp.claimed_tiers?.includes?.(i);
      const cls = canClaim ? "unlocked" : unlocked ? "claimed" : "";
      html += `<div class="bp-tier-box ${cls}${canClaim ? ' bp-claimable' : ''}" data-tier="${i}">
        <div class="tier-num">TIER ${i}</div>
        <div class="tier-icon">${canClaim ? "🎁" : unlocked ? "✅" : "🔒"}</div>
        <div class="tier-name">${canClaim ? "CLAIM" : unlocked ? "Claimed" : "Locked"}</div>
      </div>`;
    }
    html += '</div>';
    $("battlepass-content").innerHTML = html;

    // ── BP Claim Click Handler with Unlock Animation ──
    $("battlepass-content").querySelectorAll(".bp-claimable").forEach(box => {
      box.addEventListener("click", async () => {
        const tierNum = parseInt(box.dataset.tier);
        if (!tierNum) return;
        try {
          const result = await api.request("POST", "/battle-pass/claim", {
            json: { tier: tierNum }
          });
          if (result?.reward) {
            // Play the BP unlock celebration animation
            try {
              const bpAnim = new _BPUnlockAnim();
              await bpAnim.play(tierNum, {
                name: result.reward.name || "Battle Pass Reward",
                icon: result.reward.icon || "🎖",
                rarity: result.reward.rarity || "common",
                description: result.reward.description || "",
              });
            } catch { /* BP anim unavailable */ }
            log(`Battle Pass Tier ${tierNum} claimed!`, "ok");
            await refreshBattlePass();
            await refreshProfile();
          }
        } catch (err) {
          log(err instanceof ApiError ? err.message : "Failed to claim tier", "err");
        }
      });
    });
  } catch {
    $("battlepass-content").innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">Battle Pass not available.</div>';
  }
}

// ─── Ranked Lobby ───────────────────────────────────────────────────

let _rankedLobby = null;

async function refreshRanked() {
  try {
    if (!_rankedLobby) _rankedLobby = new _RankedLobby(api);
    await _rankedLobby.refresh();
  } catch {
    $("ranked-content").innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">Ranked status unavailable.</div>';
  }
}

// ─── Lobby Panel Initialization ───────────────────────────────────
// Creates the lobby panel DOM structure if it doesn't exist.
// Contains lobby browser, create form, and lobby room views.

function initLobbyPanel() {
  if ($("panel-lobby")) return;

  const mainContent = document.querySelector(".main-content");
  if (!mainContent) return;

  const panel = document.createElement("div");
  panel.id = "panel-lobby";
  panel.className = "panel";
  panel.innerHTML = `
    <div class="panel-header">
      <h2>👥 MULTIPLAYER LOBBY</h2>
      <div class="subtitle">Create or join PvP lobbies, ready up, vote on maps</div>
    </div>
    <div id="lobby-content">
      <div id="lobby-error" class="lobby-error"></div>

      <!-- Lobby Browser Section (shown before joining a lobby) -->
      <div id="lobby-create-section">
        <div class="lobby-controls">
          <input type="text" id="lobby-search-input" placeholder="🔍 Search by player name..." />
          <button class="btn btn-sm btn-secondary" id="lobby-refresh-btn">⟳ REFRESH</button>
          <select id="lobby-max-players" style="max-width:80px;">
            <option value="4">4</option>
            <option value="6">6</option>
            <option value="8" selected>8</option>
            <option value="10">10</option>
            <option value="12">12</option>
          </select>
          <span style="font-size:10px;color:var(--text-dim);font-family:'Share Tech Mono',monospace;">players</span>
          <select id="lobby-team-count" style="max-width:60px;">
            <option value="2" selected>2</option>
            <option value="3">3</option>
            <option value="4">4</option>
          </select>
          <span style="font-size:10px;color:var(--text-dim);font-family:'Share Tech Mono',monospace;">teams</span>
          <button class="btn btn-sm btn-primary" id="lobby-create-btn" style="background:var(--green);border-color:var(--green);">
            + CREATE LOBBY
          </button>
        </div>
        <div id="lobby-browser-list">
          <div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">Loading lobbies...</div>
        </div>
      </div>

      <!-- Lobby Room Section (shown after joining/creating a lobby) -->
      <div id="lobby-room-section">
        <div id="lobby-room"></div>
      </div>
    </div>
  `;

  mainContent.appendChild(panel);
}

// ─── Weapon Detail Preview ──────────────────────────────────────────

async function showWeaponDetail(invId, itemId) {
  const panel = $("weapon-detail-panel");
  if (!panel) return;

  // Get base stats from weapon presets
  const base = window.weaponPresets?.[itemId] || {};
  const type = base.type || "assault_rifle";
  const iconMap = { pistol: "🔫", smg: "🔫", assault_rifle: "🔫", shotgun: "💥", sniper: "🎯", rpg: "🚀", melee: "🔪", lmg: "🔫", dmr: "🎯", grenade: "💣", flamethrower: "🔥", launcher: "🚀", railgun: "⚡", shotgun_auto: "💥", submachine: "🔫" };

  $("wd-icon").textContent = iconMap[type] || "🔫";
  $("wd-name").textContent = base.name || itemId;
  $("wd-type").textContent = (type || "").toUpperCase().replace(/_/g, " ");

  // Rarity badge
  const rarColors = { common: "#9aa0b0", uncommon: "#4caf7d", rare: "#4a9eff", epic: "#a855f7", legendary: "#d4a844" };
  const rarity = base.rarity || "common";
  const rColor = rarColors[rarity] || "#9aa0b0";
  const rarityBadge = $("wd-rarity-badge");
  rarityBadge.textContent = rarity.toUpperCase();
  rarityBadge.style.background = rColor;
  rarityBadge.style.color = "#000";

  // Set base stats — format accuracy as rounded percentage
  const baseStats = ["damage", "fireRate", "range", "magSize", "accuracy"];
  for (const stat of baseStats) {
    const el = document.querySelector(`.wd-stat-col:first-child .wd-stat[data-stat="${stat}"] .wd-stat-val`);
    if (!el) continue;
    if (stat === "accuracy") {
      el.textContent = base[stat] != null ? Math.round(base[stat] * 100) + "%" : "?";
    } else {
      el.textContent = base[stat] ?? "?";
    }
  }
  $("wd-weight-val").textContent = (base.weight || 0).toFixed(1);

  // Reset all slots to empty
  document.querySelectorAll(".wd-slot").forEach(slot => {
    slot.classList.remove("has-item");
    slot.querySelector(".wd-slot-attach").textContent = "—";
  });

  // Reset modified stats to base — format accuracy as percentage
  for (const stat of baseStats) {
    const modVal = document.querySelector(`.wd-stat-col:last-child .wd-stat[data-stat="${stat}"] .wd-stat-val`);
    const modDelta = document.querySelector(`.wd-stat-col:last-child .wd-stat[data-stat="${stat}"] .wd-stat-delta`);
    if (!modVal) continue;
    if (stat === "accuracy") {
      modVal.textContent = base[stat] != null ? Math.round(base[stat] * 100) + "%" : "?";
    } else {
      modVal.textContent = base[stat] ?? "?";
    }
    if (modDelta) { modDelta.textContent = ""; modDelta.className = "wd-stat-delta zero"; }
  }
  $("wd-attach-stats").textContent = "";

  // Fetch attachments and modified stats
  try {
    const data = await api.getWeaponAttachments(invId);
    if (!data) return;

    // Show attached mods in slots
    if (data.attachments && Array.isArray(data.attachments)) {
      for (const a of data.attachments) {
        const slotEl = document.querySelector(`.wd-slot[data-slot="${a.slot}"]`);
        if (slotEl) {
          slotEl.classList.add("has-item");
          const def = a.definition || {};
          slotEl.querySelector(".wd-slot-attach").textContent = def.name || a.attachment_id || "?";
        }
      }
    }

    // Show modified stats — format accuracy as percentage with delta
    const modified = data.modified_weapon;
    if (modified) {
      for (const stat of baseStats) {
        const baseVal = stat === "accuracy" ? Math.round((base[stat] ?? 0) * 100) : (base[stat] ?? 0);
        const modRaw = modified[stat] ?? base[stat] ?? 0;
        const modVal = stat === "accuracy" ? Math.round(modRaw * 100) : modRaw;
        const el = document.querySelector(`.wd-stat-col:last-child .wd-stat[data-stat="${stat}"] .wd-stat-val`);
        const deltaEl = document.querySelector(`.wd-stat-col:last-child .wd-stat[data-stat="${stat}"] .wd-stat-delta`);
        if (el) el.textContent = stat === "accuracy" ? modVal + "%" : modVal;
        if (deltaEl && baseVal > 0 && modVal !== baseVal) {
          const diff = modVal - baseVal;
          const sign = diff > 0 ? "+" : "";
          deltaEl.textContent = `${sign}${diff}`;
          deltaEl.className = `wd-stat-delta ${diff > 0 ? "pos" : "neg"}`;
        } else if (deltaEl) {
          deltaEl.textContent = "—";
          deltaEl.className = "wd-stat-delta zero";
        }
      }

      // Weight
      if (modified.weight) {
        const baseWeight = base.weight || 0;
        $("wd-weight-val").textContent = modified.weight.toFixed(1);
      }
    }

    // Show attachment stat summary
    const stats = data.attachment_stats;
    if (stats) {
      const parts = [];
      if (stats.total_damage_pct) parts.push(`${stats.total_damage_pct > 0 ? "+" : ""}${stats.total_damage_pct}% DMG`);
      if (stats.total_range_pct) parts.push(`${stats.total_range_pct > 0 ? "+" : ""}${stats.total_range_pct}% RNG`);
      if (stats.total_accuracy_pct) parts.push(`${stats.total_accuracy_pct > 0 ? "+" : ""}${stats.total_accuracy_pct}% ACC`);
      if (stats.total_recoil_pct && stats.total_recoil_pct < 0) parts.push(`−${Math.abs(stats.total_recoil_pct)}% REC`);
      if (stats.total_ads_speed_ms > 0) parts.push(`+${stats.total_ads_speed_ms}ms ADS`);
      else if (stats.total_ads_speed_ms < 0) parts.push(`−${Math.abs(stats.total_ads_speed_ms)}ms ADS`);
      if (stats.total_bullet_speed_pct) parts.push(`${stats.total_bullet_speed_pct > 0 ? "+" : ""}${stats.total_bullet_speed_pct}% VEL`);
      $("wd-attach-stats").textContent = parts.join(" · ");
    }
  } catch { /* no attachments */ }

  // ── Camo Preview ──
  // Fetch the equipped camo for this weapon and show a color swatch + name badge
  (async () => {
    try {
      // Ensure camo preview container exists in the card
      let camoEl = document.getElementById("wd-camo-preview");
      if (!camoEl) {
        const attachStats = document.getElementById("wd-attach-stats");
        const parent = attachStats?.parentNode;
        if (parent) {
          camoEl = document.createElement("div");
          camoEl.id = "wd-camo-preview";
          camoEl.style.cssText = "display:none;align-items:center;gap:8px;margin-top:8px;padding:8px 10px;background:rgba(0,0,0,0.2);border:1px solid var(--border);border-radius:var(--radius-sm);";
          parent.insertBefore(camoEl, attachStats.nextElementSibling);
        }
      }
      if (!camoEl) return;
      const progressData = await api.getCamoProgress().catch(() => null);
      if (!progressData?.equipped) {
        camoEl.style.display = "none";
        return;
      }
      // Find this weapon in equipped list
      const eq = progressData.equipped.find(e => e.weapon_id === itemId);
      if (!eq || !eq.camo_id) {
        camoEl.style.display = "none";
        return;
      }
      // Look up camo definition for name & rarity
      const camosData = await api.getCamos().catch(() => null);
      const camoDef = camosData?.camos?.find(c => c.id === eq.camo_id);
      const camoName = camoDef?.name || eq.camo_id.replace(/_/g, " ").replace(/\b\w/g, s => s.toUpperCase());
      const rarity = camoDef?.rarity || "common";
      const rarColors = { common: "#9aa0b0", uncommon: "#4caf7d", rare: "#4a9eff", epic: "#a855f7", legendary: "#d4a844", exotic: "#ff4477", mythic: "#ff66ff" };
      const color = rarColors[rarity] || "#9aa0b0";

      // Get camo swatch color from renderer
      let swatchSvg = `<div style="width:24px;height:24px;border-radius:4px;background:#444;border:1px solid rgba(255,255,255,0.1);flex-shrink:0;"></div>`;
      try {
        const mod = await import("./camo-renderer.js");
        const camoColors = mod.getCamoColor?.(eq.camo_id);
        if (camoColors) {
          swatchSvg = `<svg width="24" height="24" viewBox="0 0 24 24" style="border-radius:4px;flex-shrink:0;">
            <rect width="24" height="24" fill="${camoColors.base}"/>
            <rect y="7" width="24" height="4" fill="${camoColors.accent}" opacity="0.6"/>
            <rect y="14" width="24" height="2" fill="${camoColors.accent}" opacity="0.4"/>
          </svg>`;
        }
      } catch { /* camo-renderer not loaded */ }

      camoEl.style.display = "flex";
      camoEl.innerHTML = `
        ${swatchSvg}
        <div>
          <div style="font-size:11px;font-weight:600;color:${color};letter-spacing:1px;">${camoName}</div>
          <div style="font-size:9px;color:var(--text-dim);text-transform:uppercase;letter-spacing:2px;">${rarity.toUpperCase()} CAMO</div>
        </div>
      `;
    } catch { /* camo preview unavailable */ }
  })();

  // Show panel
  panel.classList.add("active");

  // ── 3D Weapon Preview Card ──
  try {
    const previewContainer = $("wd-3d-preview");
    if (previewContainer) {
      const w3d = new _Weapon3D();
      previewContainer._w3d = w3d;
      w3d.show({
        name: base.name || itemId,
        type: type,
        rarity: rarity,
        damage: base.damage || 0,
        range: base.range || 0,
        accuracy: base.accuracy || 0,
        fire_rate: base.fireRate || 600,
        mag_size: base.magSize || 30,
      }, previewContainer);
    }
  } catch { /* 3D preview unavailable */ }

  // Add Escape key listener to close
  document.addEventListener("keydown", _wdEscapeHandler);
}

function _wdEscapeHandler(e) {
  if (e.key === "Escape") {
    hideWeaponDetail();
  }
}

function hideWeaponDetail() {
  const panel = $("weapon-detail-panel");
  if (panel) panel.classList.remove("active");
  document.removeEventListener("keydown", _wdEscapeHandler);
  // Clean up 3D weapon preview
  const previewContainer = $("wd-3d-preview");
  if (previewContainer && previewContainer._w3d) {
    previewContainer._w3d.hide();
    previewContainer._w3d = null;
  }
}

// ─── Campaign Browser ────────────────────────────────────────────

async function refreshCampaignBrowser() {
  try {
    const [nodesData, progressData, storyStateData] = await Promise.all([
      api.storyNodes(),
      api.storyProgress(),
      api.storyState().catch(() => null),
    ]);
    if (!nodesData?.nodes) return;

    const nodes = nodesData.nodes;
    const visitedSet = new Set(
      (progressData?.visited || []).map(v => v.node_id)
    );
    const currentState = storyStateData;

    // Update summary stats
    const totalNodes = progressData?.total_nodes || nodes.length;
    const completedCount = visitedSet.size;
    const pct = totalNodes > 0 ? Math.round((completedCount / totalNodes) * 100) : 0;
    $("cs-completed").textContent = completedCount;
    $("cs-total").textContent = totalNodes;
    $("cs-pct").textContent = pct + "%";
    $("cs-intel").textContent = currentState?.intel ?? 0;
    const fill = $("campaign-progress-fill");
    if (fill) fill.style.width = pct + "%";

    // Update operations card progress
    const progSpan = $("campaign-progress");
    if (progSpan) progSpan.textContent = `${completedCount}/${totalNodes}`;

    // Group nodes by act prefix
    const actMap = {};
    const actNames = {};
    for (const n of nodes) {
      const prefix = n.id.length >= 2 ? n.id.substring(0, 2) : "xx";
      if (!actMap[prefix]) actMap[prefix] = [];
      actMap[prefix].push(n);
      if (n.act && !actNames[prefix]) actNames[prefix] = n.act;
    }

    // Act order
    const actOrder = ["a1","a2","a3","a4","a5","a6","a7","a8","a9","a10"];

    // Get active filter
    const activeAct = document.querySelector("#campaign-act-tabs .tab.active")?.dataset?.act || "all";

    const container = $("campaign-browser-content");
    let html = "";

    for (const actPrefix of actOrder) {
      const actNodes = actMap[actPrefix];
      if (!actNodes || actNodes.length === 0) continue;

      // If filtering and this act doesn't match, skip
      if (activeAct !== "all" && activeAct !== actPrefix) continue;

      const actTotal = actNodes.length;
      const actVisited = actNodes.filter(n => visitedSet.has(n.id)).length;
      const actPct = Math.round((actVisited / actTotal) * 100);

      // Get act display name
      let actDisplayName = actNames[actPrefix] || actPrefix.toUpperCase();
      // Trim to just the display name part (e.g., "ACT I - ASHES OF THE OLD WORLD" → "ASHES OF THE OLD WORLD")
      const dashIdx = actDisplayName.indexOf(" - ");
      if (dashIdx >= 0) actDisplayName = actDisplayName.substring(dashIdx + 3);

      const isFullyVisited = actVisited >= actTotal;

      html += `<div class="act-card${activeAct === "all" ? " expanded" : ""}" data-act="${actPrefix}">
        <div class="act-card-header" onclick="this.parentElement.classList.toggle('expanded')">
          <div>
            <div class="act-name">${actPrefix.toUpperCase()} — ${actDisplayName}</div>
            <div style="font-size:10px;color:var(--text-dim);margin-top:2px;">${actTotal} missions · ${actVisited} completed</div>
          </div>
          <div class="act-status">
            ${isFullyVisited ? '<span class="done">✓ COMPLETE</span>' :
              actVisited > 0 ? `<span class="partial">${actPct}%</span>` :
              '<span class="lock">—</span>'}
          </div>
        </div>
        <div class="act-card-body">
          <div class="mission-grid">`;

      for (const node of actNodes) {
        const isVisited = visitedSet.has(node.id);
        const isCurrent = currentState && currentState.act && node.act === currentState.act &&
          node.title === currentState.title;

        // Determine mission type icon
        let typeIcon = "📋";
        if (node.has_encounter) typeIcon = "⚔";
        if (node.id.endsWith("epilogue") || node.id.endsWith("ending_survival") ||
            node.id.endsWith("ending_pyrrhic") || node.id.endsWith("ending_death")) typeIcon = "🏁";

        // Determine weapon requirement badge
        const hasWeaponReq = node.required_weapon && node.required_weapon !== "";
        const weaponPreset = window.weaponPresets?.[node.required_weapon] || {};
        const weaponName = weaponPreset.name || node.required_weapon || "";

        // Determine if premium weapon recommended
        const isPremium = node.required_weapon && node.required_weapon.startsWith("prem_");

        // Format the title for display
        let displayTitle = node.title || node.id;

        html += `<div class="mission-card${isVisited ? " visited" : ""}${isCurrent ? " current" : ""}"
          data-node-id="${node.id}" title="${displayTitle}">
          <div class="mc-title">${typeIcon} ${displayTitle}</div>
          <div class="mc-type">${node.act ? node.act.replace(/ACT [XVI]+ - /, "") : ""}</div>
          <div class="mc-badges">
            ${node.has_encounter ? '<span class="mc-badge encounter">⚔ Combat</span>' : ''}
            ${hasWeaponReq ? `<span class="mc-badge weapon${isPremium ? " premium" : ""}">🔫 ${weaponName}</span>` : ''}
            ${node.recommended_count > 0 ? `<span class="mc-badge intel">🎯 ${node.recommended_count} rec.</span>` : ''}
          </div>
          ${isVisited ? '<div class="mc-visit">✓ Visited</div>' : ''}
        </div>`;
      }

      html += `</div></div></div>`;
    }

    if (html === "") {
      html = '<div style="text-align:center;padding:60px;color:var(--text-dim);font-size:13px;">No missions found. Deploy to begin your campaign.</div>';
    }

    container.innerHTML = html;

    // Click mission card → open story modal at that node
    container.querySelectorAll(".mission-card").forEach(card => {
      card.addEventListener("click", () => {
        // Open the story modal and refresh story state
        const storyBtn = $("story-btn");
        if (storyBtn) storyBtn.click();
        // If we know the current node, the story modal will show it
        log(`Campaign: ${card.dataset.nodeId}`, "info");
      });
    });

  } catch (e) {
    $("campaign-browser-content").innerHTML = 
      '<div style="text-align:center;padding:60px;color:var(--red);font-size:13px;">Failed to load campaign data.</div>';
  }
}

// ─── Game Mode Overlay ──────────────────────────────────────────────

// ─── Operator Selection ──────────────────────────────────────────────
// Renders the 12 R6 Siege operators in a grid within the game mode overlay.
// Uses the OperatorSelector from operators.js (imported via window ref).

function showOperatorSelection() {
  $("mode-step-select").style.display = "none";
  const opStep = $("mode-step-operator");
  opStep.classList.add("active");
  renderOperatorGrid("attacker");
}

function hideOperatorSelection() {
  $("mode-step-select").style.display = "block";
  $("mode-step-operator").classList.remove("active");
}

function renderOperatorGrid(side) {
  // Detect if game mode overlay is active (vs sidebar operators panel)
  const isModeOverlay = $("game-mode-overlay")?.classList.contains("active");
  const grid = isModeOverlay ? $("mode-op-grid") : $("op-grid");
  const confirmBtn = isModeOverlay ? $("mode-op-confirm-btn") : $("op-confirm-btn");
  if (!grid) return;

  // Get operators from the imported module
  const OPERATORS = window.__OPERATORS || {};
  const isAttacker = side === 'attacker';
  const ops = Object.values(OPERATORS).filter(o => 
    isAttacker ? o.class === 'attacker' : o.class === 'defender'
  );

  if (ops.length === 0) {
    grid.innerHTML = '<div style="grid-column:1/-1;text-align:center;padding:24px;color:var(--text-dim);font-size:13px;">No operators available.</div>';
    return;
  }

  grid.innerHTML = ops.map(op => `
    <div class="op-card${isAttacker ? '' : ' defender'}" data-op-id="${op.id}">
      <div class="op-icon">${op.gadget?.icon || '🎯'}</div>
      <div class="op-name">${op.name}</div>
      <div class="op-gadget">${op.gadget?.name || '—'}</div>
      <div class="op-role ${isAttacker ? 'atk' : 'def'}">${isAttacker ? 'ATTACKER' : 'DEFENDER'}</div>
      <div class="op-stats">
        <span>⚡ <span class="val">${'•'.repeat(op.speed || 1)}</span></span>
        <span>🛡 <span class="val">${'•'.repeat(op.armor || 1)}</span></span>
      </div>
    </div>
  `).join('');

  // Bind selection clicks
  grid.querySelectorAll('.op-card').forEach(card => {
    card.addEventListener('click', () => {
      grid.querySelectorAll('.op-card').forEach(c => c.classList.remove('selected'));
      card.classList.add('selected');
      confirmBtn.disabled = false;
      confirmBtn.dataset.opId = card.dataset.opId;
    });
  });
}

function showGameModeOverlay() {
  console.log("[UI] showGameModeOverlay");
  $("game-mode-overlay").classList.add("active");
  // Reset to mode select step
  const step = $("mode-step-select");
  if (step) step.style.display = "block"; else console.warn("[UI] mode-step-select missing");
  const opStep = $("mode-step-operator");
  if (opStep) opStep.classList.remove("active"); else console.warn("[UI] mode-step-operator missing");
  log("Select a mission type to deploy", "info");
}

function hideGameModeOverlay() {
  console.log("[UI] hideGameModeOverlay");
  $("game-mode-overlay")?.classList.remove("active");
}

// ─── Start Game ────────────────────────────────────────────────────

async function startGame(mode, mapId) {
  if (!api.token) {
    log("Authentication required — please log in first", "err");
    throw new Error("Not authenticated");
  }

  log(`Deploying ${mode.toUpperCase()} on ${mapId.toUpperCase()}...`, "info");

  const session = await api.createSession(mode, mapId);
  log(`Session ${session.session_id} created (${mode} on ${mapId})`, "ok");

  const container = $("game-container");
  if (!container) throw new Error("Game container not found");
  container.classList.add("active");
  hideGameModeOverlay();

  const canvas = $("game-canvas");
  if (!canvas) throw new Error("Game canvas not found");
  gameClient = new GameClient(api, canvas);
  gameClient.onLeave = () => {
    container.classList.remove("active");
    gameClient = null;
    hideGameModeOverlay();
    log("Left combat deployment", "ok");
  };
  gameClient.onDisconnect = () => {
    container.classList.remove("active");
    gameClient = null;
    log("Connection lost", "err");
  };

  await gameClient.connect(session.session_id);
  log("Deployed to combat zone", "ok");

  const statusText = $("game-status-text");
  if (statusText) statusText.textContent = `DEPLOYED — ${mode.toUpperCase()} on ${mapId.toUpperCase()}`;
  const statusDot = $("game-status-dot");
  if (statusDot) statusDot.className = "status-dot live";

  const leaveBtn = $("game-leave-btn");
  if (leaveBtn) {
    leaveBtn.onclick = () => {
      if (gameClient) {
        gameClient.stop();
        container.classList.remove("active");
        gameClient = null;
        log("Left combat deployment", "ok");
      }
    };
  }
}

// ─── Campaign Combat ─────────────────────────────────────────────────
// Launches the game canvas and connects via WebSocket to an existing
// campaign encounter session (created by handleStoryState on the server).
// When the encounter is resolved (all enemies dead), the game canvas
// closes and the story modal reappears with unlocked choices.

async function startCampaignCombat(sessionId) {
  if (!api.token) { log("Authentication required", "err"); return; }
  try {
    const container = $("game-container");
    container.classList.add("active");

    const canvas = $("game-canvas");
    gameClient = new GameClient(api, canvas);

    // Mark as campaign mode so the game loop knows to auto-return
    gameClient.isCampaignMode = true;

    // Set up exit handlers
    gameClient.onLeave = () => {
      container.classList.remove("active");
      gameClient = null;
      log("Returned from campaign combat", "ok");
    };
    gameClient.onDisconnect = () => {
      container.classList.remove("active");
      gameClient = null;
      log("Campaign combat connection lost", "err");
    };

    // ─── Encounter Resolution Callback ────────────────────────────
    // When the server sends game_state with all encounters resolved,
    // close the game canvas and return to the story modal.
    gameClient.onCampaignEncounterResolved = () => {
      // Small delay so the player sees the "Area Secure" message
      setTimeout(() => {
        if (gameClient) {
          gameClient.stop();
          gameClient = null;
        }
        container.classList.remove("active");
        // Re-show the story modal with refreshed state
        resumeFromCombat();
      }, 1500);
    };

    await gameClient.connect(sessionId);
    log("Deployed to campaign combat zone", "ok");

    $("game-status-text").textContent = `CAMPAIGN — Combat Deployment`;
    $("game-status-dot").className = "status-dot live";

    // Custom leave button: when leaving early (before resolution),
    // re-show the story modal so the player can see status.
    $("game-leave-btn").onclick = () => {
      if (gameClient) {
        gameClient.stop();
        gameClient = null;
      }
      container.classList.remove("active");
      resumeFromCombat();
    };
  } catch (err) {
    log(err instanceof ApiError ? `Campaign deploy failed: ${err.message}` : "Network error", "err");
    // On failure, re-show story modal
    resumeFromCombat();
  }
}

// ═════════════════════════════════════════════════════════════════════
// SURVIVAL BOSS COMBAT (WebSocket Real-Time)
// ═════════════════════════════════════════════════════════════════════
// Connects the game client to a survival boss encounter via WebSocket
// for real-time combat. After the encounter is resolved (all enemies
// eliminated), auto-returns to the spec ops survival panel.
// ═════════════════════════════════════════════════════════════════════

async function startSurvivalBossCombat(sessionId) {
  if (!api.token) { log("Authentication required", "err"); return; }
  try {
    const container = $("game-container");
    container.classList.add("active");

    const canvas = $("game-canvas");
    gameClient = new GameClient(api, canvas);

    // Mark as campaign mode so the game loop detects encounter resolution
    // and fires onCampaignEncounterResolved when all enemies are eliminated.
    gameClient.isCampaignMode = true;

    // Set up exit handlers
    gameClient.onLeave = () => {
      container.classList.remove("active");
      gameClient = null;
      log("Returned from survival boss combat", "ok");
    };
    gameClient.onDisconnect = () => {
      container.classList.remove("active");
      gameClient = null;
      log("Survival boss combat connection lost", "err");
    };

    // ─── Encounter Resolution Callback ────────────────────────────
    // When all encounter enemies are eliminated, call /survival/boss-complete,
    // then return to the spec ops panel with refreshed state.
    gameClient.onCampaignEncounterResolved = async () => {
      // Stop the game client after a brief delay
      setTimeout(async () => {
        if (gameClient) {
          gameClient.stop();
          gameClient = null;
        }
        container.classList.remove("active");

        // Call boss-complete endpoint to mark wave as survived
        try {
          const completeResult = await api.request("POST", "/survival/boss-complete", { json: {} });
          if (completeResult) {
            log(`BOSS WAVE ${completeResult.wave} COMPLETE! +${completeResult.xp_awarded || 0} XP`, "ok");
            if (completeResult.coins_awarded > 0 || completeResult.diamonds_awarded > 0) {
              log(`💰 +${completeResult.coins_awarded || 0} war-cn +${completeResult.diamonds_awarded || 0} war-$$`, "ok");
              await refreshProfile();
            }
          }
        } catch (err) {
          log("Failed to complete boss wave (may already be done)", "err");
        }

        // Re-show spec ops panel with refreshed state
        $("specops").hidden = false;
        try {
          const st = await api.survivalState();
          const specopsStatus = $("specops-status");
          if (specopsStatus) {
            specopsStatus.textContent =
              st.active
                ? `RUN ACTIVE — WAVE ${st.wave} CLEARED — BEST ${st.best_wave}`
                : `WAVE COMPLETE — BEST WAVE ${st.best_wave || 0}`;
          }
          const specopsWave = $("specops-wave");
          if (specopsWave) {
            specopsWave.hidden = !st.active;
            specopsWave.textContent = "⚔ Next Wave";
          }
        } catch { /* ignore */ }
      }, 2000); // 2s delay so player sees the victory
    };

    await gameClient.connect(sessionId);
    log("Deployed to survival boss combat zone", "ok");

    $("game-status-text").textContent = `⚠️ SURVIVAL BOSS — Eliminate all hostiles!`;
    $("game-status-dot").className = "status-dot live status-warning";

    // Custom leave button: return to spec ops panel on early exit
    $("game-leave-btn").onclick = () => {
      if (gameClient) {
        gameClient.stop();
        gameClient = null;
      }
      container.classList.remove("active");
      $("specops").hidden = false;
      log("Left survival boss combat early", "info");
    };
  } catch (err) {
    log(err instanceof ApiError ? `Survival boss deploy failed: ${err.message}` : "Network error", "err");
    $("specops").hidden = false;
  }
}

// ═════════════════════════════════════════════════════════════════════
// INITIALIZATION
// ═════════════════════════════════════════════════════════════════════

document.addEventListener("DOMContentLoaded", () => {

  // ─── Sidebar Navigation ────────────────────────────────────────

  $$(".nav-item").forEach(item => {
    item.addEventListener("click", () => {
      $$(".nav-item").forEach(n => n.classList.remove("active"));
      $$(".panel").forEach(p => p.classList.remove("active"));
      item.classList.add("active");
      const panel = $(`panel-${item.dataset.panel}`);
      if (panel) panel.classList.add("active");

      // Refresh data on panel switch
      const panelId = item.dataset.panel;
      if (panelId === "shop") refreshShop();
      if (panelId === "arsenal") refreshArsenal();
      if (panelId === "campaign") refreshCampaignBrowser();
      if (panelId === "service-record") refreshServiceRecord();
      if (panelId === "commendations") refreshCommendations();
      if (panelId === "leaderboard") { refreshEnhancedLeaderboard(); }
      if (panelId === "battlepass") refreshBattlePass();
      if (panelId === "ranked") refreshRanked();
      if (panelId === "lobby") { initLobby(); lobbyBrowser(); }
      if (panelId === "chat") initSocialSystems();
      if (panelId === "clan") refreshClanPanel();
      if (panelId === "operators") renderOperatorGrid("attacker");
      if (panelId === "friends") initFriendPanel();
      if (panelId === "leaderboard") refreshLeaderboard();
      if (panelId === "achievements") { initAchievementsPanel(); renderAchievements("all"); }
      if (panelId === "daily-login") { initDailyLoginPanel(); refreshDailyLogin(); }
      if (panelId === "clanwars") { initClanWarsPanel(); refreshClanWars(); }
      if (panelId === "zombie") { initZombiePanel(); refreshZombiePanel(); }
    });
  });

  // ─── Lobby Game Start Callback ───────────────────────────────
  // Called by lobby.js when the host starts the game.
  window.startLobbyGame = (sessionId, mapId) => {
    if (!api.token) return;
    const container = $("game-container");
    container.classList.add("active");

    const canvas = $("game-canvas");
    gameClient = new GameClient(api, canvas);
    gameClient.onLeave = () => {
      container.classList.remove("active");
      gameClient = null;
      log("Left combat deployment", "ok");
    };
    gameClient.onDisconnect = () => {
      container.classList.remove("active");
      gameClient = null;
      log("Connection lost", "err");
    };

    gameClient.connect(sessionId).then(() => {
      log(`Deployed to lobby session ${sessionId}`, "ok");
      $("game-status-text").textContent = `LOBBY — Deployed to ${mapId.toUpperCase()}`;
      $("game-status-dot").className = "status-dot live";
      $("game-leave-btn").onclick = () => {
        if (gameClient) { gameClient.stop(); container.classList.remove("active"); gameClient = null; }
      };
    }).catch(err => {
      log(`Lobby game deploy failed: ${err.message}`, "err");
    });
  };

  // ─── Shop Tabs ─────────────────────────────────────────────────

  $("shop-tabs")?.addEventListener("click", (e) => {
    const tab = e.target.closest(".tab");
    if (!tab) return;
    $$("#shop-tabs .tab").forEach(t => t.classList.remove("active"));
    tab.classList.add("active");

    const tabId = tab.dataset.tab;
    if (tabId === "crates") {
      // Show crate history panel, hide shop grid
      const sg = $("shop-grid");
      if (sg) sg.style.display = "none";
      const vg = $("vehicle-upgrade-grid");
      if (vg) vg.style.display = "none";
      const cp = $("crate-history-panel");
      if (cp) cp.style.display = "block";
      refreshCrateHistory();
    } else if (tabId === "vehicles") {
      // Show vehicle upgrades, hide other panels
      const sg = $("shop-grid");
      if (sg) sg.style.display = "none";
      const cp = $("crate-history-panel");
      if (cp) cp.style.display = "none";
      const vg = $("vehicle-upgrade-grid");
      if (vg) vg.style.display = "grid";
      refreshVehicleUpgrades();
    } else {
      const sg = $("shop-grid");
      if (sg) sg.style.display = "grid";
      const cp = $("crate-history-panel");
      if (cp) cp.style.display = "none";
      const vg = $("vehicle-upgrade-grid");
      if (vg) vg.style.display = "none";
      refreshShop();
    }
  });

  // ─── Arsenal Tabs ──────────────────────────────────────────────

  $("arsenal-tabs")?.addEventListener("click", (e) => {
    const tab = e.target.closest(".tab");
    if (!tab) return;
    $$("#arsenal-tabs .tab").forEach(t => t.classList.remove("active"));
    tab.classList.add("active");
    $$("#arsenal-tabs ~ .tab-content").forEach(t => t.classList.remove("active"));
    const target = $(`arsenal-${tab.dataset.tab}`);
    if (target) target.classList.add("active");

    // Refresh camo data when camos tab is activated
    if (tab.dataset.tab === "camos") {
      refreshCamosTab();
    }
  });

  // ─── Campaign Act Tabs ─────────────────────────────────────────

  $("campaign-act-tabs")?.addEventListener("click", (e) => {
    const tab = e.target.closest(".tab");
    if (!tab) return;
    $$("#campaign-act-tabs .tab").forEach(t => t.classList.remove("active"));
    tab.classList.add("active");
    refreshCampaignBrowser();
  });

  // ─── Operations Card Clicks ────────────────────────────────────

  $("card-pvp")?.addEventListener("click", () => {
    console.log("[UI] card-pvp clicked");
    showGameModeOverlay();
  });
  $("card-survival")?.addEventListener("click", () => {
    console.log("[UI] card-survival clicked");
    showGameModeOverlay();
  });
  $("card-campaign")?.addEventListener("click", () => {
    console.log("[UI] card-campaign clicked");
    // Navigate to campaign panel
    $$(".nav-item").forEach(n => n.classList.remove("active"));
    $$(".panel").forEach(p => p.classList.remove("active"));
    document.querySelector('.nav-item[data-panel="campaign"]')?.classList.add("active");
    $("panel-campaign")?.classList.add("active");
    refreshCampaignBrowser();
  });
  $("card-ranked")?.addEventListener("click", () => {
    $$(".nav-item").forEach(n => n.classList.remove("active"));
    $$(".panel").forEach(p => p.classList.remove("active"));
    document.querySelector('.nav-item[data-panel="ranked"]')?.classList.add("active");
    $("panel-ranked")?.classList.add("active");
    refreshRanked();
  });

  // ─── Game Mode Overlay ─────────────────────────────────────────

  $$(".mode-option").forEach(opt => {
    opt.addEventListener("click", () => {
      console.log("[UI] mode-option clicked:", opt.dataset.mode, "map:", opt.dataset.map);
      window.__pendingMode = opt.dataset.mode;
      window.__pendingMap = opt.dataset.map || 'default';
      showOperatorSelection();
    });
  });

  // ─── Operator Confirm Button ────────────────────────────────
  // ─── Operator Confirm (sidebar) ───────────────────────────
  $('op-confirm-btn')?.addEventListener('click', () => {
    console.log("[UI] sidebar op-confirm clicked");
    const opId = $('op-confirm-btn').dataset.opId;
    if (!opId) {
      console.warn("[UI] No operator selected");
      return;
    }
    log(`Operator ${opId} selected in Operators panel`, "ok");
  });

  // ─── Operator Confirm (game mode overlay) ─────────────────
  $('mode-op-confirm-btn')?.addEventListener('click', async () => {
    console.log("[UI] mode-op-confirm clicked");
    const opId = $('mode-op-confirm-btn').dataset.opId;
    const mode = window.__pendingMode;
    const mapId = window.__pendingMap || 'default';

    if (!mode) {
      log("Select a mission type first", "err");
      return;
    }

    // Store selected operator if one was chosen
    if (opId && gameClient && gameClient.operatorSelector) {
      const toggle = document.querySelector('#mode-op-toggle');
      const isAtk = toggle?.querySelector('.active')?.dataset?.side === 'attacker';
      if (isAtk) gameClient.operatorSelector.setAttacker(opId);
      else gameClient.operatorSelector.setDefender(opId);
    }

    // Clear stored state
    window.__pendingMode = null;
    window.__pendingMap = null;
    const confirmBtn = $('mode-op-confirm-btn');
    confirmBtn.disabled = true;
    delete confirmBtn.dataset.opId;

    // Deploy — startGame handles hideGameModeOverlay + error handling
    try {
      await startGame(mode, mapId);
    } catch (e) {
      log(`Deployment failed: ${e.message || 'Unknown error'}`, "err");
      console.error("[DEPLOY]", e);
      hideGameModeOverlay();
    }
  });

  // ─── Operator Side Toggle (sidebar) ────────────────────────
  document.querySelector('#op-toggle')?.addEventListener('click', (e) => {
    const btn = e.target.closest('button');
    if (!btn) return;
    btn.closest('.op-toggle').querySelectorAll('button').forEach(b => b.classList.remove('active'));
    btn.classList.add('active');
    renderOperatorGrid(btn.dataset.side);
    const confirmBtn = $('op-confirm-btn');
    confirmBtn.disabled = true;
    delete confirmBtn.dataset.opId;
  });

  // ─── Operator Side Toggle (game mode overlay) ──────────────
  document.querySelector('#mode-op-toggle')?.addEventListener('click', (e) => {
    const btn = e.target.closest('button');
    if (!btn) return;
    btn.closest('.op-toggle').querySelectorAll('button').forEach(b => b.classList.remove('active'));
    btn.classList.add('active');
    renderOperatorGrid(btn.dataset.side);
    const confirmBtn = $('mode-op-confirm-btn');
    confirmBtn.disabled = true;
    delete confirmBtn.dataset.opId;
  });

  $("mode-overlay-back")?.addEventListener("click", hideGameModeOverlay);

  // ─── Login / Register ──────────────────────────────────────────

  $("login-form")?.addEventListener("submit", async (e) => {
    e.preventDefault();
    $("login-error").textContent = "";
    const username = $("username").value.trim();
    const password = $("password").value;
    if (!validUsername(username)) { $("login-error").textContent = "Invalid callsign (3-32 chars, a-z 0-9 _)"; return; }
    if (!validPassword(password)) { $("login-error").textContent = "Passphrase must be 12-128 characters"; return; }
    try {
      await api.login(username, password);
      log(`Deployed as ${username}`, "ok");
      $("login-error").textContent = "";
      $("login-panel").classList.add("hidden");
      const p = await refreshProfile();
      if (p) {
        api._myId = p.id;
        // Show main UI
        $("top-bar").style.display = "flex";
        $("main-content").style.display = "flex";
        // Pre-fetch all panels
        initFriendNav();
        initNewFeaturesNav();
        initShopPanel();
        initLobbyPanel();
        refreshServiceRecord();
        refreshCommendations();
        refreshLeaderboard();
        refreshShop();
        refreshArsenal();
        refreshCampaignBrowser();
        refreshBattlePass();
        refreshRanked();
      }
      // Initialize story/survival systems — pass deploy callback
      initStory(api, (sessionId) => startCampaignCombat(sessionId));
      initSpecOps(api, () => gameClient, (sessionId) => startSurvivalBossCombat(sessionId));
    } catch (err) {
      const msg = err instanceof ApiError ? err.message : "Network error";
      $("login-error").textContent = msg;
      log(msg, "err");
    }
  });

  $("register-btn")?.addEventListener("click", async () => {
    $("login-error").textContent = "";
    const username = $("username").value.trim();
    const password = $("password").value;
    const faction = $("player-faction").value;
    if (!validUsername(username)) { $("login-error").textContent = "Invalid callsign (3-32 chars, a-z 0-9 _)"; return; }
    if (!validPassword(password)) { $("login-error").textContent = "Passphrase must be 12-128 characters"; return; }
    try {
      await api.register(username, password, faction);
      log(`Recruit ${username} enlisted with ${faction}. Now deploy.`, "ok");
      $("login-error").textContent = "✓ Enlisted! Enter credentials and deploy.";
      $("login-error").style.color = "var(--green)";
    } catch (err) {
      console.error("REGISTER ERROR:", err, err instanceof ApiError ? "ApiError" : typeof err);
      $("login-error").textContent = err instanceof ApiError ? err.message : (err.message || "Network error");
    }
  });

  // ─── Logout ────────────────────────────────────────────────────

  $("logout-btn")?.addEventListener("click", () => {
    api.logout();
    if (gameClient) { gameClient.stop(); gameClient = null; }
    $("game-container").classList.remove("active");
    $("login-panel").classList.remove("hidden");
    $("top-bar").hidden = true;
    $("nav-sidebar").hidden = true;
    log("Disconnected", "info");
  });

  // ─── Weapon Detail Close ────────────────────────────────────────

  $("weapon-detail-close")?.addEventListener("click", hideWeaponDetail);
  $("weapon-detail-backdrop")?.addEventListener("click", hideWeaponDetail);

  // ─── Tutorial Init ─────────────────────────────────────────---
  initTutorial();
  // Initialize social systems (chat, voice)
  try { initSocialSystems(); } catch(e) { console.warn("Social systems init failed:", e); }
  // Tutorial button handler registered inside initTutorial (includes step reset)

  // ─── Audio Controls ────────────────────────────────────────────

  $("audio-mute-btn")?.addEventListener("click", () => {
    if (gameClient?.audio) {
      const muted = gameClient.audio.toggleMute();
      $("audio-mute-btn").textContent = muted ? "🔇" : "🔊";
    }
  });

  $("audio-volume-slider")?.addEventListener("input", (e) => {
    const vol = parseInt(e.target.value, 10) / 100;
    if (gameClient?.audio) gameClient.audio.setMasterVolume(vol);
  });

  log("Command console ready. Deploy to begin.", "info");
});
