package com.tecnocable.go

import androidx.compose.ui.input.key.Key
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.assertIsSelected
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.onFirst
import androidx.compose.ui.test.performKeyInput
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.semantics.SemanticsActions
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.HomeContentSection
import com.tecnocable.go.presentation.screens.home.HomeScreen
import com.tecnocable.go.presentation.screens.home.HomeUiState
import com.tecnocable.go.presentation.screens.home.TopNavTab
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
                HomeScreen(uiState = catalog(), onContentFocused = {}, onPlay = {}, onRetry = {})
            }
        }

        composeRule.onNodeWithTag("home-content-one").assertIsFocused().assertIsSelected()
        composeRule.onNodeWithTag("home-content-one")
            .performKeyInput { keyDown(Key.DirectionRight); keyUp(Key.DirectionRight) }
        composeRule.onNodeWithTag("home-content-two").assertIsFocused().assertIsSelected()
        composeRule.onNodeWithTag("home-content-two")
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
        composeRule.onNodeWithTag("home-content-three").assertIsFocused()
    }

    @Test
    fun dpadOkPlaysFocusedChannelId() {
        var playedChannelId: String? = null
        composeRule.setContent {
            TecnocableTheme {
                HomeScreen(
                    uiState = catalog(),
                    onContentFocused = {},
                    onPlay = { playedChannelId = (it as PlayableContent.LiveChannel).channelId },
                    onRetry = {},
                )
            }
        }

        composeRule.onNodeWithTag("home-content-one")
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }

        composeRule.runOnIdle { assertEquals("one", playedChannelId) }
    }

    @Test
    fun focusedChannelShowsLegalClassificationAndRating() {
        composeRule.setContent {
            TecnocableTheme {
                HomeScreen(uiState = catalog(), onContentFocused = {}, onPlay = {}, onRetry = {})
            }
        }

        composeRule.onAllNodesWithText("ATP").onFirst().assertIsDisplayed()
        composeRule.onAllNodesWithText("★ 8.0", substring = true).assertCountEquals(1)
    }

    @Test
    fun topNavigationShowsSelectedTabAndDispatchesFavorites() {
        var selected: TopNavTab? = null
        composeRule.setContent {
            TecnocableTheme {
                HomeScreen(catalog(), {}, {}, onTabSelected = { selected = it }, onRetry = {})
            }
        }

        composeRule.onNodeWithTag("home-tab-home").assertIsDisplayed().assertIsSelected()
        composeRule.onNodeWithTag("home-tab-mylist")
            .performSemanticsAction(SemanticsActions.RequestFocus)
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle { assertEquals(TopNavTab.MYLIST, selected) }
    }

    private fun catalog() = HomeUiState.Success(
        profileName = "Principal",
        heroContent = HomeContentItem.Live(channel("one")),
        focusedContentId = "one",
        sections = listOf(
            HomeContentSection("news", "Noticias", listOf(channel("one"), channel("two")).map(HomeContentItem::Live)),
            HomeContentSection("sports", "Deportes", listOf(channel("three")).map(HomeContentItem::Live)),
        ),
    )

    private fun channel(id: String) = Channel(
        id = id,
        name = "Canal $id",
        logoKey = "missing_logo",
        categoryId = "news",
        isFavorite = false,
        isAdult = false,
        ageRating = "ATP",
        rating = 8.0,
        currentProgram = null,
    )
}
