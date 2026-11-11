package com.tecnocable.go.presentation.screens.trailer

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class YouTubePlaybackEnvironmentTest {
    @Test fun emulatorWithUnsupportedYoutubeKeepsArtwork() {
        assertTrue(isUnsupportedYouTubeEmulator("google/sdk_google_atv_x86/emulator_x86_arm:16/BT2A.260319.001/15058170:user/dev-keys"))
    }

    @Test fun physicalTvStillAttemptsYoutubePreview() {
        assertFalse(isUnsupportedYouTubeEmulator("google/atv/atv:14/UP1A.231005.007/1234567:user/release-keys"))
    }
}
