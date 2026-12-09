package com.tecnocable.go.presentation.screens.player.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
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
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import coil3.compose.AsyncImage
import com.tecnocable.go.R
import com.tecnocable.go.domain.model.PlayerMetadata
import com.tecnocable.go.domain.model.SeasonEpisodes
import com.tecnocable.go.presentation.screens.player.EpisodeExitItem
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
    modifier: Modifier = Modifier,
) {
    var selectedSeason by remember(state.detail, state.selectedSeason) { mutableStateOf(state.selectedSeason) }
    val primaryFocusRequester = remember { FocusRequester() }
    val seasonSelectorFocusRequester = remember { FocusRequester() }
    val currentEpisodeFocusRequester = remember { FocusRequester() }
    val railEpisodeFocusRequester = remember { FocusRequester() }
    val series = state.detail?.series
    val metadata = PlayerMetadata(
        year = series?.year ?: content.year,
        genres = series?.genres?.ifEmpty { content.genres } ?: content.genres,
        ageRating = series?.ageRating ?: content.ageRating,
        advisories = series?.advisories?.ifEmpty { content.advisories } ?: content.advisories,
        videoPresentation = series?.videoPresentation ?: content.videoPresentation,
    )
    val selectedEpisodeItems = remember(selectedSeason, state.selectedSeason, state.seasonEpisodes, content.id) {
        if (selectedSeason?.season?.id == state.selectedSeason?.season?.id) {
            state.seasonEpisodes
        } else {
            selectedSeason?.episodes.orEmpty().map { episode ->
                EpisodeExitItem(episode = episode, isCurrent = episode.id == content.id, progress = null)
            }
        }
    }

    LaunchedEffect(content.id) { runCatching { primaryFocusRequester.requestFocus() } }

    Box(modifier = modifier.fillMaxSize().background(TecnocableColors.Night950)) {
        (series?.backdropUrl ?: content.artworkUrl)?.let { backdropUrl ->
            AsyncImage(
                model = backdropUrl,
                contentDescription = null,
                contentScale = ContentScale.Crop,
                modifier = Modifier.fillMaxSize().graphicsLayer(alpha = .5f),
            )
        }
        Box(
            modifier = Modifier
                .fillMaxSize()
                .background(
                    Brush.horizontalGradient(
                        0f to TecnocableColors.Night950.copy(alpha = .98f),
                        .48f to TecnocableColors.Night950.copy(alpha = .86f),
                        1f to TecnocableColors.Night950.copy(alpha = .42f),
                    ),
                ),
        )
        LazyColumn(
            modifier = Modifier.fillMaxSize(),
            contentPadding = PaddingValues(start = 64.dp, top = 52.dp, end = 64.dp, bottom = 64.dp),
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
        ) {
            if (state.kind == PlayerContentKind.SERIES_EPISODE) {
                item(key = "content-kind") {
                    Text(
                        text = stringResource(R.string.player_exit_series),
                        color = TecnocableColors.Cyan300,
                        style = MaterialTheme.typography.labelMedium,
                    )
                }
            }
            item(key = "title") {
                Text(
                    text = series?.title ?: content.seriesTitle ?: content.title,
                    color = TecnocableColors.TextPrimary,
                    style = MaterialTheme.typography.displayLarge,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.widthIn(max = 720.dp),
                )
            }
            metadata.primaryLine().takeIf(String::isNotBlank)?.let { primaryLine ->
                item(key = "metadata") {
                    Text(
                        text = primaryLine,
                        color = TecnocableColors.TextSecondary,
                        style = MaterialTheme.typography.bodyMedium,
                    )
                }
            }
            metadata.advisoryLine().takeIf(String::isNotBlank)?.let { advisoryLine ->
                item(key = "advisories") {
                    Text(
                        text = advisoryLine,
                        color = TecnocableColors.TextPrimary,
                        style = MaterialTheme.typography.bodyMedium,
                    )
                }
            }
            (series?.description ?: content.description)?.takeIf(String::isNotBlank)?.let { description ->
                item(key = "description") {
                    Text(
                        text = description,
                        color = TecnocableColors.TextSecondary,
                        style = MaterialTheme.typography.bodyMedium,
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis,
                        modifier = Modifier.widthIn(max = 680.dp),
                    )
                }
            }
            item(key = "actions") {
                Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm)) {
                    Button(
                        onClick = onResume,
                        modifier = Modifier
                            .focusRequester(primaryFocusRequester)
                            .focusProperties { down = seasonSelectorFocusRequester },
                        colors = ButtonDefaults.colors(
                            containerColor = TecnocableColors.TextPrimary,
                            contentColor = TecnocableColors.StreamingBlack,
                            focusedContainerColor = TecnocableColors.Cyan400,
                            focusedContentColor = TecnocableColors.Night950,
                        ),
                    ) {
                        Text(state.primaryActionLabel, style = MaterialTheme.typography.labelLarge)
                    }
                    if (state.kind == PlayerContentKind.SERIES_EPISODE) {
                        Button(
                            onClick = {
                                selectedSeason?.let(onSeason)
                                runCatching { seasonSelectorFocusRequester.requestFocus() }
                            },
                            colors = ButtonDefaults.colors(
                                containerColor = Color.White.copy(alpha = .14f),
                                contentColor = TecnocableColors.TextPrimary,
                                focusedContainerColor = TecnocableColors.TextPrimary,
                                focusedContentColor = TecnocableColors.StreamingBlack,
                            ),
                        ) {
                            Text(stringResource(R.string.player_exit_see_season), style = MaterialTheme.typography.labelLarge)
                        }
                    }
                }
            }
            state.currentEpisode?.takeIf { state.kind == PlayerContentKind.SERIES_EPISODE }?.let { currentEpisode ->
                item(key = "current-episode-heading") {
                    Text(
                        text = stringResource(
                            R.string.player_exit_current_episode_details,
                            currentEpisode.episode.seasonNumber,
                            currentEpisode.episode.number,
                        ),
                        color = TecnocableColors.TextPrimary,
                        style = MaterialTheme.typography.titleLarge,
                    )
                }
                item(key = "current-episode") {
                    CurrentEpisodeExitCard(
                        item = currentEpisode,
                        onClick = { onEpisode(currentEpisode.episode.id) },
                        focusRequester = currentEpisodeFocusRequester,
                        upFocusRequester = seasonSelectorFocusRequester,
                        downFocusRequester = railEpisodeFocusRequester,
                    )
                }
            }
            if (state.kind == PlayerContentKind.SERIES_EPISODE && !state.detail?.seasons.isNullOrEmpty()) {
                item(key = "season-selector") {
                    LazyRow(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs)) {
                        items(state.detail.orEmptySeasons(), key = { it.season.id }) { season ->
                            val selected = season.season.id == selectedSeason?.season?.id
                            Button(
                                onClick = {
                                    selectedSeason = season
                                    onSeason(season)
                                },
                                modifier = if (season.season.id == state.detail.orEmptySeasons().firstOrNull()?.season?.id) {
                                    Modifier
                                        .focusRequester(seasonSelectorFocusRequester)
                                        .focusProperties { down = currentEpisodeFocusRequester }
                                } else {
                                    Modifier.focusProperties { down = currentEpisodeFocusRequester }
                                }.testTag("player-exit-season-${season.season.id}"),
                                colors = ButtonDefaults.colors(
                                    containerColor = if (selected) TecnocableColors.TextPrimary else Color.White.copy(alpha = .14f),
                                    contentColor = if (selected) TecnocableColors.StreamingBlack else TecnocableColors.TextPrimary,
                                    focusedContainerColor = TecnocableColors.Cyan400,
                                    focusedContentColor = TecnocableColors.Night950,
                                ),
                            ) {
                                Text(
                                    text = season.season.title ?: stringResource(R.string.player_exit_season_fallback, season.season.number),
                                    style = MaterialTheme.typography.labelMedium,
                                )
                            }
                        }
                    }
                }
            }
            selectedSeason?.takeIf { state.kind == PlayerContentKind.SERIES_EPISODE && selectedEpisodeItems.isNotEmpty() }?.let { season ->
                item(key = "episode-rail-heading") {
                    Text(
                        text = stringResource(
                            R.string.player_exit_episode_rail_title,
                            season.season.title ?: stringResource(R.string.player_exit_season_fallback, season.season.number),
                        ),
                        color = TecnocableColors.TextPrimary,
                        style = MaterialTheme.typography.titleLarge,
                    )
                }
                item(key = "episode-rail") {
                    EpisodeExitRail(
                        items = selectedEpisodeItems,
                        onEpisode = onEpisode,
                        currentEpisodeFocusRequester = railEpisodeFocusRequester,
                        upFocusRequester = currentEpisodeFocusRequester,
                        modifier = Modifier.fillMaxWidth(),
                    )
                }
            }
            if (state.similar.isNotEmpty()) {
                item(key = "similar-heading") {
                    Text(
                        text = stringResource(R.string.player_exit_similar_titles),
                        color = TecnocableColors.TextPrimary,
                        style = MaterialTheme.typography.titleLarge,
                    )
                }
                item(key = "similar-rail") {
                    SimilarTitlesRail(items = state.similar, onOpen = onOpenSimilar)
                }
            }
        }
    }
}

private fun com.tecnocable.go.domain.model.SeriesDetail?.orEmptySeasons() = this?.seasons.orEmpty()
