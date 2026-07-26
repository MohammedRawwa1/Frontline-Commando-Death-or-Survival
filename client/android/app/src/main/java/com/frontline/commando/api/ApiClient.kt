package com.frontline.commando.api

import android.content.Context
import com.frontline.commando.auth.TokenStore
import io.ktor.client.*
import io.ktor.client.call.*
import io.ktor.client.engine.cio.*
import io.ktor.client.plugins.*
import io.ktor.client.plugins.contentnegotiation.*
import io.ktor.client.plugins.logging.*
import io.ktor.client.request.*
import io.ktor.client.statement.*
import io.ktor.http.*
import io.ktor.serialization.kotlinx.json.*
import kotlinx.serialization.json.Json

/**
 * Coroutine-based API client using Ktor.
 * All methods are suspend functions — call from ViewModel coroutines.
 * Tokens persist via EncryptedSharedPreferences and are attached to
 * each request via the auth() helper (never stored in the client config).
 */
class ApiClient(context: Context, private val baseUrl: String = BuildConfigApi.BASE_URL) {

    private val tokenStore = TokenStore(context)
    private val json = Json {
        ignoreUnknownKeys = true
        isLenient = true
        coerceInputValues = true
    }

    private val client = HttpClient(CIO) {
        install(ContentNegotiation) {
            json(this@ApiClient.json)
        }
        install(Logging) {
            logger = Logger.DEFAULT
            level = LogLevel.HEADERS
        }
        install(HttpTimeout) {
            requestTimeoutMillis = 15_000
            connectTimeoutMillis = 10_000
            socketTimeoutMillis = 15_000
        }
        defaultRequest {
            url(baseUrl)
            contentType(ContentType.Application.Json)
        }
    }

    /** Attach the bearer token from secure storage, if available. */
    private fun HttpRequestBuilder.auth() {
        tokenStore.load()?.let { header(HttpHeaders.Authorization, "Bearer $it") }
    }

    /**
     * Called after successful login to persist the token.
     * Each subsequent request reads it from TokenStore via auth().
     */
    private fun onTokenReceived(token: String) {
        tokenStore.save(token)
    }

    // ─── Auth ──────────────────────────────────────────────────────────

    suspend fun healtheck(): HealthResponse = client.get("/health").body()

    suspend fun register(username: String, password: String, faction: String = "unaligned"): PlayerResponse {
        val res = client.post("/auth/register") {
            setBody(RegisterRequest(username, password, faction))
        }
        return res.body()
    }

    suspend fun login(username: String, password: String): TokenResponse {
        val res = client.post("/auth/token") {
            contentType(ContentType.Application.FormUrlEncoded)
            setBody(listOf("username" to username, "password" to password))
        }
        val tokenRes: TokenResponse = res.body()
        onTokenReceived(tokenRes.accessToken)
        return tokenRes
    }

    fun logout() {
        tokenStore.clear()
    }

    fun isLoggedIn(): Boolean = tokenStore.load() != null

    // ─── Player ────────────────────────────────────────────────────────

    suspend fun me(): PlayerResponse = client.get("/players/me") { auth() }.body()

    // ─── Progression ───────────────────────────────────────────────────

    suspend fun submitProgression(eventType: String, xpClaimed: Int): ProgressionResponse {
        val res = client.post("/progression/events") {
            auth()
            setBody(ProgressionRequest(eventType, xpClaimed))
        }
        return res.body()
    }

    // ─── Matchmaking ───────────────────────────────────────────────────

    suspend fun joinMatchmaking(): MatchmakingResponse {
        val res = client.post("/matchmaking/queue") {
            auth()
            setBody(emptyMap<String, String>())
        }
        return res.body()
    }

    suspend fun matchmakingStatus(): MatchmakingResponse =
        client.get("/matchmaking/status") { auth() }.body()

    // ─── Story / Campaign ──────────────────────────────────────────────

    suspend fun storyState(): StoryStateResponse =
        client.get("/story/state") { auth() }.body()

    suspend fun storyChoose(choiceId: String): StoryChoiceResponse {
        val res = client.post("/story/choice") {
            auth()
            setBody(StoryChoiceRequest(choiceId))
        }
        return res.body()
    }

    suspend fun storyRestart(difficulty: String = "regular"): StoryStateResponse {
        val res = client.post("/story/restart") {
            auth()
            setBody(StoryRestartRequest(difficulty))
        }
        return res.body()
    }

    // ─── Survival / Spec Ops ───────────────────────────────────────────

    suspend fun survivalState(): SurvivalStateResponse =
        client.get("/survival/state") { auth() }.body()

    suspend fun survivalStart(loadout: String = "assault"): SurvivalStateResponse {
        val res = client.post("/survival/start") {
            auth()
            setBody(SurvivalStartRequest(loadout))
        }
        return res.body()
    }

    suspend fun survivalWave(): SurvivalWaveResponse {
        val res = client.post("/survival/wave") {
            auth()
            setBody(emptyMap<String, String>())
        }
        return res.body()
    }

    fun close() = client.close()
}

/** API endpoint per build flavor; overridden via BuildConfig in CI. */
object BuildConfigApi {
    const val BASE_URL = "http://10.0.2.2:8080" // Android emulator → host
}
