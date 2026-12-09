package com.tecnocable.go.presentation.screens.player.components

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.tv.material3.Button
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import coil3.compose.AsyncImage
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing

@Composable
fun SimilarTitlesRail(
    items: List<Series>,
    onOpen: (Series) -> Unit,
    modifier: Modifier = Modifier,
) {
    if (items.isEmpty()) return
    LazyRow(
        modifier = modifier,
        horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
    ) {
        items(items.take(6), key = { it.id }) { series ->
            Button(
                onClick = { onOpen(series) },
                modifier = Modifier
                    .width(176.dp)
                    .height(230.dp)
                    .semantics { contentDescription = listOfNotNull(series.title, series.ageRating).joinToString(", ") },
            ) {
                Column(verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs)) {
                    AsyncImage(
                        model = series.posterUrl,
                        contentDescription = null,
                        contentScale = ContentScale.Crop,
                        modifier = Modifier.width(152.dp).height(152.dp),
                    )
                    Text(series.title, maxLines = 1, overflow = TextOverflow.Ellipsis, style = MaterialTheme.typography.labelLarge)
                    series.ageRating?.takeIf(String::isNotBlank)?.let { rating ->
                        Text(rating, color = TecnocableColors.Cyan300, style = MaterialTheme.typography.labelMedium)
                    }
                }
            }
        }
    }
}
