package com.tecnocable.go

import androidx.compose.ui.input.key.Key
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performKeyInput
import com.tecnocable.go.presentation.screens.player.PlayerScreen
import com.tecnocable.go.presentation.screens.player.PlayerUiMessage
import com.tecnocable.go.presentation.screens.player.PlayerUiState
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

class PlayerScreenTest {
    @get:Rule
    val composeRule = createComposeRule()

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
}
