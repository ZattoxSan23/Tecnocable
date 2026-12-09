package com.tecnocable.go.domain.usecase

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.repository.PlaybackRepository

class RequestPlaybackUseCase(private val playbackRepository: PlaybackRepository) {
    suspend fun execute(content: PlayableContent, profileId: String): AppResult<PlaybackInfo> =
        playbackRepository.requestPlayback(content, profileId)

    suspend operator fun invoke(content: PlayableContent, profileId: String): AppResult<PlaybackInfo> =
        execute(content, profileId)

    suspend fun heartbeat(playbackId: String) = playbackRepository.heartbeat(playbackId)

    suspend fun release(playbackId: String) = playbackRepository.release(playbackId)
}
