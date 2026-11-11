package com.tecnocable.go.presentation.screens.home

import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import com.tecnocable.go.presentation.theme.LocalClientLayout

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
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.semantics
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
    unavailable: Boolean = false,
    favorite: Boolean,
    favoritePending: Boolean = false,
    favoriteMessage: String? = null,
    onPlay: () -> Unit,
    onToggleFavorite: () -> Unit,
    onTrailer: () -> Unit = {},
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    BackHandler(onBack = onBack)
    if (content == null) {
        Box(modifier.fillMaxSize().background(TecnocableColors.StreamingBlack), contentAlignment = Alignment.Center) {
            Text(stringResource(if (unavailable) R.string.detail_unavailable else R.string.home_loading), color = TecnocableColors.TextPrimary)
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
                .fillMaxWidth(if (LocalClientLayout.current.width < 760.dp) 1f else .72f)
                .widthIn(max = 900.dp)
                .verticalScroll(rememberScrollState())
                .padding(horizontal = LocalClientLayout.current.horizontalPadding, vertical = LocalClientLayout.current.verticalPadding),
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
        ) {
            OutlinedButton(onClick = onBack) { Text(stringResource(R.string.detail_back)) }
            Text(content.badge, color = TecnocableColors.Cyan400, style = MaterialTheme.typography.labelLarge)
            Text(
                content.title,
                color = TecnocableColors.TextPrimary,
                style = MaterialTheme.typography.headlineLarge,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            val metadata = buildList {
                if (content.ageRating.isNotBlank()) add(content.ageRating)
                if (content.secondaryMetadata.isNotBlank()) add(content.secondaryMetadata)
                content.rating?.let { add("★ %.1f".format(it)) }
                addAll(content.focusGenres)
            }
            Text(metadata.joinToString("  •  "), color = TecnocableColors.TextSecondary, style = MaterialTheme.typography.bodyLarge)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Button(
                    onClick = onPlay,
                    modifier = Modifier.heightIn(min = 48.dp).focusRequester(playRequester),
                    colors = ButtonDefaults.colors(
                        containerColor = TecnocableColors.TextPrimary,
                        contentColor = TecnocableColors.StreamingBlack,
                        focusedContainerColor = TecnocableColors.Cyan400,
                        focusedContentColor = TecnocableColors.Night950,
                    ),
                ) { Text(if (content is HomeContentItem.VodSeries) "Ver episodios" else stringResource(R.string.detail_play)) }
                if (content is HomeContentItem.VodMovie && content.movie.trailer != null) {
                    OutlinedButton(onClick = onTrailer) { Text("Ver tráiler") }
                }
                OutlinedButton(onClick = onToggleFavorite, enabled = !favoritePending) {
                    Text(if (favoritePending) "Guardando…" else stringResource(if (favorite) R.string.detail_remove_list else R.string.detail_add_list))
                }
            }
            favoriteMessage?.let { message ->
                Text(message, color = TecnocableColors.Cyan400,
                    modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
            }
            content.description?.takeIf(String::isNotBlank)?.let {
                Text(
                    it,
                    color = TecnocableColors.TextPrimary,
                    style = MaterialTheme.typography.bodyLarge,
                )
            }
            ContentCredits(content)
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
