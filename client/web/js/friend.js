// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — FRIEND SYSTEM MODULE
// Friend requests, friends list, player search, lobby invites
// ═════════════════════════════════════════════════════════════════════

import { ApiClient, ApiError } from "./api.js";

const api = window.__api || new ApiClient(window.FRONTLINE_API_URL || "/api");

const $ = (id) => document.getElementById(id);

// ─── State ──────────────────────────────────────────────────────────────

let friendsList = [];
let incomingRequests = [];
let lobbyInvites = [];

// ─── Init Friend Nav Panel ────────────────────────────────────────────
// Adds the Friends nav item to the sidebar and creates the panel content div.
// Called once after login to set up the DOM structure.

export function initFriendNav() {
  const mainContent = document.querySelector(".main-content");
  const navSidebar = document.querySelector(".nav-sidebar");
  if (!mainContent || !navSidebar) return;

  // Check if already exists
  if (document.getElementById("panel-friends")) return;

  // Add nav item before the nav-footer
  const footer = navSidebar.querySelector(".nav-footer");
  const navItem = document.createElement("div");
  navItem.className = "nav-item";
  navItem.setAttribute("data-panel", "friends");
  navItem.innerHTML = `<span class="icon">🤝</span><span>Friends</span>`;

  if (footer) {
    navSidebar.insertBefore(navItem, footer);
  } else {
    navSidebar.appendChild(navItem);
  }

  // Add panel div
  const panel = document.createElement("div");
  panel.id = "panel-friends";
  panel.className = "panel";
  panel.innerHTML = `
    <div class="panel-header">
      <h2>🤝 COMMANDERS</h2>
      <div class="subtitle">Friends, requests &amp; lobby invites</div>
    </div>
    <div id="friend-content"></div>
  `;
  mainContent.appendChild(panel);
}

// ─── Init Friend Panel Content ──────────────────────────────────────────

export async function initFriendPanel() {
  const content = document.getElementById("friend-content");
  if (!content) return;

  // Create the panel structure
  content.innerHTML = `
    <div style="margin-bottom:16px;">
      <div style="display:flex;gap:8px;">
        <input type="text" id="friend-search-input" placeholder="Search players by name or ID..."
          style="flex:1;padding:10px 14px;background:rgba(0,0,0,0.3);border:1px solid var(--border);
          border-radius:var(--radius-sm);color:var(--text);font-family:'Share Tech Mono',monospace;
          font-size:13px;outline:none;">
        <button id="friend-search-btn" class="btn btn-sm btn-primary" style="padding:8px 16px;">SEARCH</button>
      </div>
      <div id="friend-search-results" style="margin-top:8px;"></div>
    </div>

    <div class="tab-bar" id="friend-tabs">
      <span class="tab active" data-tab="friends">👥 Friends</span>
      <span class="tab" data-tab="requests">📩 Requests <span id="request-badge" style="display:none;background:var(--red);color:#fff;padding:1px 5px;border-radius:8px;font-size:9px;margin-left:4px;"></span></span>
      <span class="tab" data-tab="invites">📨 Invites <span id="invite-badge" style="display:none;background:var(--gold);color:#000;padding:1px 5px;border-radius:8px;font-size:9px;margin-left:4px;"></span></span>
    </div>
    <div id="friend-tab-content"></div>
  `;

  // Tab switching
  const tabs = content.querySelectorAll("#friend-tabs .tab");
  tabs.forEach((tab) => {
    tab.addEventListener("click", () => {
      tabs.forEach((t) => t.classList.remove("active"));
      tab.classList.add("active");
      renderTab(tab.dataset.tab);
    });
  });

  // Search
  const searchInput = $("friend-search-input");
  const searchBtn = $("friend-search-btn");
  if (searchInput && searchBtn) {
    let debounceTimer;
    searchInput.addEventListener("input", () => {
      clearTimeout(debounceTimer);
      debounceTimer = setTimeout(() => {
        if (searchInput.value.length >= 2) searchPlayers(searchInput.value);
      }, 400);
    });
    searchBtn.addEventListener("click", () => {
      if (searchInput.value.length >= 2) searchPlayers(searchInput.value);
    });
    searchInput.addEventListener("keydown", (e) => {
      if (e.key === "Enter" && searchInput.value.length >= 2) searchPlayers(searchInput.value);
    });
  }

  // Load data
  await refreshFriends();
  renderTab("friends");
}

async function refreshFriends() {
  try {
    const [friendsData, requestsData, invitesData] = await Promise.all([
      api.request("GET", "/friends/list").catch(() => ({ friends: [] })),
      api.request("GET", "/friends/requests").catch(() => ({ requests: [] })),
      api.request("GET", "/friends/lobby-invites").catch(() => ({ invites: [] })),
    ]);

    friendsList = friendsData.friends || [];
    incomingRequests = requestsData.requests || [];
    lobbyInvites = invitesData.invites || [];

    // Update badges
    const reqBadge = $("request-badge");
    const invBadge = $("invite-badge");
    if (reqBadge) {
      reqBadge.textContent = incomingRequests.length;
      reqBadge.style.display = incomingRequests.length > 0 ? "inline" : "none";
    }
    if (invBadge) {
      invBadge.textContent = lobbyInvites.length;
      invBadge.style.display = lobbyInvites.length > 0 ? "inline" : "none";
    }
  } catch {
    // Silently handle
  }
}

function renderTab(tabId) {
  const content = $("friend-tab-content");
  if (!content) return;

  switch (tabId) {
    case "friends":
      renderFriendsList(content);
      break;
    case "requests":
      renderRequestsList(content);
      break;
    case "invites":
      renderInvitesList(content);
      break;
  }
}

// ─── Friends List ─────────────────────────────────────────────────────────

function renderFriendsList(container) {
  const accepted = friendsList.filter((f) => f.status === "accepted");
  const pending = friendsList.filter((f) => f.status === "pending");

  let html = "";

  if (accepted.length === 0 && pending.length === 0) {
    html = `<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">
      <div style="font-size:40px;margin-bottom:8px;">🤝</div>
      <div>No friends yet. Search for players to add!</div>
    </div>`;
    container.innerHTML = html;
    return;
  }

  if (accepted.length > 0) {
    html += `<div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:1px;margin-bottom:6px;">Friends (${accepted.length})</div>`;
    html += `<div style="display:flex;flex-direction:column;gap:4px;margin-bottom:16px;">`;
    for (const f of accepted) {
      html += renderFriendRow(f, false);
    }
    html += `</div>`;
  }

  if (pending.length > 0) {
    html += `<div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:1px;margin-bottom:6px;">Sent Requests (${pending.length})</div>`;
    html += `<div style="display:flex;flex-direction:column;gap:4px;margin-bottom:16px;">`;
    for (const f of pending) {
      html += renderFriendRow(f, true);
    }
    html += `</div>`;
  }

  container.innerHTML = html;

  // Bind buttons
  container.querySelectorAll(".friend-remove-btn").forEach((btn) => {
    btn.addEventListener("click", async () => {
      const friendId = parseInt(btn.dataset.friendId);
      try {
        await api.request("POST", "/friends/remove", { json: { friend_id: friendId } });
        await refreshFriends();
        renderTab("friends");
      } catch (err) {
        console.error("Failed to remove friend:", err);
      }
    });
  });
}

function renderFriendRow(f, isPending) {
  const isOnline = f.is_online;
  const statusColor = isPending ? "var(--gold)" : isOnline ? "var(--green)" : "var(--text-dim)";
  const statusText = isPending ? "PENDING" : isOnline ? "ONLINE" : "OFFLINE";

  return `<div style="display:flex;align-items:center;gap:10px;padding:10px 14px;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius-sm);">
    <div style="width:32px;height:32px;border-radius:50%;background:linear-gradient(135deg,var(--accent),var(--accent-dark));display:flex;align-items:center;justify-content:center;font-size:14px;color:#fff;font-weight:700;">
      ${(f.username || "?").charAt(0).toUpperCase()}
    </div>
    <div style="flex:1;">
      <div style="font-size:13px;color:var(--text-bright);font-weight:600;">${escapeHtml(f.username || "Unknown")}</div>
      <div style="font-size:10px;color:var(--text-dim);">LVL ${f.level || 1}</div>
    </div>
    <span style="font-size:10px;color:${statusColor};font-weight:600;text-transform:uppercase;letter-spacing:1px;">${statusText}</span>
    <button class="btn btn-sm btn-danger friend-remove-btn" data-friend-id="${f.friend_id}" style="padding:4px 8px;font-size:10px;">✕</button>
  </div>`;
}

// ─── Requests List ──────────────────────────────────────────────────────

function renderRequestsList(container) {
  if (incomingRequests.length === 0) {
    container.innerHTML = `<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">
      <div style="font-size:40px;margin-bottom:8px;">📩</div>
      <div>No pending friend requests.</div>
    </div>`;
    return;
  }

  let html = `<div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:1px;margin-bottom:6px;">Incoming Requests (${incomingRequests.length})</div>`;
  html += `<div style="display:flex;flex-direction:column;gap:4px;">`;

  for (const f of incomingRequests) {
    html += `<div style="display:flex;align-items:center;gap:10px;padding:10px 14px;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius-sm);">
      <div style="width:32px;height:32px;border-radius:50%;background:linear-gradient(135deg,var(--gold),#b89330);display:flex;align-items:center;justify-content:center;font-size:14px;color:#fff;font-weight:700;">
        ${(f.username || "?").charAt(0).toUpperCase()}
      </div>
      <div style="flex:1;">
        <div style="font-size:13px;color:var(--text-bright);font-weight:600;">${escapeHtml(f.username || "Unknown")}</div>
        <div style="font-size:10px;color:var(--text-dim);">LVL ${f.level || 1} · sent ${timeAgo(f.created_at)}</div>
      </div>
      <button class="btn btn-sm btn-primary friend-accept-btn" data-sender-id="${f.player_id}" style="padding:4px 10px;font-size:10px;">✓ ACCEPT</button>
      <button class="btn btn-sm btn-secondary friend-decline-btn" data-sender-id="${f.player_id}" style="padding:4px 10px;font-size:10px;">✕</button>
    </div>`;
  }

  html += `</div>`;
  container.innerHTML = html;

  container.querySelectorAll(".friend-accept-btn").forEach((btn) => {
    btn.addEventListener("click", async () => {
      const senderId = parseInt(btn.dataset.senderId);
      try {
        await api.request("POST", "/friends/accept", { json: { sender_id: senderId } });
        await refreshFriends();
        renderTab("requests");
      } catch (err) {
        console.error("Failed to accept:", err);
      }
    });
  });

  container.querySelectorAll(".friend-decline-btn").forEach((btn) => {
    btn.addEventListener("click", async () => {
      const senderId = parseInt(btn.dataset.senderId);
      try {
        await api.request("POST", "/friends/decline", { json: { sender_id: senderId } });
        await refreshFriends();
        renderTab("requests");
      } catch (err) {
        console.error("Failed to decline:", err);
      }
    });
  });
}

// ─── Invites List ───────────────────────────────────────────────────────

function renderInvitesList(container) {
  if (lobbyInvites.length === 0) {
    container.innerHTML = `<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">
      <div style="font-size:40px;margin-bottom:8px;">📨</div>
      <div>No lobby invites.</div>
      <div style="font-size:11px;margin-top:4px;">Friends can invite you from their friends list.</div>
    </div>`;
    return;
  }

  let html = `<div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:1px;margin-bottom:6px;">Lobby Invites (${lobbyInvites.length})</div>`;
  html += `<div style="display:flex;flex-direction:column;gap:4px;">`;

  for (const inv of lobbyInvites) {
    html += `<div style="display:flex;align-items:center;gap:10px;padding:10px 14px;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius-sm);">
      <span style="font-size:24px;">🎮</span>
      <div style="flex:1;">
        <div style="font-size:13px;color:var(--text-bright);font-weight:600;">${escapeHtml(inv.inviter_name || "Unknown")}</div>
        <div style="font-size:10px;color:var(--text-dim);">wants you to join their lobby</div>
      </div>
      <button class="btn btn-sm btn-primary invite-accept-btn" data-invite-id="${inv.id}" style="padding:4px 10px;font-size:10px;">✓ JOIN</button>
      <button class="btn btn-sm btn-secondary invite-decline-btn" data-invite-id="${inv.id}" style="padding:4px 10px;font-size:10px;">✕</button>
    </div>`;
  }

  html += `</div>`;
  container.innerHTML = html;

  container.querySelectorAll(".invite-accept-btn").forEach((btn) => {
    btn.addEventListener("click", async () => {
      const inviteId = parseInt(btn.dataset.inviteId);
      try {
        await api.request("POST", "/friends/lobby-invite-respond", { json: { invite_id: inviteId, accept: true } });
        await refreshFriends();
        renderTab("invites");
      } catch (err) {
        console.error("Failed to accept invite:", err);
      }
    });
  });

  container.querySelectorAll(".invite-decline-btn").forEach((btn) => {
    btn.addEventListener("click", async () => {
      const inviteId = parseInt(btn.dataset.inviteId);
      try {
        await api.request("POST", "/friends/lobby-invite-respond", { json: { invite_id: inviteId, accept: false } });
        await refreshFriends();
        renderTab("invites");
      } catch (err) {
        console.error("Failed to decline invite:", err);
      }
    });
  });
}

// ─── Player Search ──────────────────────────────────────────────────────

async function searchPlayers(query) {
  const resultsEl = $("friend-search-results");
  if (!resultsEl) return;

  try {
    const data = await api.request("GET", `/friends/search?q=${encodeURIComponent(query)}&limit=20`);
    const players = data?.players || [];

    if (players.length === 0) {
      resultsEl.innerHTML = `<div style="font-size:12px;color:var(--text-dim);padding:12px;">No players found.</div>`;
      return;
    }

    let html = `<div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:1px;margin-bottom:6px;">Results (${players.length})</div>`;
    html += `<div style="display:flex;flex-direction:column;gap:4px;">`;

    for (const p of players) {
      const friendStatus = p.friend_status || "none";
      let actionBtn = "";
      let actionDisabled = false;

      if (friendStatus === "accepted") {
        actionBtn = `<span style="font-size:10px;color:var(--green);font-weight:600;">✓ FRIENDS</span>`;
        actionDisabled = true;
      } else if (friendStatus === "pending") {
        actionBtn = `<span style="font-size:10px;color:var(--gold);font-weight:600;">⏳ PENDING</span>`;
        actionDisabled = true;
      } else if (friendStatus === "blocked") {
        actionBtn = `<span style="font-size:10px;color:var(--red);font-weight:600;">🚫 BLOCKED</span>`;
        actionDisabled = true;
      } else {
        actionBtn = `<button class="btn btn-sm btn-cyan friend-add-btn" data-target-id="${p.id}" style="padding:4px 10px;font-size:10px;">＋ ADD</button>`;
      }

      const factionColors = {
        iron_wolves: "var(--cyan)", shadow_syndicate: "var(--purple)",
        crimson_dawn: "var(--red)", unaligned: "var(--text-dim)",
      };

      html += `<div style="display:flex;align-items:center;gap:10px;padding:10px 14px;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius-sm);">
        <div style="width:32px;height:32px;border-radius:50%;background:${factionColors[p.faction] || "#333"};display:flex;align-items:center;justify-content:center;font-size:14px;color:#fff;font-weight:700;">
          ${(p.username || "?").charAt(0).toUpperCase()}
        </div>
        <div style="flex:1;">
          <div style="font-size:13px;color:var(--text-bright);font-weight:600;">${escapeHtml(p.username || "Unknown")}</div>
          <div style="font-size:10px;color:var(--text-dim);">LVL ${p.level || 1} · #${p.id}</div>
        </div>
        ${actionBtn}
      </div>`;
    }

    html += `</div>`;
    resultsEl.innerHTML = html;

    // Bind add buttons
    resultsEl.querySelectorAll(".friend-add-btn").forEach((btn) => {
      btn.addEventListener("click", async () => {
        const targetId = parseInt(btn.dataset.targetId);
        try {
          await api.request("POST", "/friends/request", { json: { target_id: targetId } });
          btn.textContent = "✓ SENT";
          btn.disabled = true;
          // Refresh after brief delay
          setTimeout(() => searchPlayers(query), 1000);
        } catch (err) {
          btn.textContent = err instanceof ApiError ? err.message : "FAILED";
          btn.style.borderColor = "var(--red)";
        }
      });
    });
  } catch {
    resultsEl.innerHTML = `<div style="font-size:12px;color:var(--red);padding:12px;">Search failed.</div>`;
  }
}

// ─── Friend Notification (for in-game overlay) ──────────────────────────

export function showFriendNotification(message, type = "info") {
  const colors = { info: "var(--cyan)", success: "var(--green)", error: "var(--red)", request: "var(--gold)" };
  const icons = { info: "ℹ️", success: "✅", error: "⛔", request: "🤝" };

  const toast = document.createElement("div");
  toast.style.cssText = `
    position:fixed; bottom:80px; right:24px; z-index:2000;
    padding:10px 16px; background:rgba(10,13,20,0.9); border:1px solid ${colors[type] || "var(--border)"};
    border-radius:var(--radius-sm); font-family:'Share Tech Mono',monospace;
    font-size:12px; color:var(--text); backdrop-filter:blur(8px);
    animation:slideUp 0.3s ease; max-width:320px;
  `;
  toast.innerHTML = `<span style="margin-right:6px;">${icons[type] || "ℹ️"}</span>${escapeHtml(message)}`;
  document.body.appendChild(toast);
  setTimeout(() => {
    toast.style.opacity = "0";
    toast.style.transition = "opacity 0.3s";
    setTimeout(() => toast.remove(), 300);
  }, 4000);
}

// ─── Helpers ─────────────────────────────────────────────────────────────

function escapeHtml(str) {
  if (!str) return "";
  const div = document.createElement("div");
  div.textContent = str;
  return div.innerHTML;
}

function timeAgo(dateStr) {
  if (!dateStr) return "";
  const now = Date.now();
  const then = new Date(dateStr).getTime();
  const diff = now - then;
  const mins = Math.floor(diff / 60000);
  if (mins < 1) return "just now";
  if (mins < 60) return `${mins}m ago`;
  const hrs = Math.floor(mins / 60);
  if (hrs < 24) return `${hrs}h ago`;
  const days = Math.floor(hrs / 24);
  return `${days}d ago`;
}
