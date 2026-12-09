package com.tecnocable.go.presentation.advertising

import org.junit.Assert.*
import org.junit.Test

class PlaybackSignalStateTest {
    @Test fun eachOpportunityHasItsOwnVisibilityWindow() {
        val clock = AdVisibilityClock()
        clock.begin("first")
        assertFalse(clock.tick(0, true, 1f))
        assertTrue(clock.tick(2_000, true, 1f))
        clock.begin("first")
        assertFalse(clock.tick(4_000, true, 1f))
        clock.begin("second")
        assertFalse(clock.tick(10_000, true, 1f))
        assertTrue(clock.tick(12_000, true, 1f))
    }

    @Test fun sequenceStartsAtOneAndIncreasesThroughFailedDelivery() {
        val session = AudienceSession("profile", "playback")
        assertEquals(1L, session.next("PLAYING", true, 100L).sequence)
        assertEquals(2L, session.next("BUFFERING", true, 101L).sequence)
        assertEquals(3L, session.next("PLAYING", true, 102L).sequence)
    }

    @Test fun impressionRequiresContinuousVisiblePlayingTime() {
        val clock = AdVisibilityClock()
        assertFalse(clock.tick(0, true, 1f))
        assertFalse(clock.tick(1_500, true, .49f))
        assertFalse(clock.tick(2_000, true, 1f))
        assertFalse(clock.tick(3_999, true, 1f))
        assertTrue(clock.tick(4_000, true, 1f))
        assertFalse(clock.tick(5_000, true, 1f))
    }

    @Test fun pauseResetsImpressionWindow() {
        val clock = AdVisibilityClock()
        clock.tick(0, true, 1f)
        clock.tick(1_900, false, 1f)
        assertFalse(clock.tick(2_000, true, 1f))
        assertFalse(clock.tick(3_999, true, 1f))
        assertTrue(clock.tick(4_000, true, 1f))
    }
}
