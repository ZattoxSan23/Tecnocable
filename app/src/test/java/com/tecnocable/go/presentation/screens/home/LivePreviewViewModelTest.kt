package com.tecnocable.go.presentation.screens.home

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.PlaybackRepository
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class LivePreviewViewModelTest {
    @get:Rule val mainDispatcher = MainDispatcherRule()

    @Test fun switchingProfilesReleasesOldPreviewBeforeAnyNewFocus() = runTest(mainDispatcher.dispatcher) {
        val auth = FakeAuth()
        val playback = FakePlayback()
        val viewModel = LivePreviewViewModel(auth, playback)
        runCurrent()
        viewModel.onFocusChanged(live("news"), true)
        advanceTimeBy(1_000)
        runCurrent()
        assertEquals("adult", viewModel.active.value?.profileId)

        auth.session.value = session("kids")
        runCurrent()
        assertNull(viewModel.active.value)
        assertEquals(listOf("session-news"), playback.released)
    }

    private fun live(id: String) = HomeContentItem.Live(Channel(
        id, "Noticias", "", "news", false, false, "ATP", null, null,
    ))

    private fun session(profileId: String) = Session(User("user", "Cuenta", Plan("plan", "Plan", 1)), profileId)

    private class FakeAuth : AuthRepository {
        val session = MutableStateFlow<Session?>(Session(User("user", "Cuenta", Plan("plan", "Plan", 1)), "adult"))
        override fun observeSession() = session.asStateFlow()
        override suspend fun login(dni: String, password: String): AppResult<Session> = AppResult.Success(session.value!!)
        override suspend fun logout(): AppResult<Unit> = AppResult.Success(Unit)
    }

    private class FakePlayback : PlaybackRepository {
        val released = mutableListOf<String>()
        override suspend fun requestPlayback(content: PlayableContent, profileId: String): AppResult<PlaybackInfo> =
            AppResult.Success(PlaybackInfo("https://example.test/live.m3u8", null, StreamType.HLS,
                "session-${(content as PlayableContent.LiveChannel).channelId}", 30))
        override suspend fun heartbeat(playbackId: String): AppResult<Unit> = AppResult.Success(Unit)
        override suspend fun release(playbackId: String): AppResult<Unit> {
            released += playbackId
            return AppResult.Success(Unit)
        }
    }
}
