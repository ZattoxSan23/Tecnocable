package com.tecnocable.go.presentation.screens.home.components

import android.provider.Settings
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.ui.unit.Dp
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.Alignment
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.tv.material3.Border
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.LivePreview
import com.tecnocable.go.presentation.screens.home.LivePreviewIssue
import com.tecnocable.go.presentation.screens.home.canPreviewLiveChannel
import com.tecnocable.go.presentation.screens.home.hasPlayablePreview
import com.tecnocable.go.presentation.screens.home.previewTrailer
import com.tecnocable.go.presentation.screens.home.previewFallbackTrailer
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import com.tecnocable.go.presentation.theme.TvDimensions

@Composable
fun ChannelPosterCard(
    content: HomeContentItem,
    onClick: () -> Unit,
    onToggleFavorite: () -> Unit,
    onFocused: () -> Unit,
    onFocusChanged: (Boolean) -> Unit = {},
    focusRequester: FocusRequester,
    favorite: Boolean,
    progress: Float? = null,
    modifier: Modifier = Modifier,
    portrait: Boolean = false,
    restingWidth: Dp? = null,
    restingHeight: Dp? = null,
    expandedWidth: Dp? = null,
    expanded: Boolean = false,
    livePreview: LivePreview? = null,
    livePreviewIssue: LivePreviewIssue? = null,
    onLiveFocusChanged: (HomeContentItem.Live, Boolean) -> Unit = { _, _ -> },
    onLivePreviewError: () -> Unit = {},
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
    val cardWidth = restingWidth ?: when {
        LocalConfiguration.current.screenWidthDp <= 1000 -> TvDimensions.homeCardCompactWidth
        LocalConfiguration.current.screenWidthDp <= 1400 -> TvDimensions.homeCardMediumWidth
        else -> TvDimensions.homeCardLargeWidth
    }
    val cardHeight = restingHeight ?: (cardWidth / TvDimensions.homeCardAspectRatio)
    val visibleWidth = if (expanded) requireNotNull(expandedWidth) else cardWidth

    Box(
        modifier = modifier
            .size(visibleWidth, cardHeight)
            .then(if (expanded) Modifier.testTag("home-preview-${content.id}") else Modifier),
    ) {
    Card(
        onClick = onClick,
        onLongClick = onToggleFavorite,
        modifier = Modifier
            .size(visibleWidth, cardHeight)
            .graphicsLayer { shadowElevation = shadowPx }
            .focusRequester(focusRequester)
            .onFocusChanged {
                focused = it.isFocused
                onFocusChanged(it.isFocused)
                if (content is HomeContentItem.Live) onLiveFocusChanged(content, it.isFocused)
                if (it.isFocused) onFocused()
            }
            .semantics {
                selected = focused
                contentDescription = buildString {
                    append(content.title)
                    append(", ${content.ageRating}, ${content.badge}")
                    if (focused) append(if (content is HomeContentItem.Live) ", OK para ver el canal" else ", OK para ver detalles; mantén OK para cambiar Mi lista")
                }
            }
            .testTag("home-content-${content.id}"),
        colors = CardDefaults.colors(
            containerColor = TecnocableColors.StreamingSurface,
            focusedContainerColor = TecnocableColors.StreamingRaised,
        ),
        scale = CardDefaults.scale(
            focusedScale = if (!portrait && animationsEnabled) 1.02f else 1f,
            pressedScale = 1f,
        ),
        border = CardDefaults.border(
            border = Border(
                border = BorderStroke(0.dp, TecnocableColors.StreamingSurface),
                shape = MaterialTheme.shapes.small,
            ),
            focusedBorder = Border(
                border = BorderStroke(TecnocableSpacing.focusBorder, TecnocableColors.Cyan300),
                shape = MaterialTheme.shapes.small,
            ),
        ),
    ) {
        Box(Modifier.fillMaxSize()) {
            ContentArtwork(content, Modifier.fillMaxSize(), portrait = portrait && !expanded)
            if (content is HomeContentItem.Live && focused && canPreviewLiveChannel(content.channel) &&
                livePreview?.channelId == content.id
            ) {
                PosterPreviewPlayer(
                    previewUrl = livePreview.playback.playbackUrl,
                    modifier = Modifier.fillMaxSize().testTag("live-preview-${content.id}"),
                    dwellTimeMs = 0,
                    streamType = livePreview.playback.streamType,
                    onPlaybackError = onLivePreviewError,
                )
            }
            if (content is HomeContentItem.Live && content.channel.isLocked) {
                Row(
                    modifier = Modifier.align(Alignment.TopStart)
                        .padding(8.dp)
                        .background(TecnocableColors.StreamingBlack.copy(alpha = 0.88f))
                        .padding(horizontal = 10.dp, vertical = 6.dp)
                        .testTag("adult-channel-lock"),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Canvas(Modifier.size(18.dp)) {
                        val color = TecnocableColors.Cyan300
                        drawArc(color, 180f, 180f, false,
                            topLeft = Offset(size.width * .24f, size.height * .05f),
                            size = Size(size.width * .52f, size.height * .56f),
                            style = Stroke(2.dp.toPx()))
                        drawRoundRect(color,
                            topLeft = Offset(size.width * .16f, size.height * .43f),
                            size = Size(size.width * .68f, size.height * .50f),
                            cornerRadius = androidx.compose.ui.geometry.CornerRadius(2.dp.toPx()))
                    }
                    Text(
                        text = stringResource(R.string.channel_adult_protected),
                        modifier = Modifier.padding(start = 6.dp),
                        color = TecnocableColors.Cyan300,
                        style = MaterialTheme.typography.labelMedium,
                    )
                }
            }
            if (
                shouldRenderPreview(
                    surface = PreviewSurface.CHANNEL_CARD,
                    isFocused = focused,
                ) && content.hasPlayablePreview
            ) {
                content.previewTrailer?.let { TrailerThumbnailPreview(it, Modifier.fillMaxSize(), fallback = content.previewFallbackTrailer) }
            }
            if (focused && (!portrait || expanded)) {
                FocusExpandedOverlay(content = content, favorite = favorite)
            }
            if (focused && content is HomeContentItem.Live && livePreviewIssue?.channelId == content.id) {
                Text(
                    text = stringResource(when (livePreviewIssue.reason) {
                        LivePreviewIssue.Reason.CAPACITY -> R.string.player_concurrent_stream_limit
                        LivePreviewIssue.Reason.RELEASE_FAILED -> R.string.channel_preview_release_failed
                        LivePreviewIssue.Reason.UNAVAILABLE -> R.string.channel_preview_unavailable
                    }),
                    modifier = Modifier.align(Alignment.TopEnd).padding(8.dp)
                        .background(TecnocableColors.StreamingBlack.copy(alpha = .92f))
                        .padding(8.dp).testTag("live-preview-issue-${content.id}"),
                    color = TecnocableColors.TextPrimary,
                    style = MaterialTheme.typography.labelMedium,
                )
            }
            progress?.let {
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
}
