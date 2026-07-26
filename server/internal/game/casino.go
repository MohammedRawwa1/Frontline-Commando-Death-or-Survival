// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — CASINO / GAMBLING SYSTEM
// ═════════════════════════════════════════════════════════════════════
// High-risk high-reward gambling mechanics using the war-cn/war-$$
// dual currency system. All outcomes are server-authoritative.
//
// Games:
//   Coin Flip   — 50/50 double-or-nothing (war-cn or war-$$)
//   Dice Roll   — Predict 1-6, payout scales with odds (1x-6x)
//   Slot Machine — 3-reel slots with paylines (0.5x-100x payout)
//   Jackpot     — Cumulative diamond pool, winner takes 80%
//
// Patterns: GTA Online casino, PUBG loot crate psychology
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrCasinoTooSoon = errors.New("you're betting too fast — wait before next bet")
	ErrInvalidBet    = errors.New("invalid bet amount")
	ErrBetLimit      = errors.New("bet exceeds table limit")
)

// ─── Game Types ──────────────────────────────────────────────────────

type CasinoGameType string

const (
	GameCoinFlip CasinoGameType = "coin_flip"
	GameDiceRoll CasinoGameType = "dice_roll"
	GameSlots    CasinoGameType = "slots"
	GameJackpot  CasinoGameType = "jackpot"
)

// ─── Casino Manager ──────────────────────────────────────────────────

type CasinoManager struct {
	mu            sync.RWMutex
	lastBetTime   map[int64]time.Time   // playerID → last bet time (rate limit)
	jackpotPool   int64                 // cumulative jackpot in diamonds
	jackpotHistory []JackpotWin
	slotLines     []SlotLine            // slot machine paylines
}

type JackpotWin struct {
	PlayerID  int64     `json:"player_id"`
	Username  string    `json:"username"`
	Amount    int64     `json:"amount"`
	WonAt     time.Time `json:"won_at"`
}

type SlotLine struct {
	Symbols [3]string `json:"symbols"`
	Payout  float64   `json:"payout_multiplier"`
}

// NewCasinoManager creates the casino manager.
func NewCasinoManager() *CasinoManager {
	return &CasinoManager{
		lastBetTime: make(map[int64]time.Time),
		jackpotPool: 1000, // seed the jackpot with 1000 diamonds
		slotLines: []SlotLine{
			{Symbols: [3]string{"🍒", "🍒", "🍒"}, Payout: 2},
			{Symbols: [3]string{"🍋", "🍋", "🍋"}, Payout: 3},
			{Symbols: [3]string{"🔔", "🔔", "🔔"}, Payout: 5},
			{Symbols: [3]string{"⭐", "⭐", "⭐"}, Payout: 10},
			{Symbols: [3]string{"💎", "💎", "💎"}, Payout: 25},
			{Symbols: [3]string{"7️⃣", "7️⃣", "7️⃣"}, Payout: 50},
			{Symbols: [3]string{"👑", "👑", "👑"}, Payout: 100},
			// Partial matches
			{Symbols: [3]string{"🍒", "🍒", ""}, Payout: 1.5},
			{Symbols: [3]string{"🍋", "🍋", ""}, Payout: 2},
			{Symbols: [3]string{"🔔", "🔔", ""}, Payout: 3},
			{Symbols: [3]string{"⭐", "⭐", ""}, Payout: 5},
			{Symbols: [3]string{"💎", "💎", ""}, Payout: 10},
			{Symbols: [3]string{"7️⃣", "7️⃣", ""}, Payout: 20},
		},
	}
}

// ─── Coin Flip ──────────────────────────────────────────────────────

// CoinFlipResult is the outcome of a coin flip bet.
type CoinFlipResult struct {
	Game      string `json:"game"`
	Bet       int64  `json:"bet"`
	Choice    string `json:"choice"`     // "heads" or "tails"
	Result    string `json:"result"`     // "heads" or "tails"
	Won       bool   `json:"won"`
	Payout    int64  `json:"payout"`     // 0 if lost, bet*2 if won
	NewCoins  int64  `json:"new_coins,omitempty"`
	NewDiamonds int64 `json:"new_diamonds,omitempty"`
}

// CoinFlip performs a coin flip bet.
func (cm *CasinoManager) CoinFlip(ctx context.Context, pool *pgxpool.Pool, playerID int64, choice string, bet int64, useDiamonds bool) (*CoinFlipResult, error) {
	if bet <= 0 {
		return nil, ErrInvalidBet
	}
	if bet > 100000 {
		return nil, ErrBetLimit
	}
	if choice != "heads" && choice != "tails" {
		return nil, errors.New("choose heads or tails")
	}

	// Rate limit: 1 bet per second
	cm.mu.Lock()
	lastTime, exists := cm.lastBetTime[playerID]
	if exists && time.Since(lastTime) < time.Second {
		cm.mu.Unlock()
		return nil, ErrCasinoTooSoon
	}
	cm.lastBetTime[playerID] = time.Now()
	cm.mu.Unlock()

	// Deduct bet
	var err error
	if useDiamonds {
		err = SpendDiamonds(ctx, pool, playerID, bet)
	} else {
		err = SpendCoins(ctx, pool, playerID, bet)
	}
	if err != nil {
		return nil, err
	}

	// Flip
	result := "heads"
	if rand.Float64() < 0.5 {
		result = "tails"
	}
	won := choice == result

	resultObj := &CoinFlipResult{
		Game:   "coin_flip",
		Bet:    bet,
		Choice: choice,
		Result: result,
		Won:    won,
	}

	if won {
		payout := bet * 2 // double or nothing
		resultObj.Payout = payout
		if useDiamonds {
			_ = AddDiamonds(ctx, pool, playerID, payout)
		} else {
			_ = AddCoins(ctx, pool, playerID, payout)
		}
	} else {
		resultObj.Payout = 0
	}

	return resultObj, nil
}

// ─── Dice Roll ─────────────────────────────────────────────────────

// DiceRollResult is the outcome of a dice roll bet.
type DiceRollResult struct {
	Game       string `json:"game"`
	Bet        int64  `json:"bet"`
	Prediction int    `json:"prediction"`   // 1-6
	Roll       int    `json:"roll"`         // 1-6
	Won        bool   `json:"won"`
	Payout     int64  `json:"payout"`
}

// DiceRoll performs a dice roll bet. Payout = bet * (1/actualOdds).
func (cm *CasinoManager) DiceRoll(ctx context.Context, pool *pgxpool.Pool, playerID int64, prediction int, bet int64, useDiamonds bool) (*DiceRollResult, error) {
	if bet <= 0 {
		return nil, ErrInvalidBet
	}
	if bet > 50000 {
		return nil, ErrBetLimit
	}
	if prediction < 1 || prediction > 6 {
		return nil, errors.New("prediction must be 1-6")
	}

	// Rate limit
	cm.mu.Lock()
	lastTime, exists := cm.lastBetTime[playerID]
	if exists && time.Since(lastTime) < 800*time.Millisecond {
		cm.mu.Unlock()
		return nil, ErrCasinoTooSoon
	}
	cm.lastBetTime[playerID] = time.Now()
	cm.mu.Unlock()

	// Deduct
	var err error
	if useDiamonds {
		err = SpendDiamonds(ctx, pool, playerID, bet)
	} else {
		err = SpendCoins(ctx, pool, playerID, bet)
	}
	if err != nil {
		return nil, err
	}

	roll := rand.IntN(6) + 1
	won := roll == prediction

	result := &DiceRollResult{
		Game: "dice_roll", Bet: bet,
		Prediction: prediction, Roll: roll, Won: won,
	}

	if won {
		payout := bet * 6 // 6x for correct prediction (true odds)
		result.Payout = payout
		if useDiamonds {
			_ = AddDiamonds(ctx, pool, playerID, payout)
		} else {
			_ = AddCoins(ctx, pool, playerID, payout)
		}
	}

	return result, nil
}

// ─── Slot Machine ──────────────────────────────────────────────────

// SlotResult is the outcome of a slot machine spin.
type SlotResult struct {
	Game       string   `json:"game"`
	Bet        int64    `json:"bet"`
	Reels      [3]string `json:"reels"`
	MatchedLen int      `json:"matched_len"`
	PayoutMult float64  `json:"payout_multiplier"`
	Won        bool     `json:"won"`
	Payout     int64    `json:"payout"`
}

// SlotSymbols are the available symbols for the slot machine.
var SlotSymbols = []string{"🍒", "🍋", "🔔", "⭐", "💎", "7️⃣", "👑"}

// SpinSlots performs a slot machine spin.
func (cm *CasinoManager) SpinSlots(ctx context.Context, pool *pgxpool.Pool, playerID int64, bet int64, useDiamonds bool) (*SlotResult, error) {
	if bet <= 0 {
		return nil, ErrInvalidBet
	}
	if bet > 25000 {
		return nil, ErrBetLimit
	}

	// Rate limit
	cm.mu.Lock()
	lastTime, exists := cm.lastBetTime[playerID]
	if exists && time.Since(lastTime) < 1200*time.Millisecond {
		cm.mu.Unlock()
		return nil, ErrCasinoTooSoon
	}
	cm.lastBetTime[playerID] = time.Now()
	cm.mu.Unlock()

	// Deduct
	var err error
	if useDiamonds {
		err = SpendDiamonds(ctx, pool, playerID, bet)
	} else {
		err = SpendCoins(ctx, pool, playerID, bet)
	}
	if err != nil {
		return nil, err
	}

	// Spin the reels
	reels := [3]string{
		SlotSymbols[rand.IntN(len(SlotSymbols))],
		SlotSymbols[rand.IntN(len(SlotSymbols))],
		SlotSymbols[rand.IntN(len(SlotSymbols))],
	}

	// Check paylines
	var matchedPayout float64
	matchedLen := 0

	for _, line := range cm.slotLines {
		matched := 0
		for i := 0; i < 3; i++ {
			if line.Symbols[i] == "" {
				break // wildcard matched
			}
			if line.Symbols[i] == reels[i] {
				matched++
			} else {
				break
			}
		}
		if matched > matchedLen {
			matchedLen = matched
			matchedPayout = line.Payout
		}
	}

	won := matchedPayout > 0
	payout := int64(float64(bet) * matchedPayout)

	result := &SlotResult{
		Game: "slots", Bet: bet,
		Reels: reels, MatchedLen: matchedLen,
		PayoutMult: matchedPayout, Won: won, Payout: payout,
	}

	if won && payout > 0 {
		if useDiamonds {
			_ = AddDiamonds(ctx, pool, playerID, payout)
		} else {
			_ = AddCoins(ctx, pool, playerID, payout)
		}
	}

	return result, nil
}

// ─── Jackpot ─────────────────────────────────────────────────────────

// JackpotResult is the outcome of a jackpot bet.
type JackpotResult struct {
	Game         string `json:"game"`
	Bet          int64  `json:"bet"`
	JackpotWin   bool   `json:"jackpot_win"`
	JackpotPrize int64  `json:"jackpot_prize,omitempty"`
	NewPool      int64  `json:"new_pool"`
}

// PlayJackpot contributes to the jackpot and rolls for a chance to win.
// Each bet has a 0.5% chance to win the entire pool.
func (cm *CasinoManager) PlayJackpot(ctx context.Context, pool *pgxpool.Pool, playerID int64, bet int64, username string) (*JackpotResult, error) {
	if bet <= 0 {
		return nil, ErrInvalidBet
	}
	if bet > 50000 {
		return nil, ErrBetLimit
	}

	// Rate limit: 3 seconds between jackpot bets
	cm.mu.Lock()
	lastTime, exists := cm.lastBetTime[playerID]
	if exists && time.Since(lastTime) < 3*time.Second {
		cm.mu.Unlock()
		return nil, ErrCasinoTooSoon
	}
	cm.lastBetTime[playerID] = time.Now()
	cm.mu.Unlock()

	// Deduct bet in diamonds
	err := SpendDiamonds(ctx, pool, playerID, bet)
	if err != nil {
		return nil, err
	}

	// Add 80% of bet to the pool (20% house cut)
	cm.mu.Lock()
	cm.jackpotPool += int64(float64(bet) * 0.8)

	// Roll for jackpot: 0.5% base chance, scales with bet size
	winChance := 0.005 + float64(bet)*0.000001
	if winChance > 0.02 {
		winChance = 0.02 // max 2% chance
	}
	jackpotWin := rand.Float64() < winChance

	var prize int64
	if jackpotWin {
		prize = cm.jackpotPool
		cm.jackpotPool = 1000 // reset to seed

		// Record win
		cm.jackpotHistory = append(cm.jackpotHistory, JackpotWin{
			PlayerID: playerID, Username: username,
			Amount: prize, WonAt: time.Now(),
		})
		// Keep only last 50 wins
		if len(cm.jackpotHistory) > 50 {
			cm.jackpotHistory = cm.jackpotHistory[len(cm.jackpotHistory)-50:]
		}
	}
	currentPool := cm.jackpotPool
	cm.mu.Unlock()

	if jackpotWin {
		_ = AddDiamonds(ctx, pool, playerID, prize)
	}

	return &JackpotResult{
		Game: "jackpot", Bet: bet,
		JackpotWin: jackpotWin, JackpotPrize: prize,
		NewPool: currentPool,
	}, nil
}

// GetJackpotStatus returns the current jackpot pool and recent winners.
func (cm *CasinoManager) GetJackpotStatus() (int64, []JackpotWin) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	wins := make([]JackpotWin, len(cm.jackpotHistory))
	copy(wins, cm.jackpotHistory)
	return cm.jackpotPool, wins
}

// ─── Casino Stats ──────────────────────────────────────────────────

// CasinoStatsResponse is returned to the client.
type CasinoStatsResponse struct {
	JackpotPool   int64          `json:"jackpot_pool"`
	RecentWinners []JackpotWin   `json:"recent_winners"`
	Games         []string       `json:"available_games"`
}

// GetCasinoStatus returns the current casino state.
func (cm *CasinoManager) GetCasinoStatus() *CasinoStatsResponse {
	pool, wins := cm.GetJackpotStatus()
	return &CasinoStatsResponse{
		JackpotPool:   pool,
		RecentWinners: wins,
		Games:         []string{"coin_flip", "dice_roll", "slots", "jackpot"},
	}
}

// ─── Database: Jackpot Win Logging ─────────────────────────────────

// RecordJackpotWin logs a jackpot win to the database for persistence.
func RecordJackpotWin(ctx context.Context, pool *pgxpool.Pool, playerID int64, amount int64) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO casino_jackpot_wins (player_id, amount, created_at)
		VALUES ($1, $2, now())`, playerID, amount)
	return err
}

// GetRecentJackpotWins returns recent jackpot winners from the database.
func GetRecentJackpotWins(ctx context.Context, pool *pgxpool.Pool, limit int) ([]JackpotWin, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := pool.Query(ctx, `
		SELECT cjw.player_id, p.username, cjw.amount, cjw.created_at
		FROM casino_jackpot_wins cjw
		JOIN players p ON p.id = cjw.player_id
		ORDER BY cjw.created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var wins []JackpotWin
	for rows.Next() {
		var w JackpotWin
		if err := rows.Scan(&w.PlayerID, &w.Username, &w.Amount, &w.WonAt); err != nil {
			return nil, err
		}
		wins = append(wins, w)
	}
	return wins, nil
}
