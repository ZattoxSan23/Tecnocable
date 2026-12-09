package com.tecnocable.go

import androidx.compose.foundation.layout.Column
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.requestFocus
import androidx.tv.material3.Button
import androidx.tv.material3.Text
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.components.HeroPreviewPlayer
import com.tecnocable.go.presentation.screens.home.components.HeroSection
import com.tecnocable.go.presentation.screens.home.components.PosterPreviewPlayer
import com.tecnocable.go.presentation.screens.player.PreviewSlotManager
import com.tecnocable.go.presentation.theme.TecnocableTheme
import java.net.InetAddress
import java.net.ServerSocket
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test

class HeroPreviewTest {
    @get:Rule
    val composeRule = createComposeRule()

    private lateinit var server: ServerSocket
    private val visible = mutableStateOf(true)
    private val previewUrl get() = "http://127.0.0.1:${server.localPort}/trailer.mp4"

    @Before
    fun setUp() {
        // Keep the request pending so playback owns its lease without external media.
        server = ServerSocket(0, 8, InetAddress.getByName("127.0.0.1"))
        assertEquals(0, PreviewSlotManager.getActiveCount())
    }

    @After
    fun tearDown() {
        composeRule.runOnIdle { visible.value = false }
        composeRule.waitForIdle()
        server.close()
        assertEquals(0, PreviewSlotManager.getActiveCount())
    }

    @Test
    fun heroRetainsItsLeaseAndNeverReleasesAnotherPreviewLease() {
        val url = mutableStateOf<String?>(previewUrl)
        composeRule.setContent {
            if (visible.value) HeroPreviewPlayer(url.value, dwellTimeMs = 0)
        }
        composeRule.waitUntil(5_000) { PreviewSlotManager.getActiveCount() == 1 }
        composeRule.runOnIdle {
            assertEquals(1, PreviewSlotManager.getActiveCount())
            val acquiredAnother = PreviewSlotManager.tryAcquire()
            if (acquiredAnother) PreviewSlotManager.release()
            assertFalse("An active hero must exclude a second preview", acquiredAnother)
            url.value = null
        }
        composeRule.waitForIdle()
        assertEquals(0, PreviewSlotManager.getActiveCount())
        assertTrue(PreviewSlotManager.tryAcquire())
        try {
            composeRule.runOnIdle { visible.value = false }
            composeRule.waitForIdle()
            assertEquals("Disposing the old hero must not release another owner", 1, PreviewSlotManager.getActiveCount())
        } finally {
            PreviewSlotManager.release()
        }
    }

    @Test
    fun heroAcquiresOnlyWhileItsActionsActuallyHaveFocus() {
        setHeroContent()
        composeRule.onNodeWithTag("outside-hero").requestFocus()
        composeRule.onNodeWithTag("outside-hero").assertIsFocused()
        composeRule.onNodeWithTag("home-hero-preview").assertDoesNotExist()
        composeRule.mainClock.advanceTimeBy(1_000)
        composeRule.waitForIdle()
        composeRule.onNodeWithTag("home-hero-preview").assertDoesNotExist()
        assertEquals(0, PreviewSlotManager.getActiveCount())

        composeRule.onNodeWithTag("home-hero-play").requestFocus()
        composeRule.waitUntil(5_000) { PreviewSlotManager.getActiveCount() == 1 }
        composeRule.onNodeWithTag("home-hero-preview").assertExists()

        composeRule.onNodeWithTag("outside-hero").requestFocus()
        composeRule.waitForIdle()
        composeRule.onNodeWithTag("home-hero-preview").assertDoesNotExist()
        assertEquals(0, PreviewSlotManager.getActiveCount())
    }

    @Test
    fun focusedHeroStaysMountedWhileItsOwnPreviewUsesTheOnlySlot() {
        setHeroContent()
        composeRule.onNodeWithTag("home-hero-play").requestFocus()
        composeRule.waitUntil(5_000) { PreviewSlotManager.getActiveCount() == 1 }
        repeat(3) {
            composeRule.mainClock.advanceTimeBy(600)
            composeRule.waitForIdle()
            composeRule.onNodeWithTag("home-hero-preview").assertExists()
            assertEquals(1, PreviewSlotManager.getActiveCount())
        }
    }

    @Test
    fun heroAndCardShareOneSlotAndHandItOverOnDisposal() {
        val showHero = mutableStateOf(true)
        val showCard = mutableStateOf(false)
        val url = previewUrl
        composeRule.setContent {
            if (visible.value) Column {
                if (showHero.value) HeroPreviewPlayer(url, dwellTimeMs = 0)
                if (showCard.value) PosterPreviewPlayer(url, dwellTimeMs = 0)
            }
        }
        composeRule.waitUntil(5_000) { PreviewSlotManager.getActiveCount() == 1 }
        composeRule.runOnIdle { showCard.value = true }
        composeRule.mainClock.advanceTimeBy(1_000)
        composeRule.runOnIdle {
            assertEquals(1, PreviewSlotManager.getActiveCount())
            showHero.value = false
        }
        composeRule.waitForIdle()
        composeRule.waitUntil(5_000) { PreviewSlotManager.getActiveCount() == 1 }
        composeRule.runOnIdle { showCard.value = false }
        composeRule.waitForIdle()
        assertEquals(0, PreviewSlotManager.getActiveCount())
    }

    private fun setHeroContent() {
        val content = HomeContentItem.VodMovie(Movie(
            id = "hero", title = "Película", description = null, posterUrl = null,
            backdropUrl = null, year = 2026, durationSeconds = 60, ageRating = "ATP",
            genres = emptyList(), cast = emptyList(), director = null, isAdult = false,
            trailerUrl = previewUrl,
        ))
        composeRule.setContent {
            if (visible.value) TecnocableTheme {
                Column {
                    Button(onClick = {}, modifier = Modifier.testTag("outside-hero")) { Text("Inicio") }
                    HeroSection(content = content, onPlay = {})
                }
            }
        }
    }
}
