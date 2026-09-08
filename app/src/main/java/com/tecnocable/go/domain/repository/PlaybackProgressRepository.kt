package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.PlaybackProgress
import com.tecnocable.go.domain.model.ContentType
import kotlinx.coroutines.flow.Flow

interface PlaybackProgressRepository {
    suspend fun getProgress(profileId: String, contentType: ContentType, contentId: String): AppResult<PlaybackProgress?>
    suspend fun saveProgress(progress: PlaybackProgress): AppResult<Unit>
    suspend fun listProgress(profileId: String): AppResult<List<PlaybackProgress>>
    fun observeProgress(profileId: String): Flow<List<PlaybackProgress>>
}
