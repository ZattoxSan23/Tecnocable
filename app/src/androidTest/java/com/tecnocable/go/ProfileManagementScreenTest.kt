package com.tecnocable.go

import androidx.compose.ui.input.key.Key
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performKeyInput
import com.tecnocable.go.domain.model.MaturityLevel
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.presentation.screens.profiles.PinMode
import com.tecnocable.go.presentation.screens.profiles.PinStep
import com.tecnocable.go.presentation.screens.profiles.ProfileDraft
import com.tecnocable.go.presentation.screens.profiles.ProfileManagementScreen
import com.tecnocable.go.presentation.screens.profiles.ProfileManagementUiState
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

class ProfileManagementScreenTest {
    @get:Rule val composeRule = createComposeRule()

    @Test
    fun pinPadStartsFocusedAndSendsTheDpadDigitWithoutDisplayingIt() {
        val digits = mutableListOf<Int>()
        composeRule.setContent {
            TecnocableTheme {
                var pinCount by remember { mutableIntStateOf(0) }
                ManagementScreen(
                    state = ProfileManagementUiState.Editing(
                        draft = ProfileDraft(),
                        pinMode = PinMode.UNLOCK,
                        pinStep = PinStep.ENTER,
                        pinDigitCount = pinCount,
                    ),
                    onAppendPin = { digit ->
                        digits += digit
                        pinCount++
                    },
                )
            }
        }

        composeRule.onNodeWithTag("profile-management-pin-1").assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.onNodeWithText("1 de 4 dígitos ingresados").assertExists()
        composeRule.runOnIdle { assertEquals(listOf(1), digits) }
    }

    @Test
    fun listExposesCreateAndEditActionsWithoutAParentalPinValue() {
        val edited = mutableListOf<String>()
        composeRule.setContent {
            TecnocableTheme {
                var state by remember {
                    mutableStateOf<ProfileManagementUiState>(
                        ProfileManagementUiState.List(
                            profiles = listOf(Profile("p1", "u1", "Principal", ProfileType.ADULT, "blue", MaturityLevel.ADULT)),
                            canCreate = true,
                        ),
                    )
                }
                ManagementScreen(
                    state = state,
                    onEdit = { profileId ->
                        edited += profileId
                        state = ProfileManagementUiState.Editing(ProfileDraft(id = profileId))
                    },
                )
            }
        }

        composeRule.onNodeWithTag("profile-management-edit-p1").assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle {
            assertEquals(listOf("p1"), edited)
        }
    }

    @Test
    fun editorOnlyExposesNameTypeAndColor() {
        composeRule.setContent {
            TecnocableTheme {
                ManagementScreen(
                    state = ProfileManagementUiState.Editing(draft = ProfileDraft()),
                )
            }
        }

        composeRule.onNodeWithTag("profile-management-name").assertExists()
        composeRule.onNodeWithTag("profile-management-type-kids").assertExists()
        composeRule.onNodeWithTag("profile-management-avatar-cyan").assertExists()
        composeRule.onNodeWithTag("profile-management-maturity-7").assertDoesNotExist()
    }

    @Test
    fun principalAdultManagementShowsGeneratePinAction() {
        composeRule.setContent {
            TecnocableTheme {
                ManagementScreen(
                    state = ProfileManagementUiState.List(
                        profiles = listOf(Profile("main", "u1", "Principal", ProfileType.ADULT, "cyan", MaturityLevel.ADULT, isPrincipal = true)),
                        canCreate = true,
                        canGenerateAdultPin = true,
                    ),
                )
            }
        }
        composeRule.onNodeWithTag("profile-management-generate-adult-pin").assertExists()
    }

    @androidx.compose.runtime.Composable
    private fun ManagementScreen(
        state: ProfileManagementUiState,
        onCreate: () -> Unit = {},
        onEdit: (String) -> Unit = {},
        onAppendPin: (Int) -> Unit = {},
    ) {
        ProfileManagementScreen(
            uiState = state,
            onBack = {},
            onRetry = {},
            onCreate = onCreate,
            onEdit = onEdit,
            onChangePin = {},
            onCancelEditing = {},
            onUpdateName = {},
            onSelectType = {},
            onSelectAvatar = {},
            onSaveDraft = {},
            onAppendPin = onAppendPin,
            onDeletePin = {},
            onSubmitPin = {},
            onCancelPin = {},
        )
    }
}
