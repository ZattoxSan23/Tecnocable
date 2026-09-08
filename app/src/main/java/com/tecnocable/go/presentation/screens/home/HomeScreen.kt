package com.tecnocable.go.presentation.screens.home

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.res.stringResource
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.compose.LifecycleStartEffect
import androidx.tv.material3.Button
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.presentation.screens.home.components.ChannelRail
import com.tecnocable.go.presentation.screens.home.components.HeroSection
import com.tecnocable.go.presentation.screens.home.components.TvTopNavigation
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing

@Composable
fun HomeRoute(
    onPlay: (PlayableContent) -> Unit,
    onOpenDetails: (HomeContentItem) -> Unit,
    onOpenAccount: () -> Unit = {},
    viewModel: HomeViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    LifecycleStartEffect(viewModel) {
        viewModel.startCatalogSync()
        onStopOrDispose { viewModel.stopCatalogSync() }
    }
    HomeScreen(
        uiState = uiState,
        onContentFocused = viewModel::onContentFocused,
        onPlay = onPlay,
        onOpenDetails = onOpenDetails,
        onOpenAccount = onOpenAccount,
        onTabSelected = viewModel::onTabSelected,
        onToggleFavorite = viewModel::toggleFavorite,
        onRetry = viewModel::retry,
    )
}

@Composable
fun HomeScreen(
    uiState: HomeUiState,
    onContentFocused: (String) -> Unit,
    onPlay: (PlayableContent) -> Unit,
    onOpenDetails: (HomeContentItem) -> Unit = {},
    onOpenAccount: () -> Unit = {},
    onTabSelected: (TopNavTab) -> Unit = {},
    onToggleFavorite: (String) -> Unit = {},
    onRetry: () -> Unit,
) {
    when (uiState) {
        HomeUiState.Loading -> HomeStatus(stringResource(R.string.home_loading))
        HomeUiState.Empty -> HomeStatus(stringResource(R.string.home_empty))
        HomeUiState.Error -> HomeError(onRetry)
        is HomeUiState.Success -> HomeCatalog(uiState, onContentFocused, onTabSelected, onToggleFavorite, onPlay, onOpenDetails, onOpenAccount)
    }
}

@Composable
private fun HomeCatalog(
    state: HomeUiState.Success,
    onContentFocused: (String) -> Unit,
    onTabSelected: (TopNavTab) -> Unit,
    onToggleFavorite: (String) -> Unit,
    onPlay: (PlayableContent) -> Unit,
    onOpenDetails: (HomeContentItem) -> Unit,
    onOpenAccount: () -> Unit,
) {
    val rails = state.sections
    var focusedSectionIndex by rememberSaveable(state.currentTab) { mutableIntStateOf(0) }
    var focusedChannelIndex by rememberSaveable(state.currentTab) { mutableIntStateOf(0) }
    val requesterMatrix = remember(state.currentTab) { mutableMapOf<Int, MutableList<FocusRequester>>() }

    LaunchedEffect(state.currentTab, state.focusedContentId, rails) {
        rails.forEachIndexed { sectionIndex, section ->
            val contentIndex = section.items.indexOfFirst { it.id == state.focusedContentId }
            if (contentIndex >= 0) {
                focusedSectionIndex = sectionIndex
                focusedChannelIndex = contentIndex
                return@LaunchedEffect
            }
        }
        focusedSectionIndex = 0
        focusedChannelIndex = 0
    }

    val listState = rememberLazyListState()
    val horizontalPadding = if (LocalConfiguration.current.screenWidthDp < 760) TecnocableSpacing.md else TecnocableSpacing.xl
    Column(Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack).testTag("home-catalog")) {
        TvTopNavigation(state.currentTab, onTabSelected, state.profileName, onOpenAccount)
        if (rails.isNotEmpty()) {
            HeroSection(
                content = state.heroContent,
                onPlay = {
                    if (state.heroContent is HomeContentItem.VodSeries) onOpenDetails(state.heroContent)
                    else state.heroContent.playableContent()?.let(onPlay)
                },
                previewEnabled = state.heroContent.hasPlayablePreview,
                modifier = Modifier.padding(horizontal = horizontalPadding).clip(MaterialTheme.shapes.medium),
            )
        }
        LazyColumn(
            state = listState,
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(top = TecnocableSpacing.compact, bottom = TecnocableSpacing.xxl),
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.compact),
        ) {
            if (rails.isEmpty()) {
                item(key = "empty-tab") {
                    Text(
                        text = stringResource(
                            when (state.currentTab) {
                                TopNavTab.MOVIES -> R.string.home_movies_empty
                                TopNavTab.SERIES -> R.string.home_series_empty
                                TopNavTab.MYLIST -> R.string.home_no_favorites
                                else -> R.string.home_empty
                            },
                        ),
                        color = TecnocableColors.TextSecondary,
                        style = MaterialTheme.typography.bodyLarge,
                        modifier = Modifier.padding(horizontal = horizontalPadding, vertical = TecnocableSpacing.lg),
                    )
                }
            }
            itemsIndexed(rails, key = { _, section -> section.id }) { sectionIndex, section ->
                val requesters = requesterMatrix.getOrPut(sectionIndex) { mutableListOf() }
                val focusedIndex = if (sectionIndex == focusedSectionIndex) focusedChannelIndex else -1
                val focusChanged: (Int) -> Unit = { contentIndex ->
                    focusedSectionIndex = sectionIndex
                    focusedChannelIndex = contentIndex
                    onContentFocused(section.items[contentIndex].id)
                }
                val railModifier = Modifier.padding(horizontal = horizontalPadding)
                ChannelRail(
                    section = section,
                    focusedIndex = focusedIndex,
                    onItemFocused = focusChanged,
                    onPlay = { content ->
                        if (content is HomeContentItem.Live) {
                            content.playableContent().let(onPlay)
                        } else {
                            onOpenDetails(content)
                        }
                    },
                    onToggleFavorite = { content -> onToggleFavorite(content.id) },
                    favoriteIds = state.favoriteIds,
					progress = state.progress,
                    focusRequesters = requesters,
                    modifier = railModifier,
                )
            }
        }
    }
}

@Composable
private fun HomeStatus(message: String) {
    Box(Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack), contentAlignment = Alignment.Center) {
        Text(message, color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.bodyLarge)
    }
}

@Composable
private fun HomeError(onRetry: () -> Unit) {
    val requester = remember { FocusRequester() }
    LaunchedEffect(Unit) { requester.requestFocus() }
    Column(
        Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md, Alignment.CenterVertically),
    ) {
        Text(stringResource(R.string.home_error), color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodyLarge)
        Button(onClick = onRetry, modifier = Modifier.focusRequester(requester)) { Text(stringResource(R.string.home_retry)) }
    }
}
