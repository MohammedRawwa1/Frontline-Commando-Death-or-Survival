// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — ZOMBIE SURVIVAL MODE
// ═════════════════════════════════════════════════════════════════════
// Extended survival mode with zombie horde mechanics, special infected,
// escalating difficulty, and exclusive zombie-mode loot.
//
// Zombie Types:
//   Walker    — Basic melee zombie, slow but numerous
//   Runner    — Fast, low HP zombie that charges
//   Bomber    — Explodes on death, AoE damage
//   Spitter   — Ranged attack, deals damage over time
//   Brute     — Heavy zombie, high HP + damage resistance
//   Screamer  — Support zombie that calls reinforcements
//
// Pattern: Call of Duty Zombies × Left 4 Dead special infected
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"errors"
	"math/rand/v2"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Zombie Types ─────────────────────────────────────────────────────

type ZombieType string

const (
	ZombieWalker   ZombieType = "walker"
	ZombieRunner   ZombieType = "runner"
	ZombieBomber   ZombieType = "bomber"
	ZombieSpitter  ZombieType = "spitter"
	ZombieBrute    ZombieType = "brute"
	ZombieScreamer ZombieType = "screamer"
)

// ZombieDef defines a zombie type's base stats.
type ZombieDef struct {
	Type         ZombieType `json:"type"`
	Name         string     `json:"name"`
	Health       int        `json:"health"`
	Damage       int        `json:"damage"`
	Speed        float64    `json:"speed"`
	Special      string     `json:"special,omitempty"` // special ability description
	SpawnWeight  int        `json:"spawn_weight"`      // higher = more common
	XPReward     int        `json:"xp_reward"`
	CoinReward   int64      `json:"coin_reward"`
}

// ZombiePresets defines all zombie types and their stats.
var ZombiePresets = map[ZombieType]ZombieDef{
	ZombieWalker: {
		Type: ZombieWalker, Name: "Walker", Health: 60, Damage: 15,
		Speed: 1.0, Special: "Basic melee zombie. Slow but relentless.",
		SpawnWeight: 40, XPReward: 10, CoinReward: 15,
	},
	ZombieRunner: {
		Type: ZombieRunner, Name: "Runner", Health: 35, Damage: 20,
		Speed: 2.5, Special: "Fast charger. Closes distance quickly.",
		SpawnWeight: 25, XPReward: 15, CoinReward: 20,
	},
	ZombieBomber: {
		Type: ZombieBomber, Name: "Bomber", Health: 50, Damage: 50,
		Speed: 1.2, Special: "Explodes on death. Deals 50 AoE damage to nearby targets.",
		SpawnWeight: 12, XPReward: 25, CoinReward: 35,
	},
	ZombieSpitter: {
		Type: ZombieSpitter, Name: "Spitter", Health: 40, Damage: 12,
		Speed: 0.8, Special: "Ranged attack. Spits acid that deals 8 DMG/sec for 5s.",
		SpawnWeight: 15, XPReward: 20, CoinReward: 30,
	},
	ZombieBrute: {
		Type: ZombieBrute, Name: "Brute", Health: 250, Damage: 40,
		Speed: 0.6, Special: "Heavy zombie. 50% damage resistance. Stuns on hit.",
		SpawnWeight: 5, XPReward: 50, CoinReward: 75,
	},
	ZombieScreamer: {
		Type: ZombieScreamer, Name: "Screamer", Health: 45, Damage: 0,
		Speed: 1.0, Special: "Calls reinforcements. Must be killed first or more zombies spawn each wave.",
		SpawnWeight: 3, XPReward: 30, CoinReward: 50,
	},
}

// ─── Zombie Wave Config ───────────────────────────────────────────────

// ZombieWaveConfig defines the difficulty scaling for zombie waves.
type ZombieWaveConfig struct {
	Wave            int `json:"wave"`
	TotalZombies    int `json:"total_zombies"`
	SpecialChance   float64 `json:"special_chance"`    // chance per zombie to be special
	BruteChance     float64 `json:"brute_chance"`
	ScreamerChance  float64 `json:"screamer_chance"`
	HealthMult      float64 `json:"health_multiplier"`
	DamageMult      float64 `json:"damage_multiplier"`
	SpeedMult       float64 `json:"speed_multiplier"`
	CoinMult        int64   `json:"coin_multiplier"`
}

// GetZombieWaveConfig returns the config for a given wave number.
// Difficulty scales non-linearly — early waves are easy, later waves get brutal.
func GetZombieWaveConfig(wave int) ZombieWaveConfig {
	baseZombies := 5 + wave*2
	if baseZombies > 50 {
		baseZombies = 50
	}

	return ZombieWaveConfig{
		Wave:           wave,
		TotalZombies:   baseZombies,
		SpecialChance:  0.1 + float64(wave)*0.02,
		BruteChance:    0.02 + float64(wave)*0.01,
		ScreamerChance: 0.05 + float64(wave)*0.005,
		HealthMult:     1.0 + float64(wave)*0.08,
		DamageMult:     1.0 + float64(wave)*0.05,
		SpeedMult:      1.0 + float64(wave)*0.02,
		CoinMult:       int64(1 + wave/5),
	}
}

// ─── Zombie Survival State ────────────────────────────────────────────

// ZombieSurvivalState extends SurvivalState with zombie-specific data.
type ZombieSurvivalState struct {
	Active       bool       `json:"active"`
	Wave         int        `json:"wave"`
	Loadout      string     `json:"loadout"`
	BestWave     int        `json:"best_wave"`
	TotalKills   int        `json:"total_kills"`
	ZombiesKilled int       `json:"zombies_killed"`
	SpecialKills int        `json:"special_kills"`
	Survived     bool       `json:"survived"`
}

// ZombieWaveResult is the outcome of a zombie wave.
type ZombieWaveResult struct {
	Wave             int            `json:"wave"`
	Survived         bool           `json:"survived"`
	ZombiesSpawned   int            `json:"zombies_spawned"`
	ZombiesKilled    int            `json:"zombies_killed"`
	SpecialKilled    int            `json:"special_killed"`
	DamageTaken      int            `json:"damage_taken"`
	XPAwarded        int            `json:"xp_awarded"`
	CoinsAwarded     int64          `json:"coins_awarded"`
	DiamondsAwarded  int64          `json:"diamonds_awarded"`
	BestWave         int            `json:"best_wave"`
	WaveComposition  []ZombieType   `json:"wave_composition,omitempty"`
}

// ─── Zombie Wave Generation ───────────────────────────────────────────

// GenerateZombieWave generates the zombie composition for a given wave.
func GenerateZombieWave(wave int) []ZombieType {
	config := GetZombieWaveConfig(wave)
	total := config.TotalZombies

	var composition []ZombieType

	// Always include some walkers as the bulk
	walkerCount := total / 2
	for i := 0; i < walkerCount; i++ {
		composition = append(composition, ZombieWalker)
	}

	// Runners increase with waves
	runnerCount := total / 4
	for i := 0; i < runnerCount; i++ {
		composition = append(composition, ZombieRunner)
	}

	// Special infected
	remaining := total - len(composition)
	for i := 0; i < remaining; i++ {
		roll := rand.Float64()
		switch {
		case roll < config.ScreamerChance && wave >= 3:
			composition = append(composition, ZombieScreamer)
		case roll < config.ScreamerChance+config.BruteChance && wave >= 5:
			composition = append(composition, ZombieBrute)
		case roll < config.ScreamerChance+config.BruteChance+0.15 && wave >= 2:
			composition = append(composition, ZombieSpitter)
		case roll < config.ScreamerChance+config.BruteChance+0.25 && wave >= 4:
			composition = append(composition, ZombieBomber)
		default:
			// Fill remaining with walkers/runners
			if rand.Float64() < 0.5 {
				composition = append(composition, ZombieWalker)
			} else {
				composition = append(composition, ZombieRunner)
			}
		}
	}

	// Shuffle the composition for variety
	rand.Shuffle(len(composition), func(i, j int) {
		composition[i], composition[j] = composition[j], composition[i]
	})

	return composition
}

// ─── Combat Resolution ────────────────────────────────────────────────

// ResolveZombieCombat resolves a single zombie attack on a player.
func ResolveZombieCombat(zType ZombieType, wave int) (damage int, special string) {
	config := GetZombieWaveConfig(wave)
	def := ZombiePresets[zType]

	baseDamage := def.Damage
	if baseDamage <= 0 {
		baseDamage = 10
	}

	damage = int(float64(baseDamage) * config.DamageMult)

	// Apply special effects
	switch zType {
	case ZombieBomber:
		special = "explode"
		damage = 50 // AoE explosion damage
	case ZombieSpitter:
		special = "acid" // DOT over time
		damage = int(float64(8) * config.DamageMult) // per tick
	case ZombieBrute:
		special = "stun"
		damage = int(float64(baseDamage) * config.DamageMult * 1.5)
	case ZombieScreamer:
		special = "reinforce"
		damage = 0 // screamers don't deal direct damage
	}

	// Add variance ±20%
	variance := 0.8 + rand.Float64()*0.4
	damage = int(float64(damage) * variance)
	if damage < 1 {
		damage = 1
	}

	return
}

// ─── Database Operations ─────────────────────────────────────────────

// ZombieSurvivalLoad loads or creates a zombie survival state.
func ZombieSurvivalLoad(ctx context.Context, pool *pgxpool.Pool, playerID int64) (ZombieSurvivalState, error) {
	var s ZombieSurvivalState
	err := pool.QueryRow(ctx, `
		SELECT active, wave, loadout, best_wave, total_kills, zombie_kills, special_kills
		FROM zombie_survival_runs WHERE player_id = $1`, playerID,
	).Scan(&s.Active, &s.Wave, &s.Loadout, &s.BestWave, &s.TotalKills, &s.ZombiesKilled, &s.SpecialKills)
	if errors.Is(err, pgx.ErrNoRows) {
		return ZombieSurvivalState{Loadout: "assault"}, nil
	}
	return s, err
}

// ZombieSurvivalStart starts a new zombie survival run.
func ZombieSurvivalStart(ctx context.Context, pool *pgxpool.Pool, playerID int64, loadout string) (ZombieSurvivalState, error) {
	if _, ok := LoadoutBonus[loadout]; !ok {
		return ZombieSurvivalState{}, ErrInvalidLoadout
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO zombie_survival_runs (player_id, active, wave, loadout, total_kills, zombie_kills, special_kills)
		VALUES ($1, TRUE, 0, $2, 0, 0, 0)
		ON CONFLICT (player_id) DO UPDATE SET
			active = TRUE, wave = 0, loadout = EXCLUDED.loadout, updated_at = now()`,
		playerID, loadout)
	if err != nil {
		return ZombieSurvivalState{}, err
	}
	return ZombieSurvivalLoad(ctx, pool, playerID)
}

// ZombieSurvivalWave resolves the next zombie wave.
func ZombieSurvivalWave(ctx context.Context, pool *pgxpool.Pool, playerID int64, playerLevel int) (ZombieWaveResult, error) {
	s, err := ZombieSurvivalLoad(ctx, pool, playerID)
	if err != nil {
		return ZombieWaveResult{}, err
	}
	if !s.Active {
		return ZombieWaveResult{}, ErrNoActiveRun
	}

	wave := s.Wave + 1

	// Generate wave composition
	composition := GenerateZombieWave(wave)
	config := GetZombieWaveConfig(wave)

	// Calculate player power
	power := 34 + playerLevel*5 + LoadoutBonus[s.Loadout]

	// Calculate zombie threat based on composition
	zombiePower := 0
	specialCount := 0
	for _, z := range composition {
		zp := ZombiePresets[z]
		zombiePower += int(float64(zp.Health+zp.Damage) * config.HealthMult * 0.1)
		if zp.Type == ZombieBomber || zp.Type == ZombieBrute || zp.Type == ZombieScreamer {
			specialCount++
		}
	}
	threat := zombiePower + rand.IntN(20)

	// Screamer effect: if screamer present, more zombies can spawn mid-wave
	screamerCount := 0
	for _, z := range composition {
		if z == ZombieScreamer {
			screamerCount++
		}
	}
	if screamerCount > 0 {
		threat += screamerCount * 15 // harder if screamers are present
	}

	// Determine survival
	survived := power >= threat

	// Calculate rewards
	var xpAwarded int
	var coinsAwarded int64
	var diamondsAwarded int64
	zombiesKilled := len(composition)
	if !survived {
		// Partial credit for zombies killed before death
		survivalRatio := float64(power) / float64(threat)
		if survivalRatio < 0 {
			survivalRatio = 0
		}
		zombiesKilled = int(float64(len(composition)) * survivalRatio)
		if zombiesKilled < 1 {
			zombiesKilled = 0
		}
	}

	// XP: base + wave bonus + special kill bonus
	xpAwarded = 25 + wave*10 + specialCount*15
	if xpAwarded > 200 {
		xpAwarded = 200
	}

	// Coins
	coinsAwarded = int64(15+wave*10) * config.CoinMult
	if coinsAwarded > 500 {
		coinsAwarded = 500
	}

	// Diamonds: every 5 waves, boss waves (every 10)
	if wave%10 == 0 {
		diamondsAwarded = int64(10 + wave/5)
	} else if wave%5 == 0 && survived {
		diamondsAwarded = 5
	}

	best := s.BestWave
	totalKills := s.TotalKills + zombiesKilled

	var updateErr error
	if survived {
		if wave > best {
			best = wave
		}
		_, updateErr = pool.Exec(ctx, `
			UPDATE zombie_survival_runs SET
				wave = $2, best_wave = $3, total_kills = $4,
				zombie_kills = zombie_kills + $5, special_kills = special_kills + $6,
				updated_at = now()
			WHERE player_id = $1`,
			playerID, wave, best, totalKills, zombiesKilled, specialCount)
	} else {
		if completed := wave - 1; completed > best {
			best = completed
		}
		_, updateErr = pool.Exec(ctx, `
			UPDATE zombie_survival_runs SET
				active = FALSE, best_wave = $2, total_kills = $3,
				zombie_kills = zombie_kills + $4, special_kills = special_kills + $5,
				updated_at = now()
			WHERE player_id = $1`,
			playerID, best, totalKills, zombiesKilled, specialCount)
	}
	if updateErr != nil {
		return ZombieWaveResult{}, updateErr
	}

	// Award real currency rewards
	if survived && coinsAwarded > 0 {
		_ = AddCoins(ctx, pool, playerID, coinsAwarded)
	}
	if survived && diamondsAwarded > 0 {
		_ = AddDiamonds(ctx, pool, playerID, diamondsAwarded)
	}

	return ZombieWaveResult{
		Wave:            wave,
		Survived:        survived,
		ZombiesSpawned:  len(composition),
		ZombiesKilled:   zombiesKilled,
		SpecialKilled:   specialCount,
		DamageTaken:     threat - power,
		XPAwarded:       xpAwarded,
		CoinsAwarded:    coinsAwarded,
		DiamondsAwarded: diamondsAwarded,
		BestWave:        best,
		WaveComposition: composition,
	}, nil
}

// ─── Zombie Survival Stats ───────────────────────────────────────────

// ZombieGlobalStats tracks lifetime zombie mode stats.
type ZombieGlobalStats struct {
	TotalWaves       int   `json:"total_waves"`
	TotalKills       int   `json:"total_kills"`
	TotalSpecialKills int  `json:"total_special_kills"`
	BestWave         int   `json:"best_wave"`
	TotalRuns        int   `json:"total_runs"`
	TotalCoinsEarned int64 `json:"total_coins_earned"`
	TotalDiamondsEarned int64 `json:"total_diamonds_earned"`
}

// GetZombieGlobalStats returns a player's lifetime zombie mode stats.
func GetZombieGlobalStats(ctx context.Context, pool *pgxpool.Pool, playerID int64) (ZombieGlobalStats, error) {
	var s ZombieGlobalStats
	err := pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(wave), 0), COALESCE(SUM(total_kills), 0),
		       COALESCE(SUM(special_kills), 0), COALESCE(MAX(best_wave), 0),
		       COUNT(*)
		FROM zombie_survival_runs WHERE player_id = $1`, playerID,
	).Scan(&s.TotalWaves, &s.TotalKills, &s.TotalSpecialKills, &s.BestWave, &s.TotalRuns)
	if err != nil {
		return ZombieGlobalStats{}, err
	}
	return s, nil
}

// ─── Zombie Mutation System ──────────────────────────────────────────

// ZombieMutation represents a rare zombie mutation with enhanced stats.
type ZombieMutation struct {
	Name        string  `json:"name"`
	HealthMult  float64 `json:"health_mult"`
	DamageMult  float64 `json:"damage_mult"`
	SpeedMult   float64 `json:"speed_mult"`
	CoinBonus   int64   `json:"coin_bonus"`
	Description string  `json:"description"`
}

// ZombieMutations are rare mutations that can appear on any zombie type.
var ZombieMutations = []ZombieMutation{
	{Name: "Skeletal", HealthMult: 0.5, DamageMult: 1.0, SpeedMult: 1.0, CoinBonus: 5, Description: "Emaciated zombie. Lower HP but same damage."},
	{Name: "Bloated", HealthMult: 2.0, DamageMult: 1.5, SpeedMult: 0.7, CoinBonus: 15, Description: "Swollen with toxic gas. Explodes on death."},
	{Name: "Armored", HealthMult: 3.0, DamageMult: 1.0, SpeedMult: 0.8, CoinBonus: 20, Description: "Covered in scrap metal armor. Highly resistant."},
	{Name: "Infernal", HealthMult: 1.5, DamageMult: 2.0, SpeedMult: 1.3, CoinBonus: 25, Description: "Engulfed in flames. Sets targets on fire."},
	{Name: "Titan", HealthMult: 5.0, DamageMult: 1.5, SpeedMult: 1.1, CoinBonus: 50, Description: "Massive mutated zombie. Extremely dangerous."},
}

// ApplyZombieMutation randomly applies a mutation to a zombie type for higher waves.
func ApplyZombieMutation(wave int) *ZombieMutation {
	if wave < 5 {
		return nil // no mutations before wave 5
	}
	mutationChance := 0.05 + float64(wave-5)*0.01
	if rand.Float64() < mutationChance {
		mut := ZombieMutations[rand.IntN(len(ZombieMutations))]
		return &mut
	}
	return nil
}


