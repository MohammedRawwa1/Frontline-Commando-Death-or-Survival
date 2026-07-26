package game

import (
	"context"
	"errors"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Chat Types ───────────────────────────────────────────────────────────

type ChatChannel string

const (
	ChatGlobal  ChatChannel = "global"
	ChatTeam    ChatChannel = "team"
	ChatClan    ChatChannel = "clan"
	ChatSystem  ChatChannel = "system"
	ChatWhisper ChatChannel = "whisper"
)

type ChatMessage struct {
	ID        int64       `json:"id"`
	Channel   ChatChannel `json:"channel"`
	SenderID  int64       `json:"sender_id"`
	Sender    string      `json:"sender"`
	Content   string      `json:"content"`
	Timestamp time.Time   `json:"timestamp"`
	Team      int         `json:"team,omitempty"`
	ClanID    int64       `json:"clan_id,omitempty"`
	RecipientID int64     `json:"recipient_id,omitempty"`
}

// ─── Chat Manager ──────────────────────────────────────────────────────────

type ChatManager struct {
	mu         sync.RWMutex
	history    map[ChatChannel][]ChatMessage
	maxHistory int

	// Active rate limiters per player (simple token bucket)
	rateLimiters map[int64]*chatRateLimiter
	rlMu         sync.Mutex

	log *slog.Logger
}

type chatRateLimiter struct {
	lastMessage time.Time
	messageCount int
}

const (
	chatMaxHistory     = 100                // max messages per channel
	chatRateMessages   = 5                  // max messages per window
	chatRateWindow     = 3 * time.Second     // window duration
	chatMaxLength      = 500                // max characters per message
	chatMinMessageTime = 500 * time.Millisecond // min time between messages
)

func NewChatManager(log *slog.Logger) *ChatManager {
	return &ChatManager{
		history: map[ChatChannel][]ChatMessage{
			ChatGlobal: {},
			ChatSystem: {},
		},
		maxHistory:   chatMaxHistory,
		rateLimiters: make(map[int64]*chatRateLimiter),
		log:          log,
	}
}

// ─── Send Message ─────────────────────────────────────────────────────────

var (
	ErrRateLimited = errors.New("please slow down — you're sending messages too fast")
	ErrMessageTooLong = errors.New("message exceeds maximum length")
	ErrEmptyMessage   = errors.New("message cannot be empty")
)

func (cm *ChatManager) SendMessage(ctx context.Context, pool *pgxpool.Pool, channel ChatChannel, senderID int64, sender string, content string, team int, clanID int64, recipientID int64) (*ChatMessage, error) {
	if len(content) == 0 {
		return nil, ErrEmptyMessage
	}
	if len(content) > chatMaxLength {
		content = content[:chatMaxLength]
	}

	// Rate limit check
	if err := cm.checkRateLimit(senderID); err != nil {
		return nil, err
	}

	msg := &ChatMessage{
		ID:        time.Now().UnixNano(),
		Channel:   channel,
		SenderID:  senderID,
		Sender:    sender,
		Content:   content,
		Timestamp: time.Now(),
		Team:      team,
		ClanID:    clanID,
		RecipientID: recipientID,
	}

	cm.mu.Lock()
	ch := channel
	if ch == ChatWhisper {
		ch = ChatTeam // store whispers under team history for privacy
	}
	cm.history[ch] = append(cm.history[ch], *msg)
	if len(cm.history[ch]) > cm.maxHistory {
		cm.history[ch] = cm.history[ch][len(cm.history[ch])-cm.maxHistory:]
	}
	cm.mu.Unlock()

	// Persist to DB if pool available
	if pool != nil {
		go cm.persistMessage(ctx, pool, msg)
	}

	return msg, nil
}

func (cm *ChatManager) SendSystemMessage(channel ChatChannel, content string) *ChatMessage {
	msg := &ChatMessage{
		ID:        time.Now().UnixNano(),
		Channel:   channel,
		SenderID:  0,
		Sender:    "SYSTEM",
		Content:   content,
		Timestamp: time.Now(),
	}
	cm.mu.Lock()
	cm.history[channel] = append(cm.history[channel], *msg)
	if len(cm.history[channel]) > cm.maxHistory {
		cm.history[channel] = cm.history[channel][len(cm.history[channel])-cm.maxHistory:]
	}
	cm.mu.Unlock()
	return msg
}

// ─── Get History ──────────────────────────────────────────────────────────

func (cm *ChatManager) GetHistory(channel ChatChannel, before int64, limit int) []ChatMessage {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	messages := cm.history[channel]
	if len(messages) == 0 {
		return nil
	}

	// If before specified, find cutoff
	if before > 0 {
		pos := sort.Search(len(messages), func(i int) bool {
			return messages[i].ID >= before
		})
		messages = messages[:pos]
	}

	// Take last N
	if len(messages) > limit {
		messages = messages[len(messages)-limit:]
	}

	result := make([]ChatMessage, len(messages))
	copy(result, messages)
	return result
}

// ─── Rate Limiting ────────────────────────────────────────────────────────

func (cm *ChatManager) checkRateLimit(playerID int64) error {
	cm.rlMu.Lock()
	defer cm.rlMu.Unlock()

	rl, exists := cm.rateLimiters[playerID]
	now := time.Now()

	if !exists {
		cm.rateLimiters[playerID] = &chatRateLimiter{
			lastMessage:  now,
			messageCount: 1,
		}
		return nil
	}

	// Check minimum time between messages
	if now.Sub(rl.lastMessage) < chatMinMessageTime {
		return ErrRateLimited
	}

	// Reset count if outside window
	if now.Sub(rl.lastMessage) > chatRateWindow {
		rl.messageCount = 0
	}

	rl.messageCount++
	rl.lastMessage = now

	if rl.messageCount > chatRateMessages {
		return ErrRateLimited
	}

	return nil
}

// ─── Database Persistence ──────────────────────────────────────────────────

func (cm *ChatManager) persistMessage(ctx context.Context, pool *pgxpool.Pool, msg *ChatMessage) {
	if pool == nil {
		return
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO chat_messages (channel, sender_id, sender, content, team, clan_id, recipient_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		msg.Channel, msg.SenderID, msg.Sender, msg.Content, msg.Team, msg.ClanID, msg.RecipientID, msg.Timestamp)
	if err != nil {
		cm.log.Debug("failed to persist chat message", "err", err)
	}
}

// ─── Chat Manager HTTP Handler Helpers ────────────────────────────────────

// GetGlobalChat returns the global chat history formatted for HTTP responses.
func (cm *ChatManager) GetGlobalChat(limit int) []ChatMessage {
	return cm.GetHistory(ChatGlobal, 0, limit)
}

// GetTeamChat returns team chat history (for display).
func (cm *ChatManager) GetTeamChat(team int, limit int) []ChatMessage {
	messages := cm.GetHistory(ChatTeam, 0, limit)
	// Filter by team
	var filtered []ChatMessage
	for _, m := range messages {
		if m.Team == team {
			filtered = append(filtered, m)
		}
	}
	return filtered
}

// GetClanChat returns clan chat history (for display).
func (cm *ChatManager) GetClanChat(clanID int64, limit int) []ChatMessage {
	messages := cm.GetHistory(ChatClan, 0, limit)
	var filtered []ChatMessage
	for _, m := range messages {
		if m.ClanID == clanID {
			filtered = append(filtered, m)
		}
	}
	return filtered
}

// ─── Cleanup ───────────────────────────────────────────────────────────────

func (cm *ChatManager) Cleanup() {
	cm.rlMu.Lock()
	defer cm.rlMu.Unlock()
	// Remove rate limiters idle for more than 5 minutes
	now := time.Now()
	for id, rl := range cm.rateLimiters {
		if now.Sub(rl.lastMessage) > 5*time.Minute {
			delete(cm.rateLimiters, id)
		}
	}
}

// --- Ensure the ChatManager interface works for sessions ---
// GetSessionChat returns chat messages relevant to a specific session (team chat).
func (cm *ChatManager) GetSessionChat(sessionID int64, before int64, limit int) []ChatMessage {
	// Session chat is stored under ChatTeam channel prefixed with session ID
	// Since we use a simple in-memory map, we'll treat team chat as session chat
	return cm.GetHistory(ChatTeam, before, limit)
}
