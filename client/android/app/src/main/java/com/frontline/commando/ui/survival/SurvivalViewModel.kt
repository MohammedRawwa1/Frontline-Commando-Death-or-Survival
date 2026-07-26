package com.frontline.commando.ui.survival

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import com.frontline.commando.api.ApiClient
import com.frontline.commando.api.SurvivalStateResponse
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class SurvivalUiState(
    val state: SurvivalStateResponse? = null,
    val events: List<SurvivalEvent> = emptyList(),
    val selectedLoadout: String = "assault",
    val isLoading: Boolean = false,
    val error: String? = null,
)

data class SurvivalEvent(
    val text: String,
    val isGood: Boolean,
)

class SurvivalViewModel(private val api: ApiClient) : ViewModel() {

    private val _uiState = MutableStateFlow(SurvivalUiState())
    val uiState: StateFlow<SurvivalUiState> = _uiState.asStateFlow()

    init {
        loadState()
    }

    fun loadState() {
        viewModelScope.launch {
            _uiState.value = _uiState.value.copy(isLoading = true, error = null)
            try {
                val state = api.survivalState()
                _uiState.value = _uiState.value.copy(
                    state = state,
                    isLoading = false,
                    selectedLoadout = state.loadout,
                )
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    isLoading = false,
                    error = e.message ?: "Signal lost",
                )
            }
        }
    }

    fun updateLoadout(loadout: String) {
        _uiState.value = _uiState.value.copy(selectedLoadout = loadout)
    }

    fun startRun() {
        viewModelScope.launch {
            _uiState.value = _uiState.value.copy(isLoading = true, error = null)
            try {
                val state = api.survivalStart(_uiState.value.selectedLoadout)
                _uiState.value = _uiState.value.copy(
                    state = state,
                    isLoading = false,
                    events = listOf(
                        SurvivalEvent(
                            text = "RUN STARTED - ${state.loadout.uppercase()} LOADOUT",
                            isGood = true,
                        )
                    ),
                )
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    isLoading = false,
                    error = e.message ?: "Failed to start run",
                )
            }
        }
    }

    fun nextWave() {
        viewModelScope.launch {
            _uiState.value = _uiState.value.copy(isLoading = true, error = null)
            try {
                val result = api.survivalWave()
                val newEvent = if (result.survived) {
                    SurvivalEvent(
                        text = "WAVE ${result.wave} HELD - power ${result.power} vs threat ${result.threat} (+${result.xpAwarded} XP)",
                        isGood = true,
                    )
                } else {
                    SurvivalEvent(
                        text = "WAVE ${result.wave} OVERRAN - power ${result.power} vs threat ${result.threat}",
                        isGood = false,
                    )
                }
                val runEndEvent = if (!result.survived) {
                    listOf(
                        SurvivalEvent(
                            text = "RUN OVER - BEST WAVE: ${result.bestWave}",
                            isGood = false,
                        )
                    )
                } else emptyList()

                _uiState.value = _uiState.value.copy(
                    state = SurvivalStateResponse(
                        active = result.survived,
                        wave = result.wave,
                        loadout = _uiState.value.selectedLoadout,
                        bestWave = result.bestWave,
                    ),
                    isLoading = false,
                    events = runEndEvent + listOf(newEvent) + _uiState.value.events,
                )
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    isLoading = false,
                    error = e.message ?: "Wave failed",
                )
            }
        }
    }

    class Factory(private val api: ApiClient) : ViewModelProvider.Factory {
        @Suppress("UNCHECKED_CAST")
        override fun <T : ViewModel> create(modelClass: Class<T>): T = SurvivalViewModel(api) as T
    }
}
