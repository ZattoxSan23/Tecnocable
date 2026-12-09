package com.tecnocable.go.presentation.screens.series

import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.LiveRegionMode
import com.tecnocable.go.presentation.theme.LocalClientLayout

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import coil3.compose.AsyncImage
import coil3.request.ImageRequest
import com.tecnocable.go.R
import com.tecnocable.go.domain.model.Episode
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.components.HeroSection
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.Border
import androidx.compose.foundation.BorderStroke

@Composable
fun SeriesRoute(
    onTrailer: (String) -> Unit = {},
    onPlay: (PlayableContent) -> Unit,
    onBack: () -> Unit,
    viewModel: SeriesViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    SeriesScreen(
        uiState = uiState,
        onSeasonSelected = viewModel::selectSeason,
        onEpisodeFocused = viewModel::onEpisodeFocused,
        onPlay = { viewModel.playableEpisode()?.let(onPlay) },
        onPlayEpisode = { episode -> if (episode.playable) onPlay(PlayableContent.Episode(episode.id)) },
        onRetry = viewModel::retry,
        onTrailer = onTrailer,
        onToggleFavorite = viewModel::toggleFavorite,
        onBack = onBack,
    )
}

@Composable
fun SeriesScreen(
    uiState: SeriesUiState,
    onSeasonSelected: (String) -> Unit,
    onEpisodeFocused: (Episode) -> Unit,
    onPlay: () -> Unit,
    onPlayEpisode: (Episode) -> Unit,
    onRetry: () -> Unit,
    onTrailer: (String) -> Unit = {},
    onToggleFavorite: () -> Unit = {},
    onBack: () -> Unit,
) {
    BackHandler(onBack = onBack)
    when (uiState) {
        SeriesUiState.Loading -> Box(Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack), contentAlignment = Alignment.Center) {
            Text(stringResource(R.string.home_loading), color = TecnocableColors.TextPrimary)
        }
        SeriesUiState.Error -> Column(
            Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md, Alignment.CenterVertically),
        ) {
            Text(stringResource(R.string.series_unavailable), color = TecnocableColors.TextPrimary)
            Button(onClick = onRetry) { Text(stringResource(R.string.home_retry)) }
            Button(onClick = onBack) { Text(stringResource(R.string.detail_back)) }
        }
        is SeriesUiState.Success -> SeriesCatalog(uiState, onSeasonSelected, onEpisodeFocused, onPlay, onPlayEpisode, onTrailer, onToggleFavorite, onBack)
    }
}

@Composable
private fun SeriesCatalog(
    state: SeriesUiState.Success,
    onSeasonSelected: (String) -> Unit,
    onEpisodeFocused: (Episode) -> Unit,
    onPlay: () -> Unit,
    onPlayEpisode: (Episode) -> Unit,
    onTrailer: (String) -> Unit,
    onToggleFavorite: () -> Unit,
    onBack: () -> Unit,
) {
    val series = state.detail.series
    val episodes = state.selectedSeason?.episodes.orEmpty()
    val layout = LocalClientLayout.current
    val listState = rememberLazyListState()
    val playFocus = remember { FocusRequester() }
    val favoriteFocus = remember { FocusRequester() }
    val hasPlayableEpisode = state.detail.seasons.any { season -> season.episodes.any { it.playable } }
    val episodeRequesters = remember(episodes.map { it.id }) {
        episodes.associate { it.id to FocusRequester() }
    }
    var previousSeason by rememberSaveable(series.id) { mutableStateOf(state.selectedSeasonId) }
    var lastFocusedEpisodeId by rememberSaveable(series.id) { mutableStateOf<String?>(null) }
    LaunchedEffect(state.selectedSeasonId) {
        val restoreIndex = if (previousSeason != state.selectedSeasonId && episodes.isNotEmpty()) 0
            else episodes.indexOfFirst { it.id == lastFocusedEpisodeId }
        if (restoreIndex >= 0) {
            listState.scrollToItem(restoreIndex + 2)
            withFrameNanos { }
            episodeRequesters.getValue(episodes[restoreIndex].id).requestFocus()
        } else {
            runCatching { if (hasPlayableEpisode) playFocus.requestFocus() else favoriteFocus.requestFocus() }
        }
        previousSeason = state.selectedSeasonId
    }
    Column(Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack)) {
        FlowRow(
            Modifier.fillMaxWidth().padding(horizontal = layout.horizontalPadding, vertical = 8.dp),
            horizontalArrangement = Arrangement.spacedBy(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Button(onClick = onBack) { Text(stringResource(R.string.detail_back)) }
            if (series.trailer != null) Button(onClick = { onTrailer(series.id) }) { Text("Ver tráiler") }
            Button(onClick = onToggleFavorite, enabled = !state.favoritePending,
                modifier = Modifier.focusRequester(favoriteFocus).testTag("series-favorite")) {
                Text(when {
                    state.favoritePending -> "Guardando…"
                    state.favorite -> stringResource(R.string.detail_remove_list)
                    else -> stringResource(R.string.detail_add_list)
                })
            }
        }
        state.favoriteMessage?.let { message ->
            Text(message, color = TecnocableColors.Cyan400,
                modifier = Modifier.padding(horizontal = layout.horizontalPadding).semantics { liveRegion = LiveRegionMode.Polite })
        }
        LazyColumn(
            state = listState,
            modifier = Modifier.weight(1f).testTag("series-episodes"),
            verticalArrangement = Arrangement.spacedBy(12.dp),
            contentPadding = PaddingValues(bottom = 32.dp),
        ) {
            item(key = "series-header") {
                HeroSection(
                    content = HomeContentItem.VodSeries(series),
                    availableHeight = layout.height - 64.dp,
                    onPlay = onPlay,
                    previewEnabled = true,
                    previewUrl = state.previewUrl,
                    playFocusRequester = playFocus,
                    playEnabled = hasPlayableEpisode,
                )
            }
            item(key = "season-picker") {
                Column(Modifier.padding(horizontal = layout.horizontalPadding), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(if (state.detail.seasons.isEmpty()) "No hay episodios disponibles por ahora" else "Episodios · ${episodes.size}",
                        color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.titleMedium)
                    LazyRow(horizontalArrangement = Arrangement.spacedBy(8.dp), contentPadding = PaddingValues(vertical = 6.dp)) {
                        items(state.detail.seasons, key = { it.season.id }) { season ->
                            val selected = season.season.id == state.selectedSeasonId
                            Button(
                                onClick = { onSeasonSelected(season.season.id) },
                                modifier = Modifier.heightIn(min = 48.dp).semantics { this.selected = selected },
                                colors = ButtonDefaults.colors(
                                    containerColor = if (selected) TecnocableColors.TextPrimary else TecnocableColors.StreamingRaised,
                                    contentColor = if (selected) TecnocableColors.StreamingBlack else TecnocableColors.TextPrimary,
                                    focusedContainerColor = TecnocableColors.Cyan400,
                                    focusedContentColor = TecnocableColors.Night950,
                                ),
                            ) {
                                Text(season.season.title?.takeIf { it.isNotBlank() } ?: stringResource(R.string.series_season, season.season.number))
                            }
                        }
                    }
                }
            }
            if (episodes.isEmpty()) item(key = "empty-episodes") {
                Text("Esta temporada todavía no tiene episodios disponibles.", color = TecnocableColors.TextSecondary,
                    modifier = Modifier.padding(horizontal = layout.horizontalPadding))
            }
            itemsIndexed(episodes, key = { _, episode -> episode.id }) { _, episode ->
                Box(Modifier.padding(horizontal = layout.horizontalPadding)) {
                    EpisodeRow(
                        episode = episode,
                        selected = episode.id == state.focusedEpisode?.id,
                        onFocused = { lastFocusedEpisodeId = episode.id; onEpisodeFocused(episode) },
                        onClick = { onPlayEpisode(episode) },
                        focusRequester = episodeRequesters.getValue(episode.id),
                    )
                }
            }
        }
    }
}

@Composable
private fun EpisodeRow(
    episode: Episode,
    selected: Boolean,
    onFocused: () -> Unit,
    onClick: () -> Unit,
    focusRequester: FocusRequester,
) {
    val context = LocalContext.current
    val thumbnailWidth = (LocalClientLayout.current.width * .20f).coerceIn(104.dp, 200.dp)
    val rowHeight = (thumbnailWidth * (9f / 16f)).coerceAtLeast(104.dp)
    Card(
        onClick = onClick,
        modifier = Modifier
            .fillMaxWidth()
            .heightIn(min = rowHeight)
            .testTag("series-episode-${episode.id}")
            .focusRequester(focusRequester)
            .onFocusChanged { if (it.isFocused) onFocused() },
        colors = CardDefaults.colors(
            containerColor = TecnocableColors.StreamingSurface,
            focusedContainerColor = TecnocableColors.StreamingRaised,
        ),
        border = CardDefaults.border(
            border = Border(border = BorderStroke(1.dp, TecnocableColors.StreamingRaised), shape = MaterialTheme.shapes.small),
            focusedBorder = Border(border = BorderStroke(2.dp, TecnocableColors.Cyan400), shape = MaterialTheme.shapes.small),
        ),
        scale = CardDefaults.scale(focusedScale = 1f),
    ) {
        Row(Modifier.fillMaxWidth().padding(vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            AsyncImage(
                model = ImageRequest.Builder(context).data(episode.thumbnailUrl).build(),
                contentDescription = null,
                contentScale = ContentScale.Crop,
                modifier = Modifier.width(thumbnailWidth).height(rowHeight).background(TecnocableColors.Night800),
            )
            Column(
                modifier = Modifier.padding(horizontal = TecnocableSpacing.sm).weight(1f),
                verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.xxs),
            ) {
                Text(
                    stringResource(R.string.series_episode_label, episode.number, episode.title),
                    color = if (selected) TecnocableColors.Cyan400 else TecnocableColors.TextPrimary,
                    style = MaterialTheme.typography.titleMedium,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
                episode.description?.takeIf(String::isNotBlank)?.let {
                    Text(it, color = TecnocableColors.TextSecondary, style = MaterialTheme.typography.bodySmall, maxLines = 2, overflow = TextOverflow.Ellipsis)
                }
                episode.durationSeconds?.let { duration ->
                    Text("${duration / 60} min", style = MaterialTheme.typography.labelMedium, color = TecnocableColors.TextSecondary)
                }
            }
        }
    }
}
