package com.tecnocable.go.presentation.screens.search


import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.imePadding
import androidx.compose.ui.text.style.TextOverflow
import com.tecnocable.go.presentation.theme.LocalClientLayout

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.Border
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.components.ContentArtwork
import com.tecnocable.go.presentation.screens.home.components.TvNavPill
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.advertising.NavigationAudience

@Composable
fun SearchRoute(
    initialType: SearchType,
    onMovieSelected: (String) -> Unit,
    onSeriesSelected: (String) -> Unit,
    onBack: () -> Unit,
    viewModel: SearchViewModel = hiltViewModel(),
) {
    val state by viewModel.uiState.collectAsStateWithLifecycle()
    NavigationAudience("SEARCH")
    LaunchedEffect(initialType) { viewModel.onTypeSelected(initialType) }
    SearchScreen(
        state = state,
        onQueryChanged = viewModel::onQueryChanged,
        onTypeSelected = viewModel::onTypeSelected,
        onMovieSelected = onMovieSelected,
        onSeriesSelected = onSeriesSelected,
        onLoadMore = viewModel::loadNextPage,
        onRetry = viewModel::retry,
        onBack = onBack,
    )
}

@Composable
fun SearchScreen(
    state: SearchUiState,
    onQueryChanged: (String) -> Unit,
    onTypeSelected: (SearchType) -> Unit,
    onMovieSelected: (String) -> Unit,
    onSeriesSelected: (String) -> Unit,
    onLoadMore: () -> Unit,
    onRetry: () -> Unit,
    onBack: () -> Unit,
) {
    BackHandler(onBack = onBack)
    val searchFocus = androidx.compose.runtime.remember { FocusRequester() }
    LaunchedEffect(Unit) { searchFocus.requestFocus() }
    Column(
        Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack)
            .imePadding().padding(horizontal = LocalClientLayout.current.horizontalPadding, vertical = LocalClientLayout.current.verticalPadding).testTag("search-screen"),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
            Text(stringResource(R.string.search_title), color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.headlineMedium)
            TvNavPill(label = "Volver", selected = false, onClick = onBack)
        }
        BasicTextField(
            value = state.query,
            onValueChange = onQueryChanged,
            singleLine = true,
            textStyle = TextStyle(color = TecnocableColors.TextPrimary, fontSize = MaterialTheme.typography.titleLarge.fontSize),
            modifier = Modifier.fillMaxWidth().heightIn(min = 54.dp).focusRequester(searchFocus)
                .background(TecnocableColors.StreamingRaised, MaterialTheme.shapes.small)
                .padding(horizontal = 16.dp, vertical = 12.dp).testTag("search-input"),
            decorationBox = { inner ->
                Box(contentAlignment = Alignment.CenterStart) {
                    if (state.query.isEmpty()) Text(stringResource(R.string.search_hint), color = TecnocableColors.TextSecondary)
                    inner()
                }
            },
        )
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            SearchType.entries.forEach { type ->
                TvNavPill(
                    label = stringResource(when (type) {
                        SearchType.ALL -> R.string.search_all
                        SearchType.MOVIES -> R.string.home_tab_movies
                        SearchType.SERIES -> R.string.home_tab_series
                    }),
                    selected = state.type == type,
                    onClick = { onTypeSelected(type) },
                    modifier = Modifier.testTag("search-type-${type.name.lowercase()}"),
                )
            }
            if (state.query.isNotEmpty()) TvNavPill(label = "Borrar", selected = false, onClick = { onQueryChanged("") })
        }
        when {
            state.query.trim().length < 2 -> Text(stringResource(R.string.search_minimum), color = TecnocableColors.TextSecondary)
            state.movies.error != null || state.series.error != null -> TvNavPill(
                label = stringResource(R.string.search_retry), selected = false, onClick = onRetry,
                modifier = Modifier.testTag("search-retry"),
            )
            state.isEmpty -> Text(stringResource(R.string.search_empty), color = TecnocableColors.TextSecondary, modifier = Modifier.testTag("search-empty"))
        }
        LazyVerticalGrid(
            columns = GridCells.Adaptive(if (LocalClientLayout.current.short) 240.dp else if (LocalClientLayout.current.compact) 128.dp else 200.dp),
            modifier = Modifier.weight(1f).fillMaxWidth().testTag("search-results"),
            horizontalArrangement = Arrangement.spacedBy(16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
            contentPadding = PaddingValues(4.dp),
        ) {
            if (state.type != SearchType.SERIES && state.movies.items.isNotEmpty()) {
                item(key = "movies-heading", span = { GridItemSpan(maxLineSpan) }) {
                    Text(stringResource(R.string.home_tab_movies), color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.titleLarge)
                }
                items(state.movies.items, key = { "movie-${it.id}" }) { movie ->
                    SearchResultCard(HomeContentItem.VodMovie(movie), { onMovieSelected(movie.id) })
                }
            }
            if (state.type != SearchType.MOVIES && state.series.items.isNotEmpty()) {
                item(key = "series-heading", span = { GridItemSpan(maxLineSpan) }) {
                    Text(stringResource(R.string.home_tab_series), color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.titleLarge)
                }
                items(state.series.items, key = { "series-${it.id}" }) { series ->
                    SearchResultCard(HomeContentItem.VodSeries(series), { onSeriesSelected(series.id) })
                }
            }
            if (state.movies.loading || state.series.loading) item(key = "loading", span = { GridItemSpan(maxLineSpan) }) {
                Text(stringResource(R.string.home_loading), color = TecnocableColors.TextSecondary)
            }
            if (state.movies.nextCursor != null || state.series.nextCursor != null) item(key = "more", span = { GridItemSpan(maxLineSpan) }) {
                TvNavPill(label = stringResource(R.string.search_more), selected = false, onClick = onLoadMore,
                    modifier = Modifier.testTag("search-more"))
            }
        }
    }
}

@Composable
private fun SearchResultCard(item: HomeContentItem, onClick: () -> Unit) {
    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth().testTag("search-result-${item.id}"),
        colors = CardDefaults.colors(containerColor = TecnocableColors.StreamingRaised, focusedContainerColor = TecnocableColors.StreamingRaised),
        border = CardDefaults.border(focusedBorder = Border(BorderStroke(2.dp, TecnocableColors.Cyan300), shape = MaterialTheme.shapes.small)),
    ) {
        if (LocalClientLayout.current.short) {
            Row(
                Modifier.fillMaxWidth().padding(12.dp),
                horizontalArrangement = Arrangement.spacedBy(12.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                ContentArtwork(item, Modifier.width(72.dp).aspectRatio(2f / 3f), portrait = true)
                Text(item.title, color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.bodyMedium,
                    maxLines = 3, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
            }
        } else {
            Column {
                ContentArtwork(item, Modifier.fillMaxWidth().aspectRatio(16f / 9f))
                Text(item.title, color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.bodyMedium,
                    minLines = 2, maxLines = 2, overflow = TextOverflow.Ellipsis, modifier = Modifier.padding(12.dp))
            }
        }
    }
}
