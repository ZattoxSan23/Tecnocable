package com.tecnocable.go.presentation.screens.login

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.usecase.LoginUseCase
import com.tecnocable.go.domain.model.DeviceAuthorization
import com.tecnocable.go.domain.model.DeviceAuthorizationStatus
import com.tecnocable.go.domain.repository.DeviceAuthorizationRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

sealed interface LoginUiState {
    data object Idle : LoginUiState
    data object Loading : LoginUiState
    data object InvalidCredentials : LoginUiState
    data object ServiceSuspended : LoginUiState
    data object ServiceCancelled : LoginUiState
    data object ServiceExpired : LoginUiState
    data object ServiceInactive : LoginUiState
    data object NetworkError : LoginUiState
}

sealed interface DeviceLoginUiState {
    data object Loading : DeviceLoginUiState
    data class Awaiting(
        val authorization: DeviceAuthorization,
        val secondsRemaining: Long,
        val connectionInterrupted: Boolean = false,
    ) : DeviceLoginUiState
    data object Expired : DeviceLoginUiState
    data object Unavailable : DeviceLoginUiState
}

@HiltViewModel
class LoginViewModel @Inject constructor(
    private val loginUseCase: LoginUseCase,
    private val deviceAuthorizationRepository: DeviceAuthorizationRepository? = null,
) : ViewModel() {
    private val _uiState = MutableStateFlow<LoginUiState>(LoginUiState.Idle)
    val uiState = _uiState.asStateFlow()

    private val _pendingNavigation = MutableStateFlow(false)
    val pendingNavigation = _pendingNavigation.asStateFlow()

    private val _deviceLoginState = MutableStateFlow<DeviceLoginUiState>(DeviceLoginUiState.Loading)
    val deviceLoginState = _deviceLoginState.asStateFlow()
    private var deviceLoginJob: Job? = null

    fun startDeviceLogin() {
        if (deviceLoginJob?.isActive == true) return
        val repository = deviceAuthorizationRepository ?: run {
            _deviceLoginState.value = DeviceLoginUiState.Unavailable
            return
        }
        deviceLoginJob = viewModelScope.launch {
            when (val result = repository.begin("Android TV")) {
                is AppResult.Failure -> _deviceLoginState.value = DeviceLoginUiState.Unavailable
                is AppResult.Success -> pollDeviceAuthorization(repository, result.value)
            }
        }
    }

    fun retryDeviceLogin() {
        deviceLoginJob?.cancel()
        deviceLoginJob = null
        _deviceLoginState.value = DeviceLoginUiState.Loading
        startDeviceLogin()
    }

    fun stopDeviceLogin() {
        deviceLoginJob?.cancel()
        deviceLoginJob = null
    }

    private suspend fun pollDeviceAuthorization(
        repository: DeviceAuthorizationRepository,
        authorization: DeviceAuthorization,
    ) {
        var remaining = authorization.expiresInSeconds
        _deviceLoginState.value = DeviceLoginUiState.Awaiting(authorization, remaining)
        while (remaining > 0 && !_pendingNavigation.value) {
            delay(authorization.intervalSeconds.coerceAtLeast(1) * 1_000)
            remaining = (remaining - authorization.intervalSeconds.coerceAtLeast(1)).coerceAtLeast(0)
            when (val status = repository.exchange(authorization.deviceCode)) {
                DeviceAuthorizationStatus.Pending ->
                    _deviceLoginState.value = DeviceLoginUiState.Awaiting(authorization, remaining)
                is DeviceAuthorizationStatus.Authorized -> {
                    _deviceLoginState.value = DeviceLoginUiState.Awaiting(authorization, remaining)
                    _pendingNavigation.value = true
                    return
                }
                DeviceAuthorizationStatus.Expired -> {
                    _deviceLoginState.value = DeviceLoginUiState.Expired
                    return
                }
                DeviceAuthorizationStatus.Failed ->
                    _deviceLoginState.value = DeviceLoginUiState.Awaiting(authorization, remaining, connectionInterrupted = true)
            }
        }
        if (!_pendingNavigation.value) _deviceLoginState.value = DeviceLoginUiState.Expired
    }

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
                        AppError.ServiceSuspended -> LoginUiState.ServiceSuspended
                        AppError.ServiceCancelled -> LoginUiState.ServiceCancelled
                        AppError.ServiceExpired -> LoginUiState.ServiceExpired
                        AppError.CustomerInactive -> LoginUiState.ServiceInactive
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
