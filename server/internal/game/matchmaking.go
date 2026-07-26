package game

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const queueKey = "matchmaking:queue"

// Matchmaker implements skill-based matchmaking on a Redis sorted set,
// scored by player level (swap in MMR later without API changes).
type Matchmaker struct {
	rdb *redis.Client
}

func NewMatchmaker(rdb *redis.Client) *Matchmaker {
	return &Matchmaker{rdb: rdb}
}

func resultKey(playerID int64) string {
	return fmt.Sprintf("matchmaking:result:%d", playerID)
}

// Join tries to pair the player with an opponent within +/-10 levels;
// otherwise the player waits in the queue.
func (m *Matchmaker) Join(ctx context.Context, playerID int64, level int) (opponentID int64, matched bool, err error) {
	member := strconv.FormatInt(playerID, 10)

	candidates, err := m.rdb.ZRangeByScore(ctx, queueKey, &redis.ZRangeBy{
		Min:   strconv.Itoa(level - 10),
		Max:   strconv.Itoa(level + 10),
		Count: 5,
	}).Result()
	if err != nil {
		return 0, false, err
	}

	for _, candidate := range candidates {
		if candidate == member {
			continue
		}
		// ZRem is atomic: only one concurrent Join can claim this opponent.
		removed, err := m.rdb.ZRem(ctx, queueKey, candidate).Result()
		if err != nil {
			return 0, false, err
		}
		if removed == 1 {
			opponent, err := strconv.ParseInt(candidate, 10, 64)
			if err != nil {
				continue
			}
			matchID := fmt.Sprintf("match-%d-%d-%d", playerID, opponent, time.Now().UnixNano())
			m.rdb.Set(ctx, resultKey(playerID), matchID, 10*time.Minute)
			m.rdb.Set(ctx, resultKey(opponent), matchID, 10*time.Minute)
			return opponent, true, nil
		}
	}

	if err := m.rdb.ZAdd(ctx, queueKey, redis.Z{Score: float64(level), Member: member}).Err(); err != nil {
		return 0, false, err
	}
	return 0, false, nil
}

// Status reports "matched" (with match ID), "queued", or "idle".
func (m *Matchmaker) Status(ctx context.Context, playerID int64) (status, matchID string, err error) {
	matchID, err = m.rdb.Get(ctx, resultKey(playerID)).Result()
	if err == nil {
		return "matched", matchID, nil
	}
	if err != redis.Nil {
		return "", "", err
	}
	_, zerr := m.rdb.ZScore(ctx, queueKey, strconv.FormatInt(playerID, 10)).Result()
	if zerr == nil {
		return "queued", "", nil
	}
	if zerr == redis.Nil {
		return "idle", "", nil
	}
	return "", "", zerr
}
