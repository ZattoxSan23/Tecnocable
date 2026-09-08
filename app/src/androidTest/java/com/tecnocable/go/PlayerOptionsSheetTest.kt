package com.tecnocable.go

import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onAllNodesWithTag
import androidx.compose.ui.test.performKeyInput
import androidx.compose.ui.test.requestFocus
import androidx.media3.exoplayer.ExoPlayer
import com.tecnocable.go.presentation.screens.player.PlayerContent
import com.tecnocable.go.presentation.screens.player.PlayerOptionsSection
import com.tecnocable.go.presentation.screens.player.components.PlayerOptionsSheet
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

class PlayerOptionsSheetTest {
    @get:Rule
    val composeRule = createComposeRule()

    @Test
    fun movieSpeedOptionsAreRenderedInTheBottomSheet() {
        composeRule.setContent {
            val context = LocalContext.current
            val player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                PlayerOptionsSheet(
                    player = player,
                    content = content(isLive = false),
                    initialSection = PlayerOptionsSection.SPEED,
                    onDismiss = {},
                )
            }
        }

        composeRule.onNodeWithTag("player-options-sheet").assertIsDisplayed()
        composeRule.onNodeWithTag("player-options-speed").assertIsDisplayed()
        composeRule.onNodeWithTag("player-speed-1.0").assertIsDisplayed()
    }

    @Test
    fun liveOptionsHidePlaybackSpeed() {
        composeRule.setContent {
            val context = LocalContext.current
            val player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                PlayerOptionsSheet(
                    player = player,
                    content = content(isLive = true),
                    initialSection = PlayerOptionsSection.AUDIO_AND_SUBTITLES,
                    onDismiss = {},
                )
            }
        }

        composeRule.onNodeWithTag("player-options-sheet").assertIsDisplayed()
        composeRule.onNodeWithTag("player-options-audio-subtitles").assertIsDisplayed()
        composeRule.onAllNodesWithTag("player-options-speed").assertCountEquals(0)
    }

    @Test
    fun selectingSpeedChangesTheActivePlayerParameter() {
        lateinit var player: ExoPlayer

        composeRule.setContent {
            val context = LocalContext.current
            player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                PlayerOptionsSheet(
                    player = player,
                    content = content(isLive = false),
                    initialSection = PlayerOptionsSection.SPEED,
                    onDismiss = {},
                )
            }
        }

        composeRule.onNodeWithTag("player-speed-1.5")
            .requestFocus()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle {
            assertEquals(1.5f, player.playbackParameters.speed, .001f)
        }
    }

    @Test
    fun selectedSectionReceivesFocusAndDownReachesItsFirstOption() {
        composeRule.setContent {
            val context = LocalContext.current
            val player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                PlayerOptionsSheet(
                    player = player,
                    content = content(isLive = false),
                    initialSection = PlayerOptionsSection.SPEED,
                    onDismiss = {},
                )
            }
        }

        composeRule.onNodeWithTag("player-options-section-SPEED")
            .assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }

        composeRule.onNodeWithTag("player-speed-0.5").assertIsFocused()
    }

    private fun content(isLive: Boolean) = PlayerContent(
        id = "content-1",
        title = "Contenido",
        description = null,
        ageRating = "ATP",
        rating = null,
        artworkUrl = null,
        logoUrl = null,
        currentProgram = null,
        isLive = isLive,
        durationSeconds = if (isLive) null else 3_600L,
    )
}
