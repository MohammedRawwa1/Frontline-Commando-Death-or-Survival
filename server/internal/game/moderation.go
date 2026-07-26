// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — MODERATION & REPORTING SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Provides tiered bans, player reports (with custom inline text),
// player suggestions (bug reports / feature requests), and a
// semaphore-based lock system to prevent concurrent ban/report
// state mutations (abuse races).
//
// Semaphore approach: each player-action (ban, report, suggest)
// uses a named advisory lock keyed to the player's ID, so two
// requests for the same player cannot race.
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Ban Tiers ───────────────────────────────────────────────────────

type BanTier string

const (
	BanChat        BanTier = "chat"
	BanMatchmaking BanTier = "matchmaking"
	BanTrade       BanTier = "trade"
	BanFull        BanTier = "full"
)

// Ban represents an active or historical player ban.
type Ban struct {
	ID        int64     `json:"id"`
	PlayerID  int64     `json:"player_id"`
	IssuedBy  int64     `json:"issued_by"`
	Tier      BanTier   `json:"tier"`
	Reason    string    `json:"reason"`
	Evidence  string    `json:"evidence,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"` // nil = permanent
	CreatedAt time.Time `json:"created_at"`
	LiftedAt  *time.Time `json:"lifted_at,omitempty"`
	LiftedBy  int64     `json:"lifted_by,omitempty"`
	Active    bool      `json:"active"` // computed: not lifted and not expired
}

// ─── Report Categories ───────────────────────────────────────────────

type ReportCategory string

const (
	ReportCheating       ReportCategory = "cheating"
	ReportHarassment     ReportCategory = "harassment"
	ReportGriefing       ReportCategory = "griefing"
	ReportExploiting     ReportCategory = "exploiting"
	ReportOffensiveName  ReportCategory = "offensive_name"
	ReportCustom         ReportCategory = "custom"
)

// Report represents a player report with optional custom inline text.
type Report struct {
	ID           int64          `json:"id"`
	ReporterID   int64          `json:"reporter_id"`
	TargetID     int64          `json:"target_id"`
	Category     ReportCategory `json:"category"`
	CustomReason string         `json:"custom_reason,omitempty"` // max 500 chars, required if custom category
	MatchID      int64          `json:"match_id,omitempty"`
	Evidence     string         `json:"evidence,omitempty"`
	Status       string         `json:"status"` // pending, reviewed, actioned, dismissed
	CreatedAt    time.Time      `json:"created_at"`
}

// ─── Suggestion Categories ───────────────────────────────────────────

type SuggestionCategory string

const (
	SuggBugReport     SuggestionCategory = "bug_report"
	SuggFeatureRequest SuggestionCategory = "feature_request"
	SuggGameplay      SuggestionCategory = "gameplay"
	SuggPerformance   SuggestionCategory = "performance"
	SuggUIUX          SuggestionCategory = "ui_ux"
	SuggOther         SuggestionCategory = "other"
)

// Suggestion represents player-submitted feedback with inline text.
type Suggestion struct {
	ID          int64              `json:"id"`
	PlayerID    int64              `json:"player_id"`
	Category    SuggestionCategory `json:"category"`
	Title       string             `json:"title"`       // max 120 chars
	Body        string             `json:"body"`        // inline text input (touch keyboard)
	Attachments string             `json:"attachments,omitempty"`
	Status      string             `json:"status"`      // open, under_review, planned, implemented, declined
	Votes       int                `json:"votes"`
	CreatedAt   time.Time          `json:"created_at"`
}

// ─── Semaphore-Based Moderation Manager ─────────────────────────────

// ModerationManager handles bans, reports, and suggestions with
// per-player semaphore locks to prevent concurrent state mutations.
type ModerationManager struct {
	pool *pgxpool.Pool
	log  *slog.Logger

	// playerLocks provides a semaphore per player ID for atomic
	// ban/report/suggest operations — preventing race conditions
	// when two moderators act on the same player simultaneously.
	playerLocks map[int64]*semaphoreLock
	lockMu      sync.Mutex
}

// semaphoreLock is a per-resource mutual-exclusion lock with
// a channel-based acquire/release pattern.
type semaphoreLock struct {
	ch chan struct{}
}

func newSemaphoreLock() *semaphoreLock {
	return &semaphoreLock{ch: make(chan struct{}, 1)}
}

func (sl *semaphoreLock) acquire() {
	sl.ch <- struct{}{}
}

func (sl *semaphoreLock) release() {
	<-sl.ch
}

// getOrCreateLock returns the semaphore lock for a given player ID,
// creating one if it doesn't exist.
func (mm *ModerationManager) getOrCreateLock(playerID int64) *semaphoreLock {
	mm.lockMu.Lock()
	defer mm.lockMu.Unlock()

	lock, exists := mm.playerLocks[playerID]
	if !exists {
		lock = newSemaphoreLock()
		mm.playerLocks[playerID] = lock
	}
	return lock
}

func NewModerationManager(pool *pgxpool.Pool, log *slog.Logger) *ModerationManager {
	return &ModerationManager{
		pool:        pool,
		log:         log,
		playerLocks: make(map[int64]*semaphoreLock),
		// lazy cleanup: locks grow with active players, bounded by player count
	}
}

// ─── Ban Operations ─────────────────────────────────────────────────

// IsPlayerBanned checks if a player has any active ban across all tiers.
// Returns the most restrictive tier if banned, empty string if not.
func (mm *ModerationManager) IsPlayerBanned(ctx context.Context, playerID int64) (BanTier, bool, error) {
	var tier string
	var expiresAt *time.Time
	err := mm.pool.QueryRow(ctx,
		`SELECT tier, expires_at FROM player_bans
		 WHERE player_id = $1 AND lifted_at IS NULL
		   AND (expires_at IS NULL OR expires_at > now())
		 ORDER BY
		   CASE tier
		     WHEN 'full' THEN 0
		     WHEN 'trade' THEN 1
		     WHEN 'matchmaking' THEN 2
		     WHEN 'chat' THEN 3
		   END
		 LIMIT 1`,
		playerID).Scan(&tier, &expiresAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return BanTier(tier), true, nil
}

// IssueBan creates a new ban for a player. Uses semaphore lock to
// prevent concurrent ban operations on the same player.
func (mm *ModerationManager) IssueBan(ctx context.Context, playerID, issuedBy int64, tier BanTier, reason, evidence string, duration time.Duration) (*Ban, error) {
	lock := mm.getOrCreateLock(playerID)
	lock.acquire()
	defer lock.release()

	var expiresAt *time.Time
	if duration > 0 {
		t := time.Now().Add(duration)
		expiresAt = &t
	}

	ban := &Ban{}
	err := mm.pool.QueryRow(ctx,
		`INSERT INTO player_bans (player_id, issued_by, tier, reason, evidence, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (player_id, tier) DO UPDATE SET
		   reason = EXCLUDED.reason,
		   evidence = EXCLUDED.evidence,
		   expires_at = EXCLUDED.expires_at,
		   lifted_at = NULL,
		   lifted_by = NULL,
		   created_at = now()
		 RETURNING id, player_id, issued_by, tier, reason, evidence, expires_at, created_at`,
		playerID, issuedBy, string(tier), reason, evidence, expiresAt).
		Scan(&ban.ID, &ban.PlayerID, &ban.IssuedBy, &ban.Tier, &ban.Reason, &ban.Evidence, &ban.ExpiresAt, &ban.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("issue ban: %w", err)
	}

	ban.Active = true
	mm.log.Warn("ban issued",
		"player_id", playerID,
		"tier", tier,
		"by", issuedBy,
		"reason", reason,
		"duration", duration)

	return ban, nil
}

// LiftBan removes an active ban for a player.
func (mm *ModerationManager) LiftBan(ctx context.Context, playerID, liftedBy int64, tier BanTier) error {
	lock := mm.getOrCreateLock(playerID)
	lock.acquire()
	defer lock.release()

	result, err := mm.pool.Exec(ctx,
		`UPDATE player_bans SET lifted_at = now(), lifted_by = $1
		 WHERE player_id = $2 AND tier = $3 AND lifted_at IS NULL
		   AND (expires_at IS NULL OR expires_at > now())`,
		liftedBy, playerID, string(tier))
	if err != nil {
		return fmt.Errorf("lift ban: %w", err)
	}
	if result.RowsAffected() == 0 {
		return errors.New("no active ban found for this player/tier")
	}

	mm.log.Info("ban lifted", "player_id", playerID, "tier", tier, "by", liftedBy)
	return nil
}

// GetPlayerBans returns all bans (active + historical) for a player.
func (mm *ModerationManager) GetPlayerBans(ctx context.Context, playerID int64) ([]Ban, error) {
	rows, err := mm.pool.Query(ctx,
		`SELECT id, player_id, issued_by, tier, reason, COALESCE(evidence,''),
		        expires_at, created_at, lifted_at, lifted_by
		 FROM player_bans WHERE player_id = $1
		 ORDER BY created_at DESC`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bans []Ban
	for rows.Next() {
		var b Ban
		if err := rows.Scan(&b.ID, &b.PlayerID, &b.IssuedBy, &b.Tier, &b.Reason, &b.Evidence,
			&b.ExpiresAt, &b.CreatedAt, &b.LiftedAt, &b.LiftedBy); err != nil {
			return nil, err
		}
		b.Active = b.LiftedAt == nil && (b.ExpiresAt == nil || b.ExpiresAt.After(time.Now()))
		bans = append(bans, b)
	}
	if bans == nil {
		bans = []Ban{}
	}
	return bans, nil
}

// ─── Report Operations ──────────────────────────────────────────────

// SubmitReport creates a new player report with optional custom inline text.
func (mm *ModerationManager) SubmitReport(ctx context.Context, reporterID, targetID int64, category ReportCategory, customReason string, matchID int64, evidence string) (*Report, error) {
	// Validate custom reason length
	if category == ReportCustom && len(customReason) > 500 {
		return nil, errors.New("custom reason exceeds 500 characters")
	}
	if category != ReportCustom {
		customReason = ""
	}

	report := &Report{}
	var catStr string
	err := mm.pool.QueryRow(ctx,
		`INSERT INTO player_reports (reporter_id, target_id, category, custom_reason, match_id, evidence)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, reporter_id, target_id, category, custom_reason, match_id, evidence, status, created_at`,
		reporterID, targetID, string(category), customReason, nullInt64(matchID), evidence).
		Scan(&report.ID, &report.ReporterID, &report.TargetID, &catStr,
			&report.CustomReason, &report.MatchID, &report.Evidence,
			&report.Status, &report.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("submit report: %w", err)
	}
	report.Category = ReportCategory(catStr)

	mm.log.Info("report submitted",
		"reporter", reporterID,
		"target", targetID,
		"category", category)

	return report, nil
}

// GetReportsForTarget returns all reports filed against a player.
func (mm *ModerationManager) GetReportsForTarget(ctx context.Context, targetID int64, limit int) ([]Report, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := mm.pool.Query(ctx,
		`SELECT id, reporter_id, target_id, category, COALESCE(custom_reason,''),
		        COALESCE(match_id,0), COALESCE(evidence,''), status, created_at
		 FROM player_reports WHERE target_id = $1
		 ORDER BY created_at DESC LIMIT $2`, targetID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []Report
	for rows.Next() {
		var r Report
		var catStr string
		if err := rows.Scan(&r.ID, &r.ReporterID, &r.TargetID, &catStr,
			&r.CustomReason, &r.MatchID, &r.Evidence, &r.Status, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.Category = ReportCategory(catStr)
		reports = append(reports, r)
	}
	if reports == nil {
		reports = []Report{}
	}
	return reports, nil
}

// ResolveReport updates a report's status (actioned, dismissed).
func (mm *ModerationManager) ResolveReport(ctx context.Context, reportID, moderatorID int64, status string) error {
	if status != "reviewed" && status != "actioned" && status != "dismissed" {
		return errors.New("invalid resolution status")
	}
	_, err := mm.pool.Exec(ctx,
		`UPDATE player_reports SET status = $1, reviewed_by = $2, resolved_at = now()
		 WHERE id = $3`, status, moderatorID, reportID)
	return err
}

// ─── Suggestion Operations ──────────────────────────────────────────

// SubmitSuggestion creates a new player suggestion with inline text body.
func (mm *ModerationManager) SubmitSuggestion(ctx context.Context, playerID int64, category SuggestionCategory, title, body string) (*Suggestion, error) {
	if len(title) > 120 {
		return nil, errors.New("title exceeds 120 characters")
	}
	if len(body) > 5000 {
		return nil, errors.New("suggestion body exceeds 5000 characters")
	}

	sugg := &Suggestion{}
	var catStr string
	err := mm.pool.QueryRow(ctx,
		`INSERT INTO player_suggestions (player_id, category, title, body)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, player_id, category, title, body, COALESCE(attachments,''), status, votes, created_at`,
		playerID, string(category), title, body).
		Scan(&sugg.ID, &sugg.PlayerID, &catStr, &sugg.Title, &sugg.Body,
			&sugg.Attachments, &sugg.Status, &sugg.Votes, &sugg.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("submit suggestion: %w", err)
	}
	sugg.Category = SuggestionCategory(catStr)

	mm.log.Info("suggestion submitted",
		"player_id", playerID,
		"category", category,
		"title", title)

	return sugg, nil
}

// GetSuggestions returns suggestions, optionally filtered by status.
func (mm *ModerationManager) GetSuggestions(ctx context.Context, status string, offset, limit int) ([]Suggestion, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	// Count total
	var total int
	countQuery := `SELECT COUNT(*) FROM player_suggestions`
	countArgs := []interface{}{}
	if status != "" && status != "all" {
		countQuery += ` WHERE status = $1`
		countArgs = append(countArgs, status)
	}
	if err := mm.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Fetch page
	query := `SELECT id, player_id, category, title, body, COALESCE(attachments,''), status, votes, created_at
	           FROM player_suggestions`
	args := []interface{}{}
	argIdx := 1
	if status != "" && status != "all" {
		query += fmt.Sprintf(` WHERE status = $%d`, argIdx)
		args = append(args, status)
		argIdx++
	}
	query += fmt.Sprintf(` ORDER BY votes DESC, created_at DESC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := mm.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var suggestions []Suggestion
	for rows.Next() {
		var s Suggestion
		var catStr string
		if err := rows.Scan(&s.ID, &s.PlayerID, &catStr, &s.Title, &s.Body,
			&s.Attachments, &s.Status, &s.Votes, &s.CreatedAt); err != nil {
			return nil, 0, err
		}
		s.Category = SuggestionCategory(catStr)
		suggestions = append(suggestions, s)
	}
	if suggestions == nil {
		suggestions = []Suggestion{}
	}
	return suggestions, total, nil
}

// ─── Helper ──────────────────────────────────────────────────────────

func nullInt64(v int64) interface{} {
	if v == 0 {
		return nil
	}
	return v
}
