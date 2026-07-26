package com.frontline.commando.api

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

// ─── Auth ─────────────────────────────────────────────────────────────

@Serializable
data class RegisterRequest(
    val username: String,
    val password: String,
    val faction: String = "unaligned"
)

@Serializable
data class TokenResponse(
    @SerialName("access_token") val accessToken: String,
    @SerialName("token_type") val tokenType: String
)

// ─── Player ───────────────────────────────────────────────────────────

@Serializable
data class PlayerResponse(
    val id: Long,
    val username: String,
    val faction: String,
    val level: Int,
    val xp: Int,
    @SerialName("two_factor_enabled") val twoFactorEnabled: Boolean = false
)

// ─── Progression ──────────────────────────────────────────────────────

@Serializable
data class ProgressionRequest(
    @SerialName("event_type") val eventType: String,
    @SerialName("xp_claimed") val xpClaimed: Int
)

@Serializable
data class ProgressionResponse(
    val accepted: Boolean,
    @SerialName("xp_awarded") val xpAwarded: Int = 0,
    @SerialName("new_level") val newLevel: Int = 1,
    @SerialName("new_xp") val newXp: Int = 0,
    val reason: String? = null
)

// ─── Matchmaking ─────────────────────────────────────────────────────

@Serializable
data class MatchmakingResponse(
    val status: String,
    @SerialName("opponent_id") val opponentId: Long? = null,
    @SerialName("match_id") val matchId: String? = null
)

// ─── Story / Campaign ────────────────────────────────────────────────

@Serializable
data class StoryChoiceRequest(
    @SerialName("choice_id") val choiceId: String
)

@Serializable
data class StoryRestartRequest(
    val difficulty: String = "regular"
)

@Serializable
data class StoryStateResponse(
    val act: String = "",
    val title: String = "",
    val briefing: String = "",
    @SerialName("timed_ms") val timedMs: Int = 0,
    val choices: List<StoryChoice> = emptyList(),
    val squad: List<String> = emptyList(),
    val reputation: Int = 0,
    val intel: Int = 0,
    @SerialName("intel_total") val intelTotal: Int = 3,
    val difficulty: String = "regular",
    val ended: Boolean = false,
    val ending: String = ""
)

@Serializable
data class StoryChoice(
    val id: String,
    val label: String,
    val locked: Boolean = false,
    @SerialName("min_level") val minLevel: Int = 1
)

@Serializable
data class StoryChoiceResponse(
    val events: List<String> = emptyList(),
    @SerialName("xp_awarded") val xpAwarded: Int = 0,
    @SerialName("timed_out") val timedOut: Boolean = false,
    val state: StoryStateResponse = StoryStateResponse(),
    val player: PlayerSnapshot? = null
)

@Serializable
data class PlayerSnapshot(
    val level: Int,
    val xp: Int
)

// ─── Survival / Spec Ops ────────────────────────────────────────────

@Serializable
data class SurvivalStartRequest(
    val loadout: String = "assault"
)

@Serializable
data class SurvivalStateResponse(
    val active: Boolean = false,
    val wave: Int = 0,
    val loadout: String = "assault",
    @SerialName("best_wave") val bestWave: Int = 0
)

@Serializable
data class SurvivalWaveResponse(
    val wave: Int = 0,
    val survived: Boolean = false,
    val threat: Int = 0,
    val power: Int = 0,
    @SerialName("xp_awarded") val xpAwarded: Int = 0,
    @SerialName("best_wave") val bestWave: Int = 0,
    val player: PlayerSnapshot? = null
)

// ─── Generic ─────────────────────────────────────────────────────────

@Serializable
data class HealthResponse(
    val status: String,
    val service: String
)

@Serializable
data class ApiError(
    val detail: String = "request failed"
)
