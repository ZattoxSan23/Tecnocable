package com.tecnocable.go.presentation.screens.home.components

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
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
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.HomeContentSection
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import com.tecnocable.go.presentation.theme.TvDimensions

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

    val cardWidth = when {
        LocalConfiguration.current.screenWidthDp <= 1000 -> TvDimensions.homeCardCompactWidth
        LocalConfiguration.current.screenWidthDp <= 1400 -> TvDimensions.homeCardMediumWidth
        else -> TvDimensions.homeCardLargeWidth
    }
    val cardHeight = cardWidth / TvDimensions.homeCardAspectRatio

    val screenWidth = LocalConfiguration.current.screenWidthDp.dp
    val horizontalPadding = (screenWidth - cardWidth) / 2

    Column(modifier, verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.xxs)) {
        androidx.tv.material3.Text(
            text = section.title,
            color = com.tecnocable.go.presentation.theme.TecnocableColors.TextPrimary,
            style = androidx.tv.material3.MaterialTheme.typography.labelLarge
        )
        if (section.items.isEmpty()) {
            androidx.tv.material3.Text(
                text = "No hay contenido",
                color = com.tecnocable.go.presentation.theme.TecnocableColors.TextSecondary,
                style = androidx.tv.material3.MaterialTheme.typography.bodyMedium
            )
        } else {
            LazyRow(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(cardHeight + TecnocableSpacing.xl * 2),
                horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
                contentPadding = PaddingValues(
                    start = horizontalPadding,
                    end = horizontalPadding,
                    top = TecnocableSpacing.xl,
                    bottom = TecnocableSpacing.xl
                ),
            ) {
                itemsIndexed(section.items, key = { _, content -> "${content.badge}-${content.id}" }) { index, content ->
                    val isFocused = index == focusedIndex
                    CenteredCarouselItem(
                        index = index,
                        isFocused = isFocused,
                        cardWidth = cardWidth,
                        cardHeight = cardHeight,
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

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun CenteredCarouselItem(
    index: Int,
    isFocused: Boolean,
    cardWidth: Dp,
    cardHeight: Dp,
    content: HomeContentItem,
    onClick: () -> Unit,
    onLongClick: () -> Unit,
    focusRequester: FocusRequester,
    favorite: Boolean,
    progress: Float?,
    onFocused: () -> Unit,
) {
    val animationSpec = spring<Float>(
        dampingRatio = 0.8f,
        stiffness = 200f,
    )
    val scale by animateFloatAsState(
        targetValue = if (isFocused) 1.1f else 1.0f,
        animationSpec = animationSpec,
        label = "card-scale"
    )
    val elevation by animateFloatAsState(
        targetValue = if (isFocused) 14f else 0f,
        animationSpec = animationSpec,
        label = "card-elevation"
    )
    val elevationPx = with(LocalDensity.current) { elevation.dp.toPx() }

    Box(
        modifier = Modifier
            .width(cardWidth)
            .height(cardHeight)
            .graphicsLayer {
                scaleX = scale
                scaleY = scale
                shadowElevation = elevationPx
                transformOrigin = androidx.compose.ui.graphics.TransformOrigin.Center
            }
            .focusRequester(focusRequester)
            .onFocusChanged {
                if (it.isFocused && !isFocused) {
                    onFocused()
                }
            }
    ) {
        ChannelPosterCard(
            content = content,
            onClick = onClick,
            onToggleFavorite = onLongClick,
            onFocused = onFocused,
            focusRequester = focusRequester,
            favorite = favorite,
            progress = progress,
            modifier = Modifier.fillMaxSize(),
        )
    }
}

private fun ensureRequesters(requesters: MutableList<FocusRequester>, count: Int) {
    while (requesters.size < count) requesters += FocusRequester()
}