// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — STASH HOUSE HEIST ENCOUNTER
// ═════════════════════════════════════════════════════════════════════
// Multi-phase PvE encounter based on Payday 2 / Warzone heist patterns:
//
// Phase 1 — BREACH:  Players enter the compound. Enemies are in PhasePatrol.
// Phase 2 — ALARM:   If enemies detect the player or gunfire is heard, alarm triggers.
//                      Reinforcements swarm the compound.
// Phase 3 — VAULT:   Once outer guards are cleared, the vault phase begins.
//                      Players must survive a 15-second "crack" timer under fire.
// Phase 4 — EXTRACT: Vault cracked. Players must reach the extraction point
//                      while enemies pour in. All remaining enemies enter PhaseCombat.
//
// Earnings bonus: Faster completion = more coins. Silent alarm = diamond bonus.
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"math"
	"math/rand/v2"
	"time"
)

// ─── Heist-Specific Types ──────────────────────────────────────────────

// HeistPhase tracks the stash house heist progression.
type HeistPhase string

const (
	HeistPrep    HeistPhase = "prep"
	HeistBreach  HeistPhase = "breach"
	HeistVault   HeistPhase = "vault"
	HeistExtract HeistPhase = "extract"
	HeistComplete HeistPhase = "complete"
)

// HeistState holds the runtime state of a stash house heist encounter.
type HeistState struct {
	Phase          HeistPhase
	VaultCrackStart time.Time   // when the vault cracking began
	VaultCrackMs   int          // total ms to crack vault (default 15000)
	AlarmRaised    bool
	AlarmTime      time.Time
	StealthBonus   bool         // true if alarm was never raised before vault phase
	ExtractionPos  [2]float64   // where players must reach to extract
	LootValue      int          // coins earned from this heist
	DiamondBonus   int          // bonus diamonds for stealth
}

// ─── Heist Preset Registration ────────────────────────────────────────

// This init function registers the stash house heist presets into the global
// EncounterPresets map at startup.
func init() {
	// Register the stash house heist presets
	EncounterPresets["stash_house_heist_easy"] = EncounterPreset{
		Name: "Stash House Raid — Easy", Difficulty: BotRegular,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyGrunt, 400, 400},      // patrol front gate
			{EnemyGrunt, 450, 350},      // patrol left flank
			{EnemyGrunt, 350, 450},      // patrol right flank
			{EnemyGrunt, 500, 500},      // interior guard
			{EnemyHeavy, 300, 300},      // heavy guard — breach point
		},
	}

	EncounterPresets["stash_house_heist_medium"] = EncounterPreset{
		Name: "Fortified Stash House — Medium", Difficulty: BotVeteran,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyGrunt, 400, 450},      // patrol front
			{EnemyGrunt, 450, 400},      // patrol left
			{EnemyGrunt, 350, 500},      // patrol right
			{EnemyHeavy, 300, 350},      // heavy — breach point
			{EnemyHeavy, 500, 550},      // heavy — vault room
			{EnemySniper, 650, 300},     // rooftop overwatch
			{EnemyCommander, 400, 300},  // commander — calls alarm faster
		},
	}

	EncounterPresets["stash_house_heist_hard"] = EncounterPreset{
		Name: "Shadow Syndicate Vault — Hard", Difficulty: BotElite,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyEliteGuard, 400, 400},  // elite — front gate
			{EnemyEliteGuard, 300, 300},  // elite — left flank
			{EnemyEliteGuard, 500, 500},  // elite — right flank
			{EnemyEliteGuard, 450, 350},  // elite — vault corridor
			{EnemyHeavy, 350, 450},       // heavy support
			{EnemyHeavy, 550, 450},       // heavy support
			{EnemySniper, 700, 250},      // overwatch
			{EnemySniper, 100, 250},      // overwatch
			{EnemyCommander, 400, 300},   // commander
			{EnemyCommander, 400, 600},   // second commander
		},
	}
}

// ─── Heist Reward Calculation ────────────────────────────────────────

// CalculateHeistReward computes the coin/diamond reward for completing a heist.
// Faster completion (fewer total ticks since breach) and stealth bonus increase payout.
func CalculateHeistReward(heist *HeistState, elapsedMs int64, difficulty BotTier) (coins, diamonds int64) {
	// Base reward by difficulty
	baseCoins := int64(100 + int(difficulty)*75)
	baseDiamonds := int64(1 + int(difficulty))

	// Speed bonus: under 60 seconds = 2x, under 120 seconds = 1.5x
	multiplier := 1.0
	if elapsedMs < 60000 {
		multiplier = 2.0
	} else if elapsedMs < 120000 {
		multiplier = 1.5
	} else if elapsedMs < 180000 {
		multiplier = 1.25
	}

	coins = int64(float64(baseCoins) * multiplier)

	// Stealth bonus
	if heist.StealthBonus {
		diamonds = baseDiamonds * 3
		coins += baseCoins / 2
	} else {
		diamonds = baseDiamonds
	}

	// Loot value bonus (cracked vault content)
	coins += int64(heist.LootValue)

	return
}

// ─── Heist Vault Crack Logic ─────────────────────────────────────────

// GetVaultCrackDuration returns the vault cracking time in ms.
// Higher difficulty = longer crack time = more danger.
func GetVaultCrackDuration(difficulty BotTier) int {
	switch difficulty {
	case BotRecruit:
		return 10000 // 10 seconds — easy
	case BotRegular:
		return 15000 // 15 seconds — standard
	case BotVeteran:
		return 20000 // 20 seconds — tough
	case BotElite:
		return 25000 // 25 seconds — elite
	default:
		return 15000
	}
}

// GetVaultCrackProgress returns 0.0–1.0 progress of the vault crack.
func (h *HeistState) GetVaultCrackProgress() float64 {
	if h.VaultCrackStart.IsZero() {
		return 0
	}
	elapsed := time.Since(h.VaultCrackStart).Milliseconds()
	if elapsed >= int64(h.VaultCrackMs) {
		return 1.0
	}
	return float64(elapsed) / float64(h.VaultCrackMs)
}

// IsVaultCracked returns true if the vault crack timer has elapsed.
func (h *HeistState) IsVaultCracked() bool {
	return h.GetVaultCrackProgress() >= 1.0
}

// ─── Extraction Check ────────────────────────────────────────────────

// CheckExtraction returns true if the player position is within range of the extraction point.
func CheckExtraction(playerPos, extractionPos [2]float64, range_ float64) bool {
	dx := playerPos[0] - extractionPos[0]
	dy := playerPos[1] - extractionPos[1]
	dist := math.Sqrt(dx*dx + dy*dy)
	return dist <= range_
}

// GetExtractionPoint returns the extraction position based on map layout.
// For stash houses, extraction is typically at the entry/breach point or a designated LZ.
func GetExtractionPoint() [2]float64 {
	return [2]float64{100, 100} // default LZ: left side of map
}

// ─── Heist Phase Dialogue ──────────────────────────────────────────────

// GetHeistPhaseDialogue returns narrative dialogue for the current heist phase.
func GetHeistPhaseDialogue(phase HeistPhase, stealth bool) string {
	switch phase {
	case HeistPrep:
		return "Tactical team in position. Awaiting breach order."
	case HeistBreach:
		if stealth {
			return "Breach silent. Clear the compound quietly — no alarms."
		}
		return "🔴 BREACH! Clear the compound by force!"
	case HeistVault:
		if stealth {
			return "🟢 Compound secure. Cracking the vault now. Hold position."
		}
		return "🟠 VAULT ACCESS — Defender swarm incoming! Hold the line!"
	case HeistExtract:
		return "🟣 VAULT CRACKED! Cash secured. EXTRACT NOW! Move to the LZ!"
	case HeistComplete:
		return "✅ EXTRACTION COMPLETE. Loot secured. RTB."
	default:
		return ""
	}
}

// GetHeistPhaseLabel returns a short display label for the current heist phase.
func GetHeistPhaseLabel(phase HeistPhase) string {
	switch phase {
	case HeistPrep:
		return "STANDING BY"
	case HeistBreach:
		return "⚠️ BREACH IN PROGRESS"
	case HeistVault:
		return "🔐 CRACKING VAULT — HOLD"
	case HeistExtract:
		return "🏃 EXTRACT — MOVE TO LZ!"
	case HeistComplete:
		return "✅ HEIST COMPLETE"
	default:
		return "UNKNOWN"
	}
}

// ─── Heist HUD Data ──────────────────────────────────────────────────

// HeistHUDData is the client-facing data for heist HUD rendering.
type HeistHUDData struct {
	Active        bool    `json:"active"`
	Phase         string  `json:"phase"`
	PhaseLabel    string  `json:"phase_label"`
	PhaseDialogue string  `json:"phase_dialogue"`
	Stealth       bool    `json:"stealth"`
	VaultProgress float64 `json:"vault_progress"`
	LootValue     int     `json:"loot_value"`
	AlarmRaised   bool    `json:"alarm_raised"`
	EnemiesAlive  int     `json:"enemies_alive"`
	ExtractionDist float64 `json:"extraction_dist,omitempty"`
}

// GetHeistHUDData builds the client-facing HUD data for the current heist state.
func (h *HeistState) GetHeistHUDData(encounter *Encounter, playerPos [2]float64) HeistHUDData {
	data := HeistHUDData{
		Active:        true,
		Phase:         string(h.Phase),
		PhaseLabel:    GetHeistPhaseLabel(h.Phase),
		PhaseDialogue: GetHeistPhaseDialogue(h.Phase, h.StealthBonus && !h.AlarmRaised),
		Stealth:       h.StealthBonus && !h.AlarmRaised,
		VaultProgress: h.GetVaultCrackProgress(),
		LootValue:     h.LootValue,
		AlarmRaised:   h.AlarmRaised,
		EnemiesAlive:  encounter.AliveEnemyCount(),
	}

	if h.Phase == HeistExtract {
		dx := playerPos[0] - h.ExtractionPos[0]
		dy := playerPos[1] - h.ExtractionPos[1]
		data.ExtractionDist = math.Sqrt(dx*dx + dy*dy)
	}

	return data
}

// ─── Heist Encounter Integration ─────────────────────────────────────

// CreateHeistEncounter creates a fully initialized stash house heist encounter
// with the given preset name. This extends the NewEncounter function with
// heist-specific state.
func CreateHeistEncounter(sessionID int64, difficulty BotTier, playerTeam int, enemySlots []struct {
	Type EnemyType
	X, Y float64
}) (*Encounter, *HeistState) {
	encounter := NewEncounter(sessionID, difficulty, playerTeam, enemySlots)

	heist := &HeistState{
		Phase:         HeistBreach,
		VaultCrackMs:  GetVaultCrackDuration(difficulty),
		AlarmRaised:   false,
		StealthBonus:  true,
		ExtractionPos: GetExtractionPoint(),
		LootValue:     int(float64(50+int(difficulty)*30) * (0.5 + rand.Float64()*0.5)),
	}

	// Set heist-specific phase dialogue for the encounter
	encounter.PhaseDialogue = map[string]string{
		"sighting": GetHeistPhaseDialogue(HeistBreach, true),
		"alarm":    GetHeistPhaseDialogue(HeistBreach, false),
		"combat":   GetHeistPhaseDialogue(HeistVault, false),
		"resolved": GetHeistPhaseDialogue(HeistComplete, false),
	}

	return encounter, heist
}
