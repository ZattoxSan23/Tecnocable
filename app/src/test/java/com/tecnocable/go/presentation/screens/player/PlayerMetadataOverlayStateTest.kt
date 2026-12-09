package com.tecnocable.go.presentation.screens.player

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PlayerMetadataOverlayStateTest {
    @Test
    fun metadataOverlayShowsOnPlaybackStartAndHidesAfterTimeout() {
        val initial = PlayerMetadataOverlayState.onPlaybackStarted()

        assertTrue(initial.visible)
        assertFalse(initial.afterTimeout().visible)
    }

    @Test
    fun showingAgainCreatesANewTimerGeneration() {
        val initial = PlayerMetadataOverlayState.onPlaybackStarted()

        val refreshed = initial.showAgain()

        assertTrue(refreshed.visible)
        assertTrue(refreshed.generation > initial.generation)
    }
}
