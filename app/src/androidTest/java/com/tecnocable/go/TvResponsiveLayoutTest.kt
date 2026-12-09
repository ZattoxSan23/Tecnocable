package com.tecnocable.go

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.ui.Modifier
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.getUnclippedBoundsInRoot
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.unit.dp
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.presentation.screens.profiles.ProfileManagementScreen
import com.tecnocable.go.presentation.screens.profiles.ProfileManagementUiState
import com.tecnocable.go.presentation.screens.profiles.ProfileDraft
import com.tecnocable.go.presentation.screens.profiles.PinMode
import com.tecnocable.go.presentation.screens.profiles.ProfilesScreen
import com.tecnocable.go.presentation.screens.profiles.ProfilesUiState
import com.tecnocable.go.presentation.screens.account.AccountScreen
import com.tecnocable.go.presentation.screens.account.AccountServiceStatus
import com.tecnocable.go.presentation.screens.account.AccountUiState
import com.tecnocable.go.presentation.screens.home.TopNavTab
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.components.HeroSection
import com.tecnocable.go.presentation.screens.home.components.TvTopNavigation
import com.tecnocable.go.presentation.screens.home.AdultChannelPrompt
import com.tecnocable.go.presentation.screens.home.AdultPinDialog
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

class TvResponsiveLayoutTest {
    @get:Rule val composeRule = createComposeRule()

    private val adult = Profile("adult", "user", "Principal", ProfileType.ADULT, "cyan")

    @Test fun profileSelectorKeepsFocusedCardInsideCompactTvViewport() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(640.dp, 360.dp)) {
                    ProfilesScreen(
                        uiState = ProfilesUiState.Success("Familia", listOf(adult), adult.id),
                        onSelectProfile = {}, onRetry = {},
                    )
                }
            }
        }
        val card = composeRule.onNodeWithTag("profile-adult").getUnclippedBoundsInRoot()
        assertTrue("Profile card must fit the compact TV viewport: $card", card.bottom <= 360.dp)
        val avatar = composeRule.onNodeWithTag("profile-avatar", useUnmergedTree = true).getUnclippedBoundsInRoot()
        assertTrue("Avatar must fit inside its profile card", avatar.bottom <= card.bottom)
    }

    @Test fun managementActionsRemainReachableOnCompactTv() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(640.dp, 360.dp)) {
                    ProfileManagementScreen(
                        uiState = ProfileManagementUiState.List(listOf(adult), canCreate = true, canGenerateAdultPin = true),
                        onBack = {}, onRetry = {}, onCreate = {}, onEdit = {}, onChangePin = {},
                        onCancelEditing = {}, onUpdateName = {}, onSelectType = {}, onSelectAvatar = {},
                        onSaveDraft = {}, onAppendPin = {}, onDeletePin = {}, onSubmitPin = {}, onCancelPin = {},
                    )
                }
            }
        }
        composeRule.onNodeWithTag("profile-management-back").performScrollTo().assertIsDisplayed()
        val back = composeRule.onNodeWithTag("profile-management-back").getUnclippedBoundsInRoot()
        assertTrue("Back action must fit or scroll into compact viewport: $back", back.right <= 640.dp)
    }

    @Test fun pinPadCancelRemainsReachableOnCompactTv() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(640.dp, 360.dp)) {
                    ProfileManagementScreen(
                        uiState = ProfileManagementUiState.Editing(ProfileDraft(), pinMode = PinMode.ENTRY_SETUP),
                        onBack = {}, onRetry = {}, onCreate = {}, onEdit = {}, onChangePin = {},
                        onCancelEditing = {}, onUpdateName = {}, onSelectType = {}, onSelectAvatar = {},
                        onSaveDraft = {}, onAppendPin = {}, onDeletePin = {}, onSubmitPin = {}, onCancelPin = {},
                    )
                }
            }
        }
        composeRule.onNodeWithTag("profile-management-pin-cancel").performScrollTo().assertIsDisplayed()
    }

    @Test fun reauthenticationFieldsStayInsideNarrowTv() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(480.dp, 360.dp)) {
                    ProfileManagementScreen(
                        uiState = ProfileManagementUiState.AuthRequired(),
                        onBack = {}, onRetry = {}, onCreate = {}, onEdit = {}, onChangePin = {},
                        onCancelEditing = {}, onUpdateName = {}, onSelectType = {}, onSelectAvatar = {},
                        onSaveDraft = {}, onAppendPin = {}, onDeletePin = {}, onSubmitPin = {}, onCancelPin = {},
                    )
                }
            }
        }
        val password = composeRule.onNodeWithTag("profile-management-reauth-password").getUnclippedBoundsInRoot()
        assertTrue("Password field must fit narrow TV: $password", password.right <= 480.dp)
        composeRule.onNodeWithTag("profile-management-reauth-cancel").performScrollTo().assertIsDisplayed()
    }

    @Test fun profilePinActionsWrapInsideCompactTv() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(640.dp, 360.dp)) {
                    ProfileManagementScreen(
                        uiState = ProfileManagementUiState.Editing(
                            ProfileDraft(id = "adult", name = "Principal", type = ProfileType.ADULT,
                                hasProfilePin = true, adultPinConfigured = true),
                        ),
                        onBack = {}, onRetry = {}, onCreate = {}, onEdit = {}, onChangePin = {},
                        onCancelEditing = {}, onUpdateName = {}, onSelectType = {}, onSelectAvatar = {},
                        onSaveDraft = {}, onAppendPin = {}, onDeletePin = {}, onSubmitPin = {}, onCancelPin = {},
                    )
                }
            }
        }
        composeRule.onNodeWithTag("profile-entry-pin-recover").performScrollTo().assertIsDisplayed()
        val recover = composeRule.onNodeWithTag("profile-entry-pin-recover").getUnclippedBoundsInRoot()
        assertTrue("Profile PIN recovery action must fit compact TV: $recover", recover.right <= 640.dp)
    }

    @Test fun homeHeroLeavesRoomForChannelRailsOn720pTv() {
        val movie = Movie("movie", "Película", null, null, null, null, null, null,
            emptyList(), emptyList(), null, false)
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(960.dp, 540.dp)) {
                    HeroSection(HomeContentItem.VodMovie(movie), onPlay = {}, availableHeight = 540.dp,
                        previewEnabled = false)
                }
            }
        }
        val hero = composeRule.onNodeWithTag("home-hero").getUnclippedBoundsInRoot()
        assertTrue("Hero should leave room for a rail on 720p TV: $hero", hero.bottom - hero.top <= 320.dp)
    }

    @Test fun compactHeroKeepsPlayActionInsideArtwork() {
        val movie = Movie("movie", "Película de prueba con título largo", null, null, null, null, null, null,
            emptyList(), emptyList(), null, false)
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(640.dp, 360.dp)) {
                    HeroSection(HomeContentItem.VodMovie(movie), onPlay = {}, availableHeight = 360.dp,
                        previewEnabled = false)
                }
            }
        }
        val hero = composeRule.onNodeWithTag("home-hero").getUnclippedBoundsInRoot()
        val play = composeRule.onNodeWithTag("home-hero-play").getUnclippedBoundsInRoot()
        assertTrue("Play action must stay inside compact hero: $play / $hero", play.bottom <= hero.bottom)
        assertTrue("Compact hero must leave screen space for a rail", hero.bottom <= 240.dp)
    }

    @Test fun profileEntryPinCancelCanBeReachedOnCompactTv() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(640.dp, 360.dp)) {
                    ProfilesScreen(
                        uiState = ProfilesUiState.Success("Familia", listOf(adult), adult.id,
                            pendingPinProfileId = adult.id),
                        onSelectProfile = {}, onRetry = {},
                    )
                }
            }
        }
        composeRule.onNodeWithTag("profile-pin-cancel").performScrollTo().assertIsDisplayed()
    }

    @Test fun adultPinCancelCanBeReachedOnCompactTv() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(640.dp, 360.dp)) {
                    AdultPinDialog(AdultChannelPrompt("channel", "adult"),
                        onDismiss = {}, onDigit = {}, onDelete = {}, onSubmit = {})
                }
            }
        }
        composeRule.onNodeWithTag("adult-pin-cancel").performScrollTo().assertIsDisplayed()
    }

    @Test fun accountActionsFitWithinCompactTvWidth() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(640.dp, 360.dp)) {
                    AccountScreen(
                        uiState = AccountUiState.Success("Familia", "Familiar", 2, adult, AccountServiceStatus.Active),
                        onOpenProfiles = {}, onLogout = {}, onRetry = {},
                    )
                }
            }
        }
        val manage = composeRule.onNodeWithTag("account-manage-profiles").getUnclippedBoundsInRoot()
        val logout = composeRule.onNodeWithTag("account-logout").getUnclippedBoundsInRoot()
        assertTrue("Management action must stay within viewport: $manage", manage.right <= 640.dp)
        assertTrue("Logout action must stay within viewport: $logout", logout.right <= 640.dp)
    }

    @Test fun topNavigationKeepsAccountActionWithinNarrowTv() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(520.dp, 360.dp)) {
                    TvTopNavigation(TopNavTab.HOME, {}, "Principal", {})
                }
            }
        }
        val account = composeRule.onNodeWithTag("home-account").getUnclippedBoundsInRoot()
        assertTrue("Account button must remain inside navigation: $account", account.right <= 520.dp)
    }
}
