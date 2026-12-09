package com.tecnocable.go.presentation.screens.account

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

enum class AccountServiceStatus { Active }
enum class AccountDestination { Profiles, ProfileManagement, Login }

sealed interface AccountUiState {
    data object Loading : AccountUiState
    data class Success(
        val accountName: String,
        val planName: String,
        val maxConcurrentStreams: Int,
        val profile: Profile,
        val serviceStatus: AccountServiceStatus,
    ) : AccountUiState
    data object Error : AccountUiState
}

@HiltViewModel
class AccountViewModel @Inject constructor(
    private val authRepository: AuthRepository,
    private val profileRepository: ProfileRepository,
) : ViewModel() {
    private val _uiState = MutableStateFlow<AccountUiState>(AccountUiState.Loading)
    val uiState = _uiState.asStateFlow()

    private val _pendingDestination = MutableStateFlow<AccountDestination?>(null)
    val pendingDestination = _pendingDestination.asStateFlow()

    init {
        load()
    }

    fun openProfiles() {
        _pendingDestination.value = AccountDestination.Profiles
    }

    fun openProfileManagement() {
        _pendingDestination.value = AccountDestination.ProfileManagement
    }

    fun logout() {
        viewModelScope.launch {
            when (authRepository.logout()) {
                is AppResult.Success -> _pendingDestination.value = AccountDestination.Login
                is AppResult.Failure -> _uiState.value = AccountUiState.Error
            }
        }
    }

    fun navigationHandled() {
        _pendingDestination.value = null
    }

    fun retry() = load()

    private fun load() {
        _uiState.value = AccountUiState.Loading
        viewModelScope.launch {
            val session = authRepository.observeSession().first()
                ?: return@launch publishError()
            val profile = (profileRepository.getActiveProfile() as? AppResult.Success)?.value
                ?: return@launch publishError()
            _uiState.value = AccountUiState.Success(
                accountName = session.user.displayName,
                planName = session.user.plan.name,
                maxConcurrentStreams = session.user.plan.maxConcurrentStreams,
                profile = profile,
                serviceStatus = AccountServiceStatus.Active,
            )
        }
    }

    private fun publishError() {
        _uiState.value = AccountUiState.Error
    }
}
