package game

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Types ───────────────────────────────────────────────────────────────

type ReportStatus string

const (
	ReportStatusPending   ReportStatus = "pending"
	ReportStatusReviewed  ReportStatus = "reviewed"
	ReportStatusActioned  ReportStatus = "actioned"
	ReportStatusDismissed ReportStatus = "dismissed"
)

type PlayerReport struct {
	ID          int64        `json:"id"`
	ReporterID  int64        `json:"reporter_id"`
	ReportedID  int64        `json:"reported_id"`
	ReasonID    string       `json:"reason_id"`
	Description string       `json:"description,omitempty"`
	MatchID     *int64       `json:"match_id,omitempty"`
	SessionID   *int64       `json:"session_id,omitempty"`
	Status      ReportStatus `json:"status"`
	CreatedAt   time.Time    `json:"created_at"`
}

type ReportReason struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	Description     string `json:"description"`
	RequiresEvidence bool  `json:"requires_evidence"`
	CooldownSeconds int    `json:"cooldown_seconds"`
}

// ─── Errors ──────────────────────────────────────────────────────────────

var (
	ErrReportSelf         = errors.New("cannot report yourself")
	ErrReportCooldown     = errors.New("please wait before reporting this player again")
	ErrReportPending      = errors.New("you already have a pending report for this player")
	ErrReportInvalid      = errors.New("invalid report reason")
	ErrReportNotPending   = errors.New("report is not pending")
	ErrNotAuthorized      = errors.New("not authorized to perform this action")
)

// ─── Submit Report ───────────────────────────────────────────────────────

// SubmitReport creates a new player report after validation.
func SubmitReport(ctx context.Context, pool *pgxpool.Pool, reporterID, reportedID int64, reasonID, description string, matchID, sessionID *int64) (*PlayerReport, error) {
	if reporterID == reportedID {
		return nil, ErrReportSelf
	}

	// Validate reason exists
	var reasonExists bool
	err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM report_reasons WHERE id = $1)`, reasonID).Scan(&reasonExists)
	if err != nil || !reasonExists {
		return nil, ErrReportInvalid
	}

	// Check cooldown — prevent report spam per reporter+reported
	var cooldownEnd *time.Time
	err = pool.QueryRow(ctx, `
		SELECT MAX(created_at) + (co.report_cooldown * interval '1 second')
		FROM player_reports r
		JOIN report_reasons rr ON r.reason_id = rr.id,
		LATERAL (SELECT rr.cooldown_seconds AS report_cooldown) co
		WHERE r.reporter_id = $1 AND r.reported_id = $2
		AND r.created_at > now() - interval '24 hours'`,
		reporterID, reportedID).Scan(&cooldownEnd)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if cooldownEnd != nil && time.Now().Before(*cooldownEnd) {
		return nil, ErrReportCooldown
	}

	// Check for existing pending report (enforced by unique index, but check for better error)
	var pendingExists bool
	err = pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM player_reports
		WHERE reporter_id = $1 AND reported_id = $2 AND status = 'pending')`,
		reporterID, reportedID).Scan(&pendingExists)
	if err != nil {
		return nil, err
	}
	if pendingExists {
		return nil, ErrReportPending
	}

	// Truncate description
	if len(description) > 2000 {
		description = description[:2000]
	}

	var report PlayerReport
	err = pool.QueryRow(ctx, `
		INSERT INTO player_reports (reporter_id, reported_id, reason_id, description, match_id, session_id, status)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, 'pending')
		RETURNING id, reporter_id, reported_id, reason_id, description, match_id, session_id, status, created_at`,
		reporterID, reportedID, reasonID, description, matchID, sessionID).Scan(
		&report.ID, &report.ReporterID, &report.ReportedID, &report.ReasonID,
		&report.Description, &report.MatchID, &report.SessionID,
		&report.Status, &report.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &report, nil
}

// ─── Get Report Reasons ──────────────────────────────────────────────────

func GetReportReasons(ctx context.Context, pool *pgxpool.Pool) ([]ReportReason, error) {
	rows, err := pool.Query(ctx, `SELECT id, label, description, requires_evidence, cooldown_seconds FROM report_reasons ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reasons []ReportReason
	for rows.Next() {
		var r ReportReason
		if err := rows.Scan(&r.ID, &r.Label, &r.Description, &r.RequiresEvidence, &r.CooldownSeconds); err != nil {
			return nil, err
		}
		reasons = append(reasons, r)
	}
	return reasons, nil
}

// ─── Get Reports (for moderation) ────────────────────────────────────────

func GetReports(ctx context.Context, pool *pgxpool.Pool, status string, limit, offset int) ([]PlayerReport, int, error) {
	// Count total
	var total int
	err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM player_reports`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, reporter_id, reported_id, reason_id, description, match_id, session_id, status, created_at
		FROM player_reports`
	args := []any{}
	argIdx := 1

	if status != "" {
		query += ` WHERE status = $1`
		args = append(args, status)
		argIdx++
	}

	query += ` ORDER BY created_at DESC LIMIT $` + itoa(argIdx) + ` OFFSET $` + itoa(argIdx+1)
	args = append(args, limit, offset)

	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reports []PlayerReport
	for rows.Next() {
		var r PlayerReport
		if err := rows.Scan(&r.ID, &r.ReporterID, &r.ReportedID, &r.ReasonID,
			&r.Description, &r.MatchID, &r.SessionID, &r.Status, &r.CreatedAt); err != nil {
			return nil, 0, err
		}
		reports = append(reports, r)
	}
	return reports, total, nil
}

// Helper: cheap int→string for query building (avoid fmt import)
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
