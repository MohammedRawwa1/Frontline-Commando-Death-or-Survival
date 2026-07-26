package com.frontline.commando.ui.hub

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import com.frontline.commando.api.ApiClient
import com.frontline.commando.api.PlayerResponse
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class HubUiState(
    val player: PlayerResponse? = null,
    val isLoading: Boolean = true,
    val error: String? = null,
    val matchmakingStatus: String? = null,
    val progressResult: String? = null,
    val xpClaim: Int = 400,
)

class HubViewModel(private val api: ApiClient) : ViewModel() {

    private val _uiState = MutableStateFlow(HubUiState())
    val uiState: StateFlow<HubUiState> = _uiState.asStateFlow()

    init {
        loadProfile()
    }

    fun loadProfile() {
        viewModelScope.launch {
            _uiState.value = _uiState.value.copy(isLoading = true, error = null)
            try {
                val player = api.me()
                _uiState.value = _uiState.value.copy(player = player, isLoading = false)
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    isLoading = false,
                    error = e.message ?: "Failed to sync profile",
                )
            }
        }
    }

    fun updateXpClaim(value: Int) {
        _uiState.value = _uiState.value.copy(xpClaim = value)
    }

    fun reportMission() {
        viewModelScope.launch {
            try {
                val result = api.submitProgression("mission_complete", _uiState.value.xpClaim)
                _uiState.value = _uiState.value.copy(
                    progressResult = if (result.accepted) {
                        "Mission complete: +${result.xpAwarded} XP (LVL ${result.newLevel})"
                    } else {
                        "Command rejected: ${result.reason ?: "suspicious report"}"
                    },
                )
                loadProfile() // refresh
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    progressResult = "Error: ${e.message}"
                )
            }
        }
    }

    fun joinMatchmaking() {
        viewModelScope.launch {
            try {
                val result = api.joinMatchmaking()
                _uiState.value = _uiState.value.copy(
                    matchmakingStatus = if (result.status == "matched") {
                        "Contact! Matched vs #${result.opponentId}"
                    } else {
                        "Scanning for hostiles... queued"
                    },
                )
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    matchmakingStatus = "Error: ${e.message}"
                )
            }
        }
    }

    fun logout() {
        api.logout()
    }

    class Factory(private val api: ApiClient) : ViewModelProvider.Factory {
        @Suppress("UNCHECKED_CAST")
        override fun <T : ViewModel> create(modelClass: Class<T>): T = HubViewModel(api) as T
    }
}
