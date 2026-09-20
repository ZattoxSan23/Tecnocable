package com.tecnocable.go.presentation.screens.home.components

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
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.HomeContentSection
import com.tecnocable.go.presentation.theme.TecnocableSpacing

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
) {
    val itemCount = section.items.size
    ensureRequesters(focusRequesters, itemCount)
    val rowState = rememberLazyListState(initialFirstVisibleItemIndex = focusedIndex.coerceAtLeast(0))
    val previewIndex = remember(section.id) { mutableIntStateOf(-1) }
    val currentFocusedIndex by rememberUpdatedState(focusedIndex)
    LaunchedEffect(section.id) {
        if (focusedIndex in section.items.indices) {
            rowState.scrollToItem(focusedIndex)
            androidx.compose.runtime.withFrameNanos { }
            focusRequesters[focusedIndex].requestFocus()
        }
    }

    val portrait = section.id != "continue-watching" && section.items.isNotEmpty() && section.items.all {
        it is HomeContentItem.VodMovie || it is HomeContentItem.VodSeries
    }
    LaunchedEffect(section.id, focusedIndex, portrait, section.items.size) {
        if (!portrait || focusedIndex !in section.items.indices) {
            previewIndex.intValue = -1
        } else if (focusedIndex == section.items.lastIndex) {
            previewIndex.intValue = -1
            rowState.animateScrollToItem(focusedIndex)
            if (currentFocusedIndex == focusedIndex) {
                previewIndex.intValue = focusedIndex
            }
        } else {
            previewIndex.intValue = focusedIndex
        }
    }
    BoxWithConstraints(modifier.fillMaxWidth()) {
    val cardHeight = (maxWidth * .22f).coerceIn(144.dp, 200.dp)
    val cardWidth = if (portrait) cardHeight * (2f / 3f) else cardHeight * (16f / 9f)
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
                    end = expandedWidth - cardWidth + 16.dp,
                    top = 12.dp,
                    bottom = 20.dp
                ),
            ) {
                itemsIndexed(section.items, key = { _, content -> "${content.badge}-${content.id}" }) { index, content ->
                    val isFocused = index == focusedIndex
                    CenteredCarouselItem(
                        isFocused = isFocused,
                        previewReady = previewIndex.intValue == index,
                        cardWidth = cardWidth,
                        cardHeight = cardHeight,
                        portrait = portrait,
                        expandedWidth = expandedWidth,
                        content = content,
                        onClick = { onPlay(content) },
                        onLongClick = { onToggleFavorite(content) },
                        focusRequester = focusRequesters[index],
                        favorite = content.id in favoriteIds,
                        progress = progress[content.id],
                        onFocused = { onItemFocused(index) },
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
    isFocused: Boolean,
    previewReady: Boolean,
    cardWidth: Dp,
    cardHeight: Dp,
    portrait: Boolean,
    expandedWidth: Dp,
    content: HomeContentItem,
    onClick: () -> Unit,
    onLongClick: () -> Unit,
    focusRequester: FocusRequester,
    favorite: Boolean,
    progress: Float?,
    onFocused: () -> Unit,
) {
    val expanded = isFocused && portrait && previewReady
    val slotWidth = focusedSlotWidth(cardWidth, expandedWidth, expanded)
    Box(
        modifier = Modifier
            .width(slotWidth)
            .height(cardHeight)
            .zIndex(if (isFocused) 2f else 0f)
    ) {
        ChannelPosterCard(
            content = content,
            onClick = onClick,
            onToggleFavorite = onLongClick,
            onFocused = onFocused,
            focusRequester = focusRequester,
            favorite = favorite,
            progress = progress,
            portrait = portrait,
            restingWidth = cardWidth,
            restingHeight = cardHeight,
            expandedWidth = expandedWidth,
            expanded = expanded,
            modifier = Modifier.fillMaxSize(),
        )
    }
}

internal fun focusedSlotWidth(
    restingWidth: Dp,
    expandedWidth: Dp,
    isFocused: Boolean,
): Dp = if (isFocused) expandedWidth else restingWidth

private fun ensureRequesters(requesters: MutableList<FocusRequester>, count: Int) {
    while (requesters.size < count) requesters += FocusRequester()
}
