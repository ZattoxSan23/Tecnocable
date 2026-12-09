package com.tecnocable.go.presentation.advertising

import com.tecnocable.go.domain.model.BannerAd
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class BannerCycleTest {
    @Test fun bannerAppearsBrieflyAndExitsFaster() {
        assertEquals(280, BANNER_ENTER_DURATION_MS)
        assertEquals(160, BANNER_EXIT_DURATION_MS)
    }

    @Test fun waitsAfterHidingBeforeShowingAgain() = runTest {
        val states = mutableListOf<Boolean>()
        val job = launch { runBannerCycle(BannerAd("ad", "https://example.test/ad.png", "", 3, 60)) { states += it } }
        runCurrent()
        assertEquals(listOf(true), states)
        advanceTimeBy(3_000)
        runCurrent()
        assertEquals(listOf(true, false), states)
        advanceTimeBy(59_999)
        runCurrent()
        assertEquals(listOf(true, false), states)
        advanceTimeBy(1)
        runCurrent()
        assertEquals(listOf(true, false, true), states)
        job.cancel()
    }

    @Test fun cancellationPreventsLaterImpressions() = runTest {
        val states = mutableListOf<Boolean>()
        val job = launch { runBannerCycle(BannerAd("ad", "https://example.test/ad.png", "", 3, 60)) { states += it } }
        runCurrent()
        job.cancel()
        advanceTimeBy(120_000)
        runCurrent()
        assertEquals(listOf(true), states)
    }

    @Test fun chromeTemporarilyHidesBannerWithoutRestartingItsThirtySecondExposure() = runTest {
        val states = mutableListOf<Boolean>()
        var enabled = true
        val job = launch {
            runBannerCycle(BannerAd("ad", "https://example.test/ad.png", "", 30, 60), { enabled }) {
                states += it
            }
        }
        runCurrent()
        advanceTimeBy(10_000)
        runCurrent()
        enabled = false
        advanceTimeBy(2_000)
        runCurrent()
        assertEquals(listOf(true), states)
        enabled = true
        advanceTimeBy(20_000)
        runCurrent()
        assertEquals(listOf(true, false), states)
        job.cancel()
    }
}
