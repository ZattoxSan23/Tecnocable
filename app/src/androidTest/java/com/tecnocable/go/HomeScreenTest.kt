package com.tecnocable.go

import androidx.compose.ui.input.key.Key
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.assertIsSelected
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performKeyInput
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.presentation.screens.home.HomeChannelSection
import com.tecnocable.go.presentation.screens.home.HomeScreen
import com.tecnocable.go.presentation.screens.home.HomeUiState
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

class HomeScreenTest {
    @get:Rule
    val composeRule = createComposeRule()

    @Test
    fun firstCardReceivesFocusAndDpadNavigatesRows() {
        composeRule.setContent {
            TecnocableTheme {
                HomeScreen(uiState = catalog(), onChannelFocused = {}, onPlay = {}, onRetry = {})
            }
        }

        composeRule.onNodeWithTag("home-channel-one").assertIsFocused().assertIsSelected()
        composeRule.onNodeWithTag("home-channel-one")
            .performKeyInput { keyDown(Key.DirectionRight); keyUp(Key.DirectionRight) }
        composeRule.onNodeWithTag("home-channel-two").assertIsFocused().assertIsSelected()
        composeRule.onNodeWithTag("home-channel-two")
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
        composeRule.onNodeWithTag("home-channel-three").assertIsFocused()
    }

    @Test
    fun dpadOkPlaysFocusedChannelId() {
        var playedChannelId: String? = null
        composeRule.setContent {
            TecnocableTheme {
                HomeScreen(
                    uiState = catalog(),
                    onChannelFocused = {},
                    onPlay = { playedChannelId = it },
                    onRetry = {},
                )
            }
        }

        composeRule.onNodeWithTag("home-channel-one")
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }

        composeRule.runOnIdle { assertEquals("one", playedChannelId) }
    }

    private fun catalog() = HomeUiState.Success(
        profileName = "Principal",
        focusedChannelId = "one",
        sections = listOf(
            HomeChannelSection("news", "Noticias", listOf(channel("one"), channel("two"))),
            HomeChannelSection("sports", "Deportes", listOf(channel("three"))),
        ),
    )

    private fun channel(id: String) = Channel(
        id = id,
        name = "Canal $id",
        logoKey = "missing_logo",
        categoryId = "news",
        isFavorite = false,
        isAdult = false,
        currentProgram = null,
    )
}
