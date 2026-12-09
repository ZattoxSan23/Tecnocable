package com.tecnocable.go.presentation.screens.player

import androidx.media3.common.C
import org.junit.Assert.assertEquals
import org.junit.Test

class PlayerTrackStateTest {
    @Test
    fun audioAndSubtitleLabelsPreferTheProvidedTrackLabel() {
        assertEquals(
            "Español (5.1)",
            playerTrackLabel(C.TRACK_TYPE_AUDIO, "Español (5.1)", "es", height = 0, index = 0),
        )
    }

    @Test
    fun languageAndVideoFallbacksStayHumanReadableInSpanish() {
        assertEquals(
            "Inglés",
            playerTrackLabel(C.TRACK_TYPE_TEXT, null, "en", height = 0, index = 0),
        )
        assertEquals(
            "1080p",
            playerTrackLabel(C.TRACK_TYPE_VIDEO, null, null, height = 1080, index = 0),
        )
        assertEquals(
            "Pista 2",
            playerTrackLabel(C.TRACK_TYPE_TEXT, null, null, height = 0, index = 1),
        )
    }
}
