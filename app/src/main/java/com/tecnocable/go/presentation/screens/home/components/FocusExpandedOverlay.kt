package com.tecnocable.go.presentation.screens.home.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.focusGenres
import com.tecnocable.go.presentation.screens.home.secondaryMetadata
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing

@Composable
fun FocusExpandedOverlay(
    content: HomeContentItem,
    favorite: Boolean,
    modifier: Modifier = Modifier,
) {
    Box(
        modifier = modifier
            .fillMaxSize()
            .background(
                Brush.verticalGradient(
                    0f to Color.Transparent,
                    .42f to TecnocableColors.StreamingBlack.copy(alpha = .18f),
                    1f to TecnocableColors.StreamingBlack.copy(alpha = .97f),
                ),
            ),
    ) {
        Column(
            modifier = Modifier
                .align(Alignment.BottomStart)
                .fillMaxWidth()
                .padding(TecnocableSpacing.sm),
            verticalArrangement = Arrangement.spacedBy(4.dp),
        ) {
            Text(
                text = content.title,
                color = TecnocableColors.TextPrimary,
                style = MaterialTheme.typography.labelLarge,
                fontWeight = FontWeight.SemiBold,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs)) {
                ActionLabel(stringResource(if (content is HomeContentItem.Live) R.string.home_card_play_hint else R.string.home_card_details_hint), primary = true)
                ActionLabel(
                    stringResource(if (favorite) R.string.home_card_remove_list else R.string.home_card_list_hint),
                    primary = false,
                )
            }
            val details = buildList {
                add(content.ageRating)
                addAll(content.focusGenres)
            }.filter(String::isNotBlank)
            if (details.isNotEmpty()) {
                Text(
                    text = details.joinToString("  •  "),
                    color = TecnocableColors.TextPrimary,
                    style = MaterialTheme.typography.labelSmall,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            if (content.secondaryMetadata.isNotBlank()) {
                Text(
                    text = content.secondaryMetadata,
                    color = TecnocableColors.TextSecondary,
                    style = MaterialTheme.typography.labelSmall,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }
    }
}

@Composable
private fun ActionLabel(text: String, primary: Boolean) {
    Box(
        modifier = Modifier
            .background(
                color = if (primary) TecnocableColors.TextPrimary else TecnocableColors.OverlayMedium,
                shape = RoundedCornerShape(5.dp),
            )
            .padding(horizontal = TecnocableSpacing.xs, vertical = 3.dp),
    ) {
        Text(
            text = text,
            color = if (primary) TecnocableColors.StreamingBlack else TecnocableColors.TextPrimary,
            style = MaterialTheme.typography.labelSmall,
            maxLines = 1,
        )
    }
}
