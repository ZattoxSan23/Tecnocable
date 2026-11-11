package com.tecnocable.go

import android.webkit.WebView
import android.widget.FrameLayout
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performKeyInput
import androidx.compose.ui.test.requestFocus
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.input.key.Key
import androidx.test.platform.app.InstrumentationRegistry
import com.tecnocable.go.presentation.screens.trailer.YouTubeExternalAction
import com.tecnocable.go.presentation.screens.trailer.releaseTrailerWebView
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test

class TrailerFallbackTest {
    @get:Rule val rule = createComposeRule()

    @Test fun manualActionIsVisibleWithoutPlaybackError() {
        var clicks = 0
        rule.setContent { TecnocableTheme { YouTubeExternalAction(available = true, onClick = { clicks++ }) } }
        rule.onNodeWithText("Abrir en YouTube")
            .assertIsDisplayed().requestFocus().assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        rule.onNodeWithText("Si no ves imagen o no escuchas sonido, puedes salir de Tecnocable y abrir la app YouTube.").assertIsDisplayed()
        rule.runOnIdle { assertEquals(1, clicks) }
    }

    @Test fun authorizingActionCannotLaunchAgainFromDpad() {
        var clicks = 0
        rule.setContent { TecnocableTheme { YouTubeExternalAction(available = true, enabled = false, onClick = { clicks++ }) } }
        rule.onNodeWithText("Abrir en YouTube")
            .assertIsDisplayed().requestFocus().assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        rule.runOnIdle { assertEquals(0, clicks) }
    }

    @Test fun missingYouTubeAppHasNoExternalAction() {
        rule.setContent { TecnocableTheme { YouTubeExternalAction(available = false, onClick = {}) } }
        rule.onNodeWithText("Abrir en YouTube").assertDoesNotExist()
    }

    @Test fun webViewDetachesBeforeDestroying() {
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val context = InstrumentationRegistry.getInstrumentation().targetContext
            val parent = FrameLayout(context)
            val view = object : WebView(context) {
                override fun destroy() { assertNull("WebView still attached at destroy", this.parent); super.destroy() }
            }
            parent.addView(view)
            releaseTrailerWebView(view)
            assertEquals(0, parent.childCount)
        }
    }
}
