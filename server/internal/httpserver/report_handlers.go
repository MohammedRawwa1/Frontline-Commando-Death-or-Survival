package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"frontline/server/internal/game"
)

// ═════════════════════════════════════════════════════════════════════
// MODERATION — Player Reports & Ban System
// Players can report others, view reasons, and check ban status.
// ═════════════════════════════════════════════════════════════════════

// ─── Submit Report ─────────────────────────────────────────────────

type submitReportReq struct {
	ReportedID  int64  `json:"reported_id"`
	ReasonID    string `json:"reason_id"`
	Description string `json:"description,omitempty"`
	MatchID     *int64 `json:"match_id,omitempty"`
	SessionID   *int64 `json:"session_id,omitempty"`
}

func (s *Server) handleReportSubmit(w http.ResponseWriter, r *http.Request, p *Player) {
	var req submitReportReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	if req.ReportedID <= 0 {
		errorJSON(w, http.StatusUnprocessableEntity, "invalid reported player")
		return
	}
	if req.ReasonID == "" {
		errorJSON(w, http.StatusUnprocessableEntity, "reason_id is required")
		return
	}

	report, err := game.SubmitReport(r.Context(), s.pool, p.ID, req.ReportedID, req.ReasonID, req.Description, req.MatchID, req.SessionID)
	if err != nil {
		switch err {
		case game.ErrReportSelf:
			errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		case game.ErrReportCooldown:
			errorJSON(w, http.StatusTooManyRequests, err.Error())
		case game.ErrReportPending:
			errorJSON(w, http.StatusConflict, err.Error())
		case game.ErrReportInvalid:
			errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		default:
			errorJSON(w, http.StatusInternalServerError, "failed to submit report")
		}
		return
	}

	writeJSON(w, http.StatusCreated, report)
}

// ─── Get Report Reasons ────────────────────────────────────────────

func (s *Server) handleReportReasons(w http.ResponseWriter, r *http.Request, p *Player) {
	reasons, err := game.GetReportReasons(r.Context(), s.pool)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to get reasons")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reasons": reasons})
}

// ─── Get Reports (moderation) ──────────────────────────────────────

func (s *Server) handleReportsList(w http.ResponseWriter, r *http.Request, p *Player) {
	status := r.URL.Query().Get("status")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 50
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
		limit = l
	}
	offset := 0
	if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
		offset = o
	}

	reports, total, err := game.GetReports(r.Context(), s.pool, status, limit, offset)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to get reports")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"reports": reports,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// ═════════════════════════════════════════════════════════════════════
// BAN / SANCTION Endpoints
// ═════════════════════════════════════════════════════════════════════

// ─── Check Ban Status ──────────────────────────────────────────────

func (s *Server) handleBanStatus(w http.ResponseWriter, r *http.Request, p *Player) {
	sanction, err := game.CheckPlayerBanned(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to check ban status")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"is_banned": sanction != nil,
		"sanction":  sanction,
	})
}

// ─── Issue Sanction (moderator) ────────────────────────────────────

type issueSanctionReq struct {
	PlayerID        int64    `json:"player_id"`
	ReportID        *int64   `json:"report_id,omitempty"`
	Severity        string   `json:"severity"`
	Scope           []string `json:"scope"`
	Reason          string   `json:"reason"`
	DurationSeconds *int64   `json:"duration_seconds,omitempty"`
}

func (s *Server) handleBanIssue(w http.ResponseWriter, r *http.Request, p *Player) {
	var req issueSanctionReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	if req.PlayerID <= 0 {
		errorJSON(w, http.StatusUnprocessableEntity, "invalid player_id")
		return
	}
	if req.Reason == "" {
		errorJSON(w, http.StatusUnprocessableEntity, "reason is required")
		return
	}

	// Convert scope strings to BanScope
	scopes := make([]game.BanScope, len(req.Scope))
	for i, s := range req.Scope {
		scopes[i] = game.BanScope(s)
	}

	sanction, err := game.IssueSanction(r.Context(), s.pool, req.PlayerID, p.ID, req.ReportID,
		game.BanSeverity(req.Severity), scopes, req.Reason, req.DurationSeconds)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to issue sanction")
		return
	}

	writeJSON(w, http.StatusCreated, sanction)
}

// ─── Revoke Sanction (moderator) ──────────────────────────────────

type revokeSanctionReq struct {
	SanctionID int64 `json:"sanction_id"`
}

func (s *Server) handleBanRevoke(w http.ResponseWriter, r *http.Request, p *Player) {
	var req revokeSanctionReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	if err := game.RevokeSanction(r.Context(), s.pool, req.SanctionID, p.ID); err != nil {
		errorJSON(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}

// ─── Get Player Sanctions ──────────────────────────────────────────

func (s *Server) handleSanctionsList(w http.ResponseWriter, r *http.Request, p *Player) {
	targetID := r.URL.Query().Get("player_id")
	limitStr := r.URL.Query().Get("limit")

	limit := 20
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
		limit = l
	}

	sanctions, err := game.GetPlayerSanctions(r.Context(), s.pool, targetID, limit)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to get sanctions")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"sanctions": sanctions,
	})
}
