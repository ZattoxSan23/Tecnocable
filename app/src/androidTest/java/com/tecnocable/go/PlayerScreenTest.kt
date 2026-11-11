package com.tecnocable.go

import androidx.compose.foundation.focusable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performKeyInput
import com.tecnocable.go.presentation.screens.player.PlayerScreen
import com.tecnocable.go.presentation.screens.player.PlayerContent
import com.tecnocable.go.presentation.screens.player.PlayerUiMessage
import com.tecnocable.go.presentation.screens.player.PlayerUiState
import com.tecnocable.go.presentation.screens.player.components.PlayerSkipMarkerButton
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

class PlayerScreenTest {
    @get:Rule
    val composeRule = createComposeRule()

    @Test
    fun skipIntroReceivesFocusAndActivatesWithOneRemoteSelect() {
        val rootFocus = FocusRequester()
        var clicks = 0
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.fillMaxSize().focusRequester(rootFocus).focusable()) {
                    PlayerSkipMarkerButton(
                        label = "Saltar intro",
                        tag = "player-skip-intro",
                        autoFocus = true,
                        onFocused = {},
                        onClick = { clicks++ },
                    )
                }
            }
        }
        composeRule.onNodeWithTag("player-skip-intro").assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle { assertEquals(1, clicks) }
    }

    @Test
    fun authorizationLoadingIsVisible() {
        composeRule.setContent {
            TecnocableTheme {
                PlayerScreen(PlayerUiState.Authorizing, onRetry = {})
            }
        }

        composeRule.onNodeWithText("Autorizando reproducción").assertIsDisplayed()
    }

    @Test
    fun deniedStateSupportsDpadRetry() {
        var retries = 0
        composeRule.setContent {
            TecnocableTheme {
                PlayerScreen(
                    uiState = PlayerUiState.Denied(PlayerUiMessage.ContentUnavailable),
                    onRetry = { retries++ },
                )
            }
        }

        composeRule.onNodeWithText("Este canal no está disponible.").assertIsDisplayed()
        composeRule.onNodeWithTag("player-retry")
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle { assertEquals(1, retries) }
    }

    @Test
    fun parentalUnlockShowsMaskedPinControlsAndInvalidFeedback() {
        composeRule.setContent {
            TecnocableTheme {
                PlayerScreen(
                    uiState = PlayerUiState.ParentalUnlock(channel(), invalidPin = true),
                    onRetry = {},
                    onSubmitParentalPin = {},
                )
            }
        }

        composeRule.onNodeWithText("Contenido protegido").assertIsDisplayed()
        composeRule.onNodeWithTag("parental-pin").assertIsDisplayed()
        composeRule.onNodeWithText("El PIN no es correcto.").assertIsDisplayed()
        composeRule.onNodeWithTag("parental-submit").assertIsDisplayed()
    }

    @Test
    fun parentalSetupOffersDpadNavigationToProfileManagement() {
        var openedManagement = 0
        composeRule.setContent {
            TecnocableTheme {
                PlayerScreen(
                    uiState = PlayerUiState.ParentalSetup(channel()),
                    onRetry = {},
                    onOpenProfileManagement = { openedManagement++ },
                )
            }
        }

        composeRule.onNodeWithText("Configura el control parental").assertIsDisplayed()
        composeRule.onNodeWithTag("player-parental-setup")
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle { assertEquals(1, openedManagement) }
    }

    private fun channel() = PlayerContent(
        id = "adult-one",
        title = "Canal Adulto",
        description = null,
        ageRating = "+18",
        rating = 8.2,
        artworkUrl = null,
        logoUrl = "channel_logo_placeholder",
        currentProgram = null,
        isLive = true,
    )
}
