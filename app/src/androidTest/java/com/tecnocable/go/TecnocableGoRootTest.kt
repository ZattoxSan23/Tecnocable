package com.tecnocable.go

import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithTag
import org.junit.Rule
import org.junit.Test

class TecnocableGoRootTest {
    @get:Rule
    val composeRule = createAndroidComposeRule<MainActivity>()

    @Test
    fun appLaunchesWithRootComposeContent() {
        composeRule.onNodeWithTag("tecnocable-go-root").assertIsDisplayed()
    }
}
