// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — NEW FEATURES HANDLERS
// Zombie Survival + Nuclear Weapons + Premium Subscriptions
// ═════════════════════════════════════════════════════════════════════

package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"frontline/server/internal/game"
)

// ═════════════════════════════════════════════════════════════════════
// ZOMBIE SURVIVAL HANDLERS
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleZombieSurvivalState(w http.ResponseWriter, r *http.Request, p *Player) {
	st, err := game.ZombieSurvivalLoad(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load zombie state")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"active":        st.Active,
		"wave":          st.Wave,
		"loadout":       st.Loadout,
		"best_wave":     st.BestWave,
		"total_kills":   st.TotalKills,
		"zombies_killed": st.ZombiesKilled,
		"special_kills": st.SpecialKills,
	})
}

func (s *Server) handleZombieSurvivalStart(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		Loadout string `json:"loadout"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Loadout == "" {
		req.Loadout = "assault"
	}

	st, err := game.ZombieSurvivalStart(r.Context(), s.pool, p.ID, req.Loadout)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"active":        st.Active,
		"wave":          st.Wave,
		"loadout":       st.Loadout,
		"best_wave":     st.BestWave,
		"total_kills":   st.TotalKills,
		"zombies_killed": st.ZombiesKilled,
		"special_kills": st.SpecialKills,
	})
}

func (s *Server) handleZombieSurvivalWave(w http.ResponseWriter, r *http.Request, p *Player) {
	playerLevel := p.Level
	if playerLevel < 1 {
		playerLevel = 1
	}

	st, err := game.ZombieSurvivalLoad(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load zombie state")
		return
	}
	if !st.Active {
		errorJSON(w, http.StatusConflict, "no active zombie run — start one first")
		return
	}

	result, err := game.ZombieSurvivalWave(r.Context(), s.pool, p.ID, playerLevel)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Apply XP rewards
	newLevel, newXP := p.Level, p.XP
	if result.XPAwarded > 0 {
		newLevel, newXP = game.ApplyXP(p.Level, p.XP, result.XPAwarded)
		_ = s.awardXP(r, p.ID, newLevel, newXP, "loot_drop", result.XPAwarded)
	}

	// Build wave composition for client display
	type zombieInfo struct {
		Type    string  `json:"type"`
		Name    string  `json:"name"`
		Health  int     `json:"health"`
		Damage  int     `json:"damage"`
		Speed   float64 `json:"speed"`
		Special string  `json:"special,omitempty"`
	}
	var comp []zombieInfo
	for _, z := range result.WaveComposition {
		def := game.ZombiePresets[z]
		comp = append(comp, zombieInfo{
			Type:    string(def.Type),
			Name:    def.Name,
			Health:  def.Health,
			Damage:  def.Damage,
			Speed:   def.Speed,
			Special: def.Special,
		})
	}

	// Check for mutations
	var activeMutation *game.ZombieMutation
	if result.Wave > 0 {
		mut := game.ApplyZombieMutation(result.Wave)
		if mut != nil {
			activeMutation = mut
		}
	}

	// Award coins and diamonds if survived, push wallet update
	if result.Survived {
		if result.CoinsAwarded > 0 {
			_ = game.AddCoins(r.Context(), s.pool, p.ID, result.CoinsAwarded)
		}
		if result.DiamondsAwarded > 0 {
			_ = game.AddDiamonds(r.Context(), s.pool, p.ID, result.DiamondsAwarded)
		}
		if result.CoinsAwarded > 0 || result.DiamondsAwarded > 0 {
			s.pushWalletUpdate(r.Context(), p.ID, "zombie_wave", result.CoinsAwarded, result.DiamondsAwarded)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"wave":              result.Wave,
		"survived":          result.Survived,
		"zombies_spawned":   result.ZombiesSpawned,
		"zombies_killed":    result.ZombiesKilled,
		"special_killed":    result.SpecialKilled,
		"damage_taken":      result.DamageTaken,
		"xp_awarded":        result.XPAwarded,
		"coins_awarded":     result.CoinsAwarded,
		"diamonds_awarded":  result.DiamondsAwarded,
		"best_wave":         result.BestWave,
		"wave_composition":  comp,
		"mutation":          activeMutation,
		"player":            map[string]any{"level": newLevel, "xp": newXP},
	})
}

func (s *Server) handleZombieGlobalStats(w http.ResponseWriter, r *http.Request, p *Player) {
	stats, err := game.GetZombieGlobalStats(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load zombie stats")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"total_waves":         stats.TotalWaves,
		"total_kills":         stats.TotalKills,
		"total_special_kills":  stats.TotalSpecialKills,
		"best_wave":           stats.BestWave,
		"total_runs":          stats.TotalRuns,
		"total_coins_earned":  stats.TotalCoinsEarned,
		"total_diamonds_earned": stats.TotalDiamondsEarned,
	})
}

func (s *Server) handleZombiePresets(w http.ResponseWriter, _ *http.Request, _ *Player) {
	presets := make([]map[string]any, 0, len(game.ZombiePresets))
	for _, def := range game.ZombiePresets {
		presets = append(presets, map[string]any{
			"type":         string(def.Type),
			"name":         def.Name,
			"health":       def.Health,
			"damage":       def.Damage,
			"speed":        def.Speed,
			"special":      def.Special,
			"spawn_weight": def.SpawnWeight,
			"xp_reward":    def.XPReward,
			"coin_reward":  def.CoinReward,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"zombies": presets,
		"mutations": map[string]any{
			"enabled":  true,
			"min_wave": 5,
			"chance":   "5% base + 1% per wave after wave 5",
			"types":    len(game.ZombieMutations),
		},
	})
}

// ═════════════════════════════════════════════════════════════════════
// NUCLEAR WEAPONS HANDLERS
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleNuclearVariants(w http.ResponseWriter, _ *http.Request, _ *Player) {
	variants := make([]map[string]any, 0)
	for id, v := range game.NukeVariants {
		variants = append(variants, map[string]any{
			"id":                id,
			"name":              v.Name,
			"score_required":    v.ScoreRequired,
			"damage_radius":     v.DamageRadius,
			"base_damage":       v.BaseDamage,
			"radiation_duration": v.RadiationDuration,
			"kill_all_enemies":  v.KillAllEnemies,
			"shake_screen":      v.ShakeScreen,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"variants": variants, "presets": game.KillstreakPresets})
}

func (s *Server) handleRadiationZones(w http.ResponseWriter, r *http.Request, p *Player) {
	// Get session ID from query
	sessionIDStr := r.URL.Query().Get("session_id")
	if sessionIDStr == "" {
		errorJSON(w, http.StatusBadRequest, "session_id required")
		return
	}

	sessionID, err := strconv.ParseInt(sessionIDStr, 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid session_id")
		return
	}

	// Check the player is in this session
	session := s.sessionMgr.GetSession(sessionID)
	if session == nil {
		errorJSON(w, http.StatusNotFound, "session not found")
		return
	}

	// Return active radiation zones from the global radiation manager
	if s.radMgr == nil {
		writeJSON(w, http.StatusOK, map[string]any{"zones": []game.RadiationZone{}})
		return
	}

	zones := s.radMgr.GetActiveZones()
	writeJSON(w, http.StatusOK, map[string]any{"zones": zones})
}

// ═════════════════════════════════════════════════════════════════════
// SUBSCRIPTION HANDLERS
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleSubscriptionStatus(w http.ResponseWriter, r *http.Request, p *Player) {
	status, err := game.GetSubscriptionStatus(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load subscription status")
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (s *Server) handleSubscriptionSubscribe(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		Tier        string `json:"tier"`
		DurationDays int   `json:"duration_days"`
		AutoRenew   bool   `json:"auto_renew"`
		PriceUSD    float64 `json:"price_usd"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	tier := game.SubscriptionTier(req.Tier)
	if _, ok := game.SubscriptionTiers[tier]; !ok || tier == game.SubFree {
		errorJSON(w, http.StatusBadRequest, "invalid subscription tier")
		return
	}

	if req.DurationDays <= 0 {
		req.DurationDays = 30
	}
	if req.PriceUSD <= 0 {
		config := game.SubscriptionTiers[tier]
		req.PriceUSD = config.PriceUSD
	}

	sub, err := game.SubscribePlayer(r.Context(), s.pool, p.ID, tier, req.DurationDays, req.AutoRenew, req.PriceUSD)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sub)
}

func (s *Server) handleSubscriptionCancel(w http.ResponseWriter, r *http.Request, p *Player) {
	if err := game.CancelSubscription(r.Context(), s.pool, p.ID); err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to cancel subscription")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled", "message": "Auto-renew disabled. Subscription active until expiry."})
}

func (s *Server) handleSubscriptionDaily(w http.ResponseWriter, r *http.Request, p *Player) {
	result, err := game.ClaimDailyReward(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to claim daily reward")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleSubscriptionCrate(w http.ResponseWriter, r *http.Request, p *Player) {
	crateID, err := game.ClaimPremiumCrate(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"crate_id": crateID,
		"message":  "Premium crate credited to inventory! Open it from the Crates menu.",
	})
}

func (s *Server) handleSubscriptionTiers(w http.ResponseWriter, _ *http.Request, _ *Player) {
	tiers := make([]game.SubscriptionTierConfig, 0)
	for _, tc := range game.SubscriptionTiers {
		tiers = append(tiers, tc)
	}
	writeJSON(w, http.StatusOK, map[string]any{"tiers": tiers})
}
