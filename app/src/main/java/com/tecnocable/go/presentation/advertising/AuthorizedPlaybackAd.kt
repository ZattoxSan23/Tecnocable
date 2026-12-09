package com.tecnocable.go.presentation.advertising

import android.graphics.drawable.Animatable
import coil3.DrawableImage
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.testTag
import androidx.tv.material3.MaterialTheme
import coil3.compose.AsyncImage
import com.tecnocable.go.domain.repository.Opportunity
import kotlinx.coroutines.delay

@Composable
fun AuthorizedPlaybackAd(
    offer: Opportunity?,
    authorizedId: String?,
    eligible: Boolean,
    onImageReady: (String, Boolean) -> Unit,
    onImageError: (String) -> Unit,
    onVisibleTick: (String, Boolean, Float) -> Unit,
    modifier: Modifier = Modifier,
) {
    if (offer == null) return
    var imageReady by remember(offer.id, offer.imageUrl) { mutableStateOf(false) }
    var animation by remember(offer.id, offer.imageUrl) { mutableStateOf<Animatable?>(null) }
    val active = eligible && bannerForeground()
    val imageReadyCallback = rememberUpdatedState(onImageReady)
    val visibleCallback = rememberUpdatedState(onVisibleTick)
    LaunchedEffect(offer.id, imageReady, active) {
        if (imageReady && active) imageReadyCallback.value(offer.id, true)
    }
    val visible = imageReady && active && authorizedId == offer.id
    val motionEnabled = bannerMotionEnabled()
    val alpha by bannerAlpha(visible)
    BannerAnimation(animation, visible && motionEnabled)
    val currentAlpha = rememberUpdatedState(alpha)
    DisposableEffect(offer.id) {
        onDispose { visibleCallback.value(offer.id, false, 0f) }
    }
    LaunchedEffect(offer.id, visible) {
        while (true) {
            visibleCallback.value(offer.id, visible, if (visible) currentAlpha.value else 0f)
            delay(100L)
        }
    }
    Box(
        modifier = modifier.fillMaxWidth()
            .fillMaxHeight(offer.heightFraction.takeIf { it.isFinite() }?.coerceIn(.08f, .25f) ?: .125f)
            .bannerPresentation(if (active && imageReady) alpha else 0f, motionEnabled)
            .testTag("authorized-playback-ad"),
        contentAlignment = Alignment.Center,
    ) {
        AsyncImage(
            model = offer.imageUrl,
            contentDescription = offer.altText.ifBlank { null },
            onSuccess = { state ->
                animation = ((state.result.image as? DrawableImage)?.drawable as? Animatable)?.also { it.stop() }
                imageReady = true
            },
            onError = {
                animation?.stop()
                animation = null
                imageReady = false
                onImageError(offer.id)
            },
            modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.surface),
            contentScale = ContentScale.Crop,
        )
    }
}
