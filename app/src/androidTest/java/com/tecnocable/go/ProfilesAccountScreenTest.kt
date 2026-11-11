package com.tecnocable.go

import androidx.compose.ui.input.key.Key
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performKeyInput
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.presentation.screens.account.AccountServiceStatus
import com.tecnocable.go.presentation.screens.account.AccountScreen
import com.tecnocable.go.presentation.screens.account.AccountUiState
import com.tecnocable.go.presentation.screens.profiles.ProfilesScreen
import com.tecnocable.go.presentation.screens.profiles.ProfilesUiState
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

class ProfilesAccountScreenTest {
    @get:Rule val composeRule = createComposeRule()

    @Test fun lockedProfilePinDialogStartsOnFirstDpadDigit() {
        val adult = profile("adult", "Principal", ProfileType.ADULT).copy(hasProfilePin = true)
        composeRule.setContent {
            TecnocableTheme {
                ProfilesScreen(
                    ProfilesUiState.Success("Familia Santos", listOf(adult), adult.id, pendingPinProfileId = adult.id),
                    onSelectProfile = {}, onRetry = {},
                )
            }
        }
        composeRule.onNodeWithTag("profile-pin-dialog").assertExists()
        composeRule.onNodeWithTag("profile-pin-digit-1").assertIsFocused()
    }

    @Test
    fun selectedProfileReceivesFocusAndOkSelectsIt() {
        var selectedId: String? = null
        val adult = profile("adult", "Principal", ProfileType.ADULT)
        val kids = profile("kids", "Peques", ProfileType.KIDS)
        composeRule.setContent {
            TecnocableTheme {
                ProfilesScreen(
                    ProfilesUiState.Success("Familia Santos", listOf(adult, kids), adult.id),
                    onSelectProfile = { selectedId = it },
                    onRetry = {},
                )
            }
        }

        composeRule.onNodeWithTag("profile-adult").assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle { assertEquals("adult", selectedId) }
    }

    @Test
    fun returningFromManagementRestoresFocusToTheManagementCard() {
        var focusRestored = 0
        val adult = profile("adult", "Principal", ProfileType.ADULT)
        composeRule.setContent {
            TecnocableTheme {
                ProfilesScreen(
                    uiState = ProfilesUiState.Success("Familia Santos", listOf(adult), adult.id),
                    onSelectProfile = {},
                    onRetry = {},
                    requestManagementFocus = true,
                    onManagementFocusHandled = { focusRestored++ },
                )
            }
        }

        composeRule.onNodeWithTag("profiles-manage").assertIsFocused()
        composeRule.runOnIdle { assertEquals(1, focusRestored) }
    }

    @Test
    fun accountActionsAreReachableWithDpad() {
        var openedProfiles = 0
        var loggedOut = 0
        composeRule.setContent {
            TecnocableTheme {
                AccountScreen(
                    uiState = AccountUiState.Success(
                        accountName = "Familia Santos",
                        planName = "Plan Familiar",
                        maxConcurrentStreams = 2,
                        profile = profile("adult", "Principal", ProfileType.ADULT),
                        serviceStatus = AccountServiceStatus.Active,
                    ),
                    onOpenProfiles = { openedProfiles++ },
                    onLogout = { loggedOut++ },
                    onRetry = {},
                )
            }
        }

        composeRule.onNodeWithTag("account-change-profile").assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionRight); keyUp(Key.DirectionRight) }
        composeRule.onNodeWithTag("account-manage-profiles").assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionRight); keyUp(Key.DirectionRight) }
        composeRule.onNodeWithTag("account-logout").assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle {
            assertEquals(0, openedProfiles)
            assertEquals(1, loggedOut)
        }
    }

    @Test
    fun accountManagementActionIsReachableWithDpad() {
        var openedManagement = 0
        composeRule.setContent {
            TecnocableTheme {
                AccountScreen(
                    uiState = AccountUiState.Success(
                        accountName = "Familia Santos",
                        planName = "Plan Familiar",
                        maxConcurrentStreams = 2,
                        profile = profile("adult", "Principal", ProfileType.ADULT),
                        serviceStatus = AccountServiceStatus.Active,
                    ),
                    onOpenProfiles = {},
                    onLogout = {},
                    onRetry = {},
                    onOpenProfileManagement = { openedManagement++ },
                )
            }
        }

        composeRule.onNodeWithTag("account-change-profile")
            .performKeyInput { keyDown(Key.DirectionRight); keyUp(Key.DirectionRight) }
        composeRule.onNodeWithTag("account-manage-profiles").assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle { assertEquals(1, openedManagement) }
    }

    @Test
    fun accountLabelsTeenProfileAsAdolescent() {
        composeRule.setContent {
            TecnocableTheme {
                AccountScreen(
                    uiState = AccountUiState.Success(
                        accountName = "Familia Santos",
                        planName = "Plan Familiar",
                        maxConcurrentStreams = 2,
                        profile = profile("teen", "Alex", ProfileType.TEEN),
                        serviceStatus = AccountServiceStatus.Active,
                    ),
                    onOpenProfiles = {}, onLogout = {}, onRetry = {},
                )
            }
        }
        composeRule.onNodeWithText("Perfil adolescente").assertExists()
    }

    private fun profile(id: String, name: String, type: ProfileType) =
        Profile(id, "user", name, type, "avatar_$id")
}
