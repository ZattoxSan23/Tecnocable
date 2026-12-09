package com.tecnocable.go.presentation.advertising

import android.graphics.drawable.Animatable
import coil3.DrawableImage
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.testTag
import androidx.tv.material3.MaterialTheme
import coil3.compose.AsyncImage
import com.tecnocable.go.domain.model.BannerAd
import kotlinx.coroutines.delay

internal const val BANNER_MAX_HEIGHT_FRACTION = .125f

internal suspend fun runBannerCycle(ad: BannerAd, enabled: () -> Boolean = { true }, onVisible: (Boolean) -> Unit) {
    suspend fun waitForEligiblePlayback(milliseconds: Long) {
        var remaining = milliseconds
        while (remaining > 0L) {
            delay(250L)
            if (enabled()) remaining -= 250L
        }
    }
    while (true) {
        while (!enabled()) delay(250L)
        onVisible(true)
        waitForEligiblePlayback(ad.displaySeconds.coerceAtLeast(1) * 1_000L)
        onVisible(false)
        waitForEligiblePlayback(ad.repeatAfterSeconds.coerceAtLeast(1) * 1_000L)
    }
}

@Composable
fun BottomBannerAd(ad: BannerAd?, enabled: Boolean = true, modifier: Modifier = Modifier) {
    var visible by remember(ad) { mutableStateOf(false) }
    var imageReady by remember(ad?.imageUrl) { mutableStateOf(false) }
    var animation by remember(ad?.imageUrl) { mutableStateOf<Animatable?>(null) }
    val active = enabled && bannerForeground()
    val enabledState = rememberUpdatedState(active)
    LaunchedEffect(ad, imageReady) {
        visible = false
        if (ad == null || !imageReady) return@LaunchedEffect
        runBannerCycle(ad, { enabledState.value }) { visible = it }
    }
    val shown = visible && active && imageReady
    val motionEnabled = bannerMotionEnabled()
    val alpha by bannerAlpha(shown)
    BannerAnimation(animation, shown && motionEnabled)
    Box(
        modifier = modifier
            .fillMaxWidth()
            .fillMaxHeight(ad?.heightFraction?.takeIf { it.isFinite() }?.coerceIn(.08f, .25f) ?: BANNER_MAX_HEIGHT_FRACTION)
            .testTag("bottom-banner-ad")
            .bannerPresentation(if (active && imageReady) alpha else 0f, motionEnabled),
        contentAlignment = Alignment.Center,
    ) {
        ad?.let {
            AsyncImage(
                model = it.imageUrl,
                contentDescription = it.altText.ifBlank { null },
                onSuccess = { state ->
                    animation = ((state.result.image as? DrawableImage)?.drawable as? Animatable)?.also { it.stop() }
                    imageReady = true
                },
                onError = { animation?.stop(); animation = null; imageReady = false },
                contentScale = ContentScale.Crop,
                modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.surface.copy(alpha = .94f)),
            )
        }
    }
}
