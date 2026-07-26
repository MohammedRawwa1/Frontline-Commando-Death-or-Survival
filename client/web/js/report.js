// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — REPORT / MODERATION MODULE
// Player reporting, report reasons, and ban status display
// ═════════════════════════════════════════════════════════════════════

import { ApiClient, ApiError } from "./api.js";

const api = window.__api || new ApiClient(window.FRONTLINE_API_URL || "/api");

// ─── DOM Shortcut ─────────────────────────────────────────────────

const $ = (id) => document.getElementById(id);

// ─── Report a Player ──────────────────────────────────────────────

// Opens the report modal for a specific player
export function showReportModal(reportedId, reportedName, matchId, sessionId) {
  // Remove existing modal if any
  const existing = document.getElementById("report-modal");
  if (existing) existing.remove();

  const modal = document.createElement("div");
  modal.id = "report-modal";
  modal.style.cssText = `
    position: fixed; top:0; left:0; width:100%; height:100%; z-index:1000;
    background:rgba(0,0,0,0.8); display:flex; align-items:center; justify-content:center;
    backdrop-filter:blur(8px); animation:fadeIn 0.2s ease;
  `;

  modal.innerHTML = `
    <div class="report-modal-content" style="
      background:var(--bg-panel); border:1px solid var(--glass-border);
      border-radius:var(--radius-lg); padding:28px; width:420px; max-width:92%;
      max-height:80vh; overflow-y:auto;
    ">
      <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px;">
        <h3 style="font-family:'Orbitron',monospace;font-size:15px;color:var(--text-bright);letter-spacing:1px;">
          🚩 REPORT PLAYER
        </h3>
        <button id="report-modal-close" style="
          background:none;border:none;color:var(--text-dim);font-size:20px;cursor:pointer;
          padding:4px 8px;border-radius:4px;transition:color 0.2s;
        " onmouseover="this.style.color='#fff'" onmouseout="this.style.color='var(--text-dim)'">✕</button>
      </div>

      <div style="margin-bottom:12px;padding:8px 12px;background:rgba(224,86,58,0.08);border:1px solid rgba(224,86,58,0.2);border-radius:var(--radius-sm);">
        <span style="font-size:12px;color:var(--text-dim);">Reporting:</span>
        <span style="font-size:14px;color:var(--accent);font-weight:700;margin-left:6px;">${escapeHtml(reportedName)}</span>
        <span style="font-size:10px;color:var(--text-dim);margin-left:8px;">ID: ${reportedId}</span>
      </div>

      <div class="form-group" style="margin-bottom:12px;">
        <label style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:1px;display:block;margin-bottom:6px;">
          Reason <span style="color:var(--red);">*</span>
        </label>
        <select id="report-reason-select" style="
          width:100%;padding:10px;background:rgba(0,0,0,0.3);border:1px solid var(--border);
          border-radius:var(--radius-sm);color:var(--text);font-family:'Share Tech Mono',monospace;
          font-size:13px;outline:none;
        ">
          <option value="">Select a reason...</option>
        </select>
        <div id="report-reason-desc" style="font-size:10px;color:var(--text-dim);margin-top:4px;"></div>
      </div>

      <div class="form-group" style="margin-bottom:12px;">
        <label style="font-size:10px;color:var(--text-dim);text-transform:uppercase;letter-spacing:1px;display:block;margin-bottom:6px;">
          Details (optional)
        </label>
        <textarea id="report-description" rows="3" maxlength="2000" placeholder="Describe the incident — be specific, include timestamps if possible..."
          style="width:100%;padding:10px;background:rgba(0,0,0,0.3);border:1px solid var(--border);
          border-radius:var(--radius-sm);color:var(--text);font-family:'Share Tech Mono',monospace;
          font-size:12px;resize:vertical;outline:none;
        "></textarea>
        <div style="display:flex;justify-content:space-between;margin-top:2px;">
          <span id="report-hint" style="font-size:9px;color:var(--text-dim);"></span>
          <span id="report-char-count" style="font-size:9px;color:var(--text-dim);">0/2000</span>
        </div>
      </div>

      <div id="report-error" style="font-size:11px;color:var(--red);margin-bottom:8px;display:none;"></div>

      <div style="display:flex;gap:8px;">
        <button id="report-submit-btn" class="btn btn-primary btn-sm" style="flex:1;padding:10px;font-family:'Orbitron',monospace;font-size:11px;letter-spacing:1px;">
          🚩 SUBMIT REPORT
        </button>
        <button id="report-cancel-btn" class="btn btn-secondary btn-sm" style="padding:10px;font-size:11px;">CANCEL</button>
      </div>
    </div>
  `;

  document.body.appendChild(modal);

  // Load reasons
  loadReportReasons();

  // Events
  $("report-modal-close").addEventListener("click", closeReportModal);
  $("report-cancel-btn").addEventListener("click", closeReportModal);
  modal.addEventListener("click", (e) => { if (e.target === modal) closeReportModal(); });

  $("report-reason-select").addEventListener("change", onReasonChange);
  $("report-description").addEventListener("input", onDescriptionChange);

  $("report-submit-btn").addEventListener("click", async () => {
    const reasonId = $("report-reason-select")?.value;
    const description = $("report-description")?.value?.trim() || "";

    if (!reasonId) {
      showReportError("Please select a reason.");
      return;
    }

    try {
      await api.request("POST", "/reports/submit", {
        json: { reported_id: reportedId, reason_id: reasonId, description, match_id: matchId, session_id: sessionId },
      });
      closeReportModal();
      showReportSuccess();
    } catch (err) {
      showReportError(err instanceof ApiError ? err.message : "Failed to submit report");
    }
  });
}

function closeReportModal() {
  const modal = document.getElementById("report-modal");
  if (modal) modal.remove();
}

async function loadReportReasons() {
  const select = document.getElementById("report-reason-select");
  if (!select) return;

  try {
    const data = await api.request("GET", "/reports/reasons");
    if (data?.reasons) {
      data.reasons.forEach((r) => {
        const opt = document.createElement("option");
        opt.value = r.id;
        opt.textContent = `${getReasonIcon(r.id)} ${r.label}`;
        opt.dataset.desc = r.description || "";
        opt.dataset.evidence = r.requires_evidence ? "true" : "false";
        select.appendChild(opt);
      });
    }
  } catch {
    // Fallback: hardcoded reasons
    const fallback = [
      { id: "cheating", label: "Cheating / Hacking" },
      { id: "toxicity", label: "Toxic Behavior" },
      { id: "griefing", label: "Griefing / Sabotage" },
      { id: "other", label: "Other" },
    ];
    fallback.forEach((r) => {
      const opt = document.createElement("option");
      opt.value = r.id;
      opt.textContent = r.label;
      select.appendChild(opt);
    });
  }
}

function getReasonIcon(reasonId) {
  const icons = {
    cheating: "🤖", toxicity: "💬", griefing: "💔",
    exploiting: "🐛", boosting: "📈", idle: "💤",
    name: "🏷️", spam: "📢", other: "❓",
  };
  return icons[reasonId] || "🚩";
}

function onReasonChange() {
  const select = document.getElementById("report-reason-select");
  const descEl = document.getElementById("report-reason-desc");
  const hintEl = document.getElementById("report-hint");

  if (!select || !descEl) return;
  const selected = select.options[select.selectedIndex];
  if (!selected || !selected.value) {
    descEl.textContent = "";
    hintEl.textContent = "";
    return;
  }

  descEl.textContent = selected.dataset.desc || "";
  const needsEvidence = selected.dataset.evidence === "true";
  hintEl.textContent = needsEvidence
    ? "📸 For this reason, providing detailed evidence helps our team act faster."
    : "";
}

function onDescriptionChange() {
  const textarea = document.getElementById("report-description");
  const countEl = document.getElementById("report-char-count");
  if (!textarea || !countEl) return;
  countEl.textContent = `${textarea.value.length}/2000`;
}

function showReportError(msg) {
  const errEl = document.getElementById("report-error");
  if (errEl) {
    errEl.textContent = msg;
    errEl.style.display = "block";
    setTimeout(() => { errEl.style.display = "none"; }, 5000);
  }
}

function showReportSuccess() {
  const toast = document.createElement("div");
  toast.style.cssText = `
    position:fixed; bottom:40px; left:50%; transform:translateX(-50%);
    padding:12px 24px; background:rgba(46,204,113,0.9); color:#fff;
    border-radius:var(--radius-sm); font-family:'Share Tech Mono',monospace;
    font-size:13px; z-index:2000; animation:slideUp 0.3s ease;
    backdrop-filter:blur(8px); border:1px solid rgba(46,204,113,0.3);
  `;
  toast.textContent = "✅ Report submitted. Thank you, soldier.";
  document.body.appendChild(toast);
  setTimeout(() => {
    toast.style.opacity = "0";
    toast.style.transition = "opacity 0.3s";
    setTimeout(() => toast.remove(), 300);
  }, 3000);
}

// ─── Ban Status Display ─────────────────────────────────────────────

export async function checkBanStatus() {
  try {
    const data = await api.request("GET", "/reports/ban-status");
    if (data?.is_banned && data?.sanction) {
      showBanNotice(data.sanction);
    }
  } catch {
    // Silently fail
  }
}

function showBanNotice(sanction) {
  const existing = document.getElementById("ban-notice");
  if (existing) existing.remove();

  const notice = document.createElement("div");
  notice.id = "ban-notice";
  notice.style.cssText = `
    position:fixed; top:0; left:0; width:100%; height:100%; z-index:9999;
    background:rgba(0,0,0,0.85); display:flex; align-items:center; justify-content:center;
    backdrop-filter:blur(12px); animation:fadeIn 0.3s ease;
  `;

  const isPermanent = sanction.severity === "permanent";
  const expiresAt = sanction.expires_at ? new Date(sanction.expires_at).toLocaleString() : "Never";
  const duration = sanction.duration_seconds
    ? `${Math.round(sanction.duration_seconds / 3600)} hours`
    : "Indefinite";

  notice.innerHTML = `
    <div style="
      background:rgba(20,10,10,0.95); border:2px solid rgba(224,86,58,0.4);
      border-radius:var(--radius-lg); padding:36px; width:480px; max-width:92%;
      text-align:center;
    ">
      <div style="font-size:48px;margin-bottom:12px;">⛔</div>
      <div style="font-family:'Orbitron',monospace;font-size:20px;color:var(--red);letter-spacing:2px;margin-bottom:8px;">
        ACCOUNT SANCTIONED
      </div>
      <div style="font-size:11px;color:var(--text-dim);text-transform:uppercase;letter-spacing:1px;margin-bottom:16px;">
        ${isPermanent ? "PERMANENT BAN" : "TEMPORARY SUSPENSION"}
      </div>
      <div style="font-size:13px;color:var(--text);margin-bottom:20px;line-height:1.6;">
        ${escapeHtml(sanction.reason || "Violation of terms of service.")}
      </div>
      <div style="display:flex;justify-content:center;gap:24px;margin-bottom:20px;">
        <div>
          <div style="font-size:9px;color:var(--text-dim);text-transform:uppercase;">Severity</div>
          <div style="font-size:13px;color:var(--accent);font-weight:700;">${sanction.severity.toUpperCase()}</div>
        </div>
        <div>
          <div style="font-size:9px;color:var(--text-dim);text-transform:uppercase;">Duration</div>
          <div style="font-size:13px;color:var(--gold);font-weight:700;">${isPermanent ? "PERMANENT" : duration}</div>
        </div>
        <div>
          <div style="font-size:9px;color:var(--text-dim);text-transform:uppercase;">Expires</div>
          <div style="font-size:13px;color:var(--cyan);font-weight:700;">${isPermanent ? "—" : expiresAt}</div>
        </div>
      </div>
      ${sanction.scope?.length > 0 ? `
      <div style="margin-bottom:16px;">
        <div style="font-size:9px;color:var(--text-dim);text-transform:uppercase;margin-bottom:6px;">Restricted Areas</div>
        <div style="display:flex;gap:4px;justify-content:center;flex-wrap:wrap;">
          ${sanction.scope.map(s => `<span style="padding:3px 8px;background:rgba(224,86,58,0.1);border:1px solid rgba(224,86,58,0.3);border-radius:4px;font-size:10px;color:var(--red);text-transform:uppercase;">${s}</span>`).join("")}
        </div>
      </div>` : ""}
      <div style="font-size:10px;color:var(--text-dim);">
        If you believe this is in error, please contact support with sanction ID: <span style="color:var(--gold);font-family:'Share Tech Mono',monospace;">#${sanction.id}</span>
      </div>
    </div>
  `;

  document.body.appendChild(notice);
  notice.addEventListener("click", (e) => {
    if (e.target === notice) {
      // Don't close — they need to see it
    }
  });
}

// ─── Escape HTML ───────────────────────────────────────────────────

function escapeHtml(str) {
  if (!str) return "";
  const div = document.createElement("div");
  div.textContent = str;
  return div.innerHTML;
}
