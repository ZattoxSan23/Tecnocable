package com.tecnocable.go.presentation.screens.player

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PlayerPlaybackOptionsTest {
    @Test
    fun speedIsOfferedOnlyForVodWhenThePlayerSupportsIt() {
        assertTrue(canOfferPlaybackSpeed(isLive = false, commandAvailable = true))
        assertFalse(canOfferPlaybackSpeed(isLive = false, commandAvailable = false))
        assertFalse(canOfferPlaybackSpeed(isLive = true, commandAvailable = true))
    }

    @Test
    fun speedOptionsUseTheTvOrderAndNormalSpeedIsOneX() {
        assertEquals(listOf(.5f, .75f, 1f, 1.25f, 1.5f, 2f), tvSpeedOptions().map { it.speed })
        assertEquals(1f, tvSpeedOptions().single { it.isNormal }.speed)
    }

    @Test
    fun speedSelectionUsesToleranceForMedia3FloatValues() {
        assertTrue(isSelectedSpeed(current = 1.001f, option = 1f))
        assertFalse(isSelectedSpeed(current = 1.1f, option = 1f))
    }
}
