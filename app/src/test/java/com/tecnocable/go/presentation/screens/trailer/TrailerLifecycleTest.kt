package com.tecnocable.go.presentation.screens.trailer

import org.junit.Assert.assertEquals
import org.junit.Test

class TrailerLifecycleTest {
    @Test fun readyDoesNotCountAsPlaybackAndActualStatesDeduplicate() {
        val events = mutableListOf<String>()
        val lifecycle = TrailerLifecycle { kind, _ -> events += kind }
        lifecycle.open()
        lifecycle.open()
        assertEquals(listOf("OPEN"), events)
        lifecycle.youtubeState(1)
        lifecycle.youtubeState(1)
        lifecycle.youtubeState(2)
        lifecycle.youtubeState(1)
        lifecycle.youtubeState(0)
        lifecycle.close()
        assertEquals(listOf("OPEN", "START", "END"), events)
    }
    @Test fun earlyExitAndTimeoutAreTerminalErrors() {
        for (code in listOf("EXIT", "LOAD_TIMEOUT")) {
            val events = mutableListOf<Pair<String, String?>>()
            val lifecycle = TrailerLifecycle { kind, error -> events += kind to error }
            lifecycle.open()
            if (code == "EXIT") lifecycle.close() else lifecycle.error(code)
            lifecycle.youtubeState(1)
            lifecycle.close()
            assertEquals(listOf("OPEN" to null, "ERROR" to code), events)
        }
    }
}
