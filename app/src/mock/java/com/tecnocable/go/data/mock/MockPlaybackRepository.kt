package com.tecnocable.go.data.mock

import com.tecnocable.go.BuildConfig
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.domain.repository.PlaybackRepository
import java.time.Instant
import javax.inject.Inject

class MockPlaybackRepository @Inject constructor(
    private val parentalRepository: MockParentalRepository,
) : PlaybackRepository {
    override suspend fun requestPlayback(content: PlayableContent, profileId: String): AppResult<PlaybackInfo> {
        val profile = MockData.profileById(profileId) ?: return AppResult.Failure(AppError.Unauthorized)
        val live = content as? PlayableContent.LiveChannel ?: return AppResult.Failure(AppError.ContentUnavailable)
        val channel = MockData.channelById(live.channelId) ?: return AppResult.Failure(AppError.ContentUnavailable)
        if (channel.isAdult && profile.type == ProfileType.KIDS) return AppResult.Failure(AppError.ContentUnavailable)
        if (channel.isAdult && !parentalRepository.hasValidGrant(profileId)) {
            return AppResult.Failure(AppError.ParentalAuthorizationRequired)
        }
        return AppResult.Success(
            PlaybackInfo(
                playbackUrl = BuildConfig.MOCK_HLS_URL,
                expiresAt = Instant.now().plusSeconds(5 * 60L),
                streamType = StreamType.HLS,
            ),
        )
    }
}
