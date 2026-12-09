package com.tecnocable.go.presentation.screens.player.components

import androidx.compose.foundation.background
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.Border
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import coil3.compose.AsyncImage
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.player.EpisodeExitItem
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing

@Composable
fun CurrentEpisodeExitCard(
    item: EpisodeExitItem,
    onClick: () -> Unit,
    focusRequester: FocusRequester,
    upFocusRequester: FocusRequester,
    downFocusRequester: FocusRequester,
    modifier: Modifier = Modifier,
) {
    EpisodeExitCard(
        item = item,
        onClick = onClick,
        modifier = modifier
            .width(336.dp)
            .height(189.dp)
            .focusRequester(focusRequester)
            .focusProperties {
                up = upFocusRequester
                down = downFocusRequester
            }
            .testTag("player-exit-current-episode"),
        current = true,
    )
}

@Composable
fun EpisodeExitRail(
    items: List<EpisodeExitItem>,
    onEpisode: (String) -> Unit,
    currentEpisodeFocusRequester: FocusRequester,
    upFocusRequester: FocusRequester,
    modifier: Modifier = Modifier,
) {
    if (items.isEmpty()) return
    LazyRow(
        modifier = modifier.testTag("player-exit-episode-rail"),
        horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
    ) {
        val initialFocusIndex = items.indexOfFirst { it.isCurrent }.takeIf { it >= 0 } ?: 0
        itemsIndexed(items, key = { _, item -> item.episode.id }, contentType = { _, _ -> "episode-exit-card" }) { index, item ->
            EpisodeExitCard(
                item = item,
                onClick = { onEpisode(item.episode.id) },
                modifier = Modifier
                    .width(288.dp)
                    .height(202.dp)
                    .then(
                        if (index == initialFocusIndex) {
                            Modifier
                                .focusRequester(currentEpisodeFocusRequester)
                                .focusProperties { up = upFocusRequester }
                        } else {
                            Modifier.focusProperties { up = upFocusRequester }
                        },
                    )
                    .testTag("player-exit-episode-${item.episode.id}"),
            )
        }
    }
}

@Composable
private fun EpisodeExitCard(
    item: EpisodeExitItem,
    onClick: () -> Unit,
    modifier: Modifier,
    current: Boolean = false,
) {
    val episode = item.episode
    val description = stringResource(
        R.string.player_exit_episode_card_description,
        episode.seasonNumber,
        episode.number,
        episode.title,
    )
    Card(
        onClick = onClick,
        modifier = modifier.semantics {
            contentDescription = description
        },
        colors = CardDefaults.colors(
            containerColor = TecnocableColors.StreamingRaised,
            focusedContainerColor = TecnocableColors.StreamingSurface,
        ),
        border = CardDefaults.border(
            border = Border(
                border = BorderStroke(1.dp, TecnocableColors.StreamingRaised),
                shape = MaterialTheme.shapes.small,
            ),
            focusedBorder = Border(
                border = BorderStroke(2.dp, TecnocableColors.Cyan400),
                shape = MaterialTheme.shapes.small,
            ),
        ),
        scale = CardDefaults.scale(focusedScale = 1.025f, pressedScale = .99f),
    ) {
        Box(Modifier.fillMaxSize().background(TecnocableColors.Night800)) {
            AsyncImage(
                model = episode.thumbnailUrl,
                contentDescription = null,
                contentScale = ContentScale.Crop,
                modifier = Modifier.fillMaxSize(),
            )
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .background(
                        Brush.verticalGradient(
                            0f to Color.Transparent,
                            .48f to Color.Transparent,
                            1f to TecnocableColors.Night950.copy(alpha = .96f),
                        ),
                    ),
            )
            item.progress?.let { progress ->
                Box(
                    modifier = Modifier
                        .align(Alignment.BottomStart)
                        .fillMaxWidth()
                        .height(3.dp)
                        .background(Color.White.copy(alpha = .32f)),
                ) {
                    Box(
                        modifier = Modifier
                            .fillMaxWidth(progress.coerceIn(0f, 1f))
                            .fillMaxSize()
                            .background(TecnocableColors.Cyan400),
                    )
                }
            }
            Column(
                modifier = Modifier
                    .align(Alignment.BottomStart)
                    .padding(horizontal = TecnocableSpacing.sm, vertical = TecnocableSpacing.xs),
                verticalArrangement = Arrangement.spacedBy(2.dp),
            ) {
                Text(
                    text = stringResource(R.string.player_exit_episode_number, episode.number),
                    color = TecnocableColors.Cyan300,
                    style = MaterialTheme.typography.labelMedium,
                )
                Text(
                    text = episode.title,
                    color = TecnocableColors.TextPrimary,
                    style = MaterialTheme.typography.labelLarge,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                if (current) {
                    Text(
                        text = stringResource(R.string.player_exit_current_episode),
                        color = TecnocableColors.TextSecondary,
                        style = MaterialTheme.typography.labelMedium,
                    )
                }
            }
        }
    }
}
