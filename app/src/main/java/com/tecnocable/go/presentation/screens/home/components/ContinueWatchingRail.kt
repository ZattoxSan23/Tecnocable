package com.tecnocable.go.presentation.screens.home.components

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.res.stringResource
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.HomeContentSection

@Composable
fun ContinueWatchingRail(items: List<HomeContentItem>, progress: Map<String, Float>, focusedIndex: Int, onItemFocused: (Int) -> Unit, onPlay: (HomeContentItem) -> Unit, focusRequesters: MutableList<FocusRequester>, modifier: Modifier = Modifier) {
    if (items.isEmpty()) return
    ChannelRail(
        section = HomeContentSection("continue-watching", stringResource(R.string.home_continue_watching), items),
        focusedIndex = focusedIndex,
        onItemFocused = onItemFocused,
        onPlay = onPlay,
        focusRequesters = focusRequesters,
        progress = progress,
        modifier = modifier,
    )
}
