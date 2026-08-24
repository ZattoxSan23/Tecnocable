package com.tecnocable.go.presentation.screens.login

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.usecase.LoginUseCase
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

sealed interface LoginUiState {
    data object Idle : LoginUiState
    data object Loading : LoginUiState
    data object InvalidCredentials : LoginUiState
    data object NetworkError : LoginUiState
}

@HiltViewModel
class LoginViewModel @Inject constructor(
    private val loginUseCase: LoginUseCase,
) : ViewModel() {
    private val _uiState = MutableStateFlow<LoginUiState>(LoginUiState.Idle)
    val uiState = _uiState.asStateFlow()

    private val _pendingNavigation = MutableStateFlow(false)
    val pendingNavigation = _pendingNavigation.asStateFlow()

    fun submit(dni: String, password: String) {
        if (_uiState.value == LoginUiState.Loading || _pendingNavigation.value) return

        _uiState.value = LoginUiState.Loading
        viewModelScope.launch {
            when (val result = loginUseCase(dni, password)) {
                is AppResult.Success -> {
                    _uiState.value = LoginUiState.Idle
                    _pendingNavigation.value = true
                }
                is AppResult.Failure -> {
                    _uiState.value = when (result.error) {
                        AppError.InvalidCredentials,
                        AppError.Unauthorized,
                        -> LoginUiState.InvalidCredentials
                        else -> LoginUiState.NetworkError
                    }
                }
            }
        }
    }

    fun navigationHandled() {
        _pendingNavigation.value = false
    }
}
