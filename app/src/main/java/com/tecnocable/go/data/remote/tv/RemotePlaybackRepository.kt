package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.domain.model.SubtitleTrack
import com.tecnocable.go.domain.model.VideoPresentation
import com.tecnocable.go.domain.repository.PlaybackRepository
import com.tecnocable.go.domain.repository.ParentalRepository
import java.io.IOException
import java.time.Instant
import javax.inject.Inject
import kotlinx.coroutines.CancellationException

class RemotePlaybackRepository @Inject constructor(
    private val remote: TvRemoteDataSource,
    private val parental: ParentalRepository,
) : PlaybackRepository {
    override suspend fun requestPlayback(content: PlayableContent, profileId: String): AppResult<PlaybackInfo> = apiResult {
        val reference = when (content) {
            is PlayableContent.LiveChannel -> ContentReferenceDto("CHANNEL", content.channelId)
            is PlayableContent.Movie -> ContentReferenceDto("MOVIE", content.movieId)
            is PlayableContent.Episode -> ContentReferenceDto("EPISODE", content.episodeId)
        }
        val result = remote.createPlayback(
            CreatePlaybackDto(
                profileId = profileId,
                content = reference,
                parentalGrant = parental.currentGrantTokenForPlayback(profileId),
            ),
        )
        PlaybackInfo(
            playbackUrl = result.url,
            expiresAt = runCatching { Instant.parse(result.expiresAt) }.getOrNull(),
            streamType = when (result.protocol) { "HLS" -> StreamType.HLS; "MP4" -> StreamType.PROGRESSIVE; "DASH" -> StreamType.DASH; else -> StreamType.UNKNOWN },
            playbackId = result.playbackId,
            heartbeatIntervalSeconds = result.heartbeatIntervalSeconds,
            previewManifestUrl = result.previewThumbnails?.vttUrl,
            previewIntervalSeconds = result.previewThumbnails?.intervalSeconds,
            videoPresentation = result.videoPresentation.toDomain(),
            subtitleTracks = result.subtitleTracks.map { it.toDomain() },
        )
    }

    private fun VideoPresentationDto?.toDomain() = this?.let { presentation ->
        val resolution = presentation.resolution?.takeIf(String::isNotBlank)
        val dynamicRange = presentation.dynamicRange?.takeIf(String::isNotBlank)
        if (resolution == null && dynamicRange == null) null else VideoPresentation(resolution, dynamicRange)
    }

    private fun SubtitleTrackDto.toDomain() = SubtitleTrack(
        id = id,
        label = label,
        language = language,
        url = url,
        mimeType = mimeType,
        isDefault = isDefault,
        isForced = forced,
    )

    override suspend fun heartbeat(playbackId: String): AppResult<Unit> = apiResult { remote.heartbeat(playbackId) }
    override suspend fun release(playbackId: String): AppResult<Unit> = apiResult {
        try { remote.release(playbackId) } catch (error: RemoteApiException) {
            if (error.statusCode != 404) throw error
        }
    }

    private suspend fun <T> apiResult(block: suspend () -> T): AppResult<T> = try {
        AppResult.Success(block())
    } catch (error: CancellationException) {
        throw error
    } catch (error: RemoteApiException) {
        AppResult.Failure(when (error.errorCode) {
            "CONCURRENT_STREAM_LIMIT" -> AppError.ConcurrentStreamLimit
            "PARENTAL_AUTHORIZATION_REQUIRED" -> AppError.ParentalAuthorizationRequired
            "PROFILE_UNLOCK_REQUIRED" -> AppError.ProfileUnlockRequired
            "PLAYBACK_NOT_FOUND" -> AppError.PlaybackNotFound
            "PARENTAL_SETUP_REQUIRED" -> AppError.ParentalSetupRequired
            "CONTENT_UNAVAILABLE", "CONTENT_NOT_FOUND" -> AppError.ContentUnavailable
            "UNAUTHORIZED" -> AppError.Unauthorized
            else -> AppError.PlaybackFailed
        })
    } catch (_: IOException) {
        AppResult.Failure(AppError.NetworkUnavailable)
    } catch (error: Throwable) {
        AppResult.Failure(AppError.Unknown(error))
    }
}
