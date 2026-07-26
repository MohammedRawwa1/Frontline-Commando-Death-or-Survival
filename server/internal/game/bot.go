package game

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// ─── Bot Difficulty Tiers ──────────────────────────────────────────────

type BotTier int

const (
	BotRecruit  BotTier = iota // Easy target practice
	BotRegular                 // Average soldier
	BotVeteran                 // Tough opponent
	BotElite                   // Near-human performance
)

type BotConfig struct {
	Tier       BotTier
	Name       string
	Accuracy   float64 // 0.0-1.0
	ReactionMs int     // milliseconds before shooting
	Aggression float64 // 0.0-1.0, how aggressively they push
	HealthMult float64 // health multiplier
	DamageMult float64 // damage multiplier
}

var BotConfigs = map[BotTier]BotConfig{
	BotRecruit:  {Tier: BotRecruit, Accuracy: 0.25, ReactionMs: 1500, Aggression: 0.3, HealthMult: 0.8, DamageMult: 0.7},
	BotRegular:  {Tier: BotRegular, Accuracy: 0.45, ReactionMs: 1000, Aggression: 0.5, HealthMult: 1.0, DamageMult: 1.0},
	BotVeteran:  {Tier: BotVeteran, Accuracy: 0.65, ReactionMs: 700, Aggression: 0.7, HealthMult: 1.2, DamageMult: 1.15},
	BotElite:    {Tier: BotElite, Accuracy: 0.85, ReactionMs: 400, Aggression: 0.9, HealthMult: 1.4, DamageMult: 1.3},
}

// ─── Bot Instance ──────────────────────────────────────────────────────

type Bot struct {
	PlayerID    int64
	Username    string
	Config      BotConfig
	SessionID   int64
	WeaponID    string
	Position    [2]float64
	Health      int
	MaxHealth   int
	Alive       bool
	lastAction  time.Time
	targetID    int64
	targetPos   [2]float64
	patrolPoint [2]float64
	state       string // "patrol", "chase", "fight", "flank"
	encounterID int64  // encounter this bot belongs to (if any)
	mu          sync.Mutex
}

var nextBotID int64 = 1000000 // bots have high IDs to avoid collision with real players

// BotUsernames pool for generating bot names.
var botNames = []string{
	"Ghost_OP", "Shadow_1", "Viper_X", "Wraith", "Stalker",
	"Reaper", "Specter", "Phantom", "Blitz", "Raven",
	"Frost", "Blaze", "Storm", "Vortex", "Titan",
	"Cipher", "Rogue", "Havoc", "Savage", "Cobra",
}

// ─── Bot Manager ───────────────────────────────────────────────────────

type BotManager struct {
	bots      map[int64]*Bot
	sm        *SessionManager
	mu        sync.RWMutex
}

func NewBotManager(sm *SessionManager) *BotManager {
	return &BotManager{
		bots: make(map[int64]*Bot),
		sm:   sm,
	}
}

// SpawnBots fills a session with bots to meet player count.
func (bm *BotManager) SpawnBots(sessionID int64, count int, tier BotTier) {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	session := bm.sm.GetSession(sessionID)
	if session == nil {
		return
	}

	config, ok := BotConfigs[tier]
	if !ok {
		config = BotConfigs[BotRegular]
	}

	for i := 0; i < count; i++ {
		botID := nextBotID
		nextBotID++

		nameIdx := rand.IntN(len(botNames))
		name := botNames[nameIdx]

		bot := &Bot{
			PlayerID:  botID,
			Username:  name,
			Config:    config,
			SessionID: sessionID,
			WeaponID:  randomBotWeapon(tier),
			Health:    int(100 * config.HealthMult),
			MaxHealth: int(100 * config.HealthMult),
			Alive:     true,
			Position:  sessionStartPosition(sessionID, i),
			state:     "patrol",
			lastAction: time.Now(),
		}

		bm.bots[botID] = bot

		// Register bot as player in the session
		session.mu.Lock()
		team := i % session.TeamCount
		session.Players[botID] = &SessionPlayer{
			PlayerID:  botID,
			Username:  name,
			Team:      team,
			Health:    bot.Health,
			MaxHealth: bot.MaxHealth,
			Position:  bot.Position,
			Alive:     true,
			Weapon:    bot.WeaponID,
		}
		session.mu.Unlock()
	}
}

func randomBotWeapon(tier BotTier) string {
	weapons := []string{"pist_glock", "ar_m4", "smg_mp5", "shot_mossberg"}
	switch tier {
	case BotVeteran:
		weapons = append(weapons, "ar_hk416", "sniper_l96", "laser_cutter", "cryo_frost", "zap_shocker", "burst_impaler")
	case BotElite:
		weapons = append(weapons, "ar_beowulf", "smg_vector", "sniper_amr",
			"laser_pulse", "laser_heavylaser", "incin_melta", "cryo_blizzard",
			"burst_hammer", "zap_overload", "prem_valkyrie")
	}
	return weapons[rand.IntN(len(weapons))]
}

func sessionStartPosition(sessionID int64, index int) [2]float64 {
	// Spread bots across the map
	x := 100.0 + rand.Float64()*800.0
	y := 100.0 + rand.Float64()*800.0
	return [2]float64{x, y}
}

// ─── Bot AI Tick ───────────────────────────────────────────────────────

func (bm *BotManager) TickBots() {
	bm.mu.RLock()
	bots := make([]*Bot, 0, len(bm.bots))
	for _, b := range bm.bots {
		bots = append(bots, b)
	}
	bm.mu.RUnlock()

	for _, bot := range bots {
		bot.tick(bm)
	}
}

func (b *Bot) tick(bm *BotManager) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.Alive {
		return
	}

	session := bm.sm.GetSession(b.SessionID)
	if session == nil || session.Status != SessionActive {
		return
	}

	session.mu.RLock()
	now := time.Now()
	elapsed := now.Sub(b.lastAction)

	// Only act based on reaction time
	if elapsed.Milliseconds() < int64(b.Config.ReactionMs) {
		session.mu.RUnlock()
		return
	}
	b.lastAction = now

	// If this bot belongs to an encounter, use encounter AI
	if b.encounterID > 0 {
		session.mu.RUnlock()
		b.encounterTick(session)
		return
	}

	// Legacy bot AI for PvP fill (no encounter system)
	b.legacyTick(session)
	session.mu.RUnlock()
}

// encounterTick uses the encounter FSM for phase-aware AI behavior.
func (b *Bot) encounterTick(session *GameSession) {
	// Find our encounter from the session
	var enc *Encounter
	session.mu.RLock()
	for _, e := range session.Encounters {
		if e.ID == b.encounterID {
			enc = e
			break
		}
	}

	if enc == nil {
		session.mu.RUnlock()
		return // encounter not found — bot waits until next tick
	}

	// Find this bot's enemy state
	var enemyState *EnemyState
	for _, es := range enc.Enemies {
		if es.ID == b.PlayerID {
			enemyState = es
			break
		}
	}

	if enemyState == nil || !enemyState.Alive {
		session.mu.RUnlock()
		return
	}

	// Build player positions map
	playerPositions := make(map[int64][2]float64)
	for _, p := range session.Players {
		// Only track real players (non-bot), or bots on other teams
		if p.PlayerID < 1000000 && p.Alive {
			playerPositions[p.PlayerID] = p.Position
		}
	}

	// Move based on encounter phase
	enc.TickEnemy(enemyState, playerPositions)

	// Sync position back to session player
	if sp, exists := session.Players[b.PlayerID]; exists {
		sp.Position = enemyState.Position
	}

	// Combat phase - shoot if enemy has detected a player
	if enemyState.Phase == PhaseCombat && enemyState.Detected {
		// Find nearest alive player
		var nearestPlayer *SessionPlayer
		var nearestDist float64 = 999999
		for _, p := range session.Players {
			if p.PlayerID < 1000000 && p.Alive {
				dx := p.Position[0] - enemyState.Position[0]
				dy := p.Position[1] - enemyState.Position[1]
				dist := dx*dx + dy*dy
				if dist < nearestDist {
					nearestDist = dist
					nearestPlayer = p
				}
			}
		}

		if nearestPlayer != nil && rand.Float64() < b.Config.Accuracy {
			weaponDef, ok := WeaponPresets[b.WeaponID]
			if !ok {
				weaponDef = WeaponPresets["pist_glock"]
			}
			dist := int(nearestDist)
			result := ResolveCombat(&weaponDef, 1, 0, dist)

			if target, exists := session.Players[nearestPlayer.PlayerID]; exists && target.Alive {
				target.Health -= int(float64(result.DamageDealt) * b.Config.DamageMult)
				if target.Health <= 0 {
					target.Alive = false
					target.Health = 0
					if attacker, exists := session.Players[b.PlayerID]; exists {
						attacker.Kills++
					}
				}
			}
		}
	}

	session.mu.RUnlock()
}

// legacyTick is the original bot AI for PvP sessions without encounters.
func (b *Bot) legacyTick(session *GameSession) {
	// Find nearest enemy
	var nearestEnemy *SessionPlayer
	var nearestDist float64 = 999999

	for _, p := range session.Players {
		if p.Team == session.Players[b.PlayerID].Team || !p.Alive {
			continue
		}
		dx := p.Position[0] - b.Position[0]
		dy := p.Position[1] - b.Position[1]
		dist := dx*dx + dy*dy
		if dist < nearestDist {
			nearestDist = dist
			nearestEnemy = p
		}
	}

	if nearestEnemy == nil {
		// No enemies visible, patrol
		b.patrol()
		return
	}

	// Decide action based on distance and aggression
	engageRange := 200 + int(b.Config.Aggression*200)
	if int(nearestDist) < engageRange*engageRange {
		// In range - shoot!
		b.state = "fight"
		b.targetID = nearestEnemy.PlayerID

		// Accuracy check
		if rand.Float64() < b.Config.Accuracy {
			weaponDef, ok := WeaponPresets[b.WeaponID]
			if !ok {
				weaponDef = WeaponPresets["pist_glock"]
			}
			dist := int(nearestDist)
			result := ResolveCombat(&weaponDef, 1, 0, dist)

			if target, exists := session.Players[nearestEnemy.PlayerID]; exists && target.Alive {
				target.Health -= int(float64(result.DamageDealt) * b.Config.DamageMult)
				if target.Health <= 0 {
					target.Alive = false
					target.Health = 0
					if attacker, exists := session.Players[b.PlayerID]; exists {
						attacker.Kills++
					}
				}
			}
		}
	} else {
		// Move toward enemy
		b.state = "chase"
		dx := nearestEnemy.Position[0] - b.Position[0]
		dy := nearestEnemy.Position[1] - b.Position[1]
		dist := float64(nearestDist)
		if dist > 0 {
			speed := 50.0 + b.Config.Aggression*50.0
			b.Position[0] += (dx / dist) * speed
			b.Position[1] += (dy / dist) * speed
		}
	}
}

func (b *Bot) patrol() {
	// Move toward patrol point, pick new one if close
	dx := b.PatrolPoint()[0] - b.Position[0]
	dy := b.PatrolPoint()[1] - b.Position[1]
	dist := dx*dx + dy*dy

	if dist < 10000 { // within 100 units, pick new patrol point
		b.patrolPoint = [2]float64{rand.Float64() * 800, rand.Float64() * 800}
	} else {
		speed := 30.0
		actualDist := float64(dist)
		if actualDist > 0 {
			b.Position[0] += (dx / actualDist) * speed
			b.Position[1] += (dy / actualDist) * speed
		}
	}
}

func (b *Bot) PatrolPoint() [2]float64 {
	if b.patrolPoint[0] == 0 && b.patrolPoint[1] == 0 {
		b.patrolPoint = [2]float64{rand.Float64() * 800, rand.Float64() * 800}
	}
	return b.patrolPoint
}

// ─── Encounter Bot Spawning ───────────────────────────────────────────

// SpawnEncounter creates encounter enemies and adds them to the session.
func (bm *BotManager) SpawnEncounter(session *GameSession, presetName string) (*Encounter, error) {
	preset, ok := EncounterPresets[presetName]
	if !ok {
		return nil, fmt.Errorf("unknown encounter preset: %s", presetName)
	}

	// Get player team (usually team 0)
	playerTeam := 0
	for _, p := range session.Players {
		if p.PlayerID < 1000000 {
			playerTeam = p.Team
			break
		}
	}

	// Build enemy slots from preset
	type enemySlot struct {
		Type EnemyType
		X, Y float64
	}
	var slots []enemySlot
	for _, s := range preset.EnemySlots {
		slots = append(slots, enemySlot{Type: s.Type, X: s.X, Y: s.Y})
	}

	// Convert to the right type for NewEncounter
	rawSlots := make([]struct{ Type EnemyType; X, Y float64 }, len(slots))
	for i, s := range slots {
		rawSlots[i] = struct{ Type EnemyType; X, Y float64 }{s.Type, s.X, s.Y}
	}

	encounter := NewEncounter(session.ID, preset.Difficulty, playerTeam, rawSlots)

	// Create bot entries for each enemy and register them in the session
	enemyTeam := 1 // enemies always on team 1
	for _, es := range encounter.Enemies {
		botID := nextBotID
		nextBotID++

		// Link bot to encounter enemy state
		es.ID = botID

		bm.mu.Lock()
		bm.bots[botID] = &Bot{
			PlayerID:    botID,
			Username:    es.Name + "_" + string(es.Type[:1]),
			Config:      BotConfigs[preset.Difficulty],
			SessionID:   session.ID,
			WeaponID:    encounterBotWeapon(es.Type, preset.Difficulty),
			Position:    es.Position,
			Health:      es.Health,
			MaxHealth:   es.MaxHealth,
			Alive:       true,
			state:       "patrol",
			encounterID: encounter.ID,
			lastAction:  time.Now(),
		}
		bm.mu.Unlock()

		// Register in session
		session.mu.Lock()
		session.Players[botID] = &SessionPlayer{
			PlayerID:  botID,
			Username:  es.Name,
			Team:      enemyTeam,
			Health:    es.Health,
			MaxHealth: es.MaxHealth,
			Position:  es.Position,
			Alive:     true,
			Weapon:    encounterBotWeapon(es.Type, preset.Difficulty),
		}
		session.mu.Unlock()
	}

	encounter.Activate()

	session.mu.Lock()
	if session.Encounters == nil {
		session.Encounters = make(map[int64]*Encounter)
	}
	session.Encounters[encounter.ID] = encounter
	session.mu.Unlock()

	return encounter, nil
}

func encounterBotWeapon(eType EnemyType, tier BotTier) string {
	switch eType {
	case EnemyGrunt:
		return randomBotWeapon(tier)
	case EnemyHeavy:
		return "shot_mossberg"
	case EnemySniper:
		return "sniper_l96"
	case EnemyCommander:
		return "ar_hk416"
	case EnemyBoss:
		return "laser_heavylaser"
	case EnemyTank:
		return "launcher_javelin"
	case EnemyHelicopter:
		return "incin_hellfire"
	case EnemyEliteGuard:
		return "prem_obsidian"
	default:
		return "ar_m4"
	}
}

// ─── Bot Management ────────────────────────────────────────────────────

func (bm *BotManager) RemoveBotsFromSession(sessionID int64) {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	for id, bot := range bm.bots {
		if bot.SessionID == sessionID {
			delete(bm.bots, id)
		}
	}
}

func (bm *BotManager) StartBotLoop() {
	ticker := time.NewTicker(200 * time.Millisecond) // 5 ticks/sec for bots
	go func() {
		for range ticker.C {
			bm.TickBots()
		}
	}()
}


