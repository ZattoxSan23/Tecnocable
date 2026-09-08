package com.tecnocable.go.presentation.screens.home.components

import android.provider.Settings
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.compose.ui.zIndex
import androidx.tv.material3.Border
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.MaterialTheme
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.hasPlayablePreview
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import com.tecnocable.go.presentation.theme.TvDimensions

@Composable
fun ChannelPosterCard(
    content: HomeContentItem,
    onClick: () -> Unit,
    onToggleFavorite: () -> Unit,
    onFocused: () -> Unit,
    focusRequester: FocusRequester,
    favorite: Boolean,
    progress: Float? = null,
    modifier: Modifier = Modifier,
) {
    var focused by remember(content.id) { mutableStateOf(false) }
    val context = LocalContext.current
    val animationsEnabled = remember(context) {
        Settings.Global.getFloat(context.contentResolver, Settings.Global.ANIMATOR_DURATION_SCALE, 1f) > 0f
    }
    val shadow by animateFloatAsState(
        targetValue = if (focused) 14f else 0f,
        animationSpec = tween(if (animationsEnabled) 140 else 0),
        label = "card-shadow",
    )
    val shadowPx = with(LocalDensity.current) { shadow.dp.toPx() }
    val cardWidth = when {
        LocalConfiguration.current.screenWidthDp <= 1000 -> TvDimensions.homeCardCompactWidth
        LocalConfiguration.current.screenWidthDp <= 1400 -> TvDimensions.homeCardMediumWidth
        else -> TvDimensions.homeCardLargeWidth
    }
    val cardHeight = cardWidth / TvDimensions.homeCardAspectRatio

    Card(
        onClick = onClick,
        onLongClick = onToggleFavorite,
        modifier = modifier
            .size(width = cardWidth, height = cardHeight)
            .zIndex(if (focused) 2f else 0f)
            .graphicsLayer { shadowElevation = shadowPx }
            .focusRequester(focusRequester)
            .onFocusChanged {
                focused = it.isFocused
                if (it.isFocused) onFocused()
            }
            .semantics {
                selected = focused
                contentDescription = buildString {
                    append(content.title)
                    append(", ${content.ageRating}, ${content.badge}")
                    if (focused) append(", pulsa OK para reproducir; mantén OK para cambiar Mi lista")
                }
            }
            .testTag("home-content-${content.id}"),
        colors = CardDefaults.colors(
            containerColor = TecnocableColors.StreamingSurface,
            focusedContainerColor = TecnocableColors.StreamingRaised,
        ),
        scale = CardDefaults.scale(focusedScale = 1.1f, pressedScale = .98f),
        border = CardDefaults.border(
            border = Border(
                border = BorderStroke(TecnocableSpacing.restingBorder, TecnocableColors.StreamingRaised),
                shape = MaterialTheme.shapes.small,
            ),
            focusedBorder = Border(
                border = BorderStroke(TecnocableSpacing.focusBorder, TecnocableColors.Cyan400),
                shape = MaterialTheme.shapes.small,
            ),
        ),
    ) {
        Box(Modifier.fillMaxSize()) {
            ContentArtwork(content, Modifier.fillMaxSize())
            if (
                shouldRenderPreview(
                    surface = PreviewSurface.CHANNEL_CARD,
                    isFocused = focused,
                ) && content.hasPlayablePreview
            ) {
                PosterPreviewPlayer(requireNotNull(content.previewUrl), Modifier.fillMaxSize())
            }
            if (focused) {
                FocusExpandedOverlay(content = content, favorite = favorite)
            }
            progress?.takeIf { !focused }?.let {
                Box(
                    Modifier.align(Alignment.BottomStart).fillMaxWidth().height(3.dp)
                        .background(TecnocableColors.TextSecondary.copy(alpha = .25f)),
                ) {
                    Box(
                        Modifier.fillMaxWidth(it.coerceIn(0f, 1f)).height(3.dp)
                            .background(TecnocableColors.Cyan500),
                    )
                }
            }
        }
    }
}
