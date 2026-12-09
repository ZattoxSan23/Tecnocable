package com.tecnocable.go.presentation.screens.home

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.domain.repository.PlaybackRepository
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class LivePreviewControllerTest {
    @Test fun focusMustDwellBeforeItConsumesAPlaybackSlot() = runTest {
        val repository = FakePlaybackRepository()
        val previews = LivePreviewController(repository, backgroundScope, dwellMs = 1_000)

        previews.focus("adult", "news")
        advanceTimeBy(999)
        runCurrent()
        assertEquals(emptyList<String>(), repository.created)

        advanceTimeBy(1)
        runCurrent()
        assertEquals(listOf("adult:news"), repository.created)
        assertEquals("news", previews.active.value?.channelId)
    }

    @Test fun changingFocusReleasesOldSessionBeforeAcquiringNewOne() = runTest {
        val repository = FakePlaybackRepository()
        val previews = LivePreviewController(repository, backgroundScope, dwellMs = 1_000)
        previews.focus("adult", "news")
        advanceTimeBy(1_000)
        runCurrent()

        previews.focus("adult", "sports")
        runCurrent()
        assertEquals(listOf("session-news"), repository.released)
        assertNull(previews.active.value)
        advanceTimeBy(1_000)
        runCurrent()
        assertEquals(listOf("adult:news", "adult:sports"), repository.created)
    }

    @Test fun fullscreenWaitsForPreviewReleaseAndCannotOpenWithFailedRelease() = runTest {
        val repository = FakePlaybackRepository()
        val previews = LivePreviewController(repository, backgroundScope, dwellMs = 1_000)
        previews.focus("adult", "news")
        advanceTimeBy(1_000)
        runCurrent()

        repository.failRelease = true
        assertFalse(previews.stop())
        assertNull(previews.active.value)
        assertEquals(LivePreviewIssue("news", LivePreviewIssue.Reason.RELEASE_FAILED), previews.issue.value)
        assertFalse(previews.stop())
        assertEquals(LivePreviewIssue("news", LivePreviewIssue.Reason.RELEASE_FAILED), previews.issue.value)
        repository.failRelease = false
        assertTrue(previews.stop())
        assertNull(previews.issue.value)
        assertEquals(listOf("session-news", "session-news", "session-news"), repository.released)
    }

    @Test fun leavingFocusBeforeDwellNeverCreatesPlayback() = runTest {
        val repository = FakePlaybackRepository()
        val previews = LivePreviewController(repository, backgroundScope, dwellMs = 1_000)
        previews.focus("adult", "news")
        previews.clearFocus("news")
        advanceTimeBy(1_500)
        runCurrent()
        assertEquals(emptyList<String>(), repository.created)
    }

    @Test fun exhaustedPlanShowsCapacityInsteadOfPlayingAnUncountedUrl() = runTest {
        val repository = FakePlaybackRepository().apply { atCapacity = true }
        val previews = LivePreviewController(repository, backgroundScope, dwellMs = 1_000)
        previews.focus("adult", "news")
        advanceTimeBy(1_000)
        runCurrent()

        assertNull(previews.active.value)
        assertEquals(LivePreviewIssue("news", LivePreviewIssue.Reason.CAPACITY), previews.issue.value)
        assertTrue(previews.stop())
        assertNull(previews.issue.value)
    }

    @Test fun adultChannelsNeverQualifyForFocusPreviewEvenAfterUnlock() {
        val normal = channel(adult = false, locked = false)
        val locked = channel(adult = true, locked = true)
        val unlocked = channel(adult = true, locked = false)
        assertTrue(canPreviewLiveChannel(normal))
        assertFalse(canPreviewLiveChannel(locked))
        assertFalse(canPreviewLiveChannel(unlocked))
    }

    private fun channel(adult: Boolean, locked: Boolean) = Channel(
        "channel", "Canal", "", "category", false, adult, "ATP", null, null,
        isLocked = locked,
    )

    @Test fun lateAuthorizationAfterFocusChangeIsReleasedAndRetriedIfReleaseFails() = runTest {
        val repository = FakePlaybackRepository()
        val pending = CompletableDeferred<Unit>()
        repository.blockNews = pending
        val previews = LivePreviewController(repository, backgroundScope, dwellMs = 1_000)
        previews.focus("adult", "news")
        advanceTimeBy(1_000)
        runCurrent()

        previews.focus("adult", "sports")
        repository.failRelease = true
        pending.complete(Unit)
        runCurrent()
        assertNull(previews.active.value)
        assertFalse(previews.stop())
        repository.failRelease = false
        assertTrue(previews.stop())
        assertEquals(listOf("session-news", "session-news", "session-news", "session-news"), repository.released)
    }

    @Test fun stalledAuthorizationDoesNotBlockTheRemoteControlIndefinitely() = runTest {
        val repository = FakePlaybackRepository().apply { blockNews = CompletableDeferred() }
        val previews = LivePreviewController(repository, backgroundScope, dwellMs = 1_000)
        previews.focus("adult", "news")
        advanceTimeBy(1_000)
        runCurrent()

        advanceTimeBy(8_000)
        runCurrent()
        assertEquals(LivePreviewIssue("news", LivePreviewIssue.Reason.UNAVAILABLE), previews.issue.value)
        assertTrue(previews.stop())
    }

    @Test fun decoderErrorReleasesTheLeaseAndExplainsPreviewFailure() = runTest {
        val repository = FakePlaybackRepository()
        val previews = LivePreviewController(repository, backgroundScope, dwellMs = 1_000)
        previews.focus("adult", "news")
        advanceTimeBy(1_000)
        runCurrent()

        previews.playbackFailed()
        runCurrent()
        assertNull(previews.active.value)
        assertEquals(listOf("session-news"), repository.released)
        assertEquals(LivePreviewIssue("news", LivePreviewIssue.Reason.UNAVAILABLE), previews.issue.value)
    }

    private class FakePlaybackRepository : PlaybackRepository {
        val created = mutableListOf<String>()
        val released = mutableListOf<String>()
        var failRelease = false
        var atCapacity = false
        var blockNews: CompletableDeferred<Unit>? = null

        override suspend fun requestPlayback(content: PlayableContent, profileId: String): AppResult<PlaybackInfo> {
            val channelId = (content as PlayableContent.LiveChannel).channelId
            if (channelId == "news") blockNews?.await()
            created += "$profileId:$channelId"
            if (atCapacity) return AppResult.Failure(com.tecnocable.go.core.result.AppError.ConcurrentStreamLimit)
            return AppResult.Success(PlaybackInfo("https://example.test/$channelId.m3u8", null, StreamType.HLS, "session-$channelId", 30))
        }

        override suspend fun heartbeat(playbackId: String): AppResult<Unit> = AppResult.Success(Unit)

        override suspend fun release(playbackId: String): AppResult<Unit> {
            released += playbackId
            return if (failRelease) AppResult.Failure(com.tecnocable.go.core.result.AppError.PlaybackFailed)
            else AppResult.Success(Unit)
        }
    }
}
