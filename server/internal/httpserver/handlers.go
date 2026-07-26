package httpserver

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"regexp"

	"frontline/server/internal/auth"
	"frontline/server/internal/game"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	usernameRe = regexp.MustCompile(`^[A-Za-z0-9_]{3,32}$`)
	metricRe   = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)
	factions   = map[string]bool{"iron_wolves": true, "shadow_syndicate": true, "crimson_dawn": true, "unaligned": true}
	eventTypes = map[string]bool{"mission_complete": true, "loot_drop": true, "craft": true}
	categories = map[string]bool{"gameplay": true, "performance": true, "economy": true}
)

// dummyHash equalizes response timing between unknown-user and
// wrong-password paths (OWASP A07: no user enumeration).
var dummyHash, _ = auth.HashPassword("dummy-timing-equalizer-password")

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "frontline-commando-api"})
}

type registerReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Faction  string `json:"faction"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.Allow(r.Context(), "register:"+clientIP(r)) {
		errorJSON(w, http.StatusTooManyRequests, "too many attempts")
		return
	}
	var req registerReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Faction == "" {
		req.Faction = "unaligned"
	}
	if !usernameRe.MatchString(req.Username) || len(req.Password) < 12 || len(req.Password) > 128 || !factions[req.Faction] {
		errorJSON(w, http.StatusUnprocessableEntity, "validation failed")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	var p Player
	err = s.pool.QueryRow(r.Context(),
		`INSERT INTO players (username, password_hash, faction) VALUES ($1, $2, $3)
		 RETURNING id, username, faction, level, xp, two_factor_enabled`,
		req.Username, hash, req.Faction,
	).Scan(&p.ID, &p.Username, &p.Faction, &p.Level, &p.XP, &p.TwoFactorEnabled)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			errorJSON(w, http.StatusConflict, "username already taken")
			return
		}
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, playerOut(&p))
}

func (s *Server) handleToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid form")
		return
	}
	username := r.PostFormValue("username")
	password := r.PostFormValue("password")
	if !s.limiter.Allow(r.Context(), "token:"+clientIP(r)+":"+username) {
		errorJSON(w, http.StatusTooManyRequests, "too many attempts")
		return
	}

	var (
		id        int64
		hash      string
		twoFactor bool
	)
	err := s.pool.QueryRow(r.Context(),
		`SELECT id, password_hash, two_factor_enabled FROM players WHERE username = $1`, username,
	).Scan(&id, &hash, &twoFactor)
	if err != nil {
		auth.VerifyPassword(password, dummyHash) // timing equalization
		errorJSON(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if !auth.VerifyPassword(password, hash) {
		errorJSON(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if twoFactor {
		// 2FA hook: second-factor challenge flow plugs in here.
		errorJSON(w, http.StatusForbidden, "2FA challenge required")
		return
	}
	token, err := auth.NewAccessToken(s.cfg.JWTSecret, id, username, s.cfg.AccessTokenTTL)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"access_token": token, "token_type": "bearer"})
}

func (s *Server) handleMe(w http.ResponseWriter, _ *http.Request, p *Player) {
	writeJSON(w, http.StatusOK, playerOut(p))
}

type progressionReq struct {
	EventType string `json:"event_type"`
	XPClaimed int    `json:"xp_claimed"`
}

func (s *Server) handleProgression(w http.ResponseWriter, r *http.Request, p *Player) {
	var req progressionReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if !eventTypes[req.EventType] || req.XPClaimed < 0 || req.XPClaimed > 10000 {
		errorJSON(w, http.StatusUnprocessableEntity, "validation failed")
		return
	}

	verdict, err := game.ValidateProgression(r.Context(), s.pool, p.ID, req.EventType, req.XPClaimed)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !verdict.Accepted {
		writeJSON(w, http.StatusOK, map[string]any{
			"accepted": false, "xp_awarded": 0,
			"new_level": p.Level, "new_xp": p.XP, "reason": verdict.Reason,
		})
		return
	}

	newLevel, newXP := game.ApplyXP(p.Level, p.XP, verdict.XPAwarded)
	tx, err := s.pool.Begin(r.Context())
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer func() { _ = tx.Rollback(r.Context()) }()
	if _, err := tx.Exec(r.Context(),
		`UPDATE players SET level = $1, xp = $2 WHERE id = $3`, newLevel, newXP, p.ID); err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	if _, err := tx.Exec(r.Context(),
		`INSERT INTO progression_events (player_id, event_type, xp_awarded) VALUES ($1, $2, $3)`,
		p.ID, req.EventType, verdict.XPAwarded); err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"accepted": true, "xp_awarded": verdict.XPAwarded,
		"new_level": newLevel, "new_xp": newXP,
	})
}

type telemetryReq struct {
	Category string  `json:"category"`
	Name     string  `json:"name"`
	Value    float64 `json:"value"`
}

func (s *Server) handleTelemetry(w http.ResponseWriter, r *http.Request, p *Player) {
	var req telemetryReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if !categories[req.Category] || !metricRe.MatchString(req.Name) || req.Value < -1e9 || req.Value > 1e9 {
		errorJSON(w, http.StatusUnprocessableEntity, "validation failed")
		return
	}
	if _, err := s.pool.Exec(r.Context(),
		`INSERT INTO telemetry_events (player_id, category, name, value) VALUES ($1, $2, $3, $4)`,
		p.ID, req.Category, req.Name, req.Value); err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}

func (s *Server) handleMatchmakingJoin(w http.ResponseWriter, r *http.Request, p *Player) {
	opponent, matched, err := s.mm.Join(r.Context(), p.ID, p.Level)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	if matched {
		writeJSON(w, http.StatusOK, map[string]any{"status": "matched", "opponent_id": opponent})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"status": "queued"})
}

func (s *Server) handleMatchmakingStatus(w http.ResponseWriter, r *http.Request, p *Player) {
	status, matchID, err := s.mm.Status(r.Context(), p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	resp := map[string]any{"status": status}
	if matchID != "" {
		resp["match_id"] = matchID
	}
	writeJSON(w, http.StatusOK, resp)
}

func playerOut(p *Player) map[string]any {
	return map[string]any{
		"id": p.ID, "username": p.Username, "faction": p.Faction,
		"level": p.Level, "xp": p.XP, "two_factor_enabled": p.TwoFactorEnabled,
	}
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
