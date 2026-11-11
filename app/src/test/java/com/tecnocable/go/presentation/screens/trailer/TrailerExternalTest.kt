package com.tecnocable.go.presentation.screens.trailer

import kotlinx.coroutines.test.runTest
import org.junit.Assert.*
import org.junit.Test

class TrailerExternalTest {
    @Test fun deniedParentCannotLaunchExternalApp() = runTest {
        var launched = false
        val events = mutableListOf<String>()
        val lifecycle = TrailerLifecycle { kind, code -> events += "$kind:$code" }
        lifecycle.open()
        assertFalse(openExternalTrailer({ false }, { launched = true }, lifecycle))
        assertFalse(launched)
        assertEquals(listOf("OPEN:null"), events)
    }
    @Test fun manualFallbackAfterPlayingClosesAsExternalOnce() = runTest {
        val events = mutableListOf<String>()
        val lifecycle = TrailerLifecycle { kind, code -> events += "$kind:$code" }
        lifecycle.open()
        lifecycle.youtubeState(1) // Provider state may coexist with a black picture.
        var checks = 0
        assertTrue(openExternalTrailer({ checks++; true }, { events += "LAUNCH" }, lifecycle))
        lifecycle.close()
        assertEquals(1, checks)
        assertEquals(listOf("OPEN:null", "START:null", "LAUNCH", "ERROR:EXTERNAL"), events)
    }
}
