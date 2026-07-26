// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — SOCIAL SYSTEMS MODULE
// Global chat, clan management, enhanced leaderboard, voice chat
// ═════════════════════════════════════════════════════════════════════

import { ApiClient, ApiError } from "./api.js";

// Use the global api instance from app.js, or create one if not available.
// When imported by app.js, it already sets `window.__api = api` after login.
const api = window.__api || new ApiClient(window.FRONTLINE_API_URL || "/api");

// Re-export for use by app.js
export { api as socialApi };

// ─── DOM Shortcut ─────────────────────────────────────────────────

const $ = (id) => document.getElementById(id);

// ─── Global Chat System ───────────────────────────────────────────

// In-memory message cache
const chatCache = {
  global: [],
  team: [],
  clan: [],
};

let currentChatChannel = "global";
let chatWebSocket = null;

export function initChatSystem() {
  const chatContainer = document.getElementById("chat-messages");
  const chatInput = document.getElementById("chat-input");
  const chatSend = document.getElementById("chat-send-btn");
  const chatTabs = document.getElementById("chat-channel-tabs");

  if (!chatContainer || !chatInput || !chatSend) return;

  // Channel tabs
  if (chatTabs) {
    chatTabs.querySelectorAll(".tab").forEach((tab) => {
      tab.addEventListener("click", () => {
        chatTabs.querySelectorAll(".tab").forEach((t) => t.classList.remove("active"));
        tab.classList.add("active");
        currentChatChannel = tab.dataset.channel || "global";
        renderChatMessages(currentChatChannel);
        // Load history
        loadChatHistory(currentChatChannel);
      });
    });
  }

  // Send message on button click
  chatSend.addEventListener("click", () => sendChatMessage());

  // Send on Enter key
  chatInput.addEventListener("keydown", (e) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      sendChatMessage();
    }
  });

  // Load initial history
  loadChatHistory("global");
}

async function loadChatHistory(channel) {
  try {
    const data = await api.request("GET", `/chat/history?channel=${channel}&limit=50`);
    if (data?.messages) {
      chatCache[channel] = data.messages;
      renderChatMessages(channel);
    }
  } catch {
    // Chat not available yet
  }
}

async function sendChatMessage() {
  const input = document.getElementById("chat-input");
  const content = input?.value?.trim();
  if (!content) return;

  try {
    await api.request("POST", "/chat/send", {
      json: { channel: currentChatChannel, content },
    });
    input.value = "";
    // Reload history after sending
    await loadChatHistory(currentChatChannel);
  } catch (err) {
    const msg = err instanceof ApiError ? err.message : "Failed to send";
    const errorEl = document.getElementById("chat-error");
    if (errorEl) {
      errorEl.textContent = msg;
      setTimeout(() => { errorEl.textContent = ""; }, 3000);
    }
  }
}

function renderChatMessages(channel) {
  const container = document.getElementById("chat-messages");
  if (!container) return;

  const messages = chatCache[channel] || [];
  if (messages.length === 0) {
    container.innerHTML = '<div class="chat-empty">No messages yet. Break the silence, soldier.</div>';
    return;
  }

  container.innerHTML = messages
    .map((m) => {
      const isSystem = m.sender_id === 0 || m.sender === "SYSTEM";
      const time = m.timestamp ? new Date(m.timestamp).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }) : "";
      return `<div class="chat-msg ${isSystem ? "system" : ""}">
        <span class="chat-time">${time}</span>
        <span class="chat-sender" style="color:${isSystem ? "var(--gold)" : "var(--cyan)"}">${isSystem ? "SYSTEM" : m.sender}</span>
        <span class="chat-content">${escapeHtml(m.content)}</span>
      </div>`;
    })
    .join("");

  // Scroll to bottom
  container.scrollTop = container.scrollHeight;
}

// ─── In-Game Chat (Team Chat Overlay) ─────────────────────────────

export function showGameChat() {
  const overlay = document.getElementById("game-chat-overlay");
  if (overlay) overlay.style.display = "block";
}

export function hideGameChat() {
  const overlay = document.getElementById("game-chat-overlay");
  if (overlay) overlay.style.display = "none";
}

export function addGameChatMessage(sender, content, isSystem = false) {
  const container = document.getElementById("game-chat-messages");
  if (!container) return;

  const msgEl = document.createElement("div");
  msgEl.className = `game-chat-msg ${isSystem ? "system" : ""}`;
  msgEl.innerHTML = `<span style="color:${isSystem ? "var(--gold)" : "var(--cyan)"};font-weight:600;">${escapeHtml(sender)}</span>: ${escapeHtml(content)}`;
  container.appendChild(msgEl);

  // Keep last 20 messages
  while (container.children.length > 20) {
    container.removeChild(container.firstChild);
  }

  // Auto-scroll
  container.scrollTop = container.scrollHeight;

  // Auto-hide after 5 seconds if not actively chatting
  if (!isSystem) {
    clearTimeout(container._hideTimeout);
    container._hideTimeout = setTimeout(() => {
      if (container) {
        const overlay = document.getElementById("game-chat-overlay");
        if (overlay && !overlay.classList.contains("chat-input-active")) {
          overlay.classList.remove("active");
        }
      }
    }, 8000);
  }
}

// ─── Clan System ─────────────────────────────────────────────────

export async function refreshClanPanel() {
  const content = document.getElementById("clan-content");
  if (!content) return;

  try {
    // Check if player is in a clan
    const mine = await api.request("GET", "/clans/mine").catch(() => null);
    if (!mine) {
      renderClanSearch();
      return;
    }

    // Get members, perks, requests
    const [membersData, perksData, requestsData] = await Promise.all([
      api.request("GET", "/clans/members").catch(() => ({ members: [] })),
      api.request("GET", "/clans/perks").catch(() => ({ perks: [], clan_level: 1 })),
      api.request("GET", "/clans/join-requests").catch(() => ({ requests: [] })),
    ]);

    renderClanDashboard(mine, membersData.members || [], perksData, requestsData.requests || []);
  } catch {
    renderClanSearch();
  }
}

function renderClanDashboard(clan, members, perksData, requests) {
  const content = document.getElementById("clan-content");
  if (!content) return;

  const isLeader = clan.leader_id === api._myId;
  const isOfficer = members.some((m) => m.player_id === api._myId && m.role === "officer");

  // Clan header
  let html = `
    <div class="clan-header" style="background:linear-gradient(135deg, ${clan.banner_color || "#1a1a2e"}33, transparent);border:1px solid ${clan.banner_color || "#333"}44;border-radius:var(--radius);padding:20px;margin-bottom:16px;">
      <div style="display:flex;justify-content:space-between;align-items:center;">
        <div>
          <div style="font-size:20px;font-weight:700;color:var(--text-bright);letter-spacing:1px;">
            [${clan.tag}] ${clan.name}
          </div>
          <div style="font-size:11px;color:var(--text-dim);margin-top:4px;">${clan.description || ""}</div>
        </div>
        <div style="text-align:right;">
          <div style="font-family:'Orbitron',monospace;font-size:14px;color:var(--gold);">LVL ${clan.level}</div>
          <div style="font-size:10px;color:var(--text-dim);font-family:'Share Tech Mono',monospace;">${clan.member_count}/100 members</div>
        </div>
      </div>
      <div style="margin-top:8px;height:4px;background:var(--bg-primary);border-radius:2px;overflow:hidden;">
        <div style="height:100%;width:${Math.min(clan.xp / 500, 100)}%;background:linear-gradient(90deg,var(--gold),var(--accent));border-radius:2px;"></div>
      </div>
    </div>

    <div style="display:flex;gap:12px;margin-bottom:16px;">
      <div class="clan-stat-box" style="flex:1;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:14px;text-align:center;">
        <div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:1px;">XP</div>
        <div style="font-family:'Share Tech Mono',monospace;font-size:18px;color:var(--gold);">${clan.xp.toLocaleString()}</div>
      </div>
      <div class="clan-stat-box" style="flex:1;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:14px;text-align:center;">
        <div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:1px;">Level</div>
        <div style="font-family:'Orbitron',monospace;font-size:18px;color:var(--accent);">${clan.level}</div>
      </div>
      <div class="clan-stat-box" style="flex:1;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:14px;text-align:center;">
        <div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:1px;">Members</div>
        <div style="font-family:'Share Tech Mono',monospace;font-size:18px;color:var(--cyan);">${clan.member_count}</div>
      </div>
    </div>`;

  // Perks
  if (perksData.perks?.length > 0) {
    html += `<div style="margin-bottom:16px;">
      <div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:2px;margin-bottom:8px;">🎖 Clan Perks</div>
      <div style="display:flex;flex-wrap:wrap;gap:6px;">`;
    for (const perk of perksData.perks) {
      html += `<span style="padding:4px 10px;background:rgba(212,168,68,0.1);border:1px solid rgba(212,168,68,0.3);border-radius:var(--radius-sm);font-size:10px;color:var(--gold);">
        ${perk.name}: ${perk.description}
      </span>`;
    }
    html += `</div></div>`;
  }

  // Members
  html += `<div style="margin-bottom:16px;">
    <div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:2px;margin-bottom:8px;">👥 Members</div>
    <div style="display:flex;flex-direction:column;gap:4px;">`;
  for (const m of members) {
    const roleColors = { leader: "var(--accent)", officer: "var(--gold)", member: "var(--cyan)", recruit: "var(--text-dim)" };
    const roleIcons = { leader: "👑", officer: "★", member: "•", recruit: "○" };
    const roleColor = roleColors[m.role] || "var(--text-dim)";
    const isMe = m.player_id === api._myId;
    html += `<div style="display:flex;align-items:center;gap:8px;padding:8px 12px;background:${isMe ? 'rgba(224,86,58,0.08)' : 'var(--bg-card)'};border:1px solid ${isMe ? 'var(--accent)' : 'var(--border)'};border-radius:var(--radius-sm);">
      <span style="color:${roleColor};">${roleIcons[m.role] || "•"}</span>
      <span style="flex:1;font-size:13px;color:var(--text-bright);font-weight:${isMe ? 700 : 400};">${m.username}${isMe ? ' (YOU)' : ''}</span>
      <span style="font-size:10px;color:${roleColor};text-transform:uppercase;letter-spacing:1px;">${m.role}</span>
    </div>`;
  }
  html += `</div></div>`;

  // Join Requests (for leader/officers)
  if ((isLeader || isOfficer) && requests.length > 0) {
    html += `<div style="margin-bottom:16px;">
      <div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:2px;margin-bottom:8px;">📩 Join Requests (${requests.length})</div>`;
    for (const req of requests) {
      html += `<div style="display:flex;align-items:center;gap:8px;padding:8px 12px;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius-sm);margin-bottom:4px;">
        <span style="flex:1;font-size:13px;color:var(--text-bright);">${req.username}</span>
        <button class="btn btn-sm btn-primary clan-req-btn" data-req-id="${req.id}" data-approve="true" style="padding:3px 10px;font-size:10px;">✓ APPROVE</button>
        <button class="btn btn-sm btn-danger clan-req-btn" data-req-id="${req.id}" data-approve="false" style="padding:3px 10px;font-size:10px;">✗ REJECT</button>
      </div>`;
    }
    html += `</div>`;
  }

  // Actions
  html += `<div style="display:flex;gap:8px;margin-top:8px;">`;
  if (!isLeader) {
    html += `<button class="btn btn-sm btn-secondary" id="clan-leave-btn" style="flex:1;">LEAVE CLAN</button>`;
  }
  html += `</div>`;

  content.innerHTML = html;

  // Bind leave button
  const leaveBtn = document.getElementById("clan-leave-btn");
  if (leaveBtn) {
    leaveBtn.addEventListener("click", async () => {
      if (!confirm("Leave your clan?")) return;
      try {
        await api.request("POST", "/clans/leave");
        await refreshClanPanel();
      } catch (err) {
        console.error("Failed to leave clan:", err);
      }
    });
  }

  // Bind request buttons
  content.querySelectorAll(".clan-req-btn").forEach((btn) => {
    btn.addEventListener("click", async () => {
      const reqId = parseInt(btn.dataset.reqId);
      const approve = btn.dataset.approve === "true";
      try {
        await api.request("POST", "/clans/respond-join", {
          json: { request_id: reqId, approve },
        });
        await refreshClanPanel();
      } catch (err) {
        console.error("Failed to respond:", err);
      }
    });
  });
}

function renderClanSearch() {
  const content = document.getElementById("clan-content");
  if (!content) return;

  content.innerHTML = `
    <div class="clan-no-clan" style="text-align:center;padding:40px;">
      <div style="font-size:48px;margin-bottom:12px;">⚔️</div>
      <div style="font-size:16px;color:var(--text-bright);font-weight:700;letter-spacing:1px;">No Clan</div>
      <div style="font-size:12px;color:var(--text-dim);margin:8px 0 20px;">Join or create a clan to fight alongside brothers in arms.</div>
      <div style="display:flex;gap:8px;justify-content:center;margin-bottom:20px;">
        <button class="btn btn-primary btn-sm" id="clan-create-show-btn">CREATE CLAN</button>
      </div>
      <div style="margin-bottom:12px;">
        <input type="text" id="clan-search-input" placeholder="Search clans by name or tag..." 
          style="width:300px;max-width:80%;padding:10px 14px;background:rgba(0,0,0,0.3);border:1px solid var(--border);border-radius:var(--radius-sm);
          color:var(--text);font-family:'Share Tech Mono',monospace;font-size:14px;outline:none;">
      </div>
      <div id="clan-search-results"></div>
    </div>

    <!-- Create Clan Modal -->
    <div id="clan-create-modal" style="display:none;position:fixed;top:0;left:0;width:100%;height:100%;z-index:500;background:rgba(0,0,0,0.7);align-items:center;justify-content:center;" class="modal-active">
      <div style="background:var(--bg-panel);border:1px solid var(--border);border-radius:var(--radius-lg);padding:32px;width:400px;max-width:90%;">
        <h3 style="font-family:'Orbitron',monospace;font-size:16px;color:var(--text-bright);margin-bottom:16px;">CREATE CLAN</h3>
        <div class="form-group"><label>Name (3-24 chars)</label><input type="text" id="clan-create-name" maxlength="24" style="width:100%;padding:10px;background:rgba(0,0,0,0.3);border:1px solid var(--border);border-radius:var(--radius-sm);color:var(--text);font-family:'Share Tech Mono',monospace;"></div>
        <div class="form-group" style="margin-top:12px;"><label>Tag (2-6 chars)</label><input type="text" id="clan-create-tag" maxlength="6" style="width:100%;padding:10px;background:rgba(0,0,0,0.3);border:1px solid var(--border);border-radius:var(--radius-sm);color:var(--text);font-family:'Share Tech Mono',monospace;"></div>
        <div class="form-group" style="margin-top:12px;"><label>Description</label><textarea id="clan-create-desc" rows="2" style="width:100%;padding:10px;background:rgba(0,0,0,0.3);border:1px solid var(--border);border-radius:var(--radius-sm);color:var(--text);font-family:'Share Tech Mono',monospace;"></textarea></div>
        <div class="form-group" style="margin-top:12px;"><label>Banner Color</label><input type="color" id="clan-create-color" value="#e0563a" style="width:100%;height:36px;background:rgba(0,0,0,0.3);border:1px solid var(--border);border-radius:var(--radius-sm);"></div>
        <div style="display:flex;gap:8px;margin-top:16px;">
          <button class="btn btn-primary btn-sm" id="clan-create-confirm" style="flex:1;">CREATE</button>
          <button class="btn btn-secondary btn-sm" id="clan-create-cancel">CANCEL</button>
        </div>
        <div id="clan-create-error" style="font-size:11px;color:var(--red);margin-top:8px;text-align:center;"></div>
      </div>
    </div>
  `;

  // Search clan with debounce
  const searchInput = document.getElementById("clan-search-input");
  if (searchInput) {
    let debounceTimer;
    searchInput.addEventListener("input", () => {
      clearTimeout(debounceTimer);
      debounceTimer = setTimeout(() => searchClans(searchInput.value), 300);
    });
    // Initial search
    setTimeout(() => searchClans(""), 100);
  }

  // Create clan button
  const createBtn = document.getElementById("clan-create-show-btn");
  if (createBtn) {
    createBtn.addEventListener("click", () => {
      document.getElementById("clan-create-modal").style.display = "flex";
    });
  }

  // Create modal buttons
  const cancelBtn = document.getElementById("clan-create-cancel");
  if (cancelBtn) {
    cancelBtn.addEventListener("click", () => {
      document.getElementById("clan-create-modal").style.display = "none";
    });
  }

  const confirmBtn = document.getElementById("clan-create-confirm");
  if (confirmBtn) {
    confirmBtn.addEventListener("click", async () => {
      const name = document.getElementById("clan-create-name")?.value?.trim();
      const tag = document.getElementById("clan-create-tag")?.value?.trim().toUpperCase();
      const desc = document.getElementById("clan-create-desc")?.value?.trim();
      const color = document.getElementById("clan-create-color")?.value || "#e0563a";
      const errorEl = document.getElementById("clan-create-error");

      if (!name || name.length < 3) { errorEl.textContent = "Name must be 3-24 characters"; return; }
      if (!tag || tag.length < 2) { errorEl.textContent = "Tag must be 2-6 characters"; return; }

      try {
        await api.request("POST", "/clans/create", {
          json: { name, tag, description: desc, banner_color: color },
        });
        document.getElementById("clan-create-modal").style.display = "none";
        await refreshClanPanel();
      } catch (err) {
        errorEl.textContent = err instanceof ApiError ? err.message : "Creation failed";
      }
    });
  }
}

async function searchClans(query) {
  const resultsEl = document.getElementById("clan-search-results");
  if (!resultsEl) return;

  try {
    const data = await api.request("GET", `/clans/search?q=${encodeURIComponent(query)}&page=1&page_size=20`);
    if (!data?.clans || data.clans.length === 0) {
      resultsEl.innerHTML = '<div style="color:var(--text-dim);font-size:12px;padding:20px;">No clans found. Create one!</div>';
      return;
    }

    resultsEl.innerHTML = data.clans
      .map(
        (c) => `
      <div class="clan-search-result" style="display:flex;align-items:center;gap:12px;padding:12px 16px;background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);margin-bottom:6px;cursor:pointer;transition:all 0.2s;"
        onmouseover="this.style.borderColor='var(--accent)'" onmouseout="this.style.borderColor='var(--border)'">
        <div style="width:32px;height:32px;border-radius:50%;background:${c.banner_color || "#333"};display:flex;align-items:center;justify-content:center;font-size:12px;font-weight:700;color:#fff;font-family:'Orbitron',monospace;">${c.tag}</div>
        <div style="flex:1;text-align:left;">
          <div style="font-size:13px;font-weight:600;color:var(--text-bright);">${c.name}</div>
          <div style="font-size:10px;color:var(--text-dim);">LVL ${c.level} · ${c.member_count} members</div>
        </div>
        <button class="btn btn-sm btn-primary clan-request-join-btn" data-clan-id="${c.id}" style="padding:4px 10px;font-size:10px;">JOIN</button>
      </div>`
      )
      .join("");

    // Bind join request buttons
    resultsEl.querySelectorAll(".clan-request-join-btn").forEach((btn) => {
      btn.addEventListener("click", async (e) => {
        e.stopPropagation();
        const clanId = parseInt(btn.dataset.clanId);
        try {
          await api.request("POST", "/clans/request-join", { json: { clan_id: clanId } });
          btn.textContent = "✓ SENT";
          btn.disabled = true;
        } catch (err) {
          alert(err instanceof ApiError ? err.message : "Failed to request");
        }
      });
    });
  } catch {
    resultsEl.innerHTML = '<div style="color:var(--red);font-size:12px;padding:20px;">Search failed.</div>';
  }
}

// ─── Enhanced Leaderboard ─────────────────────────────────────────

export async function refreshEnhancedLeaderboard() {
  const content = document.getElementById("leaderboard-content");
  if (!content) return;

  try {
    const [playerData, clanData, rankedData] = await Promise.all([
      api.request("GET", "/leaderboard").catch(() => ({ entries: [] })),
      api.request("GET", "/clans/leaderboard?limit=50").catch(() => ({ entries: [] })),
      api.request("GET", "/ranked/leaderboard?limit=50").catch(() => ({ entries: [] })),
    ]);

    const entries = playerData.entries || [];
    const clans = clanData.entries || [];
    const ranked = rankedData.entries || [];

    let html = `<div class="tab-bar" id="lb-tabs">
      <span class="tab active" data-lb="players">👤 Players</span>
      <span class="tab" data-lb="clans">⚔️ Clans</span>
      <span class="tab" data-lb="ranked">👑 Ranked</span>
    </div>
    <div style="margin-bottom:12px;">
      <input type="text" id="lb-search" placeholder="Search by name..." 
        style="width:200px;padding:8px 12px;background:rgba(0,0,0,0.3);border:1px solid var(--border);border-radius:var(--radius-sm);
        color:var(--text);font-family:'Share Tech Mono',monospace;font-size:12px;outline:none;">
    </div>
    <div id="lb-content"></div>`;

    content.innerHTML = html;

    const tabs = content.querySelectorAll("#lb-tabs .tab");
    const lbContent = document.getElementById("lb-content");

    function renderPlayerLeaderboard() {
      if (entries.length === 0) {
        lbContent.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No leaderboard data yet.</div>';
        return;
      }
      const searchVal = (document.getElementById("lb-search")?.value || "").toLowerCase();
      const filtered = searchVal ? entries.filter(e => (e.username || e.name || "").toLowerCase().includes(searchVal)) : entries;

      if (filtered.length === 0) {
        lbContent.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No players match your search.</div>';
        return;
      }

      let table = '<table style="width:100%;border-collapse:collapse;font-size:13px;">';
      table += '<tr style="border-bottom:1px solid var(--border);color:var(--text-dim);font-size:10px;text-transform:uppercase;letter-spacing:2px;">' +
        '<th style="padding:8px;text-align:left;">#</th><th style="padding:8px;text-align:left;">Operative</th>' +
        '<th style="padding:8px;text-align:center;">Level</th><th style="padding:8px;text-align:center;">Score</th></tr>';
      filtered.forEach((e, i) => {
        const isMe = e.player_id === api._myId;
        const medal = i === 0 ? "🥇" : i === 1 ? "🥈" : i === 2 ? "🥉" : `${i + 1}`;
        table += `<tr style="border-bottom:1px solid var(--border);${isMe ? 'color:var(--accent);font-weight:700;' : ''}">
          <td style="padding:8px;font-size:14px;">${medal}</td>
          <td style="padding:8px;">${e.username || e.name || `P${e.player_id}`}</td>
          <td style="padding:8px;text-align:center;">${e.level || 0}</td>
          <td style="padding:8px;text-align:center;font-family:'Share Tech Mono',monospace;">${e.score || 0}</td></tr>`;
      });
      table += '</table>';
      lbContent.innerHTML = table;
    }

    function renderClanLeaderboard() {
      if (clans.length === 0) {
        lbContent.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No clan leaderboard data yet.</div>';
        return;
      }
      const searchVal = (document.getElementById("lb-search")?.value || "").toLowerCase();
      const filtered = searchVal ? clans.filter(c => c.name.toLowerCase().includes(searchVal)) : clans;

      if (filtered.length === 0) {
        lbContent.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No clans match your search.</div>';
        return;
      }

      let table = '<table style="width:100%;border-collapse:collapse;font-size:13px;">';
      table += '<tr style="border-bottom:1px solid var(--border);color:var(--text-dim);font-size:10px;text-transform:uppercase;letter-spacing:2px;">' +
        '<th style="padding:8px;text-align:left;">#</th><th style="padding:8px;text-align:left;">Clan</th>' +
        '<th style="padding:8px;text-align:center;">Level</th><th style="padding:8px;text-align:center;">XP</th><th style="padding:8px;text-align:center;">Members</th></tr>';
      filtered.forEach((c, i) => {
        table += `<tr style="border-bottom:1px solid var(--border);">
          <td style="padding:8px;">${i + 1}</td>
          <td style="padding:8px;"><span style="color:${c.banner_color || '#888'};font-weight:700;">[${c.tag}]</span> ${c.name}</td>
          <td style="padding:8px;text-align:center;color:var(--gold);font-family:'Orbitron',monospace;">${c.level}</td>
          <td style="padding:8px;text-align:center;font-family:'Share Tech Mono',monospace;">${c.xp?.toLocaleString() || 0}</td>
          <td style="padding:8px;text-align:center;">${c.member_count}</td></tr>`;
      });
      table += '</table>';
      lbContent.innerHTML = table;
    }

    function renderRankedLeaderboard() {
      if (ranked.length === 0) {
        lbContent.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No ranked data yet. Play ranked matches!</div>';
        return;
      }
      const searchVal = (document.getElementById("lb-search")?.value || "").toLowerCase();
      const filtered = searchVal ? ranked.filter(r => (r.username || "").toLowerCase().includes(searchVal)) : ranked;

      if (filtered.length === 0) {
        lbContent.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">No players match your search.</div>';
        return;
      }

      const tierColors = {
        bronze: "#cd7f32", silver: "#c0c0c0", gold: "#ffd700",
        platinum: "#e5e4e2", diamond: "#b9f2ff", master: "#a855f7",
        legend: "#ff4444",
      };

      let table = '<table style="width:100%;border-collapse:collapse;font-size:13px;">';
      table += '<tr style="border-bottom:1px solid var(--border);color:var(--text-dim);font-size:10px;text-transform:uppercase;letter-spacing:2px;">' +
        '<th style="padding:8px;text-align:left;">#</th><th style="padding:8px;text-align:left;">Operative</th>' +
        '<th style="padding:8px;text-align:center;">Tier</th><th style="padding:8px;text-align:center;">SR</th></tr>';
      filtered.forEach((r, i) => {
        const tier = (r.tier || "bronze").toLowerCase();
        const tColor = tierColors[tier] || "#888";
        const isMe = r.player_id === api._myId;
        const medal = i === 0 ? "🥇" : i === 1 ? "🥈" : i === 2 ? "🥉" : `${i + 1}`;
        table += `<tr style="border-bottom:1px solid var(--border);${isMe ? 'color:var(--accent);font-weight:700;' : ''}">
          <td style="padding:8px;font-size:14px;">${medal}</td>
          <td style="padding:8px;">${r.username || `P${r.player_id}`}</td>
          <td style="padding:8px;text-align:center;color:${tColor};font-weight:600;text-transform:uppercase;">${tier}</td>
          <td style="padding:8px;text-align:center;font-family:'Share Tech Mono',monospace;">${r.sr || 0}</td></tr>`;
      });
      table += '</table>';
      lbContent.innerHTML = table;
    }

    // Initial render
    renderPlayerLeaderboard();

    // Tab switching
    tabs.forEach((tab) => {
      tab.addEventListener("click", () => {
        tabs.forEach((t) => t.classList.remove("active"));
        tab.classList.add("active");
        const type = tab.dataset.lb;
        if (type === "players") renderPlayerLeaderboard();
        else if (type === "clans") renderClanLeaderboard();
        else if (type === "ranked") renderRankedLeaderboard();
      });
    });

    // Search debounce
    let debounceTimer;
    const searchInput = document.getElementById("lb-search");
    if (searchInput) {
      searchInput.addEventListener("input", () => {
        clearTimeout(debounceTimer);
        debounceTimer = setTimeout(() => {
          const activeTab = content.querySelector("#lb-tabs .tab.active");
          const type = activeTab?.dataset?.lb || "players";
          if (type === "players") renderPlayerLeaderboard();
          else if (type === "clans") renderClanLeaderboard();
          else if (type === "ranked") renderRankedLeaderboard();
        }, 300);
      });
    }
  } catch {
    content.innerHTML = '<div style="text-align:center;padding:40px;color:var(--red);font-size:13px;">Leaderboard unavailable.</div>';
  }
}

// ─── Voice Chat System ──────────────────────────────────────────────

let voiceManager = null;

export function initVoiceSystem() {
  const micBtn = document.getElementById("voice-mic-btn");
  const pttBtn = document.getElementById("voice-ptt-btn");
  const voiceIndicator = document.getElementById("voice-indicator");
  const voicePanel = document.getElementById("voice-panel");

  if (!micBtn) return;

  voiceManager = new VoiceChatManager();

  micBtn.addEventListener("click", async () => {
    const enabled = await voiceManager.toggleMic();
    micBtn.textContent = enabled ? "🎤" : "🔇";
    micBtn.classList.toggle("active", enabled);
    if (voiceIndicator) {
      voiceIndicator.textContent = enabled ? "MIC ON" : "MIC OFF";
      voiceIndicator.style.color = enabled ? "var(--green)" : "var(--red)";
    }
  });

  // Push-to-talk
  if (pttBtn) {
    pttBtn.addEventListener("mousedown", () => {
      voiceManager.startTransmit();
    });
    pttBtn.addEventListener("mouseup", () => {
      voiceManager.stopTransmit();
    });
    pttBtn.addEventListener("mouseleave", () => {
      voiceManager.stopTransmit();
    });
  }

  // Global PTT key (V)
  document.addEventListener("keydown", (e) => {
    if (e.key === "v" || e.key === "V") {
      if (!e.repeat) voiceManager.startTransmit();
    }
  });
  document.addEventListener("keyup", (e) => {
    if (e.key === "v" || e.key === "V") {
      voiceManager.stopTransmit();
    }
  });
}

class VoiceChatManager {
  constructor() {
    this.stream = null;
    this.audioContext = null;
    this.peerConnections = {};
    this.micEnabled = false;
    this.transmitting = false;
    this.connected = false;
  }

  async toggleMic() {
    if (this.micEnabled) {
      this.disableMic();
      return false;
    }
    return this.enableMic();
  }

  async enableMic() {
    try {
      this.stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      this.audioContext = new (window.AudioContext || window.webkitAudioContext)();

      // Create audio visualizer for voice indicator
      const source = this.audioContext.createMediaStreamSource(this.stream);
      const analyser = this.audioContext.createAnalyser();
      analyser.fftSize = 256;
      source.connect(analyser);

      this._analyser = analyser;
      this._animationFrame = true;
      this._updateVoiceLevel();

      this.micEnabled = true;
      return true;
    } catch (err) {
      console.error("Mic access denied:", err);
      return false;
    }
  }

  disableMic() {
    if (this.stream) {
      this.stream.getTracks().forEach((t) => t.stop());
      this.stream = null;
    }
    if (this.audioContext) {
      this.audioContext.close();
      this.audioContext = null;
    }
    this._animationFrame = false;
    this.micEnabled = false;
    this.transmitting = false;

    // Update visual indicator
    const indicator = document.getElementById("voice-indicator");
    if (indicator) {
      indicator.textContent = "MIC OFF";
      indicator.style.color = "var(--red)";
    }
  }

  startTransmit() {
    if (!this.micEnabled) return;
    this.transmitting = true;
    const indicator = document.getElementById("voice-indicator");
    if (indicator) {
      indicator.textContent = "🔊 TRANSMITTING";
      indicator.style.color = "var(--accent)";
    }
    // Voice WebSocket update
    this._sendVoiceUpdate(true);
  }

  stopTransmit() {
    if (!this.transmitting) return;
    this.transmitting = false;
    const indicator = document.getElementById("voice-indicator");
    if (indicator && this.micEnabled) {
      indicator.textContent = "MIC ON";
      indicator.style.color = "var(--green)";
    }
    this._sendVoiceUpdate(false);
  }

  _sendVoiceUpdate(enabled) {
    // Send via API or WebSocket
    try {
      api.request("POST", "/chat/send", {
        json: { channel: "team", content: `[VOICE ${enabled ? "🔊" : "🔇"}]` },
      }).catch(() => {});
    } catch { /* ignore */ }
  }

  _updateVoiceLevel() {
    if (!this._animationFrame || !this._analyser) return;
    const data = new Uint8Array(this._analyser.frequencyBinCount);
    this._analyser.getByteFrequencyData(data);
    const avg = data.reduce((a, b) => a + b, 0) / data.length;

    const voiceLevelEl = document.getElementById("voice-level");
    if (voiceLevelEl) {
      const pct = Math.min(100, (avg / 128) * 100);
      voiceLevelEl.style.width = `${pct}%`;
      voiceLevelEl.style.background = avg > 30 ? "var(--accent)" : "var(--green)";
    }

    requestAnimationFrame(() => this._updateVoiceLevel());
  }
}

// ─── Utility ───────────────────────────────────────────────────────

function escapeHtml(str) {
  const div = document.createElement("div");
  div.textContent = str;
  return div.innerHTML;
}

// ─── Initialization ───────────────────────────────────────────────

export function initSocialSystems() {
  initChatSystem();
  initVoiceSystem();
}

// WebSocket chat handler — called from app.js when WS message arrives
export function handleChatWSMessage(msg) {
  const type = msg.type || "";
  const payload = msg.payload || {};

  if (type === "chat") {
    addGameChatMessage(payload.sender || payload.sender_name || "Unknown", payload.content || "", false);
    // Also update the global chat panel if it's active
    const chatPanel = document.getElementById("panel-chat");
    if (chatPanel?.classList.contains("active")) {
      // Reload history to pick up new messages
      loadChatHistory(currentChatChannel);
    }
  } else if (type === "voice_update") {
    // Show voice status in game chat
    const sender = payload.sender || payload.sender_name || "Someone";
    const status = payload.mic_enabled ? "started transmitting" : "stopped transmitting";
    addGameChatMessage(sender, `[VOICE ${status}]`, true);
  }
}
