package game

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrClanFull       = errors.New("clan is at maximum capacity")
	ErrNotClanLeader  = errors.New("only the clan leader can perform this action")
	ErrAlreadyInClan  = errors.New("player is already in a clan")
	ErrNotInClan      = errors.New("player is not in a clan")
)

type Clan struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Tag         string    `json:"tag"`
	Description string    `json:"description"`
	LeaderID    int64     `json:"leader_id"`
	Level       int       `json:"level"`
	XP          int       `json:"xp"`
	MemberCount int       `json:"member_count"`
	BannerColor string    `json:"banner_color"`
	CreatedAt   time.Time `json:"created_at"`
}

type ClanMember struct {
	PlayerID int64  `json:"player_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	JoinedAt string `json:"joined_at"`
}

// ─── Clan CRUD ─────────────────────────────────────────────────────────

func CreateClan(ctx context.Context, pool *pgxpool.Pool, name, tag, description string, leaderID int64, bannerColor string) (*Clan, error) {
	// Check if player is already in a clan
	var count int
	err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM clan_members WHERE player_id = $1`, leaderID).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrAlreadyInClan
	}

	if bannerColor == "" {
		bannerColor = "#e0563a"
	}

	clan := &Clan{}
	err = pool.QueryRow(ctx, `
		INSERT INTO clans (name, tag, description, leader_id, banner_color, member_count)
		VALUES ($1, $2, $3, $4, $5, 1)
		RETURNING id, name, tag, description, leader_id, level, xp, member_count, banner_color, created_at`,
		name, tag, description, leaderID, bannerColor,
	).Scan(&clan.ID, &clan.Name, &clan.Tag, &clan.Description, &clan.LeaderID,
		&clan.Level, &clan.XP, &clan.MemberCount, &clan.BannerColor, &clan.CreatedAt)
	if err != nil {
		return nil, err
	}

	// Add leader as member
	_, err = pool.Exec(ctx,
		`INSERT INTO clan_members (clan_id, player_id, role) VALUES ($1, $2, 'leader')`,
		clan.ID, leaderID)
	if err != nil {
		return nil, err
	}

	return clan, nil
}

func GetClan(ctx context.Context, pool *pgxpool.Pool, clanID int64) (*Clan, error) {
	clan := &Clan{}
	err := pool.QueryRow(ctx, `
		SELECT id, name, tag, description, leader_id, level, xp, member_count, banner_color, created_at
		FROM clans WHERE id = $1`, clanID).
		Scan(&clan.ID, &clan.Name, &clan.Tag, &clan.Description, &clan.LeaderID,
			&clan.Level, &clan.XP, &clan.MemberCount, &clan.BannerColor, &clan.CreatedAt)
	if err != nil {
		return nil, err
	}
	return clan, nil
}

func GetPlayerClan(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*Clan, error) {
	clan := &Clan{}
	err := pool.QueryRow(ctx, `
		SELECT c.id, c.name, c.tag, c.description, c.leader_id, c.level, c.xp, c.member_count, c.banner_color, c.created_at
		FROM clans c
		JOIN clan_members cm ON cm.clan_id = c.id
		WHERE cm.player_id = $1`, playerID).
		Scan(&clan.ID, &clan.Name, &clan.Tag, &clan.Description, &clan.LeaderID,
			&clan.Level, &clan.XP, &clan.MemberCount, &clan.BannerColor, &clan.CreatedAt)
	if err != nil {
		return nil, ErrNotInClan
	}
	return clan, nil
}

// ─── Member Management ────────────────────────────────────────────────

func JoinClan(ctx context.Context, pool *pgxpool.Pool, clanID, playerID int64) error {
	// Check if already in a clan
	var count int
	err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM clan_members WHERE player_id = $1`, playerID).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrAlreadyInClan
	}

	// Check clan capacity
	clan, err := GetClan(ctx, pool, clanID)
	if err != nil {
		return err
	}
	if clan.MemberCount >= 100 {
		return ErrClanFull
	}

	_, err = pool.Exec(ctx,
		`INSERT INTO clan_members (clan_id, player_id, role) VALUES ($1, $2, 'recruit')`,
		clanID, playerID)
	if err != nil {
		return err
	}

	_, err = pool.Exec(ctx, `UPDATE clans SET member_count = member_count + 1 WHERE id = $1`, clanID)
	return err
}

func LeaveClan(ctx context.Context, pool *pgxpool.Pool, playerID int64) error {
	var clanID int64
	err := pool.QueryRow(ctx, `SELECT clan_id FROM clan_members WHERE player_id = $1`, playerID).Scan(&clanID)
	if err != nil {
		return ErrNotInClan
	}

	_, err = pool.Exec(ctx, `DELETE FROM clan_members WHERE player_id = $1`, playerID)
	if err != nil {
		return err
	}

	_, err = pool.Exec(ctx, `UPDATE clans SET member_count = member_count - 1 WHERE id = $1`, clanID)
	return err
}

func GetClanMembers(ctx context.Context, pool *pgxpool.Pool, clanID int64) ([]ClanMember, error) {
	rows, err := pool.Query(ctx, `
		SELECT cm.player_id, p.username, cm.role, cm.joined_at
		FROM clan_members cm
		JOIN players p ON p.id = cm.player_id
		WHERE cm.clan_id = $1
		ORDER BY cm.joined_at`, clanID)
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

// ─── Clan Wars ─────────────────────────────────────────────────────────

type ClanWar struct {
	ID      int64  `json:"id"`
	ClanAID int64  `json:"clan_a_id"`
	ClanBID int64  `json:"clan_b_id"`
	Status  string `json:"status"`
	ScoreA  int    `json:"score_a"`
	ScoreB  int    `json:"score_b"`
}

func DeclareWar(ctx context.Context, pool *pgxpool.Pool, clanAID, clanBID int64) (*ClanWar, error) {
	war := &ClanWar{}
	err := pool.QueryRow(ctx, `
		INSERT INTO clan_wars (clan_a_id, clan_b_id, status)
		VALUES ($1, $2, 'pending')
		RETURNING id, clan_a_id, clan_b_id, status, score_a, score_b`,
		clanAID, clanBID,
	).Scan(&war.ID, &war.ClanAID, &war.ClanBID, &war.Status, &war.ScoreA, &war.ScoreB)
	if err != nil {
		return nil, err
	}
	return war, nil
}

func RecordWarScore(ctx context.Context, pool *pgxpool.Pool, warID, clanID int64, points int) error {
	// Determine which column to update via whitelist — NO string concatenation of user data
	var war ClanWar
	err := pool.QueryRow(ctx, `SELECT clan_a_id, clan_b_id FROM clan_wars WHERE id = $1`, warID).
		Scan(&war.ClanAID, &war.ClanBID)
	if err != nil {
		return err
	}

	if clanID == war.ClanBID {
		_, err = pool.Exec(ctx, `UPDATE clan_wars SET score_b = score_b + $1 WHERE id = $2`, points, warID)
	} else {
		_, err = pool.Exec(ctx, `UPDATE clan_wars SET score_a = score_a + $1 WHERE id = $2`, points, warID)
	}
	return err
}
