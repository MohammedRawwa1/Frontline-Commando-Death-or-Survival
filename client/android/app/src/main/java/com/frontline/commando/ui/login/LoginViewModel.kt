package com.frontline.commando.ui.login

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import com.frontline.commando.api.ApiClient
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class LoginUiState(
    val username: String = "",
    val password: String = "",
    val faction: String = "unaligned",
    val isLoading: Boolean = false,
    val error: String? = null,
    val isLoggedIn: Boolean = false,
)

class LoginViewModel(private val api: ApiClient) : ViewModel() {

    private val _uiState = MutableStateFlow(LoginUiState())
    val uiState: StateFlow<LoginUiState> = _uiState.asStateFlow()

    fun updateUsername(value: String) {
        _uiState.value = _uiState.value.copy(username = value, error = null)
    }

    fun updatePassword(value: String) {
        _uiState.value = _uiState.value.copy(password = value, error = null)
    }

    fun updateFaction(value: String) {
        _uiState.value = _uiState.value.copy(faction = value)
    }

    fun login() {
        val s = _uiState.value
        if (s.username.length < 3) {
            _uiState.value = s.copy(error = "Callsign must be 3+ characters")
            return
        }
        if (s.password.length < 12) {
            _uiState.value = s.copy(error = "Passphrase must be 12+ characters")
            return
        }

        viewModelScope.launch {
            _uiState.value = _uiState.value.copy(isLoading = true, error = null)
            try {
                api.login(s.username, s.password)
                _uiState.value = _uiState.value.copy(isLoading = false, isLoggedIn = true)
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    isLoading = false,
                    error = e.message ?: "Connection failed"
                )
            }
        }
    }

    fun register() {
        val s = _uiState.value
        if (s.username.length < 3) {
            _uiState.value = s.copy(error = "Callsign must be 3+ characters")
            return
        }
        if (s.password.length < 12) {
            _uiState.value = s.copy(error = "Passphrase must be 12+ characters")
            return
        }

        viewModelScope.launch {
            _uiState.value = _uiState.value.copy(isLoading = true, error = null)
            try {
                api.register(s.username, s.password, s.faction)
                // Auto-login after successful registration
                api.login(s.username, s.password)
                _uiState.value = _uiState.value.copy(isLoading = false, isLoggedIn = true)
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    isLoading = false,
                    error = e.message ?: "Enlistment failed"
                )
            }
        }
    }

    class Factory(private val api: ApiClient) : ViewModelProvider.Factory {
        @Suppress("UNCHECKED_CAST")
        override fun <T : ViewModel> create(modelClass: Class<T>): T = LoginViewModel(api) as T
    }
}
