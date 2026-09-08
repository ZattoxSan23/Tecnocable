package com.tecnocable.go.presentation.screens.player.components

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.domain.model.PlayerMetadata
import com.tecnocable.go.presentation.screens.player.PlayerContent

@Composable
fun PlayerMetadataOverlay(
    content: PlayerContent,
    visible: Boolean,
    modifier: Modifier = Modifier,
) {
    val metadata = PlayerMetadata(
        year = content.year,
        genres = content.genres,
        ageRating = content.ageRating,
        advisories = content.advisories,
        videoPresentation = content.videoPresentation,
    )
    val episodeContext = content.seriesTitle?.takeIf(String::isNotBlank)?.let { seriesTitle ->
        val season = content.seasonNumber
        val episode = content.episodeNumber
        if (season != null && episode != null) {
            stringResource(R.string.player_metadata_series_episode, seriesTitle, season, episode)
        } else {
            seriesTitle
        }
    }
    val advisoryLine = buildList {
        metadata.ageRating?.takeIf(String::isNotBlank)?.let(::add)
        addAll(content.advisories.map { it.label }.filter(String::isNotBlank).take(3))
        val remaining = (content.advisories.count { it.label.isNotBlank() } - 3).coerceAtLeast(0)
        if (remaining > 0) add(stringResource(R.string.player_metadata_more_advisories, remaining))
    }.joinToString(" · ")

    AnimatedVisibility(
        visible = visible,
        modifier = modifier.testTag("player-metadata-overlay"),
        enter = fadeIn(tween(160)) + slideInVertically(tween(160)) { -it / 3 },
        exit = fadeOut(tween(160)) + slideOutVertically(tween(160)) { -it / 4 },
    ) {
        Column(
            modifier = Modifier
                .padding(start = 56.dp, top = 40.dp, end = 16.dp, bottom = 12.dp)
                .widthIn(max = 520.dp)
                .fillMaxWidth(.34f),
            verticalArrangement = Arrangement.spacedBy(4.dp),
        ) {
            episodeContext?.let {
                Text(
                    text = it,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    style = MaterialTheme.typography.bodySmall,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            Text(
                text = content.title,
                color = MaterialTheme.colorScheme.onBackground,
                style = MaterialTheme.typography.bodyMedium,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            metadata.primaryLine().takeIf(String::isNotBlank)?.let {
                Text(
                    text = it,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    style = MaterialTheme.typography.bodySmall,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            advisoryLine.takeIf(String::isNotBlank)?.let {
                Text(
                    text = it,
                    color = MaterialTheme.colorScheme.onBackground,
                    style = MaterialTheme.typography.bodySmall,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }
    }
}
