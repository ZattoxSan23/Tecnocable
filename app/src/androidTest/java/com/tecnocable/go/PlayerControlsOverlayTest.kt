package com.tecnocable.go

import androidx.compose.foundation.focusable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.remember
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.assertIsNotFocused
import androidx.compose.ui.test.captureToImage
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performKeyInput
import androidx.compose.ui.test.requestFocus
import androidx.compose.ui.graphics.toPixelMap
import androidx.media3.exoplayer.ExoPlayer
import com.tecnocable.go.presentation.screens.player.PlayerContent
import com.tecnocable.go.presentation.screens.player.PlayerOptionsSection
import com.tecnocable.go.presentation.screens.player.components.PlayerControlsOverlay
import com.tecnocable.go.presentation.screens.player.components.PlayerOptionsSheet
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

class PlayerControlsOverlayTest {
    @get:Rule
    val composeRule = createComposeRule()

    @Test
    fun finishingScrubRestoresPlayFocusWithoutWaitingForChromeToHide() {
        val screenFocus = FocusRequester()
        val scrubPosition = mutableStateOf<Long?>(null)
        composeRule.setContent {
            val context = LocalContext.current
            val player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                Box(Modifier.fillMaxSize().focusRequester(screenFocus).focusable()) {
                    PlayerControlsOverlay(
                        player = player,
                        content = movie(),
                        showControls = true,
                        interactionKey = 0L,
                        controlsLocked = false,
                        onBack = {},
                        onOpenSpeed = {},
                        onOpenAudioAndSubtitles = {},
                        onOpenMoreOptions = {},
                        onOpenEpisodes = {},
                        onPlayNextEpisode = {},
                        onPaused = {},
                        onDismiss = {},
                        scrubPositionMs = scrubPosition.value,
                    )
                }
            }
        }
        composeRule.onNodeWithTag("player-play-pause").assertIsFocused()
        composeRule.runOnIdle {
            scrubPosition.value = 10_000L
            screenFocus.requestFocus()
        }
        composeRule.onNodeWithTag("player-play-pause").assertDoesNotExist()
        composeRule.onNodeWithTag("player-secondary-actions").assertDoesNotExist()
        composeRule.runOnIdle { scrubPosition.value = null }
        composeRule.onNodeWithTag("player-play-pause").assertIsFocused()
    }

    @Test
    fun closingSpeedSheetReturnsFocusToItsOpeningButton() {
        val settingsOpen = mutableStateOf(false)
        composeRule.setContent {
            val context = LocalContext.current
            val player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                Box(Modifier.fillMaxSize()) {
                    PlayerControlsOverlay(
                        player = player,
                        content = movie(),
                        showControls = true,
                        interactionKey = 0L,
                        controlsLocked = settingsOpen.value,
                        onBack = {},
                        onOpenSpeed = { settingsOpen.value = true },
                        onOpenAudioAndSubtitles = {},
                        onOpenMoreOptions = {},
                        onOpenEpisodes = {},
                        onPlayNextEpisode = {},
                        onPaused = {},
                        onDismiss = {},
                    )
                    if (settingsOpen.value) {
                        PlayerOptionsSheet(player, movie(), PlayerOptionsSection.SPEED) {
                            settingsOpen.value = false
                        }
                    }
                }
            }
        }
        composeRule.onNodeWithTag("player-secondary-Speed")
            .requestFocus()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.onNodeWithTag("player-options-section-SPEED").assertIsFocused()
        composeRule.runOnIdle { settingsOpen.value = false }
        composeRule.onNodeWithTag("player-secondary-Speed").assertIsFocused()
    }

    @Test
    fun vodActionsOpenTheirOwnOptionsDestination() {
        var opened: PlayerOptionsSection? = null

        composeRule.setContent {
            val context = LocalContext.current
            val player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                PlayerControlsOverlay(
                    player = player,
                    content = movie(),
                    showControls = true,
                    interactionKey = 0L,
                    controlsLocked = false,
                    onBack = {},
                    onOpenSpeed = { opened = PlayerOptionsSection.SPEED },
                    onOpenAudioAndSubtitles = { opened = PlayerOptionsSection.AUDIO_AND_SUBTITLES },
                    onOpenMoreOptions = { opened = PlayerOptionsSection.MORE_OPTIONS },
                    onOpenEpisodes = {},
                    onPlayNextEpisode = {},
                    onPaused = {},
                    onDismiss = {},
                )
            }
        }

        composeRule.onNodeWithTag("player-secondary-Speed").assertIsDisplayed()
            .requestFocus()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle { assertEquals(PlayerOptionsSection.SPEED, opened) }

        composeRule.onNodeWithTag("player-secondary-AudioAndSubtitles")
            .requestFocus()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle { assertEquals(PlayerOptionsSection.AUDIO_AND_SUBTITLES, opened) }

        composeRule.onNodeWithTag("player-secondary-MoreOptions")
            .requestFocus()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle { assertEquals(PlayerOptionsSection.MORE_OPTIONS, opened) }
    }

    @Test
    fun visibleChromeStartsWithThePlayControlFocused() {
        composeRule.setContent {
            val context = LocalContext.current
            val player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                PlayerControlsOverlay(
                    player = player,
                    content = movie(),
                    showControls = true,
                    interactionKey = 0L,
                    controlsLocked = false,
                    onBack = {},
                    onOpenSpeed = {},
                    onOpenAudioAndSubtitles = {},
                    onOpenMoreOptions = {},
                    onOpenEpisodes = {},
                    onPlayNextEpisode = {},
                    onPaused = {},
                    onDismiss = {},
                )
            }
        }

        val play = composeRule.onNodeWithTag("player-play-pause").assertIsFocused()
        val pixels = play.captureToImage().toPixelMap()
        assertTrue("El foco del transporte debe verse cyan", (0 until pixels.height).any { y ->
            (0 until pixels.width).any { x ->
                val color = pixels[x, y]
                color.red >= .08f && color.red <= .25f && color.green > .7f && color.blue > .8f
            }
        })
    }

    @Test
    fun downFromPlayMovesToTheFirstSecondaryControl() {
        composeRule.setContent {
            val context = LocalContext.current
            val player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                PlayerControlsOverlay(
                    player = player,
                    content = movie(),
                    showControls = true,
                    interactionKey = 0L,
                    controlsLocked = false,
                    onBack = {},
                    onOpenSpeed = {},
                    onOpenAudioAndSubtitles = {},
                    onOpenMoreOptions = {},
                    onOpenEpisodes = {},
                    onPlayNextEpisode = {},
                    onPaused = {},
                    onDismiss = {},
                )
            }
        }

        composeRule.onNodeWithTag("player-play-pause")
            .requestFocus()
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }

        composeRule.onNodeWithTag("player-secondary-Speed").assertIsFocused()
    }

    private fun movie() = PlayerContent(
        id = "movie-1",
        title = "Película",
        description = null,
        ageRating = "ATP",
        rating = null,
        artworkUrl = null,
        logoUrl = null,
        currentProgram = null,
        isLive = false,
        durationSeconds = 3_600L,
    )
}
