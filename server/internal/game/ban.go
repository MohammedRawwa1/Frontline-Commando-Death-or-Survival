package game

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Types ───────────────────────────────────────────────────────────────

type BanSeverity string

const (
	BanSeverityWarning   BanSeverity = "warning"
	BanSeverityTemporary BanSeverity = "temporary"
	BanSeverityPermanent BanSeverity = "permanent"
	BanSeverityAppeal    BanSeverity = "appeal"
)

type BanScope string

const (
	BanScopeGame        BanScope = "game"
	BanScopeMatchmaking BanScope = "matchmaking"
	BanScopeChat        BanScope = "chat"
	BanScopeVoice       BanScope = "voice"
	BanScopeClan        BanScope = "clan"
)

type PlayerSanction struct {
	ID              int64       `json:"id"`
	PlayerID        int64       `json:"player_id"`
	IssuedBy        *int64      `json:"issued_by,omitempty"`
	ReportID        *int64      `json:"report_id,omitempty"`
	Severity        BanSeverity `json:"severity"`
	Scope           []BanScope  `json:"scope"`
	Reason          string      `json:"reason"`
	DurationSeconds *int64      `json:"duration_seconds,omitempty"`
	ExpiresAt       *time.Time  `json:"expires_at,omitempty"`
	IsActive        bool        `json:"is_active"`
	CreatedAt       time.Time   `json:"created_at"`
}

// ─── Errors ──────────────────────────────────────────────────────────────

var (
	ErrAlreadyBanned    = errors.New("player is already banned")
	ErrCannotBanHigher  = errors.New("cannot ban a player with higher or equal privilege")
	ErrSanctionNotFound = errors.New("sanction not found")
	ErrSanctionExpired  = errors.New("sanction has expired")
)

// ─── Check Ban Status ────────────────────────────────────────────────────

// CheckPlayerBanned returns the first active sanction that scopes 'game' (full ban),
// or nil if the player can play. It also expires old temporary bans.
func CheckPlayerBanned(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*PlayerSanction, error) {
	// Expire any overdue temporary bans first
	_, _ = pool.Exec(ctx, `
		UPDATE player_sanctions
		SET is_active = FALSE, updated_at = now()
		WHERE player_id = $1 AND is_active = TRUE
		AND severity = 'temporary' AND expires_at IS NOT NULL AND expires_at <= now()`,
		playerID)

	var s PlayerSanction
	var scopeStr []string
	var issuedBy, reportID *int64
	var dur *int64
	var expires *time.Time

	err := pool.QueryRow(ctx, `
		SELECT id, player_id, issued_by, report_id, severity, scope,
		       reason, duration_seconds, expires_at, is_active, created_at
		FROM player_sanctions
		WHERE player_id = $1 AND is_active = TRUE
		AND severity IN ('temporary', 'permanent')
		AND 'game' = ANY(scope)
		ORDER BY severity DESC, created_at DESC
		LIMIT 1`, playerID).Scan(
		&s.ID, &s.PlayerID, &issuedBy, &reportID, &s.Severity,
		&scopeStr, &s.Reason, &dur, &expires,
		&s.IsActive, &s.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	s.IssuedBy = issuedBy
	s.ReportID = reportID
	s.DurationSeconds = dur
	s.ExpiresAt = expires

	// Map string slice to BanScope slice
	for _, ss := range scopeStr {
		s.Scope = append(s.Scope, BanScope(ss))
	}

	return &s, nil
}

// ─── Issue Sanction ──────────────────────────────────────────────────────

// IssueSanction creates a new sanction against a player. Caller must verify authority.
func IssueSanction(ctx context.Context, pool *pgxpool.Pool, playerID, issuedBy int64, reportID *int64,
	severity BanSeverity, scope []BanScope, reason string, durationSeconds *int64) (*PlayerSanction, error) {

	if len(scope) == 0 {
		scope = []BanScope{BanScopeGame}
	}

	var expiresAt *time.Time
	if durationSeconds != nil && *durationSeconds > 0 {
		t := time.Now().Add(time.Duration(*durationSeconds) * time.Second)
		expiresAt = &t
	}

	// Convert scope to string array for postgres
	scopeStrs := make([]string, len(scope))
	for i, s := range scope {
		scopeStrs[i] = string(s)
	}

	var s PlayerSanction
	var issuedByVal, reportIDVal *int64
	var dur *int64
	var expires *time.Time

	err := pool.QueryRow(ctx, `
		INSERT INTO player_sanctions (player_id, issued_by, report_id, severity, scope, reason, duration_seconds, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, player_id, issued_by, report_id, severity, scope, reason, duration_seconds, expires_at, is_active, created_at`,
		playerID, issuedBy, reportID, severity, scopeStrs, reason, durationSeconds, expiresAt).Scan(
		&s.ID, &s.PlayerID, &issuedByVal, &reportIDVal, &s.Severity,
		&scopeStrs, &s.Reason, &dur, &expires,
		&s.IsActive, &s.CreatedAt)

	if err != nil {
		return nil, err
	}

	s.IssuedBy = issuedByVal
	s.ReportID = reportIDVal
	s.DurationSeconds = dur
	s.ExpiresAt = expires
	for _, ss := range scopeStrs {
		s.Scope = append(s.Scope, BanScope(ss))
	}

	return &s, nil
}

// ─── Revoke Sanction ─────────────────────────────────────────────────────

func RevokeSanction(ctx context.Context, pool *pgxpool.Pool, sanctionID, revokedBy int64) error {
	result, err := pool.Exec(ctx, `
		UPDATE player_sanctions
		SET is_active = FALSE, updated_at = now()
		WHERE id = $1 AND is_active = TRUE`,
		sanctionID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrSanctionNotFound
	}
	return nil
}

// ─── Get Player Sanctions ────────────────────────────────────────────────

func GetPlayerSanctions(ctx context.Context, pool *pgxpool.Pool, playerID string, limit int) ([]PlayerSanction, error) {
	query := `SELECT id, player_id, issued_by, report_id, severity, scope, reason, duration_seconds, expires_at, is_active, created_at
		FROM player_sanctions`

	var args []any
	argIdx := 1

	if playerID != "" {
		var pid int64
		if err := parseID(playerID, &pid); err == nil {
			query += ` WHERE player_id = $` + itoa(argIdx)
			args = append(args, pid)
			argIdx++
		}
	}

	query += ` ORDER BY created_at DESC LIMIT $` + itoa(argIdx)
	args = append(args, limit)

	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sanctions []PlayerSanction
	for rows.Next() {
		var s PlayerSanction
		var scopeStrs []string
		var issuedBy, reportID *int64
		var dur *int64
		var expires *time.Time

		if err := rows.Scan(&s.ID, &s.PlayerID, &issuedBy, &reportID, &s.Severity,
			&scopeStrs, &s.Reason, &dur, &expires, &s.IsActive, &s.CreatedAt); err != nil {
			return nil, err
		}

		s.IssuedBy = issuedBy
		s.ReportID = reportID
		s.DurationSeconds = dur
		s.ExpiresAt = expires
		for _, ss := range scopeStrs {
			s.Scope = append(s.Scope, BanScope(ss))
		}
		sanctions = append(sanctions, s)
	}
	return sanctions, nil
}

// parseID attempts to parse a string as an int64.
func parseID(s string, out *int64) error {
	*out = 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return errors.New("not a number")
		}
		*out = *out*10 + int64(c-'0')
	}
	return nil
}
