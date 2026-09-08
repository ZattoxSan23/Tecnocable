package com.tecnocable.go

import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertTextEquals
import androidx.compose.ui.test.hasStateDescription
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performKeyInput
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTextInput
import com.tecnocable.go.presentation.screens.login.LoginScreen
import com.tecnocable.go.presentation.screens.login.LoginUiState
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

class LoginScreenTest {
    @get:Rule
    val composeRule = createComposeRule()

    @Test
    fun loginStartsAtModeChoiceThenDpadTraversesCredentials() {
        composeRule.setContent {
            TecnocableTheme {
                LoginScreen(uiState = LoginUiState.Idle, onSubmit = { _, _ -> })
            }
        }

        composeRule.onNodeWithTag("login-manual-mode").assertIsFocused().performClick()
        val dni = composeRule.onNodeWithContentDescription("DNI")
        dni.assertIsFocused()

        dni.performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
        composeRule.onNodeWithContentDescription("Contraseña").assertIsFocused()

        composeRule.onNodeWithContentDescription("Contraseña")
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
        composeRule.onNodeWithTag("login-submit").assertIsFocused()
    }

    @Test
    fun invalidCredentialsShowLegibleErrorAndSubmitControl() {
        composeRule.setContent {
            TecnocableTheme {
                LoginScreen(uiState = LoginUiState.InvalidCredentials, onSubmit = { _, _ -> })
            }
        }

        openManualForm()

        composeRule.onNodeWithText("El DNI o la contraseña no son correctos.").assertIsDisplayed()
        composeRule.onNodeWithTag("login-submit").assertIsDisplayed()
    }

    @Test
    fun successfulRouteSignalClearsSensitiveFormValuesBeforeNavigation() {
        val clearSensitiveFields = mutableStateOf(false)

        composeRule.setContent {
            TecnocableTheme {
                LoginScreen(
                    uiState = LoginUiState.Idle,
                    clearSensitiveFields = clearSensitiveFields.value,
                    onSubmit = { _, _ -> },
                )
            }
        }
        openManualForm()
        composeRule.onNodeWithContentDescription("DNI").performTextInput("12345678")
        composeRule.onNodeWithContentDescription("Contraseña").performTextInput("123456")

        composeRule.runOnUiThread { clearSensitiveFields.value = true }

        composeRule.onNodeWithContentDescription("DNI").assertTextEquals("")
        composeRule.onNodeWithContentDescription("Contraseña").assertTextEquals("")
    }

    @Test
    fun submitKeepsDpadFocusOnButtonWhileAuthenticationIsInProgress() {
        val submitted = mutableStateOf(false)
        composeRule.setContent {
            TecnocableTheme {
                LoginScreen(
                    uiState = LoginUiState.Idle,
                    onSubmit = { _, _ -> submitted.value = true },
                )
            }
        }
        openManualForm()
        composeRule.onNodeWithContentDescription("DNI").performTextInput("12345678")
        composeRule.onNodeWithContentDescription("DNI")
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
        composeRule.onNodeWithContentDescription("Contraseña").performTextInput("123456")
        composeRule.onNodeWithContentDescription("Contraseña")
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }

        composeRule.onNodeWithTag("login-submit").performClick()

        composeRule.onNodeWithTag("login-submit").assertIsFocused()
        composeRule.runOnIdle { assertTrue(submitted.value) }
    }

    @Test
    fun dpadOkSubmitsAndKeepsLoadingButtonFocused() {
        val uiState = mutableStateOf<LoginUiState>(LoginUiState.Idle)
        composeRule.setContent {
            TecnocableTheme {
                LoginScreen(
                    uiState = uiState.value,
                    onSubmit = { _, _ -> uiState.value = LoginUiState.Loading },
                )
            }
        }
        openManualForm()
        composeRule.onNodeWithContentDescription("DNI").performTextInput("12345678")
        composeRule.onNodeWithContentDescription("DNI")
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
        composeRule.onNodeWithContentDescription("Contraseña").performTextInput("123456")
        composeRule.onNodeWithContentDescription("Contraseña")
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }

        composeRule.onNodeWithTag("login-submit")
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }

        composeRule.onNodeWithTag("login-submit").assertIsFocused()
        composeRule.onNode(hasStateDescription("Iniciando sesión")).assertIsDisplayed()
    }

    private fun openManualForm() {
        composeRule.onNodeWithTag("login-manual-mode").performClick()
    }
}
