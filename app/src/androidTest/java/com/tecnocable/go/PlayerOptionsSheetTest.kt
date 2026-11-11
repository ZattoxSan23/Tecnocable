package com.tecnocable.go

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.focusable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.assertIsNotFocused
import androidx.compose.ui.test.captureToImage
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.onAllNodesWithTag
import androidx.compose.ui.test.performKeyInput
import androidx.compose.ui.test.requestFocus
import androidx.compose.ui.graphics.toPixelMap
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.common.Format
import androidx.media3.common.MimeTypes
import androidx.media3.common.TrackGroup
import androidx.media3.common.TrackSelectionOverride
import androidx.media3.common.TrackSelectionParameters
import com.tecnocable.go.presentation.screens.player.PlayerContent
import com.tecnocable.go.presentation.screens.player.PlayerOptionsSection
import com.tecnocable.go.presentation.screens.player.isAutomaticVideoQualitySelection
import com.tecnocable.go.presentation.screens.player.isManuallySelectedVideoQuality
import com.tecnocable.go.presentation.screens.player.components.PlayerOptionsSheet
import com.tecnocable.go.presentation.screens.player.components.PlayerControlsOverlay
import com.tecnocable.go.presentation.screens.player.components.rememberPlayerTrackSnapshot
import com.tecnocable.go.presentation.theme.TecnocableTheme
import androidx.tv.material3.Text
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

class PlayerOptionsSheetTest {
    @get:Rule
    val composeRule = createComposeRule()

    @Test
    fun focusedSpeedHasTheTvCyanFocusIndicator() {
        composeRule.setContent {
            val context = LocalContext.current
            val player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                PlayerOptionsSheet(player, content(isLive = false), PlayerOptionsSection.SPEED, onDismiss = {})
            }
        }
        val speed = composeRule.onNodeWithTag("player-speed-0.5").requestFocus().assertIsFocused()
        val pixels = speed.captureToImage().toPixelMap()
        val hasCyan = (0 until pixels.height).any { y ->
            (0 until pixels.width).any { x ->
                val color = pixels[x, y]
                color.red >= .08f && color.red <= .25f && color.green > .7f && color.blue > .8f
            }
        }
        assertTrue("El foco debe verse cyan en TV", hasCyan)
    }

    @Test
    fun manualVideoOverrideRefreshesTheDisplayedSelectionWithoutTrackChange() {
        lateinit var player: ExoPlayer
        composeRule.setContent {
            val context = LocalContext.current
            player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            val snapshot = rememberPlayerTrackSnapshot(player)
            TecnocableTheme {
                Text(if (isAutomaticVideoQualitySelection(snapshot.parameters)) "Automática" else "Manual")
            }
        }
        composeRule.onNodeWithText("Automática").assertIsDisplayed()
        val group = TrackGroup(Format.Builder().setSampleMimeType(MimeTypes.VIDEO_H264).build())
        composeRule.runOnIdle {
            player.trackSelectionParameters = player.trackSelectionParameters.buildUpon()
                .addOverride(TrackSelectionOverride(group, 0))
                .build()
        }
        composeRule.onNodeWithText("Manual").assertIsDisplayed()
    }

    @Test
    fun autoQualityDependsOnManualOverrideNotOnThePlayingTrack() {
        val videoGroup = TrackGroup(
            Format.Builder().setSampleMimeType(MimeTypes.VIDEO_H264).setHeight(1080).build(),
        )
        val manual = TrackSelectionParameters.DEFAULT.buildUpon()
            .addOverride(TrackSelectionOverride(videoGroup, 0))
            .build()
        org.junit.Assert.assertTrue(isAutomaticVideoQualitySelection(TrackSelectionParameters.DEFAULT))
        org.junit.Assert.assertFalse(isAutomaticVideoQualitySelection(manual))
        org.junit.Assert.assertFalse(isManuallySelectedVideoQuality(TrackSelectionParameters.DEFAULT, videoGroup, 0))
        org.junit.Assert.assertTrue(isManuallySelectedVideoQuality(manual, videoGroup, 0))
    }

    @Test
    fun qualityWithoutVideoTracksDoesNotPretendToBeAdaptive() {
        composeRule.setContent {
            val context = LocalContext.current
            val player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                PlayerOptionsSheet(player, content(isLive = false), PlayerOptionsSection.MORE_OPTIONS, onDismiss = {})
            }
        }
        composeRule.onNodeWithText("Esta fuente no ofrece calidades para elegir.").assertIsDisplayed()
        composeRule.onAllNodesWithTag("player-quality-auto").assertCountEquals(0)
        composeRule.onNodeWithTag("player-options-section-MORE_OPTIONS")
            .assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
            .assertIsFocused()
    }

    @Test
    fun speedSheetKeepsUnderlyingEpisodesOutOfFocusTraversal() {
        var episodeOpens = 0
        composeRule.setContent {
            val context = LocalContext.current
            val player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                Box(Modifier.fillMaxSize()) {
                    PlayerControlsOverlay(
                        player = player,
                        content = content(isLive = false).copy(seriesId = "series-1"),
                        showControls = true,
                        interactionKey = 0L,
                        controlsLocked = true,
                        onBack = {},
                        onOpenSpeed = {},
                        onOpenAudioAndSubtitles = {},
                        onOpenMoreOptions = {},
                        onOpenEpisodes = { episodeOpens++ },
                        onPlayNextEpisode = {},
                        onPaused = {},
                        onDismiss = {},
                    )
                    PlayerOptionsSheet(player, content(isLive = false), PlayerOptionsSection.SPEED, onDismiss = {})
                }
            }
        }
        composeRule.onNodeWithTag("player-options-section-SPEED")
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
        composeRule.onNodeWithTag("player-speed-0.5")
            .assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
        composeRule.onAllNodesWithTag("player-secondary-Episodes").assertCountEquals(0)
        composeRule.runOnIdle { assertEquals(0, episodeOpens) }
    }

    @Test
    fun sheetFocusDoesNotEscapeToFocusablePlaybackBackground() {
        composeRule.setContent {
            val context = LocalContext.current
            val player = remember { ExoPlayer.Builder(context).build() }
            DisposableEffect(player) { onDispose { player.release() } }
            TecnocableTheme {
                Box(Modifier.fillMaxSize()) {
                    Box(Modifier.fillMaxSize().focusable().testTag("player-background"))
                    PlayerOptionsSheet(player, content(isLive = false), PlayerOptionsSection.SPEED, onDismiss = {})
                }
            }
        }
        val tab = composeRule.onNodeWithTag("player-options-section-SPEED").assertIsFocused()
        tab.performKeyInput {
            repeat(4) { keyDown(Key.DirectionUp); keyUp(Key.DirectionUp) }
        }
        composeRule.onNodeWithTag("player-background").assertIsNotFocused()
    }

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
        composeRule.onNodeWithTag("player-options-section-MORE_OPTIONS").assertIsDisplayed()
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
