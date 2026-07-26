package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"

	"frontline/server/internal/game"
)

type survivalStartReq struct {
	Loadout string `json:"loadout"`
}

func (s *Server) handleSurvivalState(w http.ResponseWriter, r *http.Request, p *Player) {
	st, err := game.SurvivalLoad(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	resp := survivalView(st)

	// Check if there's an active boss encounter for this player's survival run
	if st.Active && st.Wave > 0 {
		bossStatus := s.checkSurvivalBossEncounter(p, st.Wave+1)
		if bossStatus != nil {
			resp["boss_encounter"] = bossStatus
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleSurvivalStart(w http.ResponseWriter, r *http.Request, p *Player) {
	var req survivalStartReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	st, err := game.SurvivalStart(r.Context(), s.pool, p.ID, req.Loadout)
	if errors.Is(err, game.ErrInvalidLoadout) {
		errorJSON(w, http.StatusUnprocessableEntity, "invalid loadout")
		return
	}
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, survivalView(st))
}

func (s *Server) handleSurvivalWave(w http.ResponseWriter, r *http.Request, p *Player) {
	st, err := game.SurvivalLoad(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !st.Active {
		errorJSON(w, http.StatusConflict, "no active run - start one first")
		return
	}

	nextWave := st.Wave + 1

	// Check if this is a boss wave — if so, spawn the encounter instead of resolving normally
	if game.IsBossWave(nextWave) {
		bossEncounter := s.spawnSurvivalBossEncounter(p, nextWave)
		if bossEncounter != nil {
			writeJSON(w, http.StatusOK, map[string]any{
				"wave":           nextWave,
				"is_boss_wave":   true,
				"boss_encounter": bossEncounter,
				"survived":       false, // must complete encounter
				"message":        "Boss encounter spawned! Eliminate all hostiles to survive.",
			})
			return
		}
		// Fall through to normal wave resolution if spawning fails
	}

	// Normal wave resolution
	res, err := game.SurvivalWave(r.Context(), s.pool, p.ID, p.Level)
	if errors.Is(err, game.ErrNoActiveRun) {
		errorJSON(w, http.StatusConflict, "no active run - start one first")
		return
	}
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}

	newLevel, newXP := p.Level, p.XP
	if res.XPAwarded > 0 {
		newLevel, newXP = game.ApplyXP(p.Level, p.XP, res.XPAwarded)
		if err := s.awardXP(r, p.ID, newLevel, newXP, "loot_drop", res.XPAwarded); err != nil {
			errorJSON(w, http.StatusInternalServerError, "internal error")
			return
		}
	}

	// Award survival wave rewards (coins + rare diamonds) and push wallet update
	var rewardCoins, rewardDiamonds int64
	if res.Survived {
		survReward := game.CalculateSurvivalReward(res.Wave)
		rewardCoins = survReward.Coins
		rewardDiamonds = survReward.Diamonds

		if rewardCoins > 0 {
			_ = game.AddCoins(r.Context(), s.pool, p.ID, rewardCoins)
		}
		if rewardDiamonds > 0 {
			_ = game.AddDiamonds(r.Context(), s.pool, p.ID, rewardDiamonds)
		}
		if rewardCoins > 0 || rewardDiamonds > 0 {
			s.pushWalletUpdate(r.Context(), p.ID, "survival_wave", rewardCoins, rewardDiamonds)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"wave":           res.Wave,
		"survived":       res.Survived,
		"threat":         res.Threat,
		"power":          res.Power,
		"xp_awarded":     res.XPAwarded,
		"best_wave":      res.BestWave,
		"is_boss_wave":   false,
		"coins_awarded":  rewardCoins,
		"diamonds_awarded": rewardDiamonds,
		"player":         map[string]any{"level": newLevel, "xp": newXP},
	})
}

// POST /survival/boss-complete — check if the boss encounter was resolved and mark the wave as survived.
func (s *Server) handleSurvivalBossComplete(w http.ResponseWriter, r *http.Request, p *Player) {
	st, err := game.SurvivalLoad(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !st.Active {
		errorJSON(w, http.StatusConflict, "no active run")
		return
	}

	nextWave := st.Wave + 1
	if !game.IsBossWave(nextWave) {
		errorJSON(w, http.StatusConflict, "no boss encounter for this wave")
		return
	}

	// Find the boss encounter session
	session := s.sessionMgr.FindPlayerCampaignSession(p.ID)
	if session == nil {
		errorJSON(w, http.StatusNotFound, "no active boss encounter session")
		return
	}

	// Check if all encounters are resolved
	if !session.EncountersResolved() {
		errorJSON(w, http.StatusConflict, "boss encounter not resolved — eliminate all hostiles first")
		return
	}

	// Mark the wave as completed — advance survival state
	_, err = s.pool.Exec(r.Context(),
		`UPDATE survival_runs SET wave = $2, best_wave = GREATEST(best_wave, $2), updated_at = now()
		 WHERE player_id = $1`, p.ID, nextWave)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Award bonus XP for boss kill
	bossWave := game.GetSurvivalBossWave(nextWave)
	bossXP := 100
	if bossWave != nil {
		bossXP = int(float64(100+nextWave*10) * bossWave.DifficultyMult)
	}
	newLevel, newXP := game.ApplyXP(p.Level, p.XP, bossXP)
	if err := s.awardXP(r, p.ID, newLevel, newXP, "boss_kill", bossXP); err == nil {
		// Best-effort — XP award not critical for the result
	}

	// Award bonus coins/diamonds for boss kill and push wallet update
	bossCoins := int64(200 + nextWave*25)
	bossDiamonds := int64(3 + nextWave/5)
	_ = game.AddCoins(r.Context(), s.pool, p.ID, bossCoins)
	if bossDiamonds > 0 {
		_ = game.AddDiamonds(r.Context(), s.pool, p.ID, bossDiamonds)
	}
	s.pushWalletUpdate(r.Context(), p.ID, "survival_wave", bossCoins, bossDiamonds)

	writeJSON(w, http.StatusOK, map[string]any{
		"wave":             nextWave,
		"survived":         true,
		"boss_killed":      true,
		"xp_awarded":       bossXP,
		"coins_awarded":    bossCoins,
		"diamonds_awarded": bossDiamonds,
		"player":           map[string]any{"level": newLevel, "xp": newXP},
	})
}

// ─── Boss Encounter Helpers ──────────────────────────────────────────

// spawnSurvivalBossEncounter creates a game session and spawns the boss encounter.
func (s *Server) spawnSurvivalBossEncounter(p *Player, wave int) *game.SurvivalBossStatus {
	bossWave := game.GetSurvivalBossWave(wave)
	if bossWave == nil {
		return nil
	}

	// Check level requirement
	if p.Level < bossWave.MinLevel {
		return &game.SurvivalBossStatus{
			Active:          false,
			Wave:            wave,
			WarningTitle:    "LEVEL TOO LOW",
			WarningSub:      "Reach level " + string(rune('0'+bossWave.MinLevel)) + " to attempt this boss wave",
			EncounterPreset: bossWave.EncounterPreset,
		}
	}

	// Create a PvE session for this boss encounter
	session := s.sessionMgr.FindPlayerCampaignSession(p.ID)
	if session != nil {
		// Check if existing session still has unresolved encounters
		if !session.EncountersResolved() {
			// Return existing state
			encStates := session.GetEncounterStates()
			var encID int64
			var encPreset string
			for _, enc := range encStates {
				encID = enc.ID
				encPreset = bossWave.EncounterPreset
				break
			}

			return &game.SurvivalBossStatus{
				Active:          true,
				Wave:            wave,
				SessionID:       session.ID,
				EncounterID:     encID,
				EncounterPreset: encPreset,
				WarningTitle:    bossWave.WarningTitle,
				WarningSub:      bossWave.WarningSubtitle,
				BossLabel:       bossWave.BossLabel,
				Resolved:        false,
			}
		}
	}

	// Create fresh session
	session = s.sessionMgr.CreateSession(game.SessionPVE, "dust", 4, 2)
	if session == nil {
		return nil
	}

	_ = s.sessionMgr.JoinSession(session.ID, p.ID, p.Username)
	_ = s.sessionMgr.StartSession(session.ID)

	enc, err := s.bm.SpawnEncounter(session, bossWave.EncounterPreset)
	if err != nil {
		return nil
	}

	// Set phase dialogue for HUD warnings
	enc.PhaseDialogue = map[string]string{
		"sighting": bossWave.WarningSubtitle,
		"alarm":    bossWave.WarningTitle + " — " + bossWave.WarningSubtitle,
		"combat":   "🔴 " + bossWave.WarningTitle + "  •  " + bossWave.BossLabel,
		"resolved": "✅ " + bossWave.BossLabel + " NEUTRALIZED",
	}

	return &game.SurvivalBossStatus{
		Active:           true,
		Wave:             wave,
		SessionID:        session.ID,
		EncounterID:      enc.ID,
		EncounterPreset:  bossWave.EncounterPreset,
		WarningTitle:     bossWave.WarningTitle,
		WarningSub:       bossWave.WarningSubtitle,
		BossLabel:        bossWave.BossLabel,
		DifficultyMult:   bossWave.DifficultyMult,
		Resolved:         false,
	}
}

// checkSurvivalBossEncounter returns the current boss encounter status for a player.
func (s *Server) checkSurvivalBossEncounter(p *Player, wave int) *game.SurvivalBossStatus {
	if !game.IsBossWave(wave) {
		return nil
	}

	bossWave := game.GetSurvivalBossWave(wave)
	if bossWave == nil {
		return nil
	}

	session := s.sessionMgr.FindPlayerCampaignSession(p.ID)
	if session == nil {
		return &game.SurvivalBossStatus{
			Active:          false,
			Wave:            wave,
			WarningTitle:    bossWave.WarningTitle,
			WarningSub:      "Upcoming at wave " + string(rune('0'+wave)),
			EncounterPreset: bossWave.EncounterPreset,
		}
	}

	resolved := session.EncountersResolved()
	var encID int64
	encStates := session.GetEncounterStates()
	for _, enc := range encStates {
		encID = enc.ID
		break
	}

	return &game.SurvivalBossStatus{
		Active:           !resolved,
		Wave:             wave,
		SessionID:        session.ID,
		EncounterID:      encID,
		EncounterPreset:  bossWave.EncounterPreset,
		WarningTitle:     bossWave.WarningTitle,
		WarningSub:       bossWave.WarningSubtitle,
		BossLabel:        bossWave.BossLabel,
		Resolved:         resolved,
	}
}

func survivalView(st game.SurvivalState) map[string]any {
	return map[string]any{
		"active":    st.Active,
		"wave":      st.Wave,
		"loadout":   st.Loadout,
		"best_wave": st.BestWave,
	}
}
