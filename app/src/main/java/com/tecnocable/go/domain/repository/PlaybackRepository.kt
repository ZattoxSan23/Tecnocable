package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.PlaybackInfo

interface PlaybackRepository {
    suspend fun requestPlayback(content: PlayableContent, profileId: String): AppResult<PlaybackInfo>

    suspend fun heartbeat(playbackId: String): AppResult<Unit>

    suspend fun release(playbackId: String): AppResult<Unit>
}
