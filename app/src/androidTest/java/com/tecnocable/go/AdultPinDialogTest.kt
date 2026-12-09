package com.tecnocable.go

import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.assertTextEquals
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performKeyInput
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import com.tecnocable.go.presentation.screens.home.AdultChannelPrompt
import com.tecnocable.go.presentation.screens.home.AdultPinDialog
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Rule
import org.junit.Test

class AdultPinDialogTest {
    @get:Rule val composeRule = createComposeRule()

    @Test fun pinDialogStartsFocusedForDpadAndAcceptsFourDigits() {
        var digits by mutableStateOf("")
        var submitted: String? = null
        composeRule.setContent {
            TecnocableTheme {
                AdultPinDialog(
                    AdultChannelPrompt("adult", "profile", pinDigitCount = digits.length),
                    onDismiss = {},
                    onDigit = { if (digits.length < 4) digits += it },
                    onDelete = { digits = digits.dropLast(1) },
                    onSubmit = { submitted = digits },
                )
            }
        }
        composeRule.onNodeWithTag("adult-pin-digit-1").assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.onNodeWithTag("adult-pin-count").assertTextEquals("1 de 4 dígitos ingresados")
        repeat(3) {
            composeRule.onNodeWithTag("adult-pin-digit-1")
                .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        }
        composeRule.onNodeWithTag("adult-pin-count").assertTextEquals("4 de 4 dígitos ingresados")
        composeRule.onNodeWithTag("adult-pin-submit").assertExists()
    }
}
