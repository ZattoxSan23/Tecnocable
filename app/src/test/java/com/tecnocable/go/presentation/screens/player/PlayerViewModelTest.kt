package com.tecnocable.go.presentation.screens.player

import androidx.lifecycle.SavedStateHandle
import androidx.compose.ui.input.key.Key
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Category
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.ContentType
import com.tecnocable.go.domain.model.ContentAdvisory
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.domain.model.NextEpisode
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.model.PlaybackProgress
import com.tecnocable.go.domain.model.PreviewThumbnailCue
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.domain.repository.ChannelRepository
import com.tecnocable.go.domain.repository.MovieRepository
import com.tecnocable.go.domain.repository.CatalogUpdatesRepository
import com.tecnocable.go.domain.repository.SeriesRepository
import com.tecnocable.go.domain.model.Episode
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.model.SeriesDetail
import com.tecnocable.go.domain.model.Season
import com.tecnocable.go.domain.model.SeasonEpisodes
import com.tecnocable.go.domain.repository.ParentalRepository
import com.tecnocable.go.domain.repository.PlaybackRepository
import com.tecnocable.go.domain.repository.PlaybackProgressRepository
import com.tecnocable.go.domain.repository.PreviewThumbnailRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.usecase.RequestPlaybackUseCase
import com.tecnocable.go.domain.usecase.ValidateParentalPinUseCase
import com.tecnocable.go.presentation.navigation.AppRoute
import com.tecnocable.go.testing.MainDispatcherRule
import java.time.Instant
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.flow.flowOf
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class PlayerViewModelTest {
    @get:Rule
    val mainDispatcherRule = MainDispatcherRule()

    @Test fun expiredProfileEntryDuringPlaybackCanBeUnlockedAndResumed() = runTest {
        val playback = FakePlaybackRepository(AppResult.Success(playbackInfo(playbackId = "lease-one")))
        val viewModel = playerViewModel(playback = playback, channelId = "movie-one", contentType = "movie", movieRepository = MovieResultRepository(movie()), progressRepository = FakeProgressRepository(null, failFirstSaves = 100))
        advanceUntilIdle()
        viewModel.onPlaybackTick(45_000L, 120_000L, false)
        playback.heartbeatResult = AppResult.Failure(AppError.ProfileUnlockRequired)
        viewModel.heartbeat()
        advanceUntilIdle()
        val unlock = viewModel.uiState.value as PlayerUiState.ParentalUnlock
        assertTrue(unlock.profileEntry)
        viewModel.submitParentalPin("1234")
        advanceUntilIdle()
        assertTrue(viewModel.uiState.value is PlayerUiState.Ready)
        assertEquals(45_000L, (viewModel.uiState.value as PlayerUiState.Ready).playbackInfo.initialPositionMs)
        assertEquals(2, playback.requests.size)
        assertTrue("release:lease-one" in playback.leaseCalls)
    }

    @Test fun adultPolicyHeartbeatFailuresStopReadyPlayback() = runTest {
        for ((error, expected) in listOf(
            AppError.ParentalAuthorizationRequired to "adult-pin",
            AppError.ParentalSetupRequired to "setup",
            AppError.ContentUnavailable to "unavailable",
            AppError.PlaybackNotFound to "lease-expired",
        )) {
            val playback = FakePlaybackRepository(AppResult.Success(playbackInfo(playbackId = "lease-one")))
            val viewModel = playerViewModel(playback = playback)
            advanceUntilIdle()
            playback.heartbeatResult = AppResult.Failure(error)
            viewModel.heartbeat()
            advanceUntilIdle()
            when (expected) {
                "adult-pin" -> assertFalse((viewModel.uiState.value as PlayerUiState.ParentalUnlock).profileEntry)
                "setup" -> assertTrue(viewModel.uiState.value is PlayerUiState.ParentalSetup)
                "unavailable" -> assertEquals(PlayerUiMessage.ContentUnavailable, (viewModel.uiState.value as PlayerUiState.Denied).message)
                "lease-expired" -> assertEquals(PlayerUiMessage.PlaybackFailed, (viewModel.uiState.value as PlayerUiState.Error).message)
            }
        }
    }

    @Test fun deniedProgressSaveStopsReadyPlaybackBeforeNextHeartbeat() = runTest {
        val progress = FakeProgressRepository(null, saveError = AppError.ContentUnavailable)
        val viewModel = playerViewModel(
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo(playbackId = "lease-one"))),
            channelId = "movie-one", contentType = "movie", movieRepository = MovieResultRepository(movie()),
            progressRepository = progress,
        )
        advanceUntilIdle()
        viewModel.onPlaybackTick(45_000L, 120_000L, false)
        viewModel.onPlaybackPaused()
        advanceUntilIdle()
        assertTrue(progress.attempted.isNotEmpty())
        assertEquals(PlayerUiMessage.ContentUnavailable, (viewModel.uiState.value as PlayerUiState.Denied).message)
    }

    @Test
    fun tvConfirmationKeysIncludeRemoteOkAndEnterVariants() {
        assertTrue(Key.DirectionCenter.isTvConfirmationKey())
        assertTrue(Key.Enter.isTvConfirmationKey())
        assertTrue(Key.NumPadEnter.isTvConfirmationKey())
        assertFalse(Key.DirectionRight.isTvConfirmationKey())
    }

    @Test
    fun programProgressIsClampedAroundTheBroadcastWindow() {
        val start = Instant.parse("2026-08-25T20:00:00Z")
        val end = Instant.parse("2026-08-25T21:00:00Z")

        assertEquals(0f, programProgress(start, end, start.minusSeconds(1)))
        assertEquals(0.5f, programProgress(start, end, start.plusSeconds(30 * 60)))
        assertEquals(1f, programProgress(start, end, end.plusSeconds(1)))
    }

    @Test
    fun playbackAuthorizationIsRenewedOnlyWhenItsExpiryIsReached() {
        val now = Instant.parse("2026-08-25T20:00:00Z")

        assertTrue(playbackInfo(expiresAt = now).requiresReauthorization(now))
        assertTrue(playbackInfo(expiresAt = now.minusSeconds(1)).requiresReauthorization(now))
        assertFalse(playbackInfo(expiresAt = now.plusSeconds(1)).requiresReauthorization(now))
        assertFalse(playbackInfo(expiresAt = null).requiresReauthorization(now))
    }

    @Test
    fun sameUrlWithANewLeaseIsANewPlayerSessionButPreviewFramesAreNot() {
        val first = playbackInfo(playbackId = "lease-one")
        val second = playbackInfo(playbackId = "lease-two")

        assertFalse(playerSessionKey("movie-one", first) == playerSessionKey("movie-one", second))
        assertEquals(
            playerSessionKey("movie-one", first),
            playerSessionKey("movie-one", first.copy(previewThumbnails = listOf(
                PreviewThumbnailCue(0, 1_000, "https://mock.invalid/frame.jpg", 0, 0, 100, 100),
            ))),
        )
    }

    @Test
    fun validChannelAuthorizesLiveContentAndBecomesReady() = runTest {
        val playback = FakePlaybackRepository(AppResult.Success(playbackInfo()))
        val viewModel = playerViewModel(playback = playback)

        assertEquals(PlayerUiState.Authorizing, viewModel.uiState.value)
        advanceUntilIdle()

        val ready = viewModel.uiState.value as PlayerUiState.Ready
        assertEquals("channel-one", ready.channel.id)
        assertEquals("https://mock.invalid/live.m3u8", ready.playbackInfo.playbackUrl)
        assertEquals(listOf(PlayableContent.LiveChannel("channel-one") to "profile-one"), playback.requests)
    }

    @Test
    fun episodeCarriesCreditsAndBackendOwnedNextEpisode() = runTest {
        val next = NextEpisode("episode-two", "Segundo", 1, 2)
        val viewModel = playerViewModel(
            channelId = "episode-one",
            contentType = "episode",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            seriesRepository = EpisodeSeriesRepository(next),
        )
        advanceUntilIdle()

        val content = (viewModel.uiState.value as PlayerUiState.Ready).content

        assertEquals(1200L, content.creditsStartSeconds)
        assertEquals(next, content.nextEpisode)
        assertEquals("season-one", content.seasonId)
    }

    @Test
    fun playerExitDetailsMapperKeepsSeriesContextAndResumeProgress() {
        val content = PlayerContent(
            id = "episode-4",
            title = "El episodio cuatro",
            description = "Una descripción",
            ageRating = "+16",
            rating = null,
            artworkUrl = "backdrop.jpg",
            logoUrl = null,
            currentProgram = null,
            isLive = false,
            seriesId = "series-1",
            seriesTitle = "La serie",
            seasonNumber = 2,
            episodeNumber = 4,
            year = 2026,
            genres = listOf("Comedia"),
            advisories = listOf(ContentAdvisory("Violencia", "violence")),
            durationSeconds = 1_200,
        )
        val state = buildPlayerExitDetails(
            content = content,
            detail = SeriesDetail(
                series = Series(
                    id = "series-1",
                    title = "La serie",
                    description = "Descripción",
                    posterUrl = "poster.jpg",
                    backdropUrl = "backdrop.jpg",
                    year = 2026,
                    ageRating = "+16",
                    genres = listOf("Comedia"),
                    cast = emptyList(),
                    isAdult = false,
                ),
                seasons = listOf(
                    SeasonEpisodes(
                        season = Season("season-2", "series-1", 2, "Temporada 2"),
                        episodes = listOf(
                            Episode(
                                id = "episode-4",
                                seasonId = "season-2",
                                number = 4,
                                title = "El episodio cuatro",
                                description = "Descripción",
                                durationSeconds = 1_200,
                                thumbnailUrl = "thumb.jpg",
                                seriesTitle = "La serie",
                                seasonNumber = 2,
                            ),
                        ),
                    ),
                ),
            ),
            progress = PlaybackProgress("profile-1", ContentType.EPISODE, "episode-4", 420, 1_200, Instant.EPOCH, false),
            similar = emptyList(),
        )

        assertEquals("Temporada 2", state.selectedSeasonTitle)
        assertEquals(420L, state.progress?.positionSeconds)
        assertEquals("Continuar episodio", state.primaryActionLabel)
    }

    @Test
    fun playerExitDetailsMapperKeepsMovieFreeOfSeriesFallback() {
        val content = PlayerContent(
            id = "movie-1",
            title = "La película",
            description = "Una película",
            ageRating = "+16",
            rating = null,
            artworkUrl = null,
            logoUrl = null,
            currentProgram = null,
            isLive = false,
            durationSeconds = 7_200,
        )

        val state = buildPlayerExitDetails(
            content = content,
            detail = null,
            progress = PlaybackProgress("profile-1", ContentType.MOVIE, "movie-1", 420, 7_200, Instant.EPOCH, false),
            similar = emptyList(),
        )

        assertEquals(PlayerContentKind.MOVIE, state.kind)
        assertEquals(null, state.detail)
        assertEquals(null, state.selectedSeason)
        assertEquals("Continuar película", state.primaryActionLabel)
    }

    @Test
    fun exitDetailsUsesCurrentSeasonAndCurrentEpisodeThumbnail() {
        val state = buildPlayerExitDetails(
            content = episodeFour(),
            detail = detailWithSeasonTwo(),
            progress = progressAt(420),
            similar = emptyList(),
        )

        assertEquals("season-2", state.selectedSeason?.season?.id)
        assertEquals("episode-4", state.currentEpisode?.episode?.id)
        assertEquals("thumb-4.jpg", state.currentEpisode?.episode?.thumbnailUrl)
        assertEquals(420f / 1_200f, state.currentEpisode?.progress)
    }

    @Test
    fun movieExitDetailsDoNotCreateEpisodeRailState() {
        val state = buildPlayerExitDetails(
            content = movieContent(),
            detail = null,
            progress = progressAt(20),
            similar = emptyList(),
        )

        assertNull(state.currentEpisode)
        assertTrue(state.seasonEpisodes.isEmpty())
    }

    @Test
    fun exitDetailsLoadsSeriesContextForTheCurrentEpisode() = runTest {
        val progress = PlaybackProgress("profile-one", ContentType.EPISODE, "episode-one", 420, 1_200, Instant.EPOCH, false)
        val viewModel = playerViewModel(
            channelId = "episode-one",
            contentType = "episode",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            seriesRepository = ExitDetailsSeriesRepository(seriesDetail()),
            progressRepository = FakeProgressRepository(progress),
        )
        advanceUntilIdle()

        viewModel.loadExitDetails()
        advanceUntilIdle()

        assertEquals("La serie", viewModel.exitDetails.value?.detail?.series?.title)
        assertEquals("Continuar episodio", viewModel.exitDetails.value?.primaryActionLabel)
    }

    @Test
    fun movieExitDetailsUsesStoredProgressUntilPlayerReportsDuration() = runTest {
        val movie = movie()
        val viewModel = playerViewModel(
            channelId = movie.id,
            contentType = "movie",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            movieRepository = MovieResultRepository(movie),
            progressRepository = FakeProgressRepository(
                PlaybackProgress("profile-one", ContentType.MOVIE, movie.id, 45, 120, Instant.EPOCH, false),
            ),
        )
        advanceUntilIdle()

        viewModel.loadExitDetails()
        advanceUntilIdle()

        assertEquals("Continuar película", viewModel.exitDetails.value?.primaryActionLabel)
    }

    @Test
    fun missingEpisodeAndMovieAgeRatingsRemainAbsent() = runTest {
        val episodeViewModel = playerViewModel(
            channelId = "episode-one",
            contentType = "episode",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            seriesRepository = EpisodeSeriesRepository(NextEpisode("episode-two", "Segundo", 1, 2)),
        )
        val movieViewModel = playerViewModel(
            channelId = "movie-one",
            contentType = "movie",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            movieRepository = MovieResultRepository(movie().copy(ageRating = null)),
        )

        advanceUntilIdle()

        assertEquals(
            listOf("episode" to null, "movie" to null),
            listOf(
                "episode" to (episodeViewModel.uiState.value as PlayerUiState.Ready).content.ageRating,
                "movie" to (movieViewModel.uiState.value as PlayerUiState.Ready).content.ageRating,
            ),
        )
    }

    @Test
    fun movieResumesSilentlyWithoutLosingItsMetadata() = runTest {
        val movie = movie()
        val progress = FakeProgressRepository(
            PlaybackProgress("profile-one", ContentType.MOVIE, movie.id, 45, 120, Instant.EPOCH, false),
        )
        val viewModel = playerViewModel(
            channelId = movie.id,
            contentType = "movie",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            movieRepository = MovieResultRepository(movie),
            progressRepository = progress,
        )

        advanceUntilIdle()

        val ready = viewModel.uiState.value as PlayerUiState.Ready
        assertEquals(movie.title, ready.content.title)
        assertEquals(45_000L, ready.playbackInfo.initialPositionMs)
    }

    @Test
    fun moviePublishesReadyThenAttachesPreviewFrames() = runTest {
        val movie = movie()
        val cue = PreviewThumbnailCue(0, 10_000, "https://cdn/sprite.jpg", 0, 0, 320, 180)
        val viewModel = playerViewModel(
            channelId = movie.id,
            contentType = "movie",
            playback = FakePlaybackRepository(
                AppResult.Success(playbackInfo().copy(previewManifestUrl = "/assets/previews/movie/index.vtt")),
            ),
            movieRepository = MovieResultRepository(movie),
            previewRepository = PreviewThumbnailRepository { AppResult.Success(listOf(cue)) },
        )

        advanceUntilIdle()

        val ready = viewModel.uiState.value as PlayerUiState.Ready
        assertEquals(listOf(cue), ready.playbackInfo.previewThumbnails)
    }

    @Test
    fun latePreviewFramesFromOldLeaseDoNotReplaceTheNewPlayback() = runTest {
        val movie = movie()
        val oldFrames = CompletableDeferred<AppResult<List<PreviewThumbnailCue>>>()
        val newCue = PreviewThumbnailCue(0, 10_000, "https://cdn/new.jpg", 0, 0, 320, 180)
        val oldCue = PreviewThumbnailCue(0, 10_000, "https://cdn/old.jpg", 0, 0, 320, 180)
        val next = CompletableDeferred<AppResult<PlaybackInfo>>()
        val playback = FakePlaybackRepository(
            AppResult.Success(playbackInfo(playbackId = "lease-one").copy(previewManifestUrl = "/first.vtt")),
            nextResult = next,
        )
        val viewModel = playerViewModel(
            channelId = movie.id,
            contentType = "movie",
            playback = playback,
            movieRepository = MovieResultRepository(movie),
            previewRepository = PreviewThumbnailRepository { manifest ->
                if (manifest == "/first.vtt") oldFrames.await() else AppResult.Success(listOf(newCue))
            },
        )
        runCurrent()
        viewModel.retry()
        next.complete(AppResult.Success(playbackInfo(playbackId = "lease-two").copy(previewManifestUrl = "/second.vtt")))
        advanceUntilIdle()

        oldFrames.complete(AppResult.Success(listOf(oldCue)))
        advanceUntilIdle()

        val ready = viewModel.uiState.value as PlayerUiState.Ready
        assertEquals("lease-two", ready.playbackInfo.playbackId)
        assertEquals(listOf(newCue), ready.playbackInfo.previewThumbnails)
    }

    @Test
    fun completedMovieRestartsFromBeginning() = runTest {
        val movie = movie()
        val progress = FakeProgressRepository(
            PlaybackProgress("profile-one", ContentType.MOVIE, movie.id, 118, 120, Instant.EPOCH, true),
        )
        val viewModel = playerViewModel(
            channelId = movie.id,
            contentType = "movie",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            movieRepository = MovieResultRepository(movie),
            progressRepository = progress,
        )

        advanceUntilIdle()

        assertEquals(0L, (viewModel.uiState.value as PlayerUiState.Ready).playbackInfo.initialPositionMs)
    }

    @Test
    fun activePlaybackSavesEveryTenSecondsAndImmediatelyOnPause() = runTest {
        val movie = movie()
        val progress = FakeProgressRepository(null)
        val viewModel = playerViewModel(
            channelId = movie.id,
            contentType = "movie",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            movieRepository = MovieResultRepository(movie),
            progressRepository = progress,
        )
        advanceUntilIdle()

        viewModel.onPlaybackTick(5_000, 120_000, true)
        advanceUntilIdle()
        assertTrue(progress.saved.isEmpty())
        viewModel.onPlaybackTick(10_000, 120_000, true)
        advanceUntilIdle()
        assertEquals(listOf(10L), progress.saved.map { it.positionSeconds })
        viewModel.onPlaybackTick(12_000, 120_000, false)
        viewModel.onPlaybackPaused()
        advanceUntilIdle()
        assertEquals(listOf(10L, 12L), progress.saved.map { it.positionSeconds })
    }

    @Test
    fun failedProgressSaveIsRetriedOnPauseForTheSameProfileAndMovie() = runTest {
        val movie = movie()
        val progress = FakeProgressRepository(null, failFirstSaves = 1)
        val viewModel = playerViewModel(
            channelId = movie.id,
            contentType = "movie",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            movieRepository = MovieResultRepository(movie),
            progressRepository = progress,
        )
        advanceUntilIdle()

        viewModel.onPlaybackTick(10_000, 120_000, true)
        advanceUntilIdle()
        viewModel.onPlaybackPaused()
        advanceUntilIdle()

        assertEquals(listOf(10L, 10L), progress.attempted.map { it.positionSeconds })
        assertEquals(listOf(10L), progress.saved.map { it.positionSeconds })
        assertEquals("profile-one", progress.saved.single().profileId)
        assertEquals(ContentType.MOVIE, progress.saved.single().contentType)
    }

    @Test
    fun olderProgressResponseCannotOverwriteNewerPausedPosition() = runTest {
        val movie = movie()
        val gate = CompletableDeferred<Unit>()
        val progress = FakeProgressRepository(null, firstSaveGate = gate)
        val viewModel = playerViewModel(
            channelId = movie.id,
            contentType = "movie",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            movieRepository = MovieResultRepository(movie),
            progressRepository = progress,
        )
        advanceUntilIdle()

        viewModel.onPlaybackTick(10_000, 120_000, true)
        runCurrent()
        viewModel.onPlaybackTick(12_000, 120_000, false)
        viewModel.onPlaybackPaused()
        runCurrent()
        gate.complete(Unit)
        advanceUntilIdle()

        assertEquals(listOf(10L, 12L), progress.saved.map { it.positionSeconds })
    }

    @Test
    fun exitingVodDoesNotWaitForeverForAnUnresponsiveProgressServer() = runTest {
        val movie = movie()
        val progress = FakeProgressRepository(null, firstSaveGate = CompletableDeferred())
        val viewModel = playerViewModel(
            channelId = movie.id,
            contentType = "movie",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            movieRepository = MovieResultRepository(movie),
            progressRepository = progress,
        )
        advanceUntilIdle()
        viewModel.onPlaybackTick(10_000, 120_000, false)
        var exits = 0

        viewModel.onExit { exits++ }
        advanceTimeBy(3_500)
        runCurrent()

        assertEquals(1, exits)
    }

    @Test
    fun exitUsesCapturedPositionAndIgnoresLatePlaybackTicks() = runTest {
        val movie = movie()
        val gate = CompletableDeferred<Unit>()
        val progress = FakeProgressRepository(null, firstSaveGate = gate)
        val viewModel = playerViewModel(
            channelId = movie.id,
            contentType = "movie",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            movieRepository = MovieResultRepository(movie),
            progressRepository = progress,
        )
        advanceUntilIdle()
        viewModel.onPlaybackTick(10_000, 120_000, false)
        var savedAtExit: Long? = null
        viewModel.onExit { savedAtExit = progress.saved.lastOrNull()?.positionSeconds }
        runCurrent()

        viewModel.onPlaybackTick(12_000, 120_000, false)
        viewModel.onPlaybackStopped()
        runCurrent()
        gate.complete(Unit)
        advanceUntilIdle()

        assertEquals(10L, savedAtExit)
        assertTrue(progress.saved.all { it.positionSeconds == 10L })
    }

    @Test
    fun heartbeatAndReleaseAreDelegatedUsingBackendPlaybackId() = runTest {
        val playback = FakePlaybackRepository(AppResult.Success(playbackInfo(playbackId = "lease-one")))
        val viewModel = playerViewModel(playback = playback)
        advanceUntilIdle()

        viewModel.heartbeat()
        viewModel.releasePlayback()
        advanceUntilIdle()

        assertEquals(listOf("heartbeat:lease-one", "release:lease-one"), playback.leaseCalls)
    }

    @Test
    fun duplicateLifecycleReleaseIsCoalescedPerPlaybackLease() = runTest {
        val playback = FakePlaybackRepository(AppResult.Success(playbackInfo(playbackId = "lease-one")))
        val viewModel = playerViewModel(playback = playback)
        advanceUntilIdle()

        viewModel.releasePlayback()
        viewModel.releasePlayback()
        advanceUntilIdle()

        assertEquals(listOf("release:lease-one"), playback.leaseCalls)
    }

    @Test
    fun retryStillReleasesThePreviousPlaybackLeaseAfterReadyStateIsGone() = runTest {
        val next = CompletableDeferred<AppResult<PlaybackInfo>>()
        val playback = FakePlaybackRepository(
            AppResult.Success(playbackInfo(playbackId = "lease-one")),
            nextResult = next,
        )
        val viewModel = playerViewModel(playback = playback)
        runCurrent()

        viewModel.retry()
        assertEquals(PlayerUiState.Authorizing, viewModel.uiState.value)
        viewModel.releasePlayback()
        runCurrent()

        assertEquals(listOf("release:lease-one"), playback.leaseCalls)
    }

    @Test
    fun retryReleasesThePreviousLeaseBeforeRequestingAnotherPlayback() = runTest {
        val playback = FakePlaybackRepository(
            AppResult.Success(playbackInfo(playbackId = "lease-one")),
            requireReleaseBeforeRetry = true,
        )
        val viewModel = playerViewModel(playback = playback)
        advanceUntilIdle()

        viewModel.retry()
        advanceUntilIdle()

        assertEquals(listOf("release:lease-one"), playback.leaseCalls)
        assertTrue(viewModel.uiState.value is PlayerUiState.Ready)
        assertEquals(2, playback.requests.size)
    }

    @Test
    fun liveChannelExitDoesNotWaitForVodProgress() = runTest {
        val viewModel = playerViewModel(
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
        )
        advanceUntilIdle()
        var exited = false

        viewModel.onExit { exited = true }
        runCurrent()

        assertTrue(exited)
    }

    @Test
    fun exitingReleasesTheCurrentLeaseBeforeNavigatingToAnotherEpisode() = runTest {
        val playback = FakePlaybackRepository(AppResult.Success(playbackInfo(playbackId = "lease-one")))
        val viewModel = playerViewModel(playback = playback)
        advanceUntilIdle()
        var leaseWasReleasedAtNavigation = false

        viewModel.onExit {
            leaseWasReleasedAtNavigation = "release:lease-one" in playback.leaseCalls
        }
        advanceUntilIdle()

        assertTrue(leaseWasReleasedAtNavigation)
        assertEquals(listOf("release:lease-one"), playback.leaseCalls)
    }

    @Test
    fun simultaneousEndAndNextButtonRequestNavigateOnlyOnce() = runTest {
        val viewModel = playerViewModel(
            channelId = "episode-one",
            contentType = "episode",
            playback = FakePlaybackRepository(AppResult.Success(playbackInfo())),
            seriesRepository = EpisodeSeriesRepository(NextEpisode("episode-two", "Segundo", 1, 2)),
        )
        advanceUntilIdle()
        viewModel.onPlaybackTick(120_000, 120_000, false)
        var navigations = 0

        viewModel.onPlaybackCompleted()
        viewModel.onExit { navigations++ }
        viewModel.onExit { navigations++ }
        advanceUntilIdle()

        assertEquals(1, navigations)
    }

    @Test
    fun authorizationFailuresBecomeSafeDeniedMessages() = runTest {
        val cases = listOf(
            AppError.ConcurrentStreamLimit to PlayerUiMessage.ConcurrentStreamLimit,
            AppError.CustomerInactive to PlayerUiMessage.ServiceUnauthorized,
            AppError.ContentUnavailable to PlayerUiMessage.ContentUnavailable,
        )

        cases.forEach { (error, expectedMessage) ->
            val viewModel = playerViewModel(playback = FakePlaybackRepository(AppResult.Failure(error)))
            advanceUntilIdle()

            val denied = viewModel.uiState.value as PlayerUiState.Denied
            assertEquals(expectedMessage, denied.message)
            assertFalse(denied.message.name.contains("http", ignoreCase = true))
            assertFalse(denied.message.name.contains("Throwable", ignoreCase = true))
        }
    }

    @Test
    fun expiredSessionIsNotShownAsAServiceEntitlementFailure() = runTest {
        val viewModel = playerViewModel(playback = FakePlaybackRepository(AppResult.Failure(AppError.Unauthorized)))

        advanceUntilIdle()

        val denied = viewModel.uiState.value as PlayerUiState.Denied
        assertEquals("SessionExpired", denied.message.name)
    }

    @Test
    fun parentalAuthorizationRequestsPinWithoutExposingPlaybackUrl() = runTest {
        val viewModel = playerViewModel(
            playback = FakePlaybackRepository(AppResult.Failure(AppError.ParentalAuthorizationRequired)),
        )

        advanceUntilIdle()

        val state = viewModel.uiState.value as PlayerUiState.ParentalUnlock
        assertEquals("channel-one", state.channel.id)
        assertFalse(state.invalidPin)
        assertFalse(state.isSubmitting)
        assertFalse(state.toString().contains("m3u8", ignoreCase = true))
    }

    @Test
    fun parentalSetupRequiredOffersTheDedicatedSetupFlow() = runTest {
        val viewModel = playerViewModel(
            playback = FakePlaybackRepository(AppResult.Failure(AppError.ParentalSetupRequired)),
        )

        advanceUntilIdle()

        val state = viewModel.uiState.value as PlayerUiState.ParentalSetup
        assertEquals("channel-one", state.content.id)
        assertFalse(state.toString().contains("m3u8", ignoreCase = true))
    }

    @Test
    fun invalidParentalPinStaysBlockedAndNeverRetriesPlayback() = runTest {
        val playback = FakePlaybackRepository(AppResult.Failure(AppError.ParentalAuthorizationRequired))
        val parental = FakeParentalRepository(AppResult.Failure(AppError.ParentalPinInvalid))
        val viewModel = playerViewModel(playback = playback, parental = parental)
        advanceUntilIdle()

        viewModel.submitParentalPin("0000")
        advanceUntilIdle()

        val state = viewModel.uiState.value as PlayerUiState.ParentalUnlock
        assertTrue(state.invalidPin)
        assertFalse(state.isSubmitting)
        assertEquals(listOf("0000"), parental.requests)
        assertEquals(1, playback.requests.size)
    }

    @Test
    fun parentalValidationTechnicalFailureDoesNotPretendThePinIsWrong() = runTest {
        val viewModel = playerViewModel(
            playback = FakePlaybackRepository(AppResult.Failure(AppError.ParentalAuthorizationRequired)),
            parental = FakeParentalRepository(AppResult.Failure(AppError.NetworkUnavailable)),
        )
        advanceUntilIdle()

        viewModel.submitParentalPin("1234")
        advanceUntilIdle()

        assertTrue(viewModel.uiState.value is PlayerUiState.Error)
    }

    @Test
    fun validParentalPinCreatesGrantAndRetriesPlaybackAuthorization() = runTest {
        val nextPlayback = CompletableDeferred<AppResult<PlaybackInfo>>()
        nextPlayback.complete(AppResult.Success(playbackInfo()))
        val playback = FakePlaybackRepository(
            AppResult.Failure(AppError.ParentalAuthorizationRequired),
            nextResult = nextPlayback,
        )
        val parental = FakeParentalRepository(
            AppResult.Success(ParentalGrant("grant", Instant.parse("2026-08-25T21:00:00Z"))),
        )
        val viewModel = playerViewModel(playback = playback, parental = parental)
        advanceUntilIdle()

        viewModel.submitParentalPin("1234")
        advanceUntilIdle()

        assertTrue(viewModel.uiState.value is PlayerUiState.Ready)
        assertEquals(listOf("1234"), parental.requests)
        assertEquals(2, playback.requests.size)
    }

    @Test
    fun repeatedParentalSubmitWhileValidatingIsIgnored() = runTest {
        val gate = CompletableDeferred<AppResult<ParentalGrant>>()
        val parental = BlockingParentalRepository(gate)
        val viewModel = playerViewModel(
            playback = FakePlaybackRepository(AppResult.Failure(AppError.ParentalAuthorizationRequired)),
            parentalRepository = parental,
        )
        advanceUntilIdle()

        viewModel.submitParentalPin("1234")
        viewModel.submitParentalPin("1234")
        runCurrent()

        assertEquals(1, parental.requests)
        assertTrue((viewModel.uiState.value as PlayerUiState.ParentalUnlock).isSubmitting)
        gate.complete(AppResult.Failure(AppError.ParentalPinInvalid))
        advanceUntilIdle()
        assertTrue((viewModel.uiState.value as PlayerUiState.ParentalUnlock).invalidPin)
    }

    @Test
    fun technicalFailureCanRetryAndDoubleRetryWhileAuthorizingDoesNotDuplicate() = runTest {
        val gate = CompletableDeferred<AppResult<PlaybackInfo>>()
        val playback = FakePlaybackRepository(AppResult.Failure(AppError.PlaybackFailed), nextResult = gate)
        val viewModel = playerViewModel(playback = playback)
        advanceUntilIdle()
        assertTrue(viewModel.uiState.value is PlayerUiState.Error)

        viewModel.retry()
        viewModel.retry()
        runCurrent()

        assertEquals(PlayerUiState.Authorizing, viewModel.uiState.value)
        assertEquals(2, playback.requests.size)
        gate.complete(AppResult.Success(playbackInfo()))
        advanceUntilIdle()
        assertTrue(viewModel.uiState.value is PlayerUiState.Ready)
    }

    @Test
    fun missingOrUnknownChannelDoesNotRequestPlayback() = runTest {
        val missingPlayback = FakePlaybackRepository(AppResult.Success(playbackInfo()))
        val missing = playerViewModel(channelId = null, playback = missingPlayback)
        advanceUntilIdle()
        assertTrue(missing.uiState.value is PlayerUiState.Error)
        assertTrue(missingPlayback.requests.isEmpty())

        val unknownPlayback = FakePlaybackRepository(AppResult.Success(playbackInfo()))
        val unknown = playerViewModel(
            playback = unknownPlayback,
            channelResult = AppResult.Failure(AppError.ContentUnavailable),
        )
        advanceUntilIdle()
        assertTrue(unknown.uiState.value is PlayerUiState.Denied)
        assertTrue(unknownPlayback.requests.isEmpty())
    }

    private fun playerViewModel(
        channelId: String? = "channel-one",
        contentType: String = "channel",
        playback: FakePlaybackRepository,
        channelResult: AppResult<Channel> = AppResult.Success(channel()),
        parental: FakeParentalRepository = FakeParentalRepository(
            AppResult.Failure(AppError.ParentalPinInvalid),
        ),
        parentalRepository: ParentalRepository = parental,
        seriesRepository: SeriesRepository = FakeSeriesRepository(),
        movieRepository: MovieRepository = FakeMovieRepository(),
        progressRepository: PlaybackProgressRepository = FakeProgressRepository(null),
        previewRepository: PreviewThumbnailRepository = PreviewThumbnailRepository { AppResult.Success(emptyList()) },
    ) = PlayerViewModel(
        savedStateHandle = SavedStateHandle(
            if (channelId == null) emptyMap() else mapOf(
                AppRoute.Player.CONTENT_TYPE to contentType,
                AppRoute.Player.CONTENT_ID to channelId,
            ),
        ),
        profileRepository = FakeProfileRepository(),
        channelRepository = FakeChannelRepository(channelResult),
        movieRepository = movieRepository,
        seriesRepository = seriesRepository,
        progressRepository = progressRepository,
        requestPlayback = RequestPlaybackUseCase(playback),
        validateParentalPin = ValidateParentalPinUseCase(parentalRepository),
        previewThumbnailRepository = previewRepository,
        catalogUpdatesRepository = object : CatalogUpdatesRepository {
            override fun observeChanges() = kotlinx.coroutines.flow.emptyFlow<Unit>()
        },
    )

    private fun channel() = Channel(
        id = "channel-one",
        name = "Canal Uno",
        logoKey = "channel_logo_placeholder",
        categoryId = "general",
        isFavorite = false,
        isAdult = false,
        ageRating = "ATP",
        rating = 8.0,
        currentProgram = null,
    )

    private fun movie() = Movie(
        id = "movie-one", title = "Película real", description = "Sinopsis", posterUrl = null,
        backdropUrl = null, year = 2026, durationSeconds = 120, ageRating = "ATP",
        genres = listOf("Drama"), cast = emptyList(), director = null, isAdult = false,
    )

    private fun episodeFour() = PlayerContent(
        id = "episode-4",
        title = "El episodio cuatro",
        description = "Descripción",
        ageRating = "+16",
        rating = null,
        artworkUrl = "thumb-4.jpg",
        logoUrl = null,
        currentProgram = null,
        isLive = false,
        seriesId = "series-1",
        seriesTitle = "La serie",
        seasonNumber = 2,
        episodeNumber = 4,
        durationSeconds = 1_200,
    )

    private fun movieContent() = PlayerContent(
        id = "movie-1",
        title = "La película",
        description = "Una película",
        ageRating = "+16",
        rating = null,
        artworkUrl = null,
        logoUrl = null,
        currentProgram = null,
        isLive = false,
        durationSeconds = 1_200,
    )

    private fun progressAt(positionSeconds: Long) = PlaybackProgress(
        profileId = "profile-1",
        contentType = ContentType.EPISODE,
        contentId = "episode-4",
        positionSeconds = positionSeconds,
        durationSeconds = 1_200,
        updatedAt = Instant.EPOCH,
        completed = false,
    )

    private fun detailWithSeasonTwo() = SeriesDetail(
        series = Series(
            id = "series-1",
            title = "La serie",
            description = "Descripción",
            posterUrl = "poster.jpg",
            backdropUrl = "backdrop.jpg",
            year = 2026,
            ageRating = "+16",
            genres = listOf("Comedia"),
            cast = emptyList(),
            isAdult = false,
        ),
        seasons = listOf(
            SeasonEpisodes(
                season = Season("season-1", "series-1", 1, "Temporada 1"),
                episodes = emptyList(),
            ),
            SeasonEpisodes(
                season = Season("season-2", "series-1", 2, "Temporada 2"),
                episodes = listOf(
                    Episode(
                        id = "episode-4",
                        seasonId = "season-2",
                        number = 4,
                        title = "El episodio cuatro",
                        description = "Descripción",
                        durationSeconds = 1_200,
                        thumbnailUrl = "thumb-4.jpg",
                        seriesTitle = "La serie",
                        seasonNumber = 2,
                    ),
                ),
            ),
        ),
    )

    private fun seriesDetail() = SeriesDetail(
        series = Series(
            id = "series-1",
            title = "La serie",
            description = "Descripción",
            posterUrl = "poster.jpg",
            backdropUrl = "backdrop.jpg",
            year = 2026,
            ageRating = "+16",
            genres = listOf("Comedia"),
            cast = emptyList(),
            isAdult = false,
        ),
        seasons = listOf(
            SeasonEpisodes(
                season = Season("season-1", "series-1", 1, "Temporada 1"),
                episodes = listOf(
                    Episode(
                        id = "episode-one",
                        seasonId = "season-1",
                        number = 1,
                        title = "Piloto",
                        description = "Descripción",
                        durationSeconds = 1_200,
                        thumbnailUrl = null,
                        seriesTitle = "La serie",
                        seasonNumber = 1,
                        seriesId = "series-1",
                        year = 2026,
                        genres = listOf("Comedia"),
                        ageRating = "+16",
                    ),
                ),
            ),
        ),
    )

    private fun playbackInfo(expiresAt: Instant? = null, playbackId: String? = null) = PlaybackInfo(
        playbackUrl = "https://mock.invalid/live.m3u8",
        expiresAt = expiresAt,
        streamType = StreamType.HLS,
        playbackId = playbackId,
        heartbeatIntervalSeconds = if (playbackId == null) null else 30,
    )

    private class FakeProfileRepository : ProfileRepository {
        override suspend fun unlockProfile(profileId: String, pin: String) = AppResult.Success(Unit)
        override suspend fun getProfiles() = AppResult.Success(emptyList<Profile>())
        override suspend fun getActiveProfile() = AppResult.Success(
            Profile("profile-one", "user-one", "Principal", ProfileType.ADULT, "avatar"),
        )
        override suspend fun setActiveProfile(profileId: String) = AppResult.Success(Unit)
    }

    private class FakeChannelRepository(
        private val channelResult: AppResult<Channel>,
    ) : ChannelRepository {
        override suspend fun getChannels(profileId: String) = AppResult.Success(emptyList<Channel>())
        override suspend fun getCategories(profileId: String) = AppResult.Success(emptyList<Category>())
        override suspend fun getChannel(profileId: String, channelId: String) = channelResult
    }

    private class FakeMovieRepository : MovieRepository {
        override suspend fun getMovies(profileId: String) = AppResult.Success(emptyList<Movie>())
        override suspend fun getMovie(profileId: String, movieId: String) = AppResult.Failure(AppError.ContentUnavailable)
    }
    private class MovieResultRepository(private val movie: Movie) : MovieRepository {
        override suspend fun getMovies(profileId: String) = AppResult.Success(listOf(movie))
        override suspend fun getMovie(profileId: String, movieId: String) = AppResult.Success(movie)
    }

    private class FakeProgressRepository(
        initial: PlaybackProgress?,
        private var failFirstSaves: Int = 0,
        private val firstSaveGate: CompletableDeferred<Unit>? = null,
        private val saveError: AppError? = null,
    ) : PlaybackProgressRepository {
        private var current = initial
        val saved = mutableListOf<PlaybackProgress>()
        val attempted = mutableListOf<PlaybackProgress>()
        override suspend fun getProgress(profileId: String, contentType: ContentType, contentId: String) = AppResult.Success(current)
        override suspend fun saveProgress(progress: PlaybackProgress): AppResult<Unit> {
            attempted += progress
            if (attempted.size == 1) firstSaveGate?.await()
            saveError?.let { return AppResult.Failure(it) }
            if (failFirstSaves > 0) {
                failFirstSaves--
                return AppResult.Failure(AppError.NetworkUnavailable)
            }
            current = progress
            saved += progress
            return AppResult.Success(Unit)
        }
        override suspend fun listProgress(profileId: String) = AppResult.Success(listOfNotNull(current))
        override fun observeProgress(profileId: String) = flowOf(listOfNotNull(current))
    }
    private class FakeSeriesRepository : SeriesRepository {
        override suspend fun getSeries(profileId: String) = AppResult.Success(emptyList<Series>())
        override suspend fun getSeriesDetail(profileId: String, seriesId: String) = AppResult.Failure(AppError.ContentUnavailable)
        override suspend fun getEpisode(profileId: String, episodeId: String) = AppResult.Failure(AppError.ContentUnavailable)
        override suspend fun getNextEpisode(profileId: String, episodeId: String) = AppResult.Failure(AppError.ContentUnavailable)
    }

    private class EpisodeSeriesRepository(private val next: NextEpisode) : SeriesRepository {
        override suspend fun getSeries(profileId: String) = AppResult.Success(emptyList<Series>())
        override suspend fun getSeriesDetail(profileId: String, seriesId: String) = AppResult.Failure(AppError.ContentUnavailable)
        override suspend fun getEpisode(profileId: String, episodeId: String) = AppResult.Success(
            Episode(episodeId, "season-one", 1, "Piloto", "Descripción", 1500, null, "Serie", 1, 10, 80, 1200),
        )
        override suspend fun getNextEpisode(profileId: String, episodeId: String) = AppResult.Success(next)
    }

    private class ExitDetailsSeriesRepository(private val detail: SeriesDetail) : SeriesRepository {
        override suspend fun getSeries(profileId: String) = AppResult.Success(emptyList<Series>())
        override suspend fun getSeriesDetail(profileId: String, seriesId: String) = AppResult.Success(detail)
        override suspend fun getEpisode(profileId: String, episodeId: String) = AppResult.Success(detail.seasons.single().episodes.single())
        override suspend fun getNextEpisode(profileId: String, episodeId: String) = AppResult.Failure(AppError.ContentUnavailable)
    }

    private class FakePlaybackRepository(
        private val initialResult: AppResult<PlaybackInfo>,
        private val nextResult: CompletableDeferred<AppResult<PlaybackInfo>>? = null,
        private val requireReleaseBeforeRetry: Boolean = false,
    ) : PlaybackRepository {
        val leaseCalls = mutableListOf<String>()

        var heartbeatResult: AppResult<Unit> = AppResult.Success(Unit)
        override suspend fun heartbeat(playbackId: String): AppResult<Unit> = heartbeatResult.also { leaseCalls += "heartbeat:$playbackId" }

        override suspend fun release(playbackId: String): AppResult<Unit> = AppResult.Success(Unit).also { leaseCalls += "release:$playbackId" }

        val requests = mutableListOf<Pair<PlayableContent, String>>()

        override suspend fun requestPlayback(content: PlayableContent, profileId: String): AppResult<PlaybackInfo> {
            requests += content to profileId
            if (requireReleaseBeforeRetry && requests.size > 1 && "release:lease-one" !in leaseCalls) {
                return AppResult.Failure(AppError.ConcurrentStreamLimit)
            }
            return if (requests.size == 1 || nextResult == null) initialResult else nextResult.await()
        }
    }

    private class FakeParentalRepository(
        private val result: AppResult<ParentalGrant>,
    ) : ParentalRepository {
        val requests = mutableListOf<String>()

        override suspend fun authorize(pin: String): AppResult<ParentalGrant> {
            requests += pin
            return result
        }

        override fun currentGrantTokenForPlayback(): String? = null

        override fun clearGrant() = Unit
    }

    private class BlockingParentalRepository(
        private val result: CompletableDeferred<AppResult<ParentalGrant>>,
    ) : ParentalRepository {
        var requests = 0

        override suspend fun authorize(pin: String): AppResult<ParentalGrant> {
            requests++
            return result.await()
        }

        override fun currentGrantTokenForPlayback(): String? = null

        override fun clearGrant() = Unit
    }
}
