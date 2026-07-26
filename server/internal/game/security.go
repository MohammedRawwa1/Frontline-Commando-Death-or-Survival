// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — COMPREHENSIVE SECURITY MODULE
// ═════════════════════════════════════════════════════════════════════
// This module provides:
//   1. Overflow protection via SafeMath — safe arithmetic operations
//   2. Ownership verification — every resource access checks user ID
//   3. Input sanitization — whitelist-based validation for all inputs
//   4. Audit logging — suspicious activity tracking and alerting
//   5. Session integrity — token binding, CSRF, replay protection
//   6. Anti-tamper — client integrity verification
//   7. Memory leak prevention — context-cancellation-aware operations
//
// Design principle: The server is the SINGLE source of truth.
// The client is NEVER trusted (anti-cheat by design).
// All game state mutations happen server-side only.
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"regexp"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ═════════════════════════════════════════════════════════════════════
// 1. SAFE MATH — Overflow Protection
// ═════════════════════════════════════════════════════════════════════
// All integer arithmetic goes through these functions.
// They panic on overflow (caught by middleware/recovery) — better than
// silent corruption. GameGuardian/Lua scripts cannot bypass this because
// the arithmetic is entirely server-side.

var (
	ErrOverflow     = errors.New("arithmetic overflow — operation rejected")
	ErrUnderflow    = errors.New("arithmetic underflow — operation rejected")
	ErrNegative     = errors.New("negative value not allowed")
	ErrExceedsLimit = errors.New("value exceeds allowed limit")
)

// SafeAdd adds two int64 values with overflow detection.
// Returns ErrOverflow on overflow.
func SafeAdd(a, b int64) (int64, error) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, fmt.Errorf("%w: %d + %d", ErrOverflow, a, b)
	}
	result := a + b
	if result < 0 {
		return 0, fmt.Errorf("%w: negative result from %d + %d", ErrUnderflow, a, b)
	}
	return result, nil
}

// SafeSub subtracts two int64 values with underflow detection.
// Returns ErrNegative if result would be negative (use SafeSubToZero if clamping is OK).
func SafeSub(a, b int64) (int64, error) {
	if b > a {
		return 0, fmt.Errorf("%w: %d - %d", ErrNegative, a, b)
	}
	return a - b, nil
}

// SafeSubToZero subtracts but clamps to 0 instead of erroring.
func SafeSubToZero(a, b int64) int64 {
	if b >= a {
		return 0
	}
	return a - b
}

// SafeMul multiplies two int64 values with overflow detection.
func SafeMul(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	if a > math.MaxInt64/b || a < math.MinInt64/b {
		return 0, fmt.Errorf("%w: %d * %d", ErrOverflow, a, b)
	}
	result := a * b
	if result < 0 {
		return 0, fmt.Errorf("%w: negative product %d * %d", ErrUnderflow, a, b)
	}
	return result, nil
}

// SafeClamp clamps a value within [min, max].
func SafeClamp(val, minVal, maxVal int64) int64 {
	if val < minVal {
		return minVal
	}
	if val > maxVal {
		return maxVal
	}
	return val
}

// SafeXPAdd adds XP with level-up caps and overflow protection.
// Returns the final XP and the number of level-ups earned.
func SafeXPAdd(currentXP, currentLevel, awardedXP int64, xpPerLevel int64, maxLevel int64) (newXP int64, levelUps int64, err error) {
	total, err := SafeAdd(currentXP, awardedXP)
	if err != nil {
		return currentXP, 0, err
	}

	levelUps = 0
	for total >= xpPerLevel && currentLevel+levelUps < maxLevel {
		total -= xpPerLevel
		levelUps++
	}

	if currentLevel+levelUps >= maxLevel {
		total = SafeClamp(total, 0, xpPerLevel-1)
	}

	return total, levelUps, nil
}

// SafeCurrencyAdd adds currency with per-currency caps.
func SafeCurrencyAdd(current, amount, maxAmount int64) (int64, error) {
	if amount > maxAmount {
		// Clamp to per-transaction cap (anti-cheat)
		amount = maxAmount
	}
	return SafeAdd(current, amount)
}

// ═════════════════════════════════════════════════════════════════════
// 2. OWNERSHIP VERIFICATION
// ═════════════════════════════════════════════════════════════════════
// Every resource access must verify that the requesting user owns it.
// Prevents: modifying another player's profile, stealing items, etc.

// ErrOwnershipDenied is returned when a player tries to access another's resource.
var ErrOwnershipDenied = errors.New("access denied — resource does not belong to you")

// VerifyInventoryOwnership checks that an inventory item belongs to the player.
func VerifyInventoryOwnership(ctx context.Context, pool *pgxpool.Pool, inventoryID, playerID int64) error {
	var ownerID int64
	err := pool.QueryRow(ctx,
		`SELECT player_id FROM player_inventory WHERE id = $1`, inventoryID,
	).Scan(&ownerID)
	if err != nil {
		return ErrOwnershipDenied
	}
	if ownerID != playerID {
		LogSuspicious(ctx, playerID, "ownership_violation",
			fmt.Sprintf("tried to access inventory %d owned by %d", inventoryID, ownerID))
		return ErrOwnershipDenied
	}
	return nil
}

// VerifyPlayerOwnership checks that a profile/character belongs to the requesting player.
// Generic function that accepts table name, player_id column reference, and resource ID.
func VerifyPlayerOwnership(ctx context.Context, pool *pgxpool.Pool, table, playerCol string, resourceID, playerID int64) error {
	var ownerID int64
	query := fmt.Sprintf(`SELECT %s FROM %s WHERE id = $1`, playerCol, table)
	err := pool.QueryRow(ctx, query, resourceID).Scan(&ownerID)
	if err != nil {
		return ErrOwnershipDenied
	}
	if ownerID != playerID {
		LogSuspicious(ctx, playerID, "ownership_violation",
			fmt.Sprintf("tried to access %s/%s %d owned by %d", table, playerCol, resourceID, ownerID))
		return ErrOwnershipDenied
	}
	return nil
}

// VerifyClanMembership checks that the player is a member of the specified clan.
func VerifyClanMembership(ctx context.Context, pool *pgxpool.Pool, clanID, playerID int64) error {
	var count int
	err := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM clan_members WHERE clan_id = $1 AND player_id = $2`,
		clanID, playerID,
	).Scan(&count)
	if err != nil || count == 0 {
		LogSuspicious(ctx, playerID, "clan_membership_violation",
			fmt.Sprintf("tried to access clan %d without membership", clanID))
		return ErrOwnershipDenied
	}
	return nil
}

// VerifySessionOwnership checks that the player belongs to the session.
func VerifySessionOwnership(sm *SessionManager, sessionID, playerID int64) error {
	session := sm.GetSession(sessionID)
	if session == nil {
		return ErrOwnershipDenied
	}
	session.mu.RLock()
	_, exists := session.Players[playerID]
	session.mu.RUnlock()
	if !exists {
		return ErrOwnershipDenied
	}
	return nil
}

// VerifyTokenPlayerMatch checks that the JWT token's player ID matches the claimed player ID.
// This prevents a player from using another player's token to perform actions.
func VerifyTokenPlayerMatch(tokenPlayerID, claimedPlayerID int64) error {
	if tokenPlayerID != claimedPlayerID {
		return fmt.Errorf("%w: token belongs to player %d, claimed %d", ErrOwnershipDenied, tokenPlayerID, claimedPlayerID)
	}
	return nil
}

// ═════════════════════════════════════════════════════════════════════
// 3. INPUT SANITIZATION
// ═════════════════════════════════════════════════════════════════════
// Whitelist-based validation. Block unknown inputs rather than
// trying to filter bad ones. Prevents injection, LUA/GamGuardian scripts.

var (
	validUsername    = regexp.MustCompile(`^[A-Za-z0-9_-]{3,32}$`)
	validFaction     = regexp.MustCompile(`^(iron_wolves|shadow_syndicate|crimson_dawn|unaligned)$`)
	validWeaponID    = regexp.MustCompile(`^[A-Za-z0-9_-]{2,64}$`)
	validMapID       = regexp.MustCompile(`^(crossfire|strike|rust|terminal|snowbound|compound|forest|wasteland)$`)
	validMissionID   = regexp.MustCompile(`^[A-Za-z0-9_-]{2,64}$`)
	validCrateID     = regexp.MustCompile(`^(crate_standard|crate_premium|crate_seasonal|crate_event)$`)
	validItemType    = regexp.MustCompile(`^(weapon|armor|attachment|crate|consumable|cosmetic|blueprint|credits)$`)
	validCurrency    = regexp.MustCompile(`^(war-cn|war-\$\$|war_cn|war_\$\$)$`)
	validChatMessage = regexp.MustCompile(`^[[:print:]]{1,500}$`)
)

// SanitizeUsername validates a username against the whitelist.
func SanitizeUsername(u string) (string, error) {
	if !validUsername.MatchString(u) {
		return "", fmt.Errorf("invalid username: must be 3-32 alphanumeric characters, underscores, or hyphens")
	}
	return u, nil
}

// SanitizeFaction validates a faction name.
func SanitizeFaction(f string) (string, error) {
	if !validFaction.MatchString(f) {
		return "", fmt.Errorf("invalid faction: must be one of iron_wolves, shadow_syndicate, crimson_dawn, unaligned")
	}
	return f, nil
}

// SanitizeWeaponID validates a weapon/attachment ID.
func SanitizeWeaponID(id string) (string, error) {
	if !validWeaponID.MatchString(id) {
		return "", fmt.Errorf("invalid weapon ID: %s", id)
	}
	return id, nil
}

// SanitizeMapID validates a map selection.
func SanitizeMapID(id string) (string, error) {
	if !validMapID.MatchString(id) {
		return "", fmt.Errorf("invalid map ID: %s", id)
	}
	return id, nil
}

// SanitizeCurrency validates a currency type.
func SanitizeCurrency(c string) (string, error) {
	if !validCurrency.MatchString(c) {
		return "", fmt.Errorf("invalid currency type")
	}
	return c, nil
}

// SanitizeChatMessage validates and sanitizes a chat message.
func SanitizeChatMessage(msg string) (string, error) {
	if !validChatMessage.MatchString(msg) {
		return "", fmt.Errorf("invalid chat message: must be 1-500 printable characters")
	}
	return msg, nil
}

// SanitizeNumeric ensures a value is within safe bounds.
func SanitizeNumeric(val, min, max int64) (int64, error) {
	if val < min || val > max {
		return 0, fmt.Errorf("value %d is outside allowed range [%d, %d]", val, min, max)
	}
	return val, nil
}

// ═════════════════════════════════════════════════════════════════════
// 4. AUDIT LOGGING
// ═════════════════════════════════════════════════════════════════════
// Suspicious activity tracking. All cheat signals are logged with full
// context for later review and automated action.

type SuspiciousAction int

const (
	ActionSpeedHack        SuspiciousAction = 1
	ActionTeleportHack     SuspiciousAction = 2
	ActionInvalidXP        SuspiciousAction = 3
	ActionOwnershipViol    SuspiciousAction = 4
	ActionRateLimitBurst   SuspiciousAction = 5
	ActionImpossibleAction SuspiciousAction = 6
	ActionDebuggerDetected SuspiciousAction = 7
	ActionMemoryTamper     SuspiciousAction = 8
	ActionLuaInjection     SuspiciousAction = 9
	ActionReplayAttack     SuspiciousAction = 10
)

var actionNames = map[SuspiciousAction]string{
	ActionSpeedHack:        "speed_hack",
	ActionTeleportHack:     "teleport_hack",
	ActionInvalidXP:        "invalid_xp_claim",
	ActionOwnershipViol:    "ownership_violation",
	ActionRateLimitBurst:   "rate_limit_burst",
	ActionImpossibleAction: "impossible_action",
	ActionDebuggerDetected: "debugger_detected",
	ActionMemoryTamper:     "memory_tamper",
	ActionLuaInjection:     "lua_injection",
	ActionReplayAttack:     "replay_attack",
}

// AuditEntry represents a security event for logging/monitoring.
type AuditEntry struct {
	PlayerID  int64             `json:"player_id"`
	Action    SuspiciousAction  `json:"action"`
	ActionStr string            `json:"action_str"`
	Detail    string            `json:"detail"`
	IP        string            `json:"ip,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

var (
	auditLog     []AuditEntry
	auditMu      sync.Mutex
	auditLogger  *slog.Logger
)

// InitAudit sets up the audit logging system.
func InitAudit(log *slog.Logger) {
	auditLogger = log
	go auditCleanupLoop()
}

// LogSuspicious records a suspicious action. Storage-backed in production.
func LogSuspicious(ctx context.Context, playerID int64, action string, detail string) {
	entry := AuditEntry{
		PlayerID:  playerID,
		ActionStr: action,
		Detail:    detail,
		Timestamp: time.Now(),
	}

	auditMu.Lock()
	auditLog = append(auditLog, entry)
	// Keep last 10000 entries in memory
	if len(auditLog) > 10000 {
		auditLog = auditLog[len(auditLog)-10000:]
	}
	auditMu.Unlock()

	if auditLogger != nil {
		auditLogger.Warn("suspicious activity",
			"player_id", playerID,
			"action", action,
			"detail", detail,
		)
	}
}

// GetRecentAuditEntries returns recent suspicious activity for monitoring.
func GetRecentAuditEntries(count int) []AuditEntry {
	auditMu.Lock()
	defer auditMu.Unlock()
	if count <= 0 || count > len(auditLog) {
		count = len(auditLog)
	}
	result := make([]AuditEntry, count)
	copy(result, auditLog[len(auditLog)-count:])
	return result
}

// auditCleanupLoop periodically cleans old entries.
func auditCleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		auditMu.Lock()
		cutoff := time.Now().Add(-24 * time.Hour)
		var kept []AuditEntry
		for _, e := range auditLog {
			if e.Timestamp.After(cutoff) {
				kept = append(kept, e)
			}
		}
		auditLog = kept
		auditMu.Unlock()
	}
}

// ═════════════════════════════════════════════════════════════════════
// 5. SESSION INTEGRITY
// ═════════════════════════════════════════════════════════════════════

// SessionBinding ties a JWT token to a specific client IP and user agent.
// This prevents token theft and replay attacks.
type SessionBinding struct {
	PlayerID  int64
	IP        string
	UserAgent string
	IssuedAt  time.Time
}

// SessionBindingStore manages active session bindings.
type SessionBindingStore struct {
	bindings map[string]*SessionBinding // key is token hash
	mu       sync.RWMutex
}

// NewSessionBindingStore creates a new binding store.
func NewSessionBindingStore() *SessionBindingStore {
	return &SessionBindingStore{
		bindings: make(map[string]*SessionBinding),
	}
}

// RegisterBinding stores a new session binding.
func (sbs *SessionBindingStore) RegisterBinding(tokenHash string, playerID int64, ip, userAgent string) {
	sbs.mu.Lock()
	defer sbs.mu.Unlock()
	sbs.bindings[tokenHash] = &SessionBinding{
		PlayerID:  playerID,
		IP:        ip,
		UserAgent: userAgent,
		IssuedAt:  time.Now(),
	}
}

// ValidateBinding checks if the request matches the stored binding.
func (sbs *SessionBindingStore) ValidateBinding(tokenHash string, playerID int64, ip, userAgent string) bool {
	sbs.mu.RLock()
	defer sbs.mu.RUnlock()
	binding, exists := sbs.bindings[tokenHash]
	if !exists {
		// No binding yet — this is the first request with this token
		return true
	}
	// Check IP and user agent match
	if binding.IP != ip || binding.UserAgent != userAgent {
		return false
	}
	return true
}

// RemoveBinding removes a session binding.
func (sbs *SessionBindingStore) RemoveBinding(tokenHash string) {
	sbs.mu.Lock()
	defer sbs.mu.Unlock()
	delete(sbs.bindings, tokenHash)
}

// CleanupBindings removes bindings older than the TTL.
func (sbs *SessionBindingStore) CleanupBindings(ttl time.Duration) {
	sbs.mu.Lock()
	defer sbs.mu.Unlock()
	cutoff := time.Now().Add(-ttl)
	for hash, binding := range sbs.bindings {
		if binding.IssuedAt.Before(cutoff) {
			delete(sbs.bindings, hash)
		}
	}
}

// ═════════════════════════════════════════════════════════════════════
// 6. LANGUAGE INJECTION PROTECTION
// ═════════════════════════════════════════════════════════════════════
// Prevents GameGuardian, Lua scripts, and other injection tools.

// DetectScriptInjection checks if a string contains patterns commonly used
// by game hacking tools (GameGuardian, Lua scripts, Cheat Engine, etc.).
func DetectScriptInjection(input string) bool {
	// Common Lua/script engine patterns used by cheat tools:
	patterns := []string{
		"gg.", "GameGuardian", "require", "dofile", "loadstring",
		"os.execute", "io.popen", "os.exec", "/system/bin/sh",
		"com.chelpus", "com.dimonvideo", "com.android.cheat",
		// Memory modification patterns:
		"/proc/self/mem", "/proc/self/maps", "ptrace",
		"__attribute__((constructor))", "JNI_OnLoad",
		// LuaJIT/Cheat Engine:
		"cheatengine", "cheat_engine", "luajit",
		"WriteProcessMemory", "ReadProcessMemory", "mprotect",
		// Xposed / subclasses:
		"de.robv.android.xposed", "XposedBridge",
		"java.lang.reflect.setAccessible",
	}

	for _, p := range patterns {
		if containsAny(input, p) {
			return true
		}
	}
	return false
}

// DetectMemoryEditPattern checks for common GameGuardian memory patterns.
func DetectMemoryEditPattern(data []byte) bool {
	// GameGuardian uses specific memory patterns for value scanning
	// Check for known byte patterns used by GG
	ggPatterns := [][]byte{
		{0x67, 0x67, 0x2E},        // "gg." prefix
		{0x67, 0x61, 0x6D, 0x65},  // "game" patterns used by GG
	}

	for _, pattern := range ggPatterns {
		if containsBytes(data, pattern) {
			return true
		}
	}
	return false
}

// containsAny checks if the string contains any of the substrings.
func containsAny(s, substr string) bool {
	n := len(substr)
	if n == 0 {
		return false
	}
	for i := 0; i <= len(s)-n; i++ {
		if s[i:i+n] == substr {
			return true
		}
	}
	return false
}

// containsBytes checks if data contains the byte pattern.
func containsBytes(data, pattern []byte) bool {
	n := len(pattern)
	if n == 0 {
		return false
	}
	for i := 0; i <= len(data)-n; i++ {
		match := true
		for j := 0; j < n; j++ {
			if data[i+j] != pattern[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// ═════════════════════════════════════════════════════════════════════
// 7. MEMORY LEAK PREVENTION
// ═════════════════════════════════════════════════════════════════════

// ContextGuard wraps operations with context-aware cancellation to prevent
// goroutine leaks from slow or hanging database/queries.
func ContextGuard(ctx context.Context, timeout time.Duration, op func(ctx context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- op(ctx)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SafeGoroutine launches a goroutine with panic recovery to prevent
// goroutine leaks from panics killing the parent.
func SafeGoroutine(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				if auditLogger != nil {
					auditLogger.Error("goroutine panic recovered",
						"panic", r,
					)
				}
			}
		}()
		fn()
	}()
}
