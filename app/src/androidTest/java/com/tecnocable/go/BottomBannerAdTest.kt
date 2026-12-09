package com.tecnocable.go

import android.graphics.Bitmap
import android.graphics.Color
import android.net.Uri
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.getUnclippedBoundsInRoot
import androidx.compose.ui.test.captureToImage
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.unit.dp
import androidx.compose.ui.graphics.asAndroidBitmap
import androidx.test.platform.app.InstrumentationRegistry
import com.tecnocable.go.domain.model.BannerAd
import com.tecnocable.go.presentation.advertising.BottomBannerAd
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import java.io.File

class BottomBannerAdTest {
    @get:Rule val composeRule = createComposeRule()

    @Test fun gifUsesAnimatedDecoderAndKeepsItsFrames() = kotlinx.coroutines.runBlocking {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val context = instrumentation.targetContext
        val file = File(context.cacheDir, "banner-animation.gif")
        instrumentation.context.assets.open("banner-animation.gif").use { input ->
            file.outputStream().use { input.copyTo(it) }
        }
        try {
            val result = coil3.SingletonImageLoader.get(context).execute(
                coil3.request.ImageRequest.Builder(context).data(file).build(),
            )
            org.junit.Assert.assertTrue(result is coil3.request.SuccessResult)
            val drawable = (result.image as? coil3.DrawableImage)?.drawable
            org.junit.Assert.assertTrue(drawable is android.graphics.drawable.Animatable)
            (drawable as android.graphics.drawable.Animatable).stop()
        } finally {
            file.delete()
        }
    }

    @Test fun hiddenAndRemovedBannerStopsItsAnimatedDrawable() {
        val drawable = object : android.graphics.drawable.Animatable {
            var running = false
            override fun start() { running = true }
            override fun stop() { running = false }
            override fun isRunning() = running
        }
        val shown = androidx.compose.runtime.mutableStateOf(true)
        val attached = androidx.compose.runtime.mutableStateOf(true)
        composeRule.setContent {
            if (attached.value) com.tecnocable.go.presentation.advertising.BannerAnimation(drawable, shown.value)
        }
        composeRule.runOnIdle { org.junit.Assert.assertTrue(drawable.running); shown.value = false }
        composeRule.runOnIdle { org.junit.Assert.assertFalse(drawable.running); shown.value = true }
        composeRule.runOnIdle { org.junit.Assert.assertTrue(drawable.running); attached.value = false }
        composeRule.runOnIdle { org.junit.Assert.assertFalse(drawable.running) }
    }

    @Test fun playbackWaitsForAuthorizationAndStopsCountingWhenControlsOpen() {
        val file = File(InstrumentationRegistry.getInstrumentation().targetContext.cacheDir, "authorized-banner.png")
        Bitmap.createBitmap(160, 20, Bitmap.Config.ARGB_8888).apply {
            eraseColor(Color.RED)
            file.outputStream().use { compress(Bitmap.CompressFormat.PNG, 100, it) }
            recycle()
        }
        val ready = java.util.concurrent.atomic.AtomicBoolean(false)
        val ticks = java.util.concurrent.CopyOnWriteArrayList<Pair<Boolean, Float>>()
        val authorized = androidx.compose.runtime.mutableStateOf<String?>(null)
        val eligible = androidx.compose.runtime.mutableStateOf(true)
        val offer = com.tecnocable.go.domain.repository.Opportunity("test", Uri.fromFile(file).toString(), displaySeconds = 10)
        try {
            composeRule.setContent {
                TecnocableTheme {
                    Box(Modifier.size(800.dp, 450.dp)) {
                        com.tecnocable.go.presentation.advertising.AuthorizedPlaybackAd(
                            offer, authorized.value, eligible.value,
                            onImageReady = { _, _ -> ready.set(true) },
                            onImageError = { throw AssertionError("Valid PNG did not load") },
                            onVisibleTick = { _, visible, alpha -> ticks += visible to alpha },
                        )
                    }
                }
            }
            composeRule.waitUntil(10_000) { ready.get() }
            composeRule.runOnIdle {
                org.junit.Assert.assertTrue(ticks.none { it.first })
                authorized.value = offer.id
            }
            composeRule.waitUntil(10_000) { ticks.any { it.first && it.second >= .5f } }
            composeRule.runOnIdle { eligible.value = false }
            composeRule.waitUntil(10_000) { ticks.lastOrNull() == (false to 0f) }
        } finally {
            file.delete()
        }
    }

    @Test fun playbackImageFailureNeverReportsVisible() {
        val errors = java.util.concurrent.atomic.AtomicInteger(0)
        val visible = java.util.concurrent.atomic.AtomicBoolean(false)
        composeRule.setContent {
            TecnocableTheme {
                com.tecnocable.go.presentation.advertising.AuthorizedPlaybackAd(
                    com.tecnocable.go.domain.repository.Opportunity("invalid", "file:///missing-banner.gif", displaySeconds = 10),
                    "invalid", true,
                    onImageReady = { _, _ -> throw AssertionError("Invalid image reported ready") },
                    onImageError = { errors.incrementAndGet() },
                    onVisibleTick = { _, shown, _ -> if (shown) visible.set(true) },
                )
            }
        }
        composeRule.waitUntil(10_000) { errors.get() > 0 }
        composeRule.runOnIdle { org.junit.Assert.assertFalse(visible.get()) }
    }

    @Test fun bannerEnvelopeStaysWithinOneEighthOfPlayer() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(800.dp, 450.dp)) {
                    BottomBannerAd(null, modifier = Modifier.align(Alignment.BottomCenter))
                }
            }
        }
        val bounds = composeRule.onNodeWithTag("bottom-banner-ad").getUnclippedBoundsInRoot()
        assertEquals(56.25f, (bounds.bottom - bounds.top).value, 1f)
        assertEquals(800f, (bounds.right - bounds.left).value, 1f)
    }

    @Test fun campaignWith1920By200BannerUsesConfiguredScreenHeight() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.size(800.dp, 450.dp)) {
                    BottomBannerAd(
                        BannerAd("tall", "", "Test", 30, 60, 200f / 1080f),
                        modifier = Modifier.align(Alignment.BottomCenter),
                    )
                }
            }
        }
        val bounds = composeRule.onNodeWithTag("bottom-banner-ad").getUnclippedBoundsInRoot()
        assertEquals(450f * 200f / 1080f, (bounds.bottom - bounds.top).value, 1f)
        assertEquals(800f, (bounds.right - bounds.left).value, 1f)
    }

    @Test fun narrowBannerFillsBothEdgesWithoutChangingEnvelope() {
        val file = File(InstrumentationRegistry.getInstrumentation().targetContext.cacheDir, "banner-cover-test.png")
        Bitmap.createBitmap(1000, 100, Bitmap.Config.ARGB_8888).apply {
            eraseColor(Color.RED)
            file.outputStream().use { compress(Bitmap.CompressFormat.PNG, 100, it) }
            recycle()
        }
        try {
            val ad = BannerAd("cover-test", Uri.fromFile(file).toString(), "Test", 30, 60)
            composeRule.setContent {
                TecnocableTheme {
                    Box(Modifier.size(800.dp, 450.dp)) {
                        BottomBannerAd(ad, modifier = Modifier.align(Alignment.BottomCenter))
                    }
                }
            }
            composeRule.waitUntil(10_000) {
                val image = composeRule.onNodeWithTag("bottom-banner-ad").captureToImage().asAndroidBitmap()
                val left = image.getPixel(2, image.height / 2)
                val right = image.getPixel(image.width - 3, image.height / 2)
                Color.red(left) > 200 && Color.green(left) < 80 && Color.red(right) > 200 && Color.green(right) < 80
            }
        } finally {
            file.delete()
        }
    }
}
