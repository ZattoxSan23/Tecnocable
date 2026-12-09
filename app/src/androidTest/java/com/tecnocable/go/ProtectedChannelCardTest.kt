package com.tecnocable.go

import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.LivePreviewIssue
import com.tecnocable.go.presentation.screens.home.components.ChannelPosterCard
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Rule
import org.junit.Test
import org.junit.Assert.assertEquals

class ProtectedChannelCardTest {
    @get:Rule val composeRule = createComposeRule()

    @Test fun lockedAdultChannelShowsLockWithoutStartingPreview() {
        val protectedChannel = Channel(
            id = "adult-one", name = "Contenido protegido 18+", logoKey = "",
            categoryId = "adults", isFavorite = false, isAdult = true,
            ageRating = "18+", rating = null, currentProgram = null,
            isLocked = true, requiresAdultPin = true,
        )
        composeRule.setContent {
            TecnocableTheme {
                ChannelPosterCard(
                    content = HomeContentItem.Live(protectedChannel),
                    onClick = {}, onToggleFavorite = {}, onFocused = {},
                    focusRequester = FocusRequester(), favorite = false,
                )
            }
        }
        composeRule.onNodeWithTag("adult-channel-lock", useUnmergedTree = true).assertExists()
        composeRule.onNodeWithTag("live-preview-adult-one").assertDoesNotExist()
    }

    @Test fun normalChannelReportsDpadFocusForAuthorizedPreview() {
        val requester = FocusRequester()
        var focusEvents = 0
        val normal = Channel("news", "Noticias", "", "news", false, false, "ATP", null, null)
        composeRule.setContent {
            TecnocableTheme {
                ChannelPosterCard(
                    content = HomeContentItem.Live(normal), onClick = {}, onToggleFavorite = {},
                    onFocused = {}, focusRequester = requester, favorite = false,
                    onLiveFocusChanged = { _, focused -> if (focused) focusEvents++ },
                )
            }
        }
        composeRule.runOnIdle { requester.requestFocus() }
        composeRule.runOnIdle { assertEquals(1, focusEvents) }
    }

    @Test fun focusedChannelExplainsWhenThePlanHasNoFreeScreen() {
        val requester = FocusRequester()
        val normal = Channel("news", "Noticias", "", "news", false, false, "ATP", null, null)
        composeRule.setContent {
            TecnocableTheme {
                ChannelPosterCard(
                    content = HomeContentItem.Live(normal), onClick = {}, onToggleFavorite = {},
                    onFocused = {}, focusRequester = requester, favorite = false,
                    livePreviewIssue = LivePreviewIssue("news", LivePreviewIssue.Reason.CAPACITY),
                )
            }
        }
        composeRule.runOnIdle { requester.requestFocus() }
        composeRule.onNodeWithTag("live-preview-issue-news", useUnmergedTree = true).assertExists()
    }
}
