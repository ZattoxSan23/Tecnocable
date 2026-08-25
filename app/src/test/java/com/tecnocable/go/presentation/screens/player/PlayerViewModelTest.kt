package com.tecnocable.go.presentation.screens.player

import androidx.lifecycle.SavedStateHandle
import androidx.compose.ui.input.key.Key
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Category
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.domain.repository.ChannelRepository
import com.tecnocable.go.domain.repository.PlaybackRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.usecase.RequestPlaybackUseCase
import com.tecnocable.go.presentation.navigation.AppRoute
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class PlayerViewModelTest {
    @get:Rule
    val mainDispatcherRule = MainDispatcherRule()

    @Test
    fun tvConfirmationKeysIncludeRemoteOkAndEnterVariants() {
        assertTrue(Key.DirectionCenter.isTvConfirmationKey())
        assertTrue(Key.Enter.isTvConfirmationKey())
        assertTrue(Key.NumPadEnter.isTvConfirmationKey())
        assertFalse(Key.DirectionRight.isTvConfirmationKey())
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
    fun authorizationFailuresBecomeSafeDeniedMessages() = runTest {
        val cases = listOf(
            AppError.ConcurrentStreamLimit to PlayerUiMessage.ConcurrentStreamLimit,
            AppError.ParentalAuthorizationRequired to PlayerUiMessage.ParentalAuthorizationRequired,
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
        playback: FakePlaybackRepository,
        channelResult: AppResult<Channel> = AppResult.Success(channel()),
    ) = PlayerViewModel(
        savedStateHandle = SavedStateHandle(
            if (channelId == null) emptyMap() else mapOf(AppRoute.Player.CHANNEL_ID to channelId),
        ),
        profileRepository = FakeProfileRepository(),
        channelRepository = FakeChannelRepository(channelResult),
        requestPlayback = RequestPlaybackUseCase(playback),
    )

    private fun channel() = Channel(
        id = "channel-one",
        name = "Canal Uno",
        logoKey = "channel_logo_placeholder",
        categoryId = "general",
        isFavorite = false,
        isAdult = false,
        currentProgram = null,
    )

    private fun playbackInfo() = PlaybackInfo(
        playbackUrl = "https://mock.invalid/live.m3u8",
        expiresAt = null,
        streamType = StreamType.HLS,
    )

    private class FakeProfileRepository : ProfileRepository {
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

    private class FakePlaybackRepository(
        private val initialResult: AppResult<PlaybackInfo>,
        private val nextResult: CompletableDeferred<AppResult<PlaybackInfo>>? = null,
    ) : PlaybackRepository {
        val requests = mutableListOf<Pair<PlayableContent, String>>()

        override suspend fun requestPlayback(content: PlayableContent, profileId: String): AppResult<PlaybackInfo> {
            requests += content to profileId
            return if (requests.size == 1 || nextResult == null) initialResult else nextResult.await()
        }
    }
}
