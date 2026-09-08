package com.tecnocable.go.presentation.screens.home

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.activity.compose.BackHandler
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.OutlinedButton
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.home.components.ContentArtwork
import com.tecnocable.go.presentation.screens.home.components.PosterPreviewPlayer
import com.tecnocable.go.presentation.screens.home.components.PreviewSurface
import com.tecnocable.go.presentation.screens.home.components.shouldRenderPreview
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing

@Composable
fun ContentDetailScreen(
    content: HomeContentItem?,
    favorite: Boolean,
    onPlay: () -> Unit,
    onToggleFavorite: () -> Unit,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    BackHandler(onBack = onBack)
    if (content == null) {
        Box(modifier.fillMaxSize().background(TecnocableColors.StreamingBlack), contentAlignment = Alignment.Center) {
            Text(stringResource(R.string.home_loading), color = TecnocableColors.TextPrimary)
        }
        return
    }
    val playRequester = androidx.compose.runtime.remember { FocusRequester() }
    LaunchedEffect(content.id) { playRequester.requestFocus() }

    Box(modifier.fillMaxSize().background(TecnocableColors.StreamingBlack)) {
        ContentArtwork(content, Modifier.fillMaxSize())
        content.previewUrl?.takeIf(String::isNotBlank)?.takeIf {
            shouldRenderPreview(PreviewSurface.DETAIL, isFocused = true)
        }?.let {
            PosterPreviewPlayer(previewUrl = it, modifier = Modifier.fillMaxSize(), dwellTimeMs = 350L)
        }
        Box(
            Modifier.fillMaxSize().background(
                Brush.horizontalGradient(
                    listOf(
                        TecnocableColors.StreamingBlack,
                        TecnocableColors.StreamingBlack.copy(alpha = .88f),
                        TecnocableColors.StreamingBlack.copy(alpha = .22f),
                        Color.Transparent,
                    ),
                ),
            ),
        )
        Box(
            Modifier.fillMaxSize().background(
                Brush.verticalGradient(listOf(Color.Transparent, TecnocableColors.StreamingBlack.copy(alpha = .8f))),
            ),
        )
        Column(
            modifier = Modifier
                .align(Alignment.CenterStart)
                .fillMaxWidth(.58f)
                .widthIn(max = 760.dp)
                .padding(start = TecnocableSpacing.xxl, end = TecnocableSpacing.xl),
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
        ) {
            Text(content.badge, color = TecnocableColors.Cyan400, style = MaterialTheme.typography.labelLarge)
            Text(
                content.title,
                color = TecnocableColors.TextPrimary,
                style = MaterialTheme.typography.displaySmall,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            val metadata = buildList {
                add(content.ageRating)
                if (content.secondaryMetadata.isNotBlank()) add(content.secondaryMetadata)
                content.rating?.let { add("★ %.1f".format(it)) }
                addAll(content.focusGenres)
            }
            Text(metadata.joinToString("  •  "), color = TecnocableColors.TextSecondary, style = MaterialTheme.typography.bodyLarge)
            content.description?.takeIf(String::isNotBlank)?.let {
                Text(
                    it,
                    color = TecnocableColors.TextPrimary,
                    style = MaterialTheme.typography.bodyLarge,
                    maxLines = 4,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            ContentCredits(content)
            Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm)) {
                Button(
                    onClick = onPlay,
                    modifier = Modifier.focusRequester(playRequester),
                    colors = ButtonDefaults.colors(
                        containerColor = TecnocableColors.TextPrimary,
                        contentColor = TecnocableColors.StreamingBlack,
                        focusedContainerColor = TecnocableColors.Cyan400,
                        focusedContentColor = TecnocableColors.Night950,
                    ),
                ) { Text(stringResource(R.string.detail_play)) }
                OutlinedButton(onClick = onToggleFavorite) {
                    Text(stringResource(if (favorite) R.string.detail_remove_list else R.string.detail_add_list))
                }
                OutlinedButton(onClick = onBack) { Text(stringResource(R.string.detail_back)) }
            }
        }
    }
}

@Composable
private fun ContentCredits(content: HomeContentItem) {
    when (content) {
        is HomeContentItem.VodMovie -> {
            content.movie.director?.takeIf(String::isNotBlank)?.let {
                Text(stringResource(R.string.detail_director, it), color = TecnocableColors.TextSecondary)
            }
            content.movie.cast.take(5).takeIf(List<String>::isNotEmpty)?.let {
                Text(stringResource(R.string.detail_cast, it.joinToString()), color = TecnocableColors.TextSecondary)
            }
        }
        is HomeContentItem.VodSeries -> content.series.cast.take(5).takeIf(List<String>::isNotEmpty)?.let {
            Text(stringResource(R.string.detail_cast, it.joinToString()), color = TecnocableColors.TextSecondary)
        }
        is HomeContentItem.Live -> Unit
		is HomeContentItem.VodEpisode -> Unit
    }
}
