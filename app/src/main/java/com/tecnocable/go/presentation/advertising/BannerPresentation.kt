package com.tecnocable.go.presentation.advertising

import android.provider.Settings
import android.graphics.drawable.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.snap
import androidx.compose.animation.core.tween
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.State
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.currentStateAsState

internal const val BANNER_ENTER_DURATION_MS = 280
internal const val BANNER_EXIT_DURATION_MS = 160

@Composable
internal fun bannerForeground(): Boolean {
    val state by LocalLifecycleOwner.current.lifecycle.currentStateAsState()
    return state.isAtLeast(Lifecycle.State.RESUMED)
}

@Composable
internal fun bannerMotionEnabled(): Boolean = Settings.Global.getFloat(
    LocalContext.current.contentResolver, Settings.Global.ANIMATOR_DURATION_SCALE, 1f,
) > 0f

@Composable
internal fun bannerAlpha(visible: Boolean): State<Float> = animateFloatAsState(
    targetValue = if (visible) 1f else 0f,
    animationSpec = if (bannerMotionEnabled()) tween(
        if (visible) BANNER_ENTER_DURATION_MS else BANNER_EXIT_DURATION_MS,
        easing = FastOutSlowInEasing,
    ) else snap(),
    label = "banner-entry",
)

internal fun Modifier.bannerPresentation(alpha: Float, motionEnabled: Boolean): Modifier = graphicsLayer {
    this.alpha = alpha
    translationY = if (motionEnabled) 20.dp.toPx() * (1f - alpha) else 0f
    shadowElevation = 3.dp.toPx()
}.drawWithContent {
    drawContent()
    drawLine(Color.White.copy(alpha = .18f), Offset.Zero, Offset(size.width, 0f), 1.dp.toPx())
}

/** Coil starts animated drawables when the painter is attached; stop hidden/preloaded images. */
@Composable
internal fun BannerAnimation(drawable: Animatable?, visible: Boolean) {
    DisposableEffect(drawable, visible) {
        if (visible) drawable?.start() else drawable?.stop()
        onDispose { drawable?.stop() }
    }
}
