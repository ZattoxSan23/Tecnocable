package com.tecnocable.go

import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.hasClickAction
import androidx.compose.ui.test.hasStateDescription
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithText
import com.tecnocable.go.presentation.screens.splash.SplashScreen
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Rule
import org.junit.Test

class SplashScreenTest {
    @get:Rule
    val composeRule = createComposeRule()

    @Test
    fun splashShowsBrandAndAccessibleProgressWithoutTouchActions() {
        composeRule.setContent {
            TecnocableTheme { SplashScreen() }
        }

        composeRule.onNodeWithText("TECNOCABLE").assertIsDisplayed()
        composeRule.onNodeWithText("GO").assertIsDisplayed()
        composeRule.onNode(hasStateDescription("Cargando")).assertIsDisplayed()
        composeRule.onAllNodes(hasClickAction()).assertCountEquals(0)
    }
}
