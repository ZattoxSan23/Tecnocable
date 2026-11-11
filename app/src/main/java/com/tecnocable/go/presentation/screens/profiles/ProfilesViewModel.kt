package com.tecnocable.go.presentation.screens.profiles

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

sealed interface ProfilesUiState {
    data object Loading : ProfilesUiState
    data class Success(
        val accountName: String,
        val profiles: List<Profile>,
        val selectedProfileId: String,
        val selectingProfileId: String? = null,
        val pendingPinProfileId: String? = null,
        val pinError: String? = null,
    ) : ProfilesUiState
    data object Error : ProfilesUiState
}

@HiltViewModel
class ProfilesViewModel @Inject constructor(
    private val authRepository: AuthRepository,
    private val profileRepository: ProfileRepository,
) : ViewModel() {
    private val _uiState = MutableStateFlow<ProfilesUiState>(ProfilesUiState.Loading)
    val uiState = _uiState.asStateFlow()

    private val _pendingHome = MutableStateFlow(false)
    val pendingHome = _pendingHome.asStateFlow()
    private var selectionJob: Job? = null

    init {
        load()
    }

    fun selectProfile(profileId: String) {
        val state = _uiState.value as? ProfilesUiState.Success ?: return
        if (selectionJob?.isActive == true || state.profiles.none { it.id == profileId }) return
        if (state.profiles.first { it.id == profileId }.hasProfilePin) {
            _uiState.value = state.copy(pendingPinProfileId = profileId, pinError = null)
            return
        }
        activateProfile(profileId)
    }

    fun submitProfilePin(pin: String) {
        val state = _uiState.value as? ProfilesUiState.Success ?: return
        val profileId = state.pendingPinProfileId ?: return
        if (selectionJob?.isActive == true) return
        if (pin.length != 4 || !pin.all(Char::isDigit)) {
            _uiState.value = state.copy(pinError = "Ingresa cuatro dígitos")
            return
        }
        selectionJob = viewModelScope.launch {
            when (profileRepository.unlockProfile(profileId, pin)) {
                is AppResult.Success -> {
                    _uiState.value = state.copy(pendingPinProfileId = null, pinError = null)
                    activateProfile(profileId)
                }
                is AppResult.Failure -> _uiState.value = state.copy(pinError = "PIN incorrecto o acceso no disponible")
            }
        }
    }

    fun cancelProfilePin() {
        val state = _uiState.value as? ProfilesUiState.Success ?: return
        _uiState.value = state.copy(pendingPinProfileId = null, pinError = null)
    }

    private fun activateProfile(profileId: String) {
        val state = _uiState.value as? ProfilesUiState.Success ?: return
        _uiState.value = state.copy(selectingProfileId = profileId)
        selectionJob = viewModelScope.launch {
            when (profileRepository.setActiveProfile(profileId)) {
                is AppResult.Success -> {
                    _uiState.value = state.copy(selectedProfileId = profileId, selectingProfileId = null)
                    _pendingHome.value = true
                }
                is AppResult.Failure -> _uiState.value = ProfilesUiState.Error
            }
        }
    }

    fun navigationHandled() {
        _pendingHome.value = false
    }

    fun retry() = load()

    private fun load() {
        _uiState.value = ProfilesUiState.Loading
        viewModelScope.launch {
            val session = authRepository.observeSession().first()
                ?: return@launch publishError()
            val profiles = (profileRepository.getProfiles() as? AppResult.Success)?.value
                ?: return@launch publishError()
            _uiState.value = ProfilesUiState.Success(
                accountName = session.user.displayName,
                profiles = profiles,
                selectedProfileId = session.activeProfileId,
            )
        }
    }

    private fun publishError() {
        _uiState.value = ProfilesUiState.Error
    }
}
