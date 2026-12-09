package com.tecnocable.go.presentation.screens.player

import android.graphics.Color
import androidx.media3.common.C
import androidx.media3.common.PlaybackException
import androidx.media3.ui.AspectRatioFrameLayout
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.presentation.screens.player.components.primaryPlayerResizeMode
import com.tecnocable.go.presentation.screens.player.components.primaryPlayerShutterColor
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class TvPlayerConfigTest {
    @Test fun canonicalSourceMimeTypesDoNotDependOnUrlExtensions() {
        assertEquals("video/mp4", playbackMimeType(StreamType.PROGRESSIVE))
        assertEquals("application/x-mpegURL", playbackMimeType(StreamType.HLS))
        assertEquals("application/dash+xml", playbackMimeType(StreamType.valueOf("DASH")))
        assertEquals(null, playbackMimeType(StreamType.UNKNOWN))
    }

    @Test
    fun `default preview capacity is one until the current preview releases it`() {
        assertEquals(1, PreviewSlotManager.getMaxConcurrent())
        assertEquals(0, PreviewSlotManager.getActiveCount())
        assertTrue(PreviewSlotManager.tryAcquire())
        try {
            assertFalse(PreviewSlotManager.tryAcquire())
            assertEquals(1, PreviewSlotManager.getActiveCount())
        } finally {
            PreviewSlotManager.release()
        }
        assertTrue(PreviewSlotManager.tryAcquire())
        PreviewSlotManager.release()
        assertEquals(0, PreviewSlotManager.getActiveCount())
    }

    @Test
    fun `preview reuses its lease while its media changes`() {
        assertTrue(shouldAcquirePreviewSlot(hasSlot = false))
        assertEquals(false, shouldAcquirePreviewSlot(hasSlot = true))
    }

    @Test
    fun `silent preview never competes for audio focus`() {
        val policy = playerAudioPolicy(PlayerAudioRole.SILENT_PREVIEW)

        assertEquals(false, policy.handleAudioFocus)
        assertEquals(false, policy.audioTrackEnabled)
        assertEquals(0f, policy.volume)
    }

    @Test
    fun `primary playback owns audio focus at audible volume`() {
        val policy = playerAudioPolicy(PlayerAudioRole.PRIMARY)

        assertEquals(true, policy.handleAudioFocus)
        assertEquals(true, policy.audioTrackEnabled)
        assertEquals(1f, policy.volume)
    }

    @Test
    fun `primary playback preserves video aspect ratio`() {
        assertEquals(
            AspectRatioFrameLayout.RESIZE_MODE_FIT,
            primaryPlayerResizeMode(),
        )
    }

    @Test
    fun `primary playback uses a neutral shutter before its first frame`() {
        assertEquals(Color.BLACK, primaryPlayerShutterColor())
    }

    @Test
    fun `live profile starts faster and buffers less than VOD`() {
        val live = TvPlayerConfig.bufferProfile(StreamType.HLS)
        val vod = TvPlayerConfig.bufferProfile(StreamType.PROGRESSIVE)

        assertTrue(live.bufferForPlaybackMs <= vod.bufferForPlaybackMs)
        assertTrue(live.maxBufferMs < vod.maxBufferMs)
        assertTrue(live.minBufferMs <= live.maxBufferMs)
    }

    @Test
    fun `live playback starts with enough bandwidth estimate to evaluate hd tracks`() {
        assertTrue(requireNotNull(TvPlayerConfig.initialBitrateEstimate(StreamType.HLS)) >= 5_000_000L)
        assertEquals(null, TvPlayerConfig.initialBitrateEstimate(StreamType.PROGRESSIVE))
        assertEquals(null, TvPlayerConfig.initialBitrateEstimate(StreamType.UNKNOWN))
    }

    @Test
    fun `optimized tv profiles bound decoder memory without starving playback`() {
        val live = TvPlayerConfig.bufferProfile(StreamType.HLS)
        val vod = TvPlayerConfig.bufferProfile(StreamType.PROGRESSIVE)

        assertTrue(live.minBufferMs <= 10_000)
        assertTrue(live.maxBufferMs <= 24_000)
        assertTrue(vod.minBufferMs <= 15_000)
        assertTrue(vod.maxBufferMs <= 30_000)
        assertTrue(live.bufferForPlaybackMs >= 2_500)
        assertTrue(vod.bufferForPlaybackAfterRebufferMs >= 6_000)
    }

    @Test
    fun `authorization and missing source errors are not retried`() {
        for (status in listOf(401, 403, 404, 410)) {
            assertEquals(C.TIME_UNSET, TvLoadErrorPolicy.retryDelayMs(errorCount = 1, httpStatus = status))
        }
    }

    @Test
    fun `network retry uses bounded backoff`() {
        assertEquals(0L, TvLoadErrorPolicy.retryDelayMs(errorCount = 1, httpStatus = null))
        assertEquals(1_000L, TvLoadErrorPolicy.retryDelayMs(errorCount = 2, httpStatus = null))
        assertEquals(5_000L, TvLoadErrorPolicy.retryDelayMs(errorCount = 20, httpStatus = null))
    }

    @Test
    fun `live playback rejoins live edge after recoverable source failures`() {
        assertEquals(
            PlayerRecoveryAction.REJOIN_LIVE_EDGE,
            playerRecoveryAction(PlaybackException.ERROR_CODE_BEHIND_LIVE_WINDOW, isLive = true, attempt = 0),
        )
        assertEquals(
            PlayerRecoveryAction.REJOIN_LIVE_EDGE,
            playerRecoveryAction(PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_TIMEOUT, isLive = true, attempt = 1),
        )
    }

    @Test
    fun `audio renderer is rebuilt once but unsupported formats are not retried`() {
        assertEquals(
            PlayerRecoveryAction.REPREPARE_CURRENT_POSITION,
            playerRecoveryAction(PlaybackException.ERROR_CODE_AUDIO_TRACK_WRITE_FAILED, isLive = false, attempt = 0),
        )
        assertEquals(
            PlayerRecoveryAction.NONE,
            playerRecoveryAction(PlaybackException.ERROR_CODE_AUDIO_TRACK_WRITE_FAILED, isLive = false, attempt = 1),
        )
        assertEquals(
            PlayerRecoveryAction.NONE,
            playerRecoveryAction(PlaybackException.ERROR_CODE_DECODING_FORMAT_UNSUPPORTED, isLive = true, attempt = 0),
        )
    }
}
