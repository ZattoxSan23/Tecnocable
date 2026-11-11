package com.tecnocable.go.data.remote

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.tv.CreatePlaybackDto
import com.tecnocable.go.data.remote.tv.PlaybackDto
import com.tecnocable.go.data.remote.tv.PreviewThumbnailsDto
import com.tecnocable.go.data.remote.tv.RemotePlaybackRepository
import com.tecnocable.go.data.remote.tv.SubtitleTrackDto
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.data.remote.tv.VideoPresentationDto
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.domain.repository.ParentalRepository
import java.io.IOException
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Test

class RemotePlaybackRepositoryTest {
    @Test fun mapsCanonicalProtocolEvenWhenPrivateUrlHasNoExtension() = runTest {
        for ((protocol, expected) in listOf("MP4" to "PROGRESSIVE", "HLS" to "HLS", "DASH" to "DASH", "other" to "UNKNOWN")) {
            val repository = RemotePlaybackRepository(FakeTvRemote(protocol = protocol, url = "https://api.test/v1/vod/file?ticket=opaque"), NoGrantParentalRepository)
            val info = (repository.requestPlayback(PlayableContent.Movie("movie"), "profile") as AppResult.Success).value
            assertEquals(expected, info.streamType.name)
            assertEquals("https://api.test/v1/vod/file?ticket=opaque", info.playbackUrl)
        }
    }

    @Test fun heartbeatKeepsPolicyDenialsDistinct() = runTest {
        for ((code, expected) in listOf(
            "PARENTAL_AUTHORIZATION_REQUIRED" to AppError.ParentalAuthorizationRequired,
            "PROFILE_UNLOCK_REQUIRED" to AppError.ProfileUnlockRequired,
            "PARENTAL_SETUP_REQUIRED" to AppError.ParentalSetupRequired,
            "CONTENT_UNAVAILABLE" to AppError.ContentUnavailable,
            "PLAYBACK_NOT_FOUND" to AppError.PlaybackNotFound,
        )) {
            val repository = RemotePlaybackRepository(FakeTvRemote(error = RemoteApiException(404, code)), NoGrantParentalRepository)
            assertEquals(code, AppResult.Failure(expected), repository.heartbeat("lease"))
        }
    }
    @Test
    fun createsPlaybackAndMapsLeaseInformation() = runTest {
        val remote = FakeTvRemote()
        val repository = RemotePlaybackRepository(remote, NoGrantParentalRepository)

        val result = repository.requestPlayback(PlayableContent.LiveChannel("channel-1"), "profile-1")

        val info = (result as AppResult.Success).value
        assertEquals("playback-1", info.playbackId)
        assertEquals(StreamType.HLS, info.streamType)
        assertEquals(30L, info.heartbeatIntervalSeconds)
        assertEquals("CHANNEL", remote.lastRequest?.content?.type)
        assertEquals("channel-1", remote.lastRequest?.content?.id)
    }

    @Test
    fun returnsPreviewManifestDescriptorWithoutDownloadingIt() = runTest {
        val remote = FakeTvRemote(preview = PreviewThumbnailsDto("/assets/previews/index.vtt", 10, 320, 180))
        val repository = RemotePlaybackRepository(remote, NoGrantParentalRepository)

        val info = (repository.requestPlayback(PlayableContent.Movie("movie-1"), "profile-1") as AppResult.Success).value

        assertEquals("/assets/previews/index.vtt", info.previewManifestUrl)
        assertEquals(10, info.previewIntervalSeconds)
        assertEquals(0, info.previewThumbnails.size)
    }

    @Test
    fun mapsConcurrentLimitAndNetworkFailures() = runTest {
        val limited = RemotePlaybackRepository(FakeTvRemote(error = RemoteApiException(409, "CONCURRENT_STREAM_LIMIT")), NoGrantParentalRepository)
        assertEquals(AppResult.Failure(AppError.ConcurrentStreamLimit), limited.requestPlayback(PlayableContent.LiveChannel("c"), "p"))
        val offline = RemotePlaybackRepository(FakeTvRemote(error = IOException("offline")), NoGrantParentalRepository)
        assertEquals(AppResult.Failure(AppError.NetworkUnavailable), offline.requestPlayback(PlayableContent.LiveChannel("c"), "p"))
    }

    @Test
    fun heartbeatAndReleaseUsePlaybackIdentifier() = runTest {
        val remote = FakeTvRemote()
        val repository = RemotePlaybackRepository(remote, NoGrantParentalRepository)
        assertEquals(AppResult.Success(Unit), repository.heartbeat("playback-1"))
        assertEquals(AppResult.Success(Unit), repository.release("playback-1"))
        assertEquals(listOf("heartbeat:playback-1", "release:playback-1"), remote.calls)
    }

    @Test
    fun mapsVideoPresentationDeliveredByPlayback() = runTest {
        val repository = RemotePlaybackRepository(
            FakeTvRemote(videoPresentation = VideoPresentationDto("4K", "Dolby Vision")),
            NoGrantParentalRepository,
        )

        val info = (repository.requestPlayback(PlayableContent.Movie("movie-1"), "profile-1") as AppResult.Success).value

        assertEquals("4K", info.videoPresentation?.resolutionLabel)
        assertEquals("Dolby Vision", info.videoPresentation?.dynamicRangeLabel)
    }

    @Test
    fun mapsExternalSubtitleTracksDeliveredByPlayback() = runTest {
        val repository = RemotePlaybackRepository(
            FakeTvRemote(
                subtitleTracks = listOf(
                    SubtitleTrackDto(
                        id = "es-419",
                        label = "Español (Latinoamérica)",
                        language = "es-419",
                        url = "https://video.example/subtitles/es-419.vtt",
                        mimeType = "text/vtt",
                        isDefault = true,
                    ),
                ),
            ),
            NoGrantParentalRepository,
        )

        val info = (repository.requestPlayback(PlayableContent.Movie("movie-1"), "profile-1") as AppResult.Success).value

        assertEquals(1, info.subtitleTracks.size)
        assertEquals("es-419", info.subtitleTracks.single().id)
        assertEquals("text/vtt", info.subtitleTracks.single().mimeType)
        assertEquals(true, info.subtitleTracks.single().isDefault)
    }

    @Test
    fun attachesOnlyTheCurrentOpaqueGrantToPlaybackCreation() = runTest {
        val remote = FakeTvRemote()
        val repository = RemotePlaybackRepository(remote, FixedParentalRepository("opaque-grant"))

        repository.requestPlayback(PlayableContent.Movie("movie-1"), "profile-1")

        assertEquals("opaque-grant", remote.lastRequest?.parentalGrant)
    }

    private class FakeTvRemote(
        private val error: Throwable? = null,
        private val preview: PreviewThumbnailsDto? = null,
        private val videoPresentation: VideoPresentationDto? = null,
        private val subtitleTracks: List<SubtitleTrackDto> = emptyList(),
        private val protocol: String = "HLS",
        private val url: String = "https://video.example/live.m3u8",
    ) : TvRemoteDataSource {
        var lastRequest: CreatePlaybackDto? = null
        val calls = mutableListOf<String>()
        override suspend fun createPlayback(request: CreatePlaybackDto): PlaybackDto {
            error?.let { throw it }
            lastRequest = request
            return PlaybackDto(
                "playback-1",
                url,
                protocol,
                "2026-08-25T16:00:00Z",
                30,
                preview,
                videoPresentation,
                subtitleTracks,
            )
        }
        override suspend fun heartbeat(playbackId: String) { error?.let { throw it }; calls += "heartbeat:$playbackId" }
        override suspend fun release(playbackId: String) { error?.let { throw it }; calls += "release:$playbackId" }
    }

    private class FixedParentalRepository(
        private val token: String?,
    ) : ParentalRepository {
        override suspend fun authorize(pin: String) = AppResult.Success(ParentalGrant("unused", java.time.Instant.MAX))
        override fun currentGrantTokenForPlayback(): String? = token
        override fun clearGrant() = Unit
    }

    private data object NoGrantParentalRepository : ParentalRepository {
        override suspend fun authorize(pin: String) = AppResult.Failure(com.tecnocable.go.core.result.AppError.ParentalPinInvalid)
        override fun currentGrantTokenForPlayback(): String? = null
        override fun clearGrant() = Unit
    }
}
