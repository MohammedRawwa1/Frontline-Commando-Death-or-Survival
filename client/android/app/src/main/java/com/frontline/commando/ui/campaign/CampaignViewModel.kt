package com.frontline.commando.ui.campaign

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import com.frontline.commando.api.ApiClient
import com.frontline.commando.api.StoryChoiceResponse
import com.frontline.commando.api.StoryStateResponse
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class CampaignUiState(
    val story: StoryStateResponse? = null,
    val events: List<EventItem> = emptyList(),
    val isChoosing: Boolean = false,
    val error: String? = null,
    val choiceResult: StoryChoiceResponse? = null,
)

data class EventItem(
    val text: String,
    val isGain: Boolean,
    val timestamp: Long = System.currentTimeMillis(),
)

class CampaignViewModel(private val api: ApiClient) : ViewModel() {

    private val _uiState = MutableStateFlow(CampaignUiState())
    val uiState: StateFlow<CampaignUiState> = _uiState.asStateFlow()

    init {
        loadStory()
    }

    fun loadStory() {
        viewModelScope.launch {
            _uiState.value = _uiState.value.copy(error = null)
            try {
                val state = api.storyState()
                _uiState.value = _uiState.value.copy(story = state, events = emptyList())
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(error = e.message ?: "Signal lost")
            }
        }
    }

    fun choose(choiceId: String) {
        viewModelScope.launch {
            _uiState.value = _uiState.value.copy(isChoosing = true, error = null)
            try {
                val result = api.storyChoose(choiceId)
                val newEvents = result.events.map { EventItem(text = it, isGain = false) } +
                    if (result.xpAwarded > 0) listOf(
                        EventItem(text = "+${result.xpAwarded} XP", isGain = true)
                    ) else emptyList()

                _uiState.value = _uiState.value.copy(
                    isChoosing = false,
                    story = result.state,
                    events = newEvents + _uiState.value.events,
                    choiceResult = result,
                )
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    isChoosing = false,
                    error = e.message ?: "Command rejected",
                )
            }
        }
    }

    fun restart(difficulty: String) {
        viewModelScope.launch {
            _uiState.value = _uiState.value.copy(isChoosing = true, error = null)
            try {
                val state = api.storyRestart(difficulty)
                _uiState.value = _uiState.value.copy(
                    isChoosing = false,
                    story = state,
                    events = listOf(
                        EventItem(
                            text = "NEW CAMPAIGN - $difficulty",
                            isGain = true,
                        )
                    ),
                )
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    isChoosing = false,
                    error = e.message ?: "Failed to restart",
                )
            }
        }
    }

    class Factory(private val api: ApiClient) : ViewModelProvider.Factory {
        @Suppress("UNCHECKED_CAST")
        override fun <T : ViewModel> create(modelClass: Class<T>): T = CampaignViewModel(api) as T
    }
}
