package com.tecnocable.go.presentation.screens.player

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class PlaybackMarkerPolicyTest {
    @Test
    fun `shows intro action only within verified intro range`() {
        val state = playbackMarkerState(
            positionSeconds = 125,
            durationSeconds = 3_000,
            introStartSeconds = 120,
            introEndSeconds = 160,
            creditsStartSeconds = null,
            nextEpisodeAvailable = true,
        )

        assertTrue(state.showSkipIntro)
        assertFalse(state.showSkipCredits)
        assertFalse(state.showNextEpisode)
    }

    @Test
    fun `shows next episode at verified credits or natural ending`() {
        val credits = playbackMarkerState(2_800, 3_000, 0, 0, 2_800, true)
        val end = playbackMarkerState(2_993, 3_000, 0, 0, null, true)

        assertTrue(credits.showSkipCredits)
        assertTrue(credits.showNextEpisode)
        assertTrue(end.showNextEpisode)
    }

    @Test
    fun `does not schedule a marker loop when nothing can change`() {
        assertNull(
            markerPollingDelayMillis(
                positionSeconds = 300,
                durationSeconds = 3_000,
                introStartSeconds = 0,
                introEndSeconds = 0,
                creditsStartSeconds = null,
                nextEpisodeAvailable = false,
            ),
        )
    }

    @Test
    fun `slows marker polling until the next relevant boundary`() {
        assertEquals(
            5_000L,
            markerPollingDelayMillis(
                positionSeconds = 30,
                durationSeconds = 3_000,
                introStartSeconds = 600,
                introEndSeconds = 660,
                creditsStartSeconds = null,
                nextEpisodeAvailable = false,
            ),
        )
        assertEquals(
            250L,
            markerPollingDelayMillis(
                positionSeconds = 599,
                durationSeconds = 3_000,
                introStartSeconds = 600,
                introEndSeconds = 660,
                creditsStartSeconds = null,
                nextEpisodeAvailable = false,
            ),
        )
    }
}
