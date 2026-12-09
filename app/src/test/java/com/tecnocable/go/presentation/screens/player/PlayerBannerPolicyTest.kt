package com.tecnocable.go.presentation.screens.player

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PlayerBannerPolicyTest {
    @Test fun onlyActivePlaybackWithoutChromeCanShowBanner() {
        assertTrue(shouldShowPlaybackBanner(true, false, false, false, false))
        assertFalse(shouldShowPlaybackBanner(false, false, false, false, false))
        assertFalse(shouldShowPlaybackBanner(true, true, false, false, false))
        assertFalse(shouldShowPlaybackBanner(true, false, true, false, false))
        assertFalse(shouldShowPlaybackBanner(true, false, false, true, false))
        assertFalse(shouldShowPlaybackBanner(true, false, false, false, true))
    }
}
