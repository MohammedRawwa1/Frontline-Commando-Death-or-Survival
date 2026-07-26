// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — SURVIVAL BOSS ENCOUNTER SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Defines boss/vehicle encounters at specific survival wave thresholds.
// Each threshold has:
//   - A boss encounter preset (tank, chopper, armored column, boss arena)
//   - A HUD warning banner text
//   - A difficulty multiplier for rewards
//
// Wave thresholds:
//   Wave 5:  Tank Assault (M1A2 Abrams + infantry)     — ⚠️ TANK INCOMING
//   Wave 10: Chopper Assault (AH-64 Apache)             — 🚁 HOSTILE HELICOPTER
//   Wave 15: Armored Column (Bradleys + elites)         — ⚠️ ARMORED COLUMN
//   Wave 20: Boss Arena (Colossus/Juggernaut)           — 🔴 BOSS ENCOUNTER
//   Wave 25+: Random boss from pool with escalating diff — 👹 NIGHTMARE WAVE
// ═════════════════════════════════════════════════════════════════════

package game

import "fmt"

// SurvivalBossWave defines a boss encounter at a specific survival wave threshold.
type SurvivalBossWave struct {
	Wave            int    `json:"wave"`
	EncounterPreset string `json:"encounter_preset"`
	WarningTitle    string `json:"warning_title"`
	WarningSubtitle string `json:"warning_subtitle"`
	WarningIcon     string `json:"warning_icon"`
	BossLabel       string `json:"boss_label"` // shown during the fight
	DifficultyMult  float64 `json:"difficulty_mult"`
	MinLevel        int    `json:"min_level"`
}

// SurvivalBossWaves maps wave thresholds to boss encounters.
var SurvivalBossWaves = []SurvivalBossWave{
	{
		Wave: 5, EncounterPreset: "tank_assault",
		WarningTitle:    "⚠️ TANK INCOMING",
		WarningSubtitle: "Hostile armor detected on the battlefield — M1A2 Abrams with infantry support!",
		WarningIcon:     "🛡️",
		BossLabel:       "M1A2 ABRAMS — Main Battle Tank",
		DifficultyMult:  1.5,
		MinLevel:        10,
	},
	{
		Wave: 10, EncounterPreset: "chopper_assault",
		WarningTitle:    "🚁 HOSTILE HELICOPTER",
		WarningSubtitle: "AH-64 Apache gunship inbound! Take cover and use anti-air weapons!",
		WarningIcon:     "🚁",
		BossLabel:       "AH-64 APACHE — Attack Helicopter",
		DifficultyMult:  2.0,
		MinLevel:        15,
	},
	{
		Wave: 15, EncounterPreset: "armored_convoy",
		WarningTitle:    "⚠️ ARMORED CONVOY",
		WarningSubtitle: "Multiple armored vehicles advancing! Bradley IFVs with elite infantry support!",
		WarningIcon:     "⚙️",
		BossLabel:       "ARMORED CONVOY — 2x Tanks + Elite Infantry",
		DifficultyMult:  2.5,
		MinLevel:        20,
	},
	{
		Wave: 20, EncounterPreset: "boss_arena",
		WarningTitle:    "🔴 BOSS ENCOUNTER",
		WarningSubtitle: "Elite boss unit detected! Extreme threat level — all weapons authorized!",
		WarningIcon:     "👑",
		BossLabel:       "BOSS — Elite Commander Unit",
		DifficultyMult:  3.0,
		MinLevel:        25,
	},
	{
		Wave: 30, EncounterPreset: "nightmare_gauntlet",
		WarningTitle:    "👹 NIGHTMARE WAVE",
		WarningSubtitle: "Impossible difficulty gauntlet — maximum reinforcements, no retreat!",
		WarningIcon:     "💀",
		BossLabel:       "NIGHTMARE — Infinite Gauntlet",
		DifficultyMult:  5.0,
		MinLevel:        35,
	},
}

// GetSurvivalBossWave returns the boss encounter for a given wave, or nil if none.
func GetSurvivalBossWave(wave int) *SurvivalBossWave {
	for _, b := range SurvivalBossWaves {
		if b.Wave == wave {
			return &b
		}
	}
	return nil
}

// IsBossWave returns true if the given wave number has a boss encounter.
func IsBossWave(wave int) bool {
	return GetSurvivalBossWave(wave) != nil
}

// SurvivalBossStatus tracks the state of a survival boss encounter.
type SurvivalBossStatus struct {
	Active        bool    `json:"active"`
	Wave          int     `json:"wave"`
	SessionID     int64   `json:"session_id,omitempty"`
	EncounterID   int64   `json:"encounter_id,omitempty"`
	EncounterPreset string `json:"encounter_preset,omitempty"`
	WarningTitle  string  `json:"warning_title,omitempty"`
	WarningSub   string  `json:"warning_subtitle,omitempty"`
	BossLabel     string  `json:"boss_label,omitempty"`
	DifficultyMult float64 `json:"difficulty_mult,omitempty"`
	Resolved      bool    `json:"resolved"`
}

// GetBossWaveWarning returns the HUD warning string for a boss wave.
func GetBossWaveWarning(wave int) string {
	bw := GetSurvivalBossWave(wave)
	if bw == nil {
		return ""
	}
	return fmt.Sprintf("%s — %s", bw.WarningTitle, bw.WarningSubtitle)
}

// GetBossEncounterForWave returns the encounter preset name for a boss wave.
func GetBossEncounterForWave(wave int) string {
	bw := GetSurvivalBossWave(wave)
	if bw == nil {
		return ""
	}
	return bw.EncounterPreset
}
