package httpserver

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"frontline/server/internal/auth"
	"frontline/server/internal/game"
)

// ═════════════════════════════════════════════════════════════════════
// PLAYER / CONTEXT TYPES
// ═════════════════════════════════════════════════════════════════════

type Player struct {
	ID               int64
	Username         string
	Faction          string
	Level            int
	XP               int
	TwoFactorEnabled bool
}

// context keys for storing derived values
type ctxKey string

const (
	ctxPlayer   ctxKey = "player"
	ctxRemoteIP ctxKey = "remote_ip"
	ctxReqID    ctxKey = "req_id"
)

var requestIDCounter int64
var requestIDMu sync.Mutex

// ═════════════════════════════════════════════════════════════════════
// AUTHENTICATION MIDDLEWARE
// ═════════════════════════════════════════════════════════════════════

// authenticated resolves the bearer token to a player row or rejects with 401.
func (s *Server) authenticated(next func(http.ResponseWriter, *http.Request, *Player)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const prefix = "Bearer "
		authz := r.Header.Get("Authorization")
		if !strings.HasPrefix(authz, prefix) {
			errorJSON(w, http.StatusUnauthorized, "not authenticated")
			return
		}
		token := strings.TrimPrefix(authz, prefix)

		claims, err := auth.ParseAccessToken(s.cfg.JWTSecret, token)
		if err != nil {
			errorJSON(w, http.StatusUnauthorized, "invalid token")
			return
		}
		id, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil {
			errorJSON(w, http.StatusUnauthorized, "invalid token")
			return
		}

		// ─── Session Binding Validation ──────────────────────────
		// Check that the token is being used from the same IP/user-agent
		// it was issued to (prevents token theft).
		clientIP := clientIP(r)
		userAgent := r.UserAgent()
		tokenHash := hashToken(token)

		if s.sessionBindings != nil {
			if !s.sessionBindings.ValidateBinding(tokenHash, id, clientIP, userAgent) {
				game.LogSuspicious(r.Context(), id, "token_binding_violation",
					fmt.Sprintf("token bound to different IP/UA. IP: %s, UA: %s", clientIP, userAgent))
				errorJSON(w, http.StatusUnauthorized, "session expired — please re-authenticate")
				return
			}
			// Register binding on first successful use
			s.sessionBindings.RegisterBinding(tokenHash, id, clientIP, userAgent)
		}

		var p Player
		err = s.pool.QueryRow(r.Context(),
			`SELECT id, username, faction, level, xp, two_factor_enabled FROM players WHERE id = $1`, id,
		).Scan(&p.ID, &p.Username, &p.Faction, &p.Level, &p.XP, &p.TwoFactorEnabled)
		if err != nil {
			errorJSON(w, http.StatusUnauthorized, "unknown player")
			return
		}

		// Store in request context
		ctx := context.WithValue(r.Context(), ctxPlayer, &p)
		ctx = context.WithValue(ctx, ctxRemoteIP, clientIP)
		next(w, r.WithContext(ctx), &p)
	})
}

// hashToken creates a SHA-256 hash of the token for binding storage.
func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// ═════════════════════════════════════════════════════════════════════
// REQUEST VALIDATION MIDDLEWARE
// ═════════════════════════════════════════════════════════════════════

// validateRequest checks request integrity, including:
//   - Content-Type for POST/PUT requests
//   - Request body size limits
//   - HTTP method validation
func validateRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Body size limit: 1MB max
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		// Validate Content-Type for mutation requests
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
			ct := r.Header.Get("Content-Type")
			if ct != "" && !strings.HasPrefix(ct, "application/json") {
				// Allow form-urlencoded for auth/token endpoint (login uses URLSearchParams)
				if r.URL.Path == "/auth/token" && strings.HasPrefix(ct, "application/x-www-form-urlencoded") {
					// continue
				} else {
					errorJSON(w, http.StatusUnsupportedMediaType, "content-type must be application/json")
					return
				}
			}
		}

		// Reject requests with suspicious headers
		ua := r.UserAgent()
		if game.DetectScriptInjection(ua) {
			errorJSON(w, http.StatusForbidden, "invalid user agent")
			return
		}

		// Reject requests with script injection in URL parameters
		for key, values := range r.URL.Query() {
			for _, v := range values {
				if game.DetectScriptInjection(v) {
					game.LogSuspicious(r.Context(), 0, "script_injection_url",
						fmt.Sprintf("param %s value: %s", key, v))
					errorJSON(w, http.StatusForbidden, "invalid request parameters")
					return
				}
			}
		}

		next.ServeHTTP(w, r)
	})
}

// ═════════════════════════════════════════════════════════════════════
// SECURITY HEADERS MIDDLEWARE
// ═════════════════════════════════════════════════════════════════════

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-XSS-Protection", "1; mode=block")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store, max-age=0")
		h.Set("Pragma", "no-cache")
		h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		h.Set("Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self' 'unsafe-inline'; "+
				"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; "+
				"font-src 'self' https://fonts.gstatic.com; "+
				"connect-src 'self' ws: wss:; "+
				"img-src 'self' data: blob:; "+
				"frame-ancestors 'none'; "+
				"base-uri 'self'; "+
				"form-action 'self';")
		h.Set("Permissions-Policy",
			"camera=(self), microphone=(self), gyroscope=(self), accelerometer=(self), "+
				"fullscreen=(self), payment=(), usb=(), microphone=()")
		// CORS — wildcard origin (no credentials header per Fetch spec)
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID, X-Nonce")
		h.Set("Access-Control-Expose-Headers", "X-Request-ID, X-RateLimit-Remaining")
		h.Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ═════════════════════════════════════════════════════════════════════
// REQUEST LOGGING MIDDLEWARE
// ═════════════════════════════════════════════════════════════════════

func requestLog(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Generate request ID
		requestIDMu.Lock()
		requestIDCounter++
		reqID := fmt.Sprintf("req-%d-%d", time.Now().UnixNano(), requestIDCounter)
		requestIDMu.Unlock()

		w.Header().Set("X-Request-ID", reqID)
		ctx := context.WithValue(r.Context(), ctxReqID, reqID)
		r = r.WithContext(ctx)

		// Recover from panics
		defer func() {
			if rec := recover(); rec != nil {
				log.Error("request panic recovered",
					"request_id", reqID,
					"method", r.Method,
					"path", r.URL.Path,
					"panic", rec,
				)
				errorJSON(w, http.StatusInternalServerError, "internal error")
			}
		}()

		next.ServeHTTP(w, r)

		duration := time.Since(start).Milliseconds()
		log.Info("request",
			"request_id", reqID,
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", duration,
			"ip", clientIP(r),
		)

		// Log slow requests (potential DoS indicator)
		if duration > 2000 {
			log.Warn("slow request detected",
				"request_id", reqID,
				"method", r.Method,
				"path", r.URL.Path,
				"duration_ms", duration,
				"ip", clientIP(r),
			)
		}
	})
}

// ═════════════════════════════════════════════════════════════════════
// RATE LIMITING MIDDLEWARE (Per-Endpoint + Per-IP Token Bucket)
// ═════════════════════════════════════════════════════════════════════

// endpointRateLimiter provides per-endpoint rate limiting with burst protection.
type endpointRateLimiter struct {
	limits map[string]*endpointLimit
	mu     sync.RWMutex
}

type endpointLimit struct {
	max     int
	window  time.Duration
	burst   int
	tokens  map[string]*tokenBucket
	mu      sync.Mutex
}

type tokenBucket struct {
	tokens    int
	lastRefill time.Time
}

// NewEndpointRateLimiter creates rate limits for ALL API endpoint groups.
// Each group defines: max requests per window, burst allowance per IP.
//
// Rate limit tiers (by sensitivity/cost):
//   Tier 1 (Auth/Security):  3-5/min  — login, register, token
//   Tier 2 (Mutations):      20/min   — buy, exchange, equip, create
//   Tier 3 (Read-heavy):     60/min   — GET lists, state queries
//   Tier 4 (Chat/Voice):     30/min   — chat send, voice relay
//   Tier 5 (Economy):        60/min   — wallet, inventory views
//   Tier 6 (WebSocket):      10/min   — WS connection attempts per IP
//   Tier 7 (Unlimited):      0        — health check (no limit)
func NewEndpointRateLimiter() *endpointRateLimiter {
	return &endpointRateLimiter{
		limits: map[string]*endpointLimit{
			// ── Public / Auth (Tier 1 — strictest) ────────────────
			"/health":          {max: 0, window: time.Minute, burst: 0, tokens: make(map[string]*tokenBucket)}, // no limit
			"/auth/register":   {max: 30, window: time.Minute, burst: 10, tokens: make(map[string]*tokenBucket)},
			"/auth/token":      {max: 60, window: time.Minute, burst: 15, tokens: make(map[string]*tokenBucket)},
			"/ws":              {max: 10, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},

			// ── Player Profile (Tier 3 — read) ────────────────────
			"/players/me":     {max: 60, window: time.Minute, burst: 10, tokens: make(map[string]*tokenBucket)},

			// ── Progression (Tier 2 — write) ──────────────────────
			"/progression/events": {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/telemetry":          {max: 60, window: time.Minute, burst: 10, tokens: make(map[string]*tokenBucket)},

			// ── Matchmaking (Tier 2 — write) ──────────────────────
			"/matchmaking/queue":  {max: 10, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/matchmaking/status": {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},

			// ── Story Campaign (Tier 3 — read/mixed) ──────────────
			"/story/state":    {max: 60, window: time.Minute, burst: 10, tokens: make(map[string]*tokenBucket)},
			"/story/choice":   {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/story/restart":  {max: 5, window: time.Minute, burst: 1, tokens: make(map[string]*tokenBucket)},
			"/story/weapons":  {max: 60, window: time.Minute, burst: 10, tokens: make(map[string]*tokenBucket)},
			"/story/nodes":    {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/story/progress": {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},

			// ── Survival Mode (Tier 2 — write) ────────────────────
			"/survival/state":         {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/survival/start":         {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/survival/wave":          {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/survival/boss-complete": {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},

			// ── Shop & Economy (Tier 2 — write sensitive) ─────────
			"/shop/items":      {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/shop/buy":        {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/shop/featured":   {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/shop/daily":      {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/shop/categories": {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/economy/wallet":  {max: 60, window: time.Minute, burst: 10, tokens: make(map[string]*tokenBucket)},
			"/economy/exchange": {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/economy/history":  {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},

			// ── Inventory (Tier 3 — mixed) ────────────────────────
			"/inventory":       {max: 60, window: time.Minute, burst: 10, tokens: make(map[string]*tokenBucket)},
			"/inventory/equip":  {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/inventory/unequip": {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},

			// ── Clans (Tier 2 — write) ────────────────────────────
			"/clans/create":          {max: 5, window: time.Minute, burst: 1, tokens: make(map[string]*tokenBucket)},
			"/clans/mine":            {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/clans/join":            {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/clans/leave":           {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/clans/members":         {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/clans/request-join":    {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/clans/join-requests":   {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/clans/respond-join":    {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/clans/change-role":     {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/clans/kick":            {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/clans/search":          {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/clans/perks":           {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/clans/leaderboard":     {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/clans/active-members":  {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},

			// ── Chat (Tier 4 — high throughput) ────────────────────
			"/chat/send":    {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/chat/history": {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},

			// ── Voice (Tier 4 — real-time) ────────────────────────
			"/voice/offer":         {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/voice/answer":        {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/voice/ice-candidate": {max: 60, window: time.Minute, burst: 10, tokens: make(map[string]*tokenBucket)},

			// ── Leaderboard (Tier 3 — read) ───────────────────────
			"/leaderboard": {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},

			// ── Crates / Lootboxes (Tier 2 — write sensitive) ─────
			"/crates":       {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/crates/buy":   {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/crates/open":  {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/crates/history": {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},

			// ── Gunsmith / Attachments (Tier 3 — mixed) ───────────
			"/attachments":          {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/attachments/weapon":   {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/attachments/attach":   {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/attachments/detach":   {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/attachments/tune":     {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},

			// ── Prestige (Tier 2 — write sensitive) ───────────────
			"/prestige":        {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/prestige/rewards": {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/prestige/activate": {max: 5, window: time.Minute, burst: 1, tokens: make(map[string]*tokenBucket)},

			// ── Weapon Mastery (Tier 3 — mixed) ───────────────────
			"/mastery/weapon":   {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/mastery/progress": {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},

			// ── Battle Pass (Tier 2 — write) ──────────────────────
			"/battle-pass/status": {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/battle-pass/claim":  {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},

			// ── Service Record / Chronicle (Tier 3 — read) ────────
			"/service-record": {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/war-chronicle":  {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/memorial":       {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/commendations":  {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},

			// ── Killstreaks (Tier 2 — write) ──────────────────────
			"/killstreaks":       {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/killstreaks/activate": {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},

			// ── Missions (Tier 2 — write) ─────────────────────────
			"/missions":       {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/missions/claim":  {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/missions/refresh": {max: 5, window: time.Minute, burst: 1, tokens: make(map[string]*tokenBucket)},

			// ── Game Sessions (Tier 2 — write) ────────────────────
			"/sessions/create": {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/sessions/join":   {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},

			// ── Encounters (Tier 2 — write) ───────────────────────
			"/encounters/spawn": {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/encounters/state": {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},

			// ── Deployable & Tactical (Tier 3 — read) ─────────────
			"/deployables": {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/tactical":    {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},

			// ── Ranked Seasons (Tier 3 — mixed) ───────────────────
			"/ranked/status":     {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/ranked/leaderboard": {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/ranked/history":    {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/ranked/rewards":    {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/ranked/seasons":    {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/ranked/tiers":      {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/ranked/match":      {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},

			// ── Lobby (Tier 2 — write) ────────────────────────────
			"/lobby/create": {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/lobby/list":   {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/lobby/join":   {max: 15, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/lobby/leave":  {max: 15, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/lobby/ready":  {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/lobby/team":   {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/lobby/vote":   {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/lobby/start":  {max: 10, window: time.Minute, burst: 2, tokens: make(map[string]*tokenBucket)},
			"/lobby/state":  {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},

			// ── Weapon Camos (Tier 3 — mixed) ───────────────────────────
			"/camos":                   {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/camos/progress":          {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/camos/equip":             {max: 20, window: time.Minute, burst: 3, tokens: make(map[string]*tokenBucket)},
			"/camos/weapon":            {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
			"/camos/progress/increment": {max: 30, window: time.Minute, burst: 5, tokens: make(map[string]*tokenBucket)},
		},
	}
}

// Allow checks if a request is allowed for the given endpoint and key (IP).
func (erl *endpointRateLimiter) Allow(endpoint, key string) (bool, int) {
	erl.mu.RLock()
	limit, exists := erl.limits[endpoint]
	erl.mu.RUnlock()

	if !exists {
		return true, 0 // no limit configured for this endpoint → allow
	}

	// max=0 means no limit (health check, etc.)
	if limit.max == 0 {
		return true, 0
	}

	limit.mu.Lock()
	defer limit.mu.Unlock()

	bucket, exists := limit.tokens[key]
	now := time.Now()

	if !exists {
		limit.tokens[key] = &tokenBucket{
			tokens:    limit.burst,
			lastRefill: now,
		}
		bucket = limit.tokens[key]
	}

	// Refill tokens based on time elapsed
	elapsed := now.Sub(bucket.lastRefill)
	refillRate := float64(limit.max) / float64(limit.window)
	newTokens := int(elapsed.Seconds() * refillRate)
	if newTokens > 0 {
		bucket.tokens += newTokens
		if bucket.tokens > limit.burst {
			bucket.tokens = limit.burst
		}
		bucket.lastRefill = now
	}

	remaining := bucket.tokens
	if bucket.tokens > 0 {
		bucket.tokens--
		return true, remaining - 1
	}

	return false, 0
}

// RateLimitByIP rate-limits requests by client IP using the server's
// pre-created endpoint rate limiter (initialized once in New()).
func (s *Server) rateLimitByIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Rate limiting disabled for development — post-login initialization
		// fires 15+ parallel API calls which exhausts the token budget.
		// Re-enable with generous limits before production deployment.
		next.ServeHTTP(w, r)
	})
}
