package com.tecnocable.go.presentation.screens.home.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.HomeContentSection
import com.tecnocable.go.presentation.screens.home.LivePreview
import com.tecnocable.go.presentation.screens.home.LivePreviewIssue
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing

@Composable
fun ChannelRail(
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
    CenteredChannelRail(
        section = section,
        focusedIndex = focusedIndex,
        onItemFocused = onItemFocused,
        onPlay = onPlay,
        onToggleFavorite = onToggleFavorite,
        favoriteIds = favoriteIds,
        focusRequesters = focusRequesters,
        progress = progress,
        modifier = modifier,
        livePreview = livePreview,
        livePreviewIssue = livePreviewIssue,
        onLiveFocusChanged = onLiveFocusChanged,
        onLivePreviewError = onLivePreviewError,
    )
}

@Deprecated("Use CenteredChannelRail instead", ReplaceWith("CenteredChannelRail(...)"))
@Composable
fun LegacyChannelRail(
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
    ensureRequesters(focusRequesters, section.items.size)
    LaunchedEffect(section.id, focusedIndex) {
        if (focusedIndex in section.items.indices) runCatching { focusRequesters[focusedIndex].requestFocus() }
    }
    Column(modifier, verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.xxs)) {
        Text(section.title, color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.labelLarge)
        if (section.items.isEmpty()) {
            Text(stringResource(R.string.home_category_empty), color = TecnocableColors.TextSecondary, style = MaterialTheme.typography.bodyMedium)
        } else {
            LazyRow(
                horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
                contentPadding = PaddingValues(horizontal = 5.dp, vertical = 6.dp),
            ) {
                itemsIndexed(section.items, key = { _, content -> "${content.badge}-${content.id}" }) { index, content ->
                    ChannelPosterCard(
                        content = content,
                        onClick = { onPlay(content) },
                        onToggleFavorite = { onToggleFavorite(content) },
                        onFocused = { onItemFocused(index) },
                        focusRequester = focusRequesters[index],
                        favorite = content.id in favoriteIds,
                        progress = progress[content.id],
                    )
                }
            }
        }
    }
}

private fun ensureRequesters(requesters: MutableList<FocusRequester>, count: Int) {
    while (requesters.size < count) requesters += FocusRequester()
}
