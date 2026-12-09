package com.tecnocable.go.presentation.screens.home.components

import android.provider.Settings
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.ui.zIndex
import androidx.compose.ui.focus.focusRestorer
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.HomeContentSection
import com.tecnocable.go.presentation.screens.home.LivePreview
import com.tecnocable.go.presentation.screens.home.LivePreviewIssue
import com.tecnocable.go.presentation.screens.home.previewTrailer
import com.tecnocable.go.domain.model.TrailerProvider
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import com.tecnocable.go.presentation.theme.TvDesignTokens

@OptIn(ExperimentalFoundationApi::class)
@Composable
fun CenteredChannelRail(
    section: HomeContentSection,
    focusedIndex: Int,
    onItemFocused: (Int) -> Unit,
    onPlay: (HomeContentItem) -> Unit,
    onToggleFavorite: (HomeContentItem) -> Unit = {},
    favoriteIds: Set<String> = emptySet(),
    focusRequesters: MutableList<FocusRequester>,
    progress: Map<String, Float> = emptyMap(),
    modifier: Modifier = Modifier,
    livePreview: LivePreview? = null,
    livePreviewIssue: LivePreviewIssue? = null,
    onLiveFocusChanged: (HomeContentItem.Live, Boolean) -> Unit = { _, _ -> },
    onLivePreviewError: () -> Unit = {},
) {
    val itemCount = section.items.size
    ensureRequesters(focusRequesters, itemCount)
    val rowState = rememberLazyListState(initialFirstVisibleItemIndex = focusedIndex.coerceAtLeast(0))
    LaunchedEffect(section.id) {
        if (focusedIndex in section.items.indices) {
            rowState.scrollToItem(focusedIndex)
            androidx.compose.runtime.withFrameNanos { }
            focusRequesters[focusedIndex].requestFocus()
        }
    }

    val focusedPortrait = section.items.getOrNull(focusedIndex)?.isPortraitRailCard() == true
    LaunchedEffect(section.id, focusedIndex, focusedPortrait, section.items.size) {
        if (focusedPortrait && focusedIndex == section.items.lastIndex) {
            rowState.animateScrollToItem(focusedIndex)
        }
    }
    BoxWithConstraints(modifier.fillMaxWidth()) {
    // YouTube embeds need a viewport of at least 200 × 200 physical pixels.
    val youtubeInRail = section.items.any { it.previewTrailer?.provider == TrailerProvider.YOUTUBE }
    val minimumYouTubeHeight = with(androidx.compose.ui.platform.LocalDensity.current) { 208.toDp() }
    val cardHeight = (maxWidth * .22f).coerceIn(144.dp, 200.dp)
        .coerceAtLeast(if (youtubeInRail) minimumYouTubeHeight else 144.dp)
    val portraitCardWidth = cardHeight * (2f / 3f)
    val expandedWidth = (cardHeight * (16f / 9f)).coerceAtMost(maxWidth - 16.dp)
    Column(verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.xxs)) {
        androidx.tv.material3.Text(
            text = section.title,
            color = com.tecnocable.go.presentation.theme.TecnocableColors.TextPrimary,
            style = androidx.tv.material3.MaterialTheme.typography.titleMedium
        )
        if (section.items.isEmpty()) {
            androidx.tv.material3.Text(
                text = "No hay contenido",
                color = com.tecnocable.go.presentation.theme.TecnocableColors.TextSecondary,
                style = androidx.tv.material3.MaterialTheme.typography.bodyMedium
            )
        } else {
            LazyRow(
                state = rowState,
                modifier = Modifier
                    .fillMaxWidth()
                    .focusRestorer()
                    .height(cardHeight + 32.dp),
                horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
                contentPadding = PaddingValues(
                    start = 8.dp,
                    end = expandedWidth - portraitCardWidth + 16.dp,
                    top = 12.dp,
                    bottom = 20.dp
                ),
            ) {
                itemsIndexed(section.items, key = { _, content -> "${content.badge}-${content.id}" }) { index, content ->
                    CenteredCarouselItem(
                        cardHeight = cardHeight,
                        expandedWidth = expandedWidth,
                        content = content,
                        onClick = { onPlay(content) },
                        onLongClick = { onToggleFavorite(content) },
                        focusRequester = focusRequesters[index],
                        favorite = content.id in favoriteIds,
                        progress = progress[content.id],
                        onFocused = { onItemFocused(index) },
                        livePreview = livePreview,
                        livePreviewIssue = livePreviewIssue,
                        onLiveFocusChanged = onLiveFocusChanged,
                        onLivePreviewError = onLivePreviewError,
                    )
                }
            }
        }
    }
    }
}

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun CenteredCarouselItem(
    cardHeight: Dp,
    expandedWidth: Dp,
    content: HomeContentItem,
    onClick: () -> Unit,
    onLongClick: () -> Unit,
    focusRequester: FocusRequester,
    favorite: Boolean,
    progress: Float?,
    onFocused: () -> Unit,
    livePreview: LivePreview?,
    livePreviewIssue: LivePreviewIssue?,
    onLiveFocusChanged: (HomeContentItem.Live, Boolean) -> Unit,
    onLivePreviewError: () -> Unit,
) {
    var cardHasFocus by remember { mutableStateOf(false) }
    val portrait = content.isPortraitRailCard()
    val cardWidth = if (portrait) cardHeight * (2f / 3f) else cardHeight * (16f / 9f)
    val expanded = cardHasFocus && portrait
    val context = LocalContext.current
    val duration = remember(context) { carouselExpansionDuration(Settings.Global.getFloat(context.contentResolver, Settings.Global.ANIMATOR_DURATION_SCALE, 1f)) }
    val slotWidth by animateDpAsState(
        targetValue = focusedSlotWidth(cardWidth, expandedWidth, expanded),
        animationSpec = tween(duration),
        label = "catalog-card-slot",
    )
    Box(
        modifier = Modifier
            .width(slotWidth)
            .height(cardHeight)
            .zIndex(if (cardHasFocus) 2f else 0f)
    ) {
        ChannelPosterCard(
            content = content,
            onClick = onClick,
            onToggleFavorite = onLongClick,
            onFocused = onFocused,
            onFocusChanged = { cardHasFocus = it },
            focusRequester = focusRequester,
            favorite = favorite,
            progress = progress,
            portrait = portrait,
            restingWidth = slotWidth,
            restingHeight = cardHeight,
            expandedWidth = slotWidth,
            expanded = expanded,
            modifier = Modifier.fillMaxSize(),
            livePreview = livePreview,
            livePreviewIssue = livePreviewIssue,
            onLiveFocusChanged = onLiveFocusChanged,
            onLivePreviewError = onLivePreviewError,
        )
    }
}

private fun HomeContentItem.isPortraitRailCard(): Boolean = this is HomeContentItem.VodMovie || this is HomeContentItem.VodSeries || this is HomeContentItem.VodEpisode

internal fun focusedSlotWidth(
    restingWidth: Dp,
    expandedWidth: Dp,
    isFocused: Boolean,
): Dp = if (isFocused) expandedWidth else restingWidth

internal fun carouselExpansionDuration(animatorScale: Float): Int = if (animatorScale > 0f) TvDesignTokens.MotionExpandMs else 0

private fun ensureRequesters(requesters: MutableList<FocusRequester>, count: Int) {
    while (requesters.size < count) requesters += FocusRequester()
}
