package com.tecnocable.go.presentation.screens.home.components

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.tv.material3.Border
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.home.HomeTopTenItem
import com.tecnocable.go.presentation.screens.home.HomeTopTenState
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import androidx.compose.foundation.layout.fillMaxSize
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing

@OptIn(ExperimentalFoundationApi::class)
@Composable
fun TopTenRail(
    topTen: HomeTopTenState,
    onOpenDetails: (HomeContentItem.VodMovie) -> Unit,
    modifier: Modifier = Modifier,
) {
    val visibleItems = topTen.items.take(10)
    if (visibleItems.isEmpty()) return

    Column(modifier, verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.xxs)) {
        Text(
            text = stringResource(R.string.home_top_ten_title),
            color = TecnocableColors.TextPrimary,
            style = MaterialTheme.typography.titleMedium,
        )
        LazyRow(
            horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs),
            contentPadding = PaddingValues(start = 8.dp, end = TecnocableSpacing.md, top = 8.dp, bottom = 10.dp),
        ) {
            items(visibleItems, key = { item -> item.content.id }) { item ->
                TopTenCard(item = item, onOpenDetails = onOpenDetails)
            }
        }
    }
}

@Composable
private fun TopTenCard(
    item: HomeTopTenItem,
    onOpenDetails: (HomeContentItem.VodMovie) -> Unit,
) {
    var focused by remember(item.content.id) { mutableStateOf(false) }
    Box(
        modifier = Modifier
            .width(164.dp)
            .height(216.dp),
    ) {
        Text(
            text = item.rank.toString(),
            color = TecnocableColors.TextSecondary.copy(alpha = .5f),
            style = MaterialTheme.typography.displayLarge.copy(
                fontSize = 128.sp,
                fontWeight = FontWeight.Black,
                lineHeight = 128.sp,
            ),
            modifier = Modifier
                .align(Alignment.BottomStart)
                .offset(x = (-4).dp, y = 10.dp)
                .clearAndSetSemantics { },
        )
        Card(
            onClick = { onOpenDetails(item.content) },
            modifier = Modifier
                .align(Alignment.TopEnd)
                .width(128.dp)
                .height(192.dp)
                .onFocusChanged { focused = it.isFocused }
                .semantics {
                    selected = focused
                    contentDescription = "Puesto ${item.rank}. ${item.content.title}"
                }
                .testTag("home-top-ten-${item.content.id}"),
            colors = CardDefaults.colors(
                containerColor = TecnocableColors.StreamingSurface,
                focusedContainerColor = TecnocableColors.StreamingRaised,
            ),
            scale = CardDefaults.scale(focusedScale = 1.035f, pressedScale = 1f),
            border = CardDefaults.border(
                border = Border(
                    border = androidx.compose.foundation.BorderStroke(0.dp, Color.Transparent),
                    shape = MaterialTheme.shapes.small,
                ),
                focusedBorder = Border(
                    border = androidx.compose.foundation.BorderStroke(TecnocableSpacing.focusBorder, TecnocableColors.Cyan300),
                    shape = MaterialTheme.shapes.small,
                ),
            ),
        ) {
            ContentArtwork(
                content = item.content,
                portrait = true,
                modifier = Modifier.fillMaxSize().clip(MaterialTheme.shapes.small),
            )
        }
    }
}
