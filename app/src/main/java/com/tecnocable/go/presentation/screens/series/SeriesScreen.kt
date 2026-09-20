package com.tecnocable.go.presentation.screens.series

import androidx.activity.compose.BackHandler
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
        is SeriesUiState.Success -> SeriesCatalog(uiState, onSeasonSelected, onEpisodeFocused, onPlay, onPlayEpisode, onBack)
    }
}

@Composable
private fun SeriesCatalog(
    state: SeriesUiState.Success,
    onSeasonSelected: (String) -> Unit,
    onEpisodeFocused: (Episode) -> Unit,
    onPlay: () -> Unit,
    onPlayEpisode: (Episode) -> Unit,
    onBack: () -> Unit,
) {
    val series = state.detail.series
    val focused = state.focusedEpisode
    val hero = if (focused != null) {
        HomeContentItem.VodEpisode(focused)
    } else {
        HomeContentItem.VodSeries(series)
    }
    val firstEpisode = remember { FocusRequester() }
    LaunchedEffect(state.selectedSeasonId) {
        runCatching { firstEpisode.requestFocus() }
    }
    Column(Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack).padding(horizontal = TecnocableSpacing.xl)) {
        HeroSection(
            content = hero,
            onPlay = onPlay,
            previewEnabled = true,
            previewUrl = state.previewUrl,
            modifier = Modifier.fillMaxWidth(),
        )
        Text(
            stringResource(R.string.series_episodes),
            color = TecnocableColors.TextPrimary,
            style = MaterialTheme.typography.titleMedium,
            modifier = Modifier.padding(top = TecnocableSpacing.sm, bottom = TecnocableSpacing.xs),
        )
        LazyRow(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs), modifier = Modifier.padding(bottom = TecnocableSpacing.sm)) {
            items(state.detail.seasons, key = { it.season.id }) { season ->
                val selected = season.season.id == state.selectedSeasonId
                Button(
                    onClick = { onSeasonSelected(season.season.id) },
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
        val episodes = state.selectedSeason?.episodes.orEmpty()
        LazyColumn(
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs),
            contentPadding = PaddingValues(bottom = TecnocableSpacing.xxl),
            modifier = Modifier.weight(1f),
        ) {
            itemsIndexed(episodes, key = { _, episode -> episode.id }) { index, episode ->
                EpisodeRow(
                    episode = episode,
                    selected = episode.id == focused?.id,
                    onFocused = { onEpisodeFocused(episode) },
                    onClick = { onPlayEpisode(episode) },
                    focusRequester = if (index == 0) firstEpisode else remember(episode.id) { FocusRequester() },
                )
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
    val thumbnailWidth = (LocalConfiguration.current.screenWidthDp * .24f).dp.coerceIn(144.dp, 260.dp)
    val rowHeight = (thumbnailWidth * (9f / 16f)).coerceAtLeast(104.dp)
    Card(
        onClick = onClick,
        modifier = Modifier
            .fillMaxWidth()
            .height(rowHeight)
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
        scale = CardDefaults.scale(focusedScale = 1.02f),
    ) {
        Row(Modifier.fillMaxSize(), verticalAlignment = Alignment.CenterVertically) {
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
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                episode.description?.takeIf(String::isNotBlank)?.let {
                    Text(it, color = TecnocableColors.TextSecondary, style = MaterialTheme.typography.bodySmall, maxLines = 2, overflow = TextOverflow.Ellipsis)
                }
            }
            episode.durationSeconds?.let { duration ->
                Text("${duration / 60} min", style = MaterialTheme.typography.labelMedium, color = TecnocableColors.TextSecondary, modifier = Modifier.padding(end = 16.dp))
            }
        }
    }
}
