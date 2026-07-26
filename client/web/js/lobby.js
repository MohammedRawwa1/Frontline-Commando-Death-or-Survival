// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — LOBBY SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Multiplayer lobby: create, join, ready, team select, map voting, start.
// ═════════════════════════════════════════════════════════════════════

const $ = (id) => document.getElementById(id);

let lobbyWebSocket = null;
let currentLobbyId = null;
let lobbyPollInterval = null;

// ─── Initialize Lobby Module ──────────────────────────────────────

export function initLobby() {
  bindLobbyUI();
}

// ─── DOM Binding ──────────────────────────────────────────────────

function bindLobbyUI() {
  const container = $("lobby-content");
  if (!container) return;

  // Delegate clicks for lobby actions
  container.addEventListener("click", async (e) => {
    const btn = e.target.closest("button");
    if (!btn) return;

    // Create lobby
    if (btn.id === "lobby-create-btn") {
      await createLobby();
      return;
    }

    // Join lobby
    if (btn.id === "lobby-join-btn") {
      const lobbyId = parseInt(btn.dataset.lobbyId);
      if (lobbyId) await joinLobby(lobbyId);
      return;
    }

    // Leave lobby
    if (btn.id === "lobby-leave-btn") {
      await leaveLobby();
      return;
    }

    // Toggle ready
    if (btn.id === "lobby-ready-btn") {
      const isReady = btn.dataset.ready === "true";
      await setReady(!isReady);
      return;
    }

    // Select team
    if (btn.classList.contains("lobby-team-btn")) {
      const team = parseInt(btn.dataset.team);
      await setTeam(team);
      return;
    }

    // Vote map
    if (btn.classList.contains("lobby-vote-btn")) {
      const mapId = btn.dataset.mapId;
      await voteMap(mapId);
      return;
    }

    // Start game (host only)
    if (btn.id === "lobby-start-btn") {
      await startGame();
      return;
    }
  });

  // Lobby browser search
  const searchInput = $("lobby-search-input");
  if (searchInput) {
    searchInput.addEventListener("input", () => {
      clearTimeout(searchInput._debounce);
      searchInput._debounce = setTimeout(() => lobbyBrowser(), 300);
    });
  }

  // Refresh lobby browser
  const refreshBtn = $("lobby-refresh-btn");
  if (refreshBtn) {
    refreshBtn.addEventListener("click", () => lobbyBrowser());
  }
}

// ─── Lobby Browser ────────────────────────────────────────────────

export async function lobbyBrowser() {
  try {
    const data = await window.__api.request("GET", "/lobby/list");
    const lobbies = data?.lobbies || [];
    const container = $("lobby-browser-list");
    if (!container) return;

    // Search filter
    const query = ($("lobby-search-input")?.value || "").toLowerCase().trim();

    const filtered = query
      ? lobbies.filter(l => {
          const hasPlayer = (l.players || []).some(p =>
            (p.username || "").toLowerCase().includes(query)
          );
          return hasPlayer;
        })
      : lobbies;

    if (filtered.length === 0) {
      container.innerHTML = `
        <div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">
          ${query ? 'No lobbies match your search.' : 'No open lobbies. Create one!'}
        </div>`;
      return;
    }

    container.innerHTML = filtered.map(l => {
      const players = l.players || [];
      const playerList = players.map(p => p.username || `P${p.player_id}`).join(", ");
      const maps = l.maps || [];
      const mapNames = { crossfire: "Crossfire", dust: "Dust Storm", urban: "Urban Ops", compound: "Compound" };
      const mapName = mapNames[l.map_id] || l.map_id;
      const status = l.status === "ready" ? "🟢" : "🟡";

      return `<div class="lobby-card" style="background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:14px;margin-bottom:8px;transition:all 0.2s;">
        <div style="display:flex;justify-content:space-between;align-items:center;">
          <div style="flex:1;">
            <div style="display:flex;align-items:center;gap:8px;">
              <span style="font-size:13px;font-weight:700;color:var(--text-bright);">${status} LOBBY #${l.id}</span>
              <span style="font-size:10px;color:var(--text-dim);background:var(--bg-panel);padding:2px 8px;border-radius:3px;text-transform:uppercase;letter-spacing:1px;">
                ${l.team_count || 2}v${l.team_count || 2}
              </span>
              <span style="font-size:10px;color:var(--cyan);">${mapName}</span>
            </div>
            <div style="font-size:11px;color:var(--text-dim);margin-top:4px;">
              👥 ${players.length}/${l.max_players} players · ${playerList}
            </div>
          </div>
          <button class="btn btn-sm btn-primary" id="lobby-join-btn" data-lobby-id="${l.id}" style="padding:6px 16px;">
            JOIN
          </button>
        </div>
      </div>`;
    }).join("");
  } catch {
    const container = $("lobby-browser-list");
    if (container) {
      container.innerHTML = '<div style="text-align:center;padding:40px;color:var(--text-dim);font-size:13px;">Lobby browser unavailable.</div>';
    }
  }
}

// ─── Create Lobby ─────────────────────────────────────────────────

async function createLobby() {
  const maxPlayers = parseInt($("lobby-max-players")?.value || "8");
  const teamCount = parseInt($("lobby-team-count")?.value || "2");

  try {
    const data = await window.__api.request("POST", "/lobby/create", {
      json: { max_players: maxPlayers, team_count: teamCount },
    });
    currentLobbyId = data.id;
    await connectLobbyWS(data.id);
    await refreshLobbyState();
    $("lobby-create-section").style.display = "none";
    $("lobby-room-section").style.display = "block";
  } catch (err) {
    showLobbyError(err.message || "Failed to create lobby");
  }
}

// ─── Join Lobby ───────────────────────────────────────────────────

async function joinLobby(lobbyId) {
  try {
    const data = await window.__api.request("POST", "/lobby/join", {
      json: { lobby_id: lobbyId },
    });
    currentLobbyId = data.id;
    await connectLobbyWS(data.id);
    await refreshLobbyState();
    $("lobby-create-section").style.display = "none";
    $("lobby-room-section").style.display = "block";
  } catch (err) {
    showLobbyError(err.message || "Failed to join lobby");
  }
}

// ─── Leave Lobby ──────────────────────────────────────────────────

async function leaveLobby() {
  try {
    await window.__api.request("POST", "/lobby/leave");
  } catch { /* ignore */ }
  disconnectLobbyWS();
  currentLobbyId = null;
  $("lobby-create-section").style.display = "block";
  $("lobby-room-section").style.display = "none";
  lobbyBrowser();
}

// ─── Set Ready ────────────────────────────────────────────────────

async function setReady(ready) {
  try {
    const data = await window.__api.request("POST", "/lobby/ready", {
      json: { ready },
    });
    await renderLobbyRoom(data);
  } catch (err) {
    showLobbyError(err.message || "Failed to set ready");
  }
}

// ─── Set Team ─────────────────────────────────────────────────────

async function setTeam(team) {
  try {
    const data = await window.__api.request("POST", "/lobby/team", {
      json: { team },
    });
    await renderLobbyRoom(data);
  } catch (err) {
    showLobbyError(err.message || "Failed to set team");
  }
}

// ─── Vote Map ─────────────────────────────────────────────────────

async function voteMap(mapId) {
  try {
    const data = await window.__api.request("POST", "/lobby/vote", {
      json: { map_id: mapId },
    });
    await renderLobbyRoom(data);
  } catch (err) {
    showLobbyError(err.message || "Failed to vote map");
  }
}

// ─── Start Game (Host only) ───────────────────────────────────────

async function startGame() {
  try {
    const data = await window.__api.request("POST", "/lobby/start");
    if (data?.session_id) {
      // Transition to game — close lobby and open game canvas
      disconnectLobbyWS();
      currentLobbyId = null;
      $("lobby-create-section").style.display = "block";
      $("lobby-room-section").style.display = "none";

      // Launch the game via the existing startGame pipeline
      // The app.js will handle game launch via the session_id
      if (window.startLobbyGame) {
        window.startLobbyGame(data.session_id, data.map_id);
      }
    }
  } catch (err) {
    showLobbyError(err.message || "Failed to start game");
  }
}

// ─── Refresh Lobby State ──────────────────────────────────────────

async function refreshLobbyState() {
  if (!currentLobbyId) return;
  try {
    const data = await window.__api.request("GET", "/lobby/state");
    await renderLobbyRoom(data);
  } catch { /* lobby may have ended */ }
}

// ─── Render Lobby Room ────────────────────────────────────────────

async function renderLobbyRoom(data) {
  const container = $("lobby-room");
  if (!container || !data) return;

  const players = data.players || [];
  const maps = data.maps || ["crossfire", "dust", "urban", "compound"];
  const currentMap = data.map_id || "crossfire";
  const votes = data.votes || {};
  const teamCount = data.team_count || 2;
  const hostId = data.host_id;
  const myId = window.__api?._myId;

  // Determine my player info
  const me = players.find(p => p.player_id === myId);
  const isHost = myId === hostId;

  const mapNames = { crossfire: "Crossfire", dust: "Dust Storm", urban: "Urban Ops", compound: "Compound" };
  const mapIcons = { crossfire: "🏙️", dust: "🏜️", urban: "🌃", compound: "🏗️" };
  const teamColors = ["#4a9eff", "#ff4a4a", "#4caf7d", "#d4a844"];

  let html = `<div style="display:grid;grid-template-columns:1fr 280px;gap:16px;">`;

  // ── Left: Player List + Teams ──
  html += `<div>`;

  // Team columns
  for (let t = 0; t < teamCount; t++) {
    const teamPlayers = players.filter(p => p.team === t);
    const teamName = ["ALPHA", "BRAVO", "CHARLIE", "DELTA"][t] || `TEAM ${t + 1}`;
    const color = teamColors[t % teamColors.length];
    html += `<div style="margin-bottom:12px;">
      <div style="display:flex;align-items:center;gap:8px;margin-bottom:6px;">
        <span style="font-size:12px;font-weight:700;color:${color};text-transform:uppercase;letter-spacing:2px;">
          ■ ${teamName}
        </span>
        <span style="font-size:10px;color:var(--text-dim);">${teamPlayers.length} players</span>
      </div>
      <div style="display:flex;flex-direction:column;gap:4px;">`;

    for (const p of teamPlayers) {
      const isMe = p.player_id === myId;
      const isReady = p.ready;
      const roleIcon = p.is_host ? "👑" : isReady ? "✅" : "⏳";

      html += `<div style="display:flex;align-items:center;gap:8px;padding:8px 12px;
        background:${isMe ? 'rgba(224,86,58,0.1)' : 'var(--bg-card)'};
        border:1px solid ${isMe ? 'var(--accent)' : 'var(--border)'};
        border-radius:var(--radius-sm);">
        <span style="font-size:14px;">${roleIcon}</span>
        <span style="flex:1;font-size:13px;color:var(--text-bright);font-weight:${isMe ? 700 : 400};">
          ${p.username || `P${p.player_id}`}${isMe ? ' (YOU)' : ''}
        </span>
        <span style="font-size:10px;color:${isReady ? 'var(--green)' : 'var(--text-dim)'};text-transform:uppercase;letter-spacing:1px;">
          ${isReady ? 'READY' : 'WAITING'}
        </span>
      </div>`;
    }

    html += `</div></div>`;
  }

  // ── Ready / Controls ──
  html += `<div style="display:flex;gap:8px;margin-top:12px;">`;
  if (me) {
    html += `<button class="btn btn-sm ${me.ready ? 'btn-secondary' : 'btn-primary'}"
      id="lobby-ready-btn" data-ready="${me.ready}"
      style="flex:1;padding:8px;">
      ${me.ready ? '⏸ UNREADY' : '✅ READY'}
    </button>`;
  }
  html += `<button class="btn btn-sm btn-secondary" id="lobby-leave-btn" style="padding:8px;">
    ✕ LEAVE
  </button>`;
  if (isHost) {
    html += `<button class="btn btn-sm btn-primary" id="lobby-start-btn" style="padding:8px;background:var(--accent);border-color:var(--accent);font-weight:700;">
      ▶ START MISSION
    </button>`;
  }
  html += `</div>`;

  html += `</div>`; // End left column

  // ── Right: Map Voting ──
  html += `<div style="background:var(--bg-card);border:1px solid var(--border);border-radius:var(--radius);padding:14px;">`;

  // Team selection (when not ready)
  if (me && !me.ready) {
    html += `<div style="margin-bottom:12px;">
      <div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:2px;margin-bottom:6px;">
        🎯 SELECT TEAM
      </div>
      <div style="display:flex;gap:4px;">`;
    for (let t = 0; t < teamCount; t++) {
      const name = ["ALPHA", "BRAVO", "CHARLIE", "DELTA"][t] || `TEAM ${t + 1}`;
      const isActive = (me.team === t);
      html += `<button class="btn btn-xs ${isActive ? 'btn-primary' : 'btn-secondary'} lobby-team-btn"
        data-team="${t}" style="flex:1;padding:4px 8px;font-size:10px;">
        ${name}
      </button>`;
    }
    html += `</div></div>`;
  }

  // Map voting
  html += `<div>
    <div style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:2px;margin-bottom:6px;">
      🗺️ MAP VOTE
    </div>
    <div style="display:flex;flex-direction:column;gap:4px;">`;

  for (const mapId of maps) {
    const name = mapNames[mapId] || mapId;
    const icon = mapIcons[mapId] || "🗺️";
    const voteCount = votes[mapId] || 0;
    const isSelected = currentMap === mapId;
    const maxVotes = Math.max(...Object.values(votes), 1);
    const barPct = (voteCount / maxVotes) * 100;

    html += `<button class="lobby-vote-btn" data-map-id="${mapId}"
      style="display:flex;align-items:center;gap:8px;padding:8px 10px;
        background:${isSelected ? 'rgba(74,158,255,0.15)' : 'var(--bg-primary)'};
        border:1px solid ${isSelected ? 'var(--cyan)' : 'var(--border)'};
        border-radius:var(--radius-sm);cursor:pointer;text-align:left;transition:all 0.2s;">
      <span style="font-size:16px;">${icon}</span>
      <span style="flex:1;font-size:12px;color:var(--text-bright);">${name}</span>
      <span style="font-size:10px;color:var(--text-dim);font-family:'Share Tech Mono',monospace;">
        ${voteCount} vote${voteCount !== 1 ? 's' : ''}
      </span>
      <div style="width:40px;height:4px;background:var(--bg-primary);border-radius:2px;overflow:hidden;">
        <div style="height:100%;width:${barPct}%;background:var(--cyan);border-radius:2px;"></div>
      </div>
      ${isSelected ? '<span style="font-size:10px;color:var(--cyan);">✓</span>' : ''}
    </button>`;
  }

  html += `</div></div>`;

  // Lobby info
  html += `<div style="margin-top:12px;padding-top:12px;border-top:1px solid var(--border);">
    <div style="font-size:10px;color:var(--text-dim);font-family:'Share Tech Mono',monospace;">
      LOBBY #${data.id} · ${players.length}/${data.max_players} players · ${data.status.toUpperCase()}
    </div>
  </div>`;

  html += `</div>`; // End right column
  html += `</div>`; // End grid

  container.innerHTML = html;
}

// ─── Lobby WebSocket ──────────────────────────────────────────────

async function connectLobbyWS(lobbyId) {
  disconnectLobbyWS();

  const token = window.__api?.token;
  if (!token) return;

  const url = (window.FRONTLINE_WS_URL || "/ws") + `?token=${encodeURIComponent(token)}`;

  try {
    lobbyWebSocket = new WebSocket(url);
    lobbyWebSocket.onopen = () => {
      // Register for lobby updates
      lobbyWebSocket.send(JSON.stringify({
        type: "join_lobby",
        payload: { lobby_id: lobbyId },
      }));
    };
    lobbyWebSocket.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        if (msg.type === "lobby_update" && msg.payload) {
          renderLobbyRoom(msg.payload);
        }
        if (msg.type === "lobby_game_starting" && msg.payload) {
          // Game is starting — close lobby and launch game
          disconnectLobbyWS();
          currentLobbyId = null;
          $("lobby-create-section").style.display = "block";
          $("lobby-room-section").style.display = "none";
          if (window.startLobbyGame) {
            window.startLobbyGame(msg.payload.session_id, msg.payload.map_id);
          }
        }
      } catch { /* ignore */ }
    };
    lobbyWebSocket.onclose = () => {
      lobbyWebSocket = null;
    };
  } catch { /* WS connection failed — fall back to HTTP polling */ }
}

function disconnectLobbyWS() {
  if (lobbyWebSocket) {
    try {
      lobbyWebSocket.send(JSON.stringify({
        type: "leave_lobby",
        payload: { lobby_id: currentLobbyId },
      }));
    } catch { /* ignore */ }
    lobbyWebSocket.close();
    lobbyWebSocket = null;
  }
}

// ─── Polling Fallback ──────────────────────────────────────────────

function startLobbyPolling() {
  stopLobbyPolling();
  lobbyPollInterval = setInterval(() => {
    if (currentLobbyId) refreshLobbyState();
  }, 3000);
}

function stopLobbyPolling() {
  if (lobbyPollInterval) {
    clearInterval(lobbyPollInterval);
    lobbyPollInterval = null;
  }
}

// ─── Helpers ──────────────────────────────────────────────────────

function showLobbyError(msg) {
  const el = $("lobby-error");
  if (el) {
    el.textContent = msg;
    el.style.display = "block";
    setTimeout(() => { el.style.display = "none"; }, 4000);
  }
}

// ─── Cleanup ──────────────────────────────────────────────────────

export function cleanupLobby() {
  disconnectLobbyWS();
  stopLobbyPolling();
  currentLobbyId = null;
}
