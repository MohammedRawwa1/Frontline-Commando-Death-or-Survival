package game

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Extended Clan Types ──────────────────────────────────────────────────

type ClanRole string

const (
	ClanRoleLeader  ClanRole = "leader"
	ClanRoleOfficer ClanRole = "officer"
	ClanRoleMember  ClanRole = "member"
	ClanRoleRecruit ClanRole = "recruit"
)

type JoinRequest struct {
	ID          int64     `json:"id"`
	ClanID      int64     `json:"clan_id"`
	PlayerID    int64     `json:"player_id"`
	Username    string    `json:"username"`
	Status      string    `json:"status"` // pending, approved, rejected
	CreatedAt   time.Time `json:"created_at"`
	RespondedAt *time.Time `json:"responded_at,omitempty"`
}

type ClanPerk struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	MinLevel    int    `json:"min_level"`
	Effect      string `json:"effect"` // XP bonus, coin discount, etc.
}

// Clan level thresholds and perks
var clanLevelThresholds = []int{0, 500, 1500, 3500, 7000, 12000, 20000, 35000, 55000, 80000}
var clanPerksByLevel = []ClanPerk{
	{ID: "clan_tag", Name: "Clan Tag", Description: "Display clan tag next to your name", MinLevel: 1, Effect: "cosmetic"},
	{ID: "xp_bonus_5", Name: "XP Boost I", Description: "+5% XP from all sources", MinLevel: 2, Effect: "xp_bonus:5"},
	{ID: "coin_discount_5", Name: "Shop Discount I", Description: "5% discount on shop items", MinLevel: 3, Effect: "discount:5"},
	{ID: "xp_bonus_10", Name: "XP Boost II", Description: "+10% XP from all sources", MinLevel: 5, Effect: "xp_bonus:10"},
	{ID: "coin_discount_10", Name: "Shop Discount II", Description: "10% discount on shop items", MinLevel: 7, Effect: "discount:10"},
	{ID: "daily_reward", Name: "Daily Supply Drop", Description: "Bonus daily rewards for clan members", MinLevel: 8, Effect: "daily_bonus"},
	{ID: "xp_bonus_15", Name: "XP Boost III", Description: "+15% XP from all sources", MinLevel: 9, Effect: "xp_bonus:15"},
	{ID: "special_crate", Name: "Monthly Clan Crate", Description: "Free crate every month for active members", MinLevel: 10, Effect: "monthly_crate"},
}

// ─── Clan XP ──────────────────────────────────────────────────────────────

func AddClanXP(ctx context.Context, pool *pgxpool.Pool, clanID int64, xp int) (int, int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Read current XP and level
	var currentXP, currentLevel int
	err = tx.QueryRow(ctx, `SELECT xp, level FROM clans WHERE id = $1 FOR UPDATE`, clanID).
		Scan(&currentXP, &currentLevel)
	if err != nil {
		return 0, 0, err
	}

	newXP := currentXP + xp
	newLevel := currentLevel

	// Check for level ups
	for newLevel < len(clanLevelThresholds)-1 && newXP >= clanLevelThresholds[newLevel+1] {
		newLevel++
	}

	_, err = tx.Exec(ctx, `UPDATE clans SET xp = $1, level = $2 WHERE id = $3`, newXP, newLevel, clanID)
	if err != nil {
		return 0, 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, 0, err
	}

	// Get unlocked perks
	var unlockedPerks []ClanPerk
	for _, p := range clanPerksByLevel {
		if p.MinLevel <= newLevel {
			unlockedPerks = append(unlockedPerks, p)
		}
	}

	// Log level up
	if newLevel > currentLevel {
		return newLevel, newXP, nil // Level up occurred
	}

	return newLevel, newXP, nil
}

func GetClanLevelXP(clanLevel int) int {
	if clanLevel >= len(clanLevelThresholds) {
		return clanLevelThresholds[len(clanLevelThresholds)-1]
	}
	return clanLevelThresholds[clanLevel]
}

func GetClanPerks(level int) []ClanPerk {
	var perks []ClanPerk
	for _, p := range clanPerksByLevel {
		if p.MinLevel <= level {
			perks = append(perks, p)
		}
	}
	return perks
}

// ─── Role Management ──────────────────────────────────────────────────────

var (
	ErrPermissionDenied = errors.New("you don't have permission to perform this action")
	ErrCannotDemoteLeader = errors.New("cannot demote the clan leader")
)

// Role hierarchy: leader > officer > member > recruit
var roleHierarchy = map[ClanRole]int{
	ClanRoleLeader:  4,
	ClanRoleOfficer: 3,
	ClanRoleMember:  2,
	ClanRoleRecruit: 1,
}

func CanManageRole(actorRole ClanRole, targetRole ClanRole) bool {
	return roleHierarchy[actorRole] > roleHierarchy[targetRole] && actorRole == ClanRoleLeader
}

func CanKickMember(actorRole ClanRole, targetRole ClanRole) bool {
	return roleHierarchy[actorRole] > roleHierarchy[targetRole]
}

func ChangeMemberRole(ctx context.Context, pool *pgxpool.Pool, actorID, targetID int64, newRole ClanRole) error {
	// Validate role
	if _, exists := roleHierarchy[newRole]; !exists {
		return errors.New("invalid role: " + string(newRole))
	}

	// Get actor's clan and role
	var actorClanID int64
	var actorRole ClanRole
	err := pool.QueryRow(ctx, `SELECT clan_id, role FROM clan_members WHERE player_id = $1`, actorID).
		Scan(&actorClanID, &actorRole)
	if err != nil {
		return ErrNotInClan
	}

	// Get target's current role
	var targetRole ClanRole
	var targetClanID int64
	err = pool.QueryRow(ctx, `SELECT clan_id, role FROM clan_members WHERE player_id = $1`, targetID).
		Scan(&targetClanID, &targetRole)
	if err != nil {
		return errors.New("target is not in your clan")
	}

	if targetClanID != actorClanID {
		return errors.New("target is not in your clan")
	}

	if targetRole == ClanRoleLeader {
		return ErrCannotDemoteLeader
	}

	if !CanManageRole(actorRole, targetRole) {
		return ErrPermissionDenied
	}

	_, err = pool.Exec(ctx, `UPDATE clan_members SET role = $1 WHERE player_id = $2 AND clan_id = $3`,
		string(newRole), targetID, actorClanID)
	return err
}

func KickMember(ctx context.Context, pool *pgxpool.Pool, actorID, targetID int64) error {
	// Get actor's clan and role
	var actorClanID int64
	var actorRole ClanRole
	err := pool.QueryRow(ctx, `SELECT clan_id, role FROM clan_members WHERE player_id = $1`, actorID).
		Scan(&actorClanID, &actorRole)
	if err != nil {
		return ErrNotInClan
	}

	// Get target's info
	var targetRole ClanRole
	var targetClanID int64
	err = pool.QueryRow(ctx, `SELECT clan_id, role FROM clan_members WHERE player_id = $1`, targetID).
		Scan(&targetClanID, &targetRole)
	if err != nil {
		return errors.New("target is not in your clan")
	}

	if targetClanID != actorClanID {
		return errors.New("target is not in your clan")
	}

	if targetRole == ClanRoleLeader {
		return ErrCannotDemoteLeader
	}

	if !CanKickMember(actorRole, targetRole) {
		return ErrPermissionDenied
	}

	// Remove member
	_, err = pool.Exec(ctx, `DELETE FROM clan_members WHERE player_id = $1 AND clan_id = $2`,
		targetID, actorClanID)
	if err != nil {
		return err
	}

	_, err = pool.Exec(ctx, `UPDATE clans SET member_count = member_count - 1 WHERE id = $1`, actorClanID)
	return err
}

// ─── Join Requests ─────────────────────────────────────────────────────────

var ErrRequestExists = errors.New("you already have a pending join request")

func RequestJoinClan(ctx context.Context, pool *pgxpool.Pool, clanID, playerID int64) error {
	// Check if already in a clan
	var count int
	err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM clan_members WHERE player_id = $1`, playerID).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrAlreadyInClan
	}

	// Check existing pending request
	var pendingCount int
	err = pool.QueryRow(ctx, `SELECT COUNT(*) FROM clan_join_requests WHERE clan_id = $1 AND player_id = $2 AND status = 'pending'`,
		clanID, playerID).Scan(&pendingCount)
	if err != nil {
		return err
	}
	if pendingCount > 0 {
		return ErrRequestExists
	}

	// Get player username
	var username string
	err = pool.QueryRow(ctx, `SELECT username FROM players WHERE id = $1`, playerID).Scan(&username)
	if err != nil {
		return err
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO clan_join_requests (clan_id, player_id, username, status)
		VALUES ($1, $2, $3, 'pending')`,
		clanID, playerID, username)
	return err
}

func GetJoinRequests(ctx context.Context, pool *pgxpool.Pool, clanID int64) ([]JoinRequest, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, clan_id, player_id, username, status, created_at, responded_at
		FROM clan_join_requests
		WHERE clan_id = $1 AND status = 'pending'
		ORDER BY created_at DESC`,
		clanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []JoinRequest
	for rows.Next() {
		var req JoinRequest
		if err := rows.Scan(&req.ID, &req.ClanID, &req.PlayerID, &req.Username,
			&req.Status, &req.CreatedAt, &req.RespondedAt); err != nil {
			return nil, err
		}
		requests = append(requests, req)
	}
	return requests, nil
}

func RespondJoinRequest(ctx context.Context, pool *pgxpool.Pool, actorID int64, requestID int64, approve bool) error {
	// Get actor's role
	var actorRole ClanRole
	err := pool.QueryRow(ctx, `SELECT role FROM clan_members WHERE player_id = $1`, actorID).Scan(&actorRole)
	if err != nil {
		return ErrNotInClan
	}

	// Only leader and officers can approve
	if actorRole != ClanRoleLeader && actorRole != ClanRoleOfficer {
		return ErrPermissionDenied
	}

	// Get request info
	var request JoinRequest
	err = pool.QueryRow(ctx, `
		SELECT id, clan_id, player_id, username, status FROM clan_join_requests WHERE id = $1`,
		requestID).Scan(&request.ID, &request.ClanID, &request.PlayerID, &request.Username, &request.Status)
	if err != nil {
		return errors.New("join request not found")
	}

	if request.Status != "pending" {
		return errors.New("request already processed")
	}

	now := time.Now()
	status := "rejected"
	if approve {
		status = "approved"
		// Add member to clan
		err = JoinClan(ctx, pool, request.ClanID, request.PlayerID)
		if err != nil {
			return err
		}
	}

	_, err = pool.Exec(ctx, `
		UPDATE clan_join_requests SET status = $1, responded_at = $2 WHERE id = $3`,
		status, now, requestID)
	return err
}

// ─── Clan Search ──────────────────────────────────────────────────────────

type ClanSearchResult struct {
	Clans []Clan `json:"clans"`
	Total int    `json:"total"`
}

func SearchClans(ctx context.Context, pool *pgxpool.Pool, query string, page, pageSize int) (*ClanSearchResult, error) {
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	// Count total
	var total int
	searchPattern := "%" + query + "%"
	err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM clans
		WHERE name ILIKE $1 OR tag ILIKE $1`, searchPattern).Scan(&total)
	if err != nil {
		return nil, err
	}

	// Search clans
	rows, err := pool.Query(ctx, `
		SELECT id, name, tag, description, leader_id, level, xp, member_count, banner_color, created_at
		FROM clans
		WHERE name ILIKE $1 OR tag ILIKE $1
		ORDER BY member_count DESC, level DESC
		LIMIT $2 OFFSET $3`,
		searchPattern, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clans []Clan
	for rows.Next() {
		var c Clan
		if err := rows.Scan(&c.ID, &c.Name, &c.Tag, &c.Description, &c.LeaderID,
			&c.Level, &c.XP, &c.MemberCount, &c.BannerColor, &c.CreatedAt); err != nil {
			return nil, err
		}
		clans = append(clans, c)
	}

	return &ClanSearchResult{Clans: clans, Total: total}, nil
}

// ─── Clan Leaderboard ─────────────────────────────────────────────────────

type ClanLeaderboardEntry struct {
	Clan
	Rank int `json:"rank"`
}

func GetClanLeaderboard(ctx context.Context, pool *pgxpool.Pool, limit int) ([]ClanLeaderboardEntry, error) {
	if limit < 1 || limit > 200 {
		limit = 100
	}
	rows, err := pool.Query(ctx, `
		SELECT id, name, tag, description, leader_id, level, xp, member_count, banner_color, created_at
		FROM clans
		ORDER BY level DESC, xp DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []ClanLeaderboardEntry
	rank := 1
	for rows.Next() {
		var c Clan
		if err := rows.Scan(&c.ID, &c.Name, &c.Tag, &c.Description, &c.LeaderID,
			&c.Level, &c.XP, &c.MemberCount, &c.BannerColor, &c.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, ClanLeaderboardEntry{Clan: c, Rank: rank})
		rank++
	}
	return entries, nil
}

// ─── Clan Member Activity ─────────────────────────────────────────────────

func GetClanActiveMembers(ctx context.Context, pool *pgxpool.Pool, clanID int64, days int) ([]ClanMember, error) {
	if days < 1 {
		days = 7
	}
	cutoff := time.Now().AddDate(0, 0, -days)
	rows, err := pool.Query(ctx, `
		SELECT cm.player_id, p.username, cm.role, cm.joined_at
		FROM clan_members cm
		JOIN players p ON p.id = cm.player_id
		JOIN player_sessions ps ON ps.player_id = cm.player_id
		WHERE cm.clan_id = $1 AND ps.started_at >= $2
		GROUP BY cm.player_id, p.username, cm.role, cm.joined_at
		ORDER BY MAX(ps.started_at) DESC`,
		clanID, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []ClanMember
	for rows.Next() {
		var m ClanMember
		var joinedAt time.Time
		if err := rows.Scan(&m.PlayerID, &m.Username, &m.Role, &joinedAt); err != nil {
			return nil, err
		}
		m.JoinedAt = joinedAt.Format(time.RFC3339)
		members = append(members, m)
	}
	return members, nil
}

// ─── Clan Chat Messages ───────────────────────────────────────────────────

// GetClanChatHistory retrieves clan chat messages from DB.
func GetClanChatHistory(ctx context.Context, pool *pgxpool.Pool, clanID int64, limit int) ([]ChatMessage, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	rows, err := pool.Query(ctx, `
		SELECT id, channel, sender_id, sender, content, created_at, team, clan_id
		FROM chat_messages
		WHERE channel = 'clan' AND clan_id = $1
		ORDER BY created_at DESC
		LIMIT $2`, clanID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []ChatMessage
	for rows.Next() {
		var msg ChatMessage
		if err := rows.Scan(&msg.ID, &msg.Channel, &msg.SenderID, &msg.Sender,
			&msg.Content, &msg.Timestamp, &msg.Team, &msg.ClanID); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	// Reverse to chronological order
	sort.Slice(messages, func(i, j int) bool {
		return messages[i].Timestamp.Before(messages[j].Timestamp)
	})
	return messages, nil
}

// ─── Clan XP Contribution ─────────────────────────────────────────────────

// RecordClanContribution adds XP to the player's clan when they earn XP in matches.
func RecordClanContribution(ctx context.Context, pool *pgxpool.Pool, playerID int64, xp int) error {
	var clanID int64
	err := pool.QueryRow(ctx, `SELECT clan_id FROM clan_members WHERE player_id = $1`, playerID).Scan(&clanID)
	if err != nil {
		return ErrNotInClan
	}

	// Check expected level
	clan, err := GetClan(ctx, pool, clanID)
	if err != nil {
		return err
	}

	clanXpContribution := xp
	_, _, err = AddClanXP(ctx, pool, clan.ID, clanXpContribution)
	if err != nil {
		return fmt.Errorf("failed to add clan xp: %w", err)
	}

	return nil
}
