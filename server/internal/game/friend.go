package game

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Types ───────────────────────────────────────────────────────────────

type FriendStatus string

const (
	FriendStatusPending  FriendStatus = "pending"
	FriendStatusAccepted FriendStatus = "accepted"
	FriendStatusBlocked  FriendStatus = "blocked"
)

type Friendship struct {
	ID        int64        `json:"id"`
	PlayerID  int64        `json:"player_id"`
	FriendID  int64        `json:"friend_id"`
	Username  string       `json:"username,omitempty"`
	Level     int          `json:"level,omitempty"`
	IsOnline  bool         `json:"is_online"`
	Status    FriendStatus `json:"status"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

type LobbyInvite struct {
	ID          int64     `json:"id"`
	LobbyID     int64     `json:"lobby_id"`
	InviterID   int64     `json:"inviter_id"`
	InviterName string    `json:"inviter_name,omitempty"`
	InviteeID   int64     `json:"invitee_id"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type PlayerSearchResult struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Level     int    `json:"level"`
	Faction   string `json:"faction"`
	IsOnline  bool   `json:"is_online"`
	FriendStatus string `json:"friend_status,omitempty"` // "none", "pending", "accepted", "blocked"
}

// ─── Errors ──────────────────────────────────────────────────────────────

var (
	ErrFriendSelf        = errors.New("cannot friend yourself")
	ErrFriendExists      = errors.New("friendship already exists")
	ErrFriendNotFound    = errors.New("friendship not found")
	ErrInviteNotFound    = errors.New("invite not found")
	ErrInviteExpired     = errors.New("invite has expired")
	ErrPlayerNotFound    = errors.New("player not found")
	ErrAlreadyInvited    = errors.New("player already invited to this lobby")
)

// ─── Send Friend Request ────────────────────────────────────────────────

func SendFriendRequest(ctx context.Context, pool *pgxpool.Pool, requesterID, targetID int64) (*Friendship, error) {
	if requesterID == targetID {
		return nil, ErrFriendSelf
	}

	// Check target player exists
	var exists bool
	err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM players WHERE id = $1)`, targetID).Scan(&exists)
	if err != nil || !exists {
		return nil, ErrPlayerNotFound
	}

	// Check for existing friendship (either direction)
	var existingID int64
	err = pool.QueryRow(ctx, `
		SELECT id FROM friendships
		WHERE (player_id = $1 AND friend_id = $2)
		   OR (player_id = $2 AND friend_id = $1)`,
		requesterID, targetID).Scan(&existingID)
	if err == nil {
		return nil, ErrFriendExists
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	var f Friendship
	err = pool.QueryRow(ctx, `
		INSERT INTO friendships (player_id, friend_id, status)
		VALUES ($1, $2, 'pending')
		RETURNING id, player_id, friend_id, status, created_at, updated_at`,
		requesterID, targetID).Scan(&f.ID, &f.PlayerID, &f.FriendID, &f.Status, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &f, nil
}

// ─── Accept Friend Request ──────────────────────────────────────────────

func AcceptFriendRequest(ctx context.Context, pool *pgxpool.Pool, accepterID, requesterID int64) error {
	result, err := pool.Exec(ctx, `
		UPDATE friendships
		SET status = 'accepted', updated_at = now()
		WHERE player_id = $1 AND friend_id = $2 AND status = 'pending'`,
		requesterID, accepterID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrFriendNotFound
	}
	return nil
}

// ─── Decline / Remove Friend ────────────────────────────────────────────

func DeclineFriendRequest(ctx context.Context, pool *pgxpool.Pool, declinerID, requesterID int64) error {
	result, err := pool.Exec(ctx, `
		DELETE FROM friendships
		WHERE (player_id = $1 AND friend_id = $2 AND status = 'pending')
		   OR (player_id = $2 AND friend_id = $1 AND status = 'pending')`,
		requesterID, declinerID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrFriendNotFound
	}
	return nil
}

func RemoveFriend(ctx context.Context, pool *pgxpool.Pool, playerID, friendID int64) error {
	result, err := pool.Exec(ctx, `
		DELETE FROM friendships
		WHERE (player_id = $1 AND friend_id = $2)
		   OR (player_id = $2 AND friend_id = $1)`,
		playerID, friendID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrFriendNotFound
	}
	return nil
}

// ─── Block Friend ───────────────────────────────────────────────────────

func BlockPlayer(ctx context.Context, pool *pgxpool.Pool, blockerID, blockedID int64) error {
	if blockerID == blockedID {
		return ErrFriendSelf
	}

	// Upsert: delete any existing friendship, insert block
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Remove any existing friendship in either direction
	_, _ = tx.Exec(ctx, `
		DELETE FROM friendships
		WHERE (player_id = $1 AND friend_id = $2)
		   OR (player_id = $2 AND friend_id = $1)`,
		blockerID, blockedID)

	// Insert block
	_, err = tx.Exec(ctx, `
		INSERT INTO friendships (player_id, friend_id, status)
		VALUES ($1, $2, 'blocked')
		ON CONFLICT (player_id, friend_id) DO UPDATE SET status = 'blocked', updated_at = now()`,
		blockerID, blockedID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// ─── List Friends ───────────────────────────────────────────────────────

func ListFriends(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]Friendship, error) {
	rows, err := pool.Query(ctx, `
		SELECT f.id, f.player_id, f.friend_id, p.username, p.level, f.status, f.created_at, f.updated_at,
		       EXISTS(SELECT 1 FROM player_sessions ps WHERE ps.player_id = CASE WHEN f.player_id = $1 THEN f.friend_id ELSE f.player_id END AND ps.is_active = TRUE AND ps.last_heartbeat > now() - interval '5 minutes') AS is_online
		FROM friendships f
		JOIN players p ON p.id = CASE WHEN f.player_id = $1 THEN f.friend_id ELSE f.player_id END
		WHERE (f.player_id = $1 OR f.friend_id = $1)
		AND f.status IN ('pending', 'accepted')
		ORDER BY is_online DESC, f.updated_at DESC`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var friends []Friendship
	for rows.Next() {
		var f Friendship
		var isOnline bool
		if err := rows.Scan(&f.ID, &f.PlayerID, &f.FriendID, &f.Username, &f.Level, &f.Status, &f.CreatedAt, &f.UpdatedAt, &isOnline); err != nil {
			return nil, err
		}
		f.IsOnline = isOnline
		friends = append(friends, f)
	}
	return friends, nil
}

// ─── List Incoming Friend Requests ─────────────────────────────────────

func ListIncomingRequests(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]Friendship, error) {
	rows, err := pool.Query(ctx, `
		SELECT f.id, f.player_id, f.friend_id, p.username, p.level, f.status, f.created_at, f.updated_at
		FROM friendships f
		JOIN players p ON p.id = f.player_id
		WHERE f.friend_id = $1 AND f.status = 'pending'
		ORDER BY f.created_at DESC`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []Friendship
	for rows.Next() {
		var f Friendship
		if err := rows.Scan(&f.ID, &f.PlayerID, &f.FriendID, &f.Username, &f.Level, &f.Status, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		requests = append(requests, f)
	}
	return requests, nil
}

// ─── Search Players ─────────────────────────────────────────────────────

func SearchPlayers(ctx context.Context, pool *pgxpool.Pool, query string, playerID int64, limit int) ([]PlayerSearchResult, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	rows, err := pool.Query(ctx, `
		SELECT p.id, p.username, p.level, p.faction,
		       COALESCE(f.status, 'none') AS friend_status,
		       EXISTS(SELECT 1 FROM player_sessions ps WHERE ps.player_id = p.id AND ps.is_active = TRUE AND ps.last_heartbeat > now() - interval '5 minutes') AS is_online
		FROM players p
		LEFT JOIN friendships f ON
			(f.player_id = $2 AND f.friend_id = p.id) OR
			(f.player_id = p.id AND f.friend_id = $2)
		WHERE p.id != $2
		AND (p.username ILIKE '%' || $1 || '%' OR p.id::text = $1)
		ORDER BY is_online DESC,
			CASE WHEN p.username ILIKE $1 || '%' THEN 0 ELSE 1 END,
			p.level DESC
		LIMIT $3`,
		query, playerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []PlayerSearchResult
	for rows.Next() {
		var r PlayerSearchResult
		if err := rows.Scan(&r.ID, &r.Username, &r.Level, &r.Faction, &r.FriendStatus, &r.IsOnline); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, nil
}

// ─── Lobby Invites ──────────────────────────────────────────────────────

func SendLobbyInvite(ctx context.Context, pool *pgxpool.Pool, lobbyID, inviterID, inviteeID int64) (*LobbyInvite, error) {
	// Check not already invited
	var existing int64
	err := pool.QueryRow(ctx, `
		SELECT id FROM lobby_invites
		WHERE inviter_id = $1 AND invitee_id = $2 AND lobby_id = $3 AND status = 'pending'`,
		inviterID, inviteeID, lobbyID).Scan(&existing)
	if err == nil {
		return nil, ErrAlreadyInvited
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	var inv LobbyInvite
	err = pool.QueryRow(ctx, `
		INSERT INTO lobby_invites (lobby_id, inviter_id, invitee_id, status)
		VALUES ($1, $2, $3, 'pending')
		RETURNING id, lobby_id, inviter_id, invitee_id, status, created_at`,
		lobbyID, inviterID, inviteeID).Scan(&inv.ID, &inv.LobbyID, &inv.InviterID, &inv.InviteeID, &inv.Status, &inv.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &inv, nil
}

func RespondLobbyInvite(ctx context.Context, pool *pgxpool.Pool, inviteID, playerID int64, accept bool) error {
	status := "declined"
	if accept {
		status = "accepted"
	}

	result, err := pool.Exec(ctx, `
		UPDATE lobby_invites
		SET status = $2, responded_at = now()
		WHERE id = $1 AND invitee_id = $3 AND status = 'pending'`,
		inviteID, status, playerID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrInviteNotFound
	}
	return nil
}

func ListLobbyInvites(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]LobbyInvite, error) {
	// Expire old pending invites
	_, _ = pool.Exec(ctx, `
		UPDATE lobby_invites
		SET status = 'expired', responded_at = now()
		WHERE invitee_id = $1 AND status = 'pending'
		AND created_at < now() - interval '2 minutes'`, playerID)

	rows, err := pool.Query(ctx, `
		SELECT i.id, i.lobby_id, i.inviter_id, p.username, i.invitee_id, i.status, i.created_at
		FROM lobby_invites i
		JOIN players p ON p.id = i.inviter_id
		WHERE i.invitee_id = $1 AND i.status = 'pending'
		ORDER BY i.created_at DESC
		LIMIT 20`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invites []LobbyInvite
	for rows.Next() {
		var inv LobbyInvite
		if err := rows.Scan(&inv.ID, &inv.LobbyID, &inv.InviterID, &inv.InviterName, &inv.InviteeID, &inv.Status, &inv.CreatedAt); err != nil {
			return nil, err
		}
		invites = append(invites, inv)
	}
	return invites, nil
}
