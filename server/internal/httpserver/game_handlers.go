package httpserver

import (
	"net/http"
	"strconv"

	"frontline/server/internal/auth"
)

// ═════════════════════════════════════════════════════════════════════
// WEBSOCKET — Inline-authenticated WebSocket upgrade
// ═════════════════════════════════════════════════════════════════════

// handleWebSocket upgrades to WebSocket after authenticating via query token or header.
// The authenticated() middleware can't be used directly because WebSocket upgrade
// requires a raw http.HandlerFunc, so we handle auth inline here.
func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	if s.wsHub == nil {
		errorJSON(w, http.StatusServiceUnavailable, "WebSocket not available")
		return
	}

	// Extract token from query or Authorization header
	tokenStr := r.URL.Query().Get("token")
	if tokenStr == "" {
		authz := r.Header.Get("Authorization")
		if len(authz) > 7 && authz[:7] == "Bearer " {
			tokenStr = authz[7:]
		}
	}
	if tokenStr == "" {
		errorJSON(w, http.StatusUnauthorized, "authentication required (?token= or Bearer header)")
		return
	}

	claims, err := auth.ParseAccessToken(s.cfg.JWTSecret, tokenStr)
	if err != nil {
		errorJSON(w, http.StatusUnauthorized, "invalid token")
		return
	}

	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		errorJSON(w, http.StatusUnauthorized, "invalid token")
		return
	}

	// Look up player
	var p Player
	err = s.pool.QueryRow(r.Context(),
		`SELECT id, username, faction, level, xp, two_factor_enabled FROM players WHERE id = $1`, id,
	).Scan(&p.ID, &p.Username, &p.Faction, &p.Level, &p.XP, &p.TwoFactorEnabled)
	if err != nil {
		errorJSON(w, http.StatusUnauthorized, "unknown player")
		return
	}

	s.wsHub.HandleWebSocket(w, r, &p)
}
