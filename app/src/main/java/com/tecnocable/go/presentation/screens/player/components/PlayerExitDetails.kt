package com.tecnocable.go.presentation.screens.player.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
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
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.tv.material3.Button
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import coil3.compose.AsyncImage
import com.tecnocable.go.R
import com.tecnocable.go.domain.model.PlayerMetadata
import com.tecnocable.go.domain.model.SeasonEpisodes
import com.tecnocable.go.presentation.screens.player.PlayerContent
import com.tecnocable.go.presentation.screens.player.PlayerContentKind
import com.tecnocable.go.presentation.screens.player.PlayerExitDetailsState
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing

@Composable
fun PlayerExitDetails(
    state: PlayerExitDetailsState,
    content: PlayerContent,
    onResume: () -> Unit,
    onSeason: (SeasonEpisodes) -> Unit = {},
    onEpisode: (String) -> Unit = {},
    onOpenSimilar: (com.tecnocable.go.domain.model.Series) -> Unit = {},
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    var selectedSeason by remember(state.detail, state.selectedSeason) { mutableStateOf(state.selectedSeason) }
    val primaryFocusRequester = remember { FocusRequester() }
    val series = state.detail?.series
    val metadata = PlayerMetadata(
        year = series?.year ?: content.year,
        genres = series?.genres?.ifEmpty { content.genres } ?: content.genres,
        ageRating = series?.ageRating ?: content.ageRating,
        advisories = series?.advisories?.ifEmpty { content.advisories } ?: content.advisories,
        videoPresentation = series?.videoPresentation ?: content.videoPresentation,
    )

    LaunchedEffect(state) { runCatching { primaryFocusRequester.requestFocus() } }

    Box(modifier = modifier.fillMaxSize().background(TecnocableColors.Night950)) {
        (series?.backdropUrl ?: content.artworkUrl)?.let { backdropUrl ->
            AsyncImage(
                model = backdropUrl,
                contentDescription = null,
                contentScale = ContentScale.Crop,
                modifier = Modifier.fillMaxSize().graphicsLayer(alpha = .46f),
            )
        }
        Box(
            modifier = Modifier
                .fillMaxSize()
                .background(
                    Brush.horizontalGradient(
                        0f to TecnocableColors.Night950.copy(alpha = .98f),
                        .54f to TecnocableColors.Night950.copy(alpha = .82f),
                        1f to TecnocableColors.Night950.copy(alpha = .46f),
                    ),
                ),
        )
        LazyColumn(
            modifier = Modifier
                .align(Alignment.CenterStart)
                .widthIn(max = 760.dp)
                .fillMaxWidth(.78f)
                .padding(start = 56.dp, top = 44.dp, bottom = 64.dp),
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
        ) {
            item {
                Button(onClick = onResume) {
                    Text(stringResource(R.string.player_exit_return), style = MaterialTheme.typography.labelLarge)
                }
            }
            if (state.kind == PlayerContentKind.SERIES_EPISODE) item {
                Text(text = stringResource(R.string.player_exit_series), color = TecnocableColors.Cyan300, style = MaterialTheme.typography.labelMedium)
            }
            item {
                Text(
                    text = series?.title ?: content.title,
                    color = TecnocableColors.TextPrimary,
                    style = MaterialTheme.typography.displayLarge,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            metadata.primaryLine().takeIf(String::isNotBlank)?.let { primaryLine ->
                item {
                    Text(primaryLine, color = TecnocableColors.TextSecondary, style = MaterialTheme.typography.bodyMedium)
                }
            }
            metadata.advisoryLine().takeIf(String::isNotBlank)?.let { advisoryLine ->
                item {
                    Text(advisoryLine, color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.bodyMedium)
                }
            }
            (series?.description ?: content.description)?.takeIf(String::isNotBlank)?.let { description ->
                item {
                    Text(
                        text = description,
                        color = TecnocableColors.TextSecondary,
                        style = MaterialTheme.typography.bodyMedium,
                        maxLines = 4,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
            }
            item {
                Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm)) {
                    Button(onClick = onResume, modifier = Modifier.focusRequester(primaryFocusRequester)) {
                        Text(state.primaryActionLabel, style = MaterialTheme.typography.labelLarge)
                    }
                    if (state.kind == PlayerContentKind.SERIES_EPISODE) {
                        Button(onClick = { selectedSeason?.let(onSeason) }) {
                            Text(stringResource(R.string.player_exit_see_season), style = MaterialTheme.typography.labelLarge)
                        }
                    }
                }
            }
            if (state.kind == PlayerContentKind.SERIES_EPISODE && !state.detail?.seasons.isNullOrEmpty()) {
                item {
                    Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs)) {
                        state.detail.orEmptySeasons().forEach { season ->
                            Button(onClick = {
                                selectedSeason = season
                                onSeason(season)
                            }) {
                                Text(
                                    text = season.season.title ?: stringResource(R.string.player_exit_season_fallback, season.season.number),
                                    style = MaterialTheme.typography.labelMedium,
                                )
                            }
                        }
                    }
                }
            }
            selectedSeason?.takeIf { state.kind == PlayerContentKind.SERIES_EPISODE }?.let { season ->
                item {
                    Text(
                        text = season.season.title ?: stringResource(R.string.player_exit_season_fallback, season.season.number),
                        color = TecnocableColors.TextPrimary,
                        style = MaterialTheme.typography.titleLarge,
                    )
                }
                items(season.episodes, key = { it.id }) { episode ->
                    val isCurrent = episode.id == content.id
                    Button(
                        onClick = { onEpisode(episode.id) },
                        modifier = Modifier.fillMaxWidth().height(72.dp),
                    ) {
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(
                                text = stringResource(R.string.player_exit_episode_number, episode.number),
                                style = MaterialTheme.typography.labelLarge,
                            )
                            Column(modifier = Modifier.weight(1f)) {
                                Text(episode.title, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                if (isCurrent) {
                                    Text(
                                        stringResource(R.string.player_exit_current_episode),
                                        color = TecnocableColors.Cyan300,
                                        style = MaterialTheme.typography.labelMedium,
                                    )
                                }
                            }
                        }
                    }
                }
            }
            if (state.similar.isNotEmpty()) {
                item {
                    Text(stringResource(R.string.player_exit_similar_titles), color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.titleLarge)
                }
                item {
                    SimilarTitlesRail(items = state.similar, onOpen = onOpenSimilar)
                }
            }
            item {
                Button(onClick = onBack) {
                    Text(stringResource(R.string.player_exit_return), style = MaterialTheme.typography.labelLarge)
                }
            }
        }
    }
}

private fun com.tecnocable.go.domain.model.SeriesDetail?.orEmptySeasons() = this?.seasons.orEmpty()
