package com.tecnocable.go.presentation.screens.player

import androidx.compose.ui.layout.ContentScale
import androidx.media3.common.Player
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PlayerPresentationPolicyTest {
    @Test
    fun `startup artwork never crops channel content`() {
        assertEquals(ContentScale.Fit, playerStartupArtworkScale())
    }

    @Test
    fun `resume at the end of a shorter actual stream restarts safely`() {
        assertEquals(0L, safeInitialResumePositionMs(634_000L, 635_000L))
    }

    @Test
    fun `resume within the actual movie duration is preserved`() {
        assertEquals(634_000L, safeInitialResumePositionMs(634_000L, 8_880_000L))
        assertEquals(8_600_000L, safeInitialResumePositionMs(8_600_000L, 8_880_000L))
    }

    @Test
    fun `unknown actual duration does not seek blindly`() {
        assertEquals(0L, safeInitialResumePositionMs(634_000L, -1L))
    }

    @Test
    fun `ended player is a terminal state and play should restart it`() {
        assertEquals(MediaPlaybackState.Ended, mediaPlaybackState(Player.STATE_ENDED, false, MediaPlaybackState.Buffering))
        assertTrue(shouldRestartAfterEnd(Player.STATE_ENDED))
        assertFalse(shouldRestartAfterEnd(Player.STATE_READY))
    }

    @Test
    fun `playback diagnostic contains only safe state and error code`() {
        assertEquals("playback_error code=4003 live=false attempt=0", playerFailureDiagnostic(4003, false, 0))
    }
}
