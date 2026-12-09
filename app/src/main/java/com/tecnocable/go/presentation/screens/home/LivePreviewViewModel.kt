package com.tecnocable.go.presentation.screens.home

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.PlaybackRepository
import com.tecnocable.go.domain.model.Channel
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch

@HiltViewModel
class LivePreviewViewModel @Inject constructor(
    authRepository: AuthRepository,
    playbackRepository: PlaybackRepository,
) : ViewModel() {
    private val controller = LivePreviewController(playbackRepository, viewModelScope)
    val active = controller.active
    val issue = controller.issue
    private var profileId: String? = null

    init {
        viewModelScope.launch {
            authRepository.observeSession().map { it?.activeProfileId }.distinctUntilChanged().collect { nextId ->
                controller.stop()
                profileId = nextId
            }
        }
    }

    fun onFocusChanged(content: HomeContentItem.Live, focused: Boolean) {
        if (!focused) {
            controller.clearFocus(content.id)
            return
        }
        val id = profileId ?: return
        if (!canPreviewLiveChannel(content.channel)) return
        controller.focus(id, content.id)
    }

    fun stopAsync() {
        viewModelScope.launch { controller.stop() }
    }

    fun onPlayerError() = controller.playbackFailed()

    suspend fun stopBeforeNavigation(): Boolean = controller.stop()
}

internal fun canPreviewLiveChannel(channel: Channel): Boolean =
    !channel.isAdult && !channel.isLocked && !channel.requiresAdultPin
