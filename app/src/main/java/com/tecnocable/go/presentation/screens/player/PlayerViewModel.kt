package com.tecnocable.go.presentation.screens.player

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.repository.ChannelRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.usecase.RequestPlaybackUseCase
import com.tecnocable.go.presentation.navigation.AppRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

enum class PlayerUiMessage {
    ConcurrentStreamLimit,
    ServiceUnauthorized,
    ParentalAuthorizationRequired,
    ContentUnavailable,
    PlaybackFailed,
}

sealed interface PlayerUiState {
    data object Authorizing : PlayerUiState
    data class Ready(val channel: Channel, val playbackInfo: PlaybackInfo) : PlayerUiState
    data class Denied(val message: PlayerUiMessage) : PlayerUiState
    data class Error(val message: PlayerUiMessage = PlayerUiMessage.PlaybackFailed) : PlayerUiState
}

@HiltViewModel
class PlayerViewModel @Inject constructor(
    savedStateHandle: SavedStateHandle,
    private val profileRepository: ProfileRepository,
    private val channelRepository: ChannelRepository,
    private val requestPlayback: RequestPlaybackUseCase,
) : ViewModel() {
    private val channelId = savedStateHandle.get<String>(AppRoute.Player.CHANNEL_ID)
    private val _uiState = MutableStateFlow<PlayerUiState>(PlayerUiState.Authorizing)
    val uiState = _uiState.asStateFlow()
    private var authorizationJob: Job? = null

    init {
        authorize()
    }

    fun retry() {
        if (_uiState.value == PlayerUiState.Authorizing || authorizationJob?.isActive == true) return
        authorize()
    }

    private fun authorize() {
        val requestedChannelId = channelId?.takeIf(String::isNotBlank)
        if (requestedChannelId == null) {
            _uiState.value = PlayerUiState.Error()
            return
        }
        _uiState.value = PlayerUiState.Authorizing
        authorizationJob = viewModelScope.launch {
            val profile = when (val result = profileRepository.getActiveProfile()) {
                is AppResult.Success -> result.value
                is AppResult.Failure -> return@launch publishFailure(result.error)
            }
            val channel = when (val result = channelRepository.getChannel(profile.id, requestedChannelId)) {
                is AppResult.Success -> result.value
                is AppResult.Failure -> return@launch publishFailure(result.error)
            }
            when (val result = requestPlayback(PlayableContent.LiveChannel(channel.id), profile.id)) {
                is AppResult.Success -> _uiState.value = PlayerUiState.Ready(channel, result.value)
                is AppResult.Failure -> publishFailure(result.error)
            }
        }
    }

    private fun publishFailure(error: AppError) {
        _uiState.value = when (error) {
            AppError.ConcurrentStreamLimit -> PlayerUiState.Denied(PlayerUiMessage.ConcurrentStreamLimit)
            AppError.CustomerInactive,
            AppError.Unauthorized,
            -> PlayerUiState.Denied(PlayerUiMessage.ServiceUnauthorized)
            AppError.ParentalAuthorizationRequired ->
                PlayerUiState.Denied(PlayerUiMessage.ParentalAuthorizationRequired)
            AppError.ContentUnavailable -> PlayerUiState.Denied(PlayerUiMessage.ContentUnavailable)
            else -> PlayerUiState.Error()
        }
    }
}
