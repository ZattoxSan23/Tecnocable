package com.tecnocable.go

import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.getUnclippedBoundsInRoot
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.presentation.screens.account.AccountScreen
import com.tecnocable.go.presentation.screens.account.AccountServiceStatus
import com.tecnocable.go.presentation.screens.account.AccountUiState
import com.tecnocable.go.presentation.screens.profiles.ProfileAvatar
import com.tecnocable.go.presentation.screens.home.TopNavTab
import com.tecnocable.go.presentation.screens.home.components.TvTopNavigation
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Rule
import org.junit.Test
import org.junit.Assert.assertEquals

class ProfileAvatarTest {
    @get:Rule val composeRule = createComposeRule()

    @Test
    fun avatarUsesTheFirstNonBlankLetterOfTheName() {
        composeRule.setContent {
            TecnocableTheme {
                ProfileAvatar(
                    profile = Profile(
                        id = "profile-1",
                        userId = "user-1",
                        name = " Ana",
                        type = ProfileType.ADULT,
                        avatarKey = "green",
                    ),
                )
            }
        }

        composeRule.onNodeWithText("A").assertExists()
    }

    @Test
    fun accountAvatarIsSquareAndInitialIsCentered() {
        val profile = Profile("profile-1", "user-1", " Ana", ProfileType.ADULT, "green")
        composeRule.setContent {
            TecnocableTheme {
                AccountScreen(
                    uiState = AccountUiState.Success(
                        accountName = "Familia Santos",
                        planName = "Plan Familiar",
                        maxConcurrentStreams = 2,
                        profile = profile,
                        serviceStatus = AccountServiceStatus.Active,
                    ),
                    onOpenProfiles = {},
                    onLogout = {},
                    onRetry = {},
                )
            }
        }

        val avatar = composeRule.onNodeWithTag("profile-avatar").getUnclippedBoundsInRoot()
        val initial = composeRule.onNodeWithTag("profile-avatar-initial").getUnclippedBoundsInRoot()
        assertEquals((avatar.right - avatar.left).value, (avatar.bottom - avatar.top).value, 1f)
        assertEquals((avatar.left + avatar.right).value, (initial.left + initial.right).value, 2f)
        assertEquals((avatar.top + avatar.bottom).value, (initial.top + initial.bottom).value, 2f)
    }

    @Test
    fun navbarProfileInitialIsCenteredInsideItsFocusTarget() {
        composeRule.setContent {
            TecnocableTheme {
                TvTopNavigation(TopNavTab.HOME, onTabSelected = {}, profileName = " Ana", onProfileClick = {})
            }
        }
        val button = composeRule.onNodeWithTag("home-account").getUnclippedBoundsInRoot()
        val initial = composeRule.onNodeWithTag("home-profile-initial", useUnmergedTree = true).getUnclippedBoundsInRoot()
        assertEquals((button.left + button.right).value, (initial.left + initial.right).value, 2f)
        assertEquals((button.top + button.bottom).value, (initial.top + initial.bottom).value, 2f)
    }
}
