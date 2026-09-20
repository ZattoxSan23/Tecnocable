package com.tecnocable.go.presentation.screens.home.components

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.graphics.Color
import androidx.tv.material3.Border
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.home.TopNavTab
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import com.tecnocable.go.presentation.theme.TvDimensions

@Composable
fun TvTopNavigation(currentTab: TopNavTab, onTabSelected: (TopNavTab) -> Unit, profileName: String, onProfileClick: () -> Unit, modifier: Modifier = Modifier) {
    BoxWithConstraints(modifier.fillMaxWidth()) {
        val compact = maxWidth < 760.dp
        val horizontalPadding = if (compact) 32.dp else TecnocableSpacing.xl
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .height(if (compact) TvDimensions.homeTopBarCompactHeight else TvDimensions.homeTopBarHeight)
                .background(TecnocableColors.StreamingBlack)
                .padding(horizontal = horizontalPadding),
            horizontalArrangement = Arrangement.spacedBy(if (compact) TecnocableSpacing.xs else TecnocableSpacing.compact),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Image(
                painter = painterResource(R.drawable.logoo),
                contentDescription = null,
                modifier = Modifier.size(if (compact) 24.dp else 28.dp),
                contentScale = ContentScale.Fit,
            )
            if (!compact) {
                Text(
                    text = stringResource(R.string.home_wordmark),
                    color = TecnocableColors.TextPrimary,
                    style = MaterialTheme.typography.labelLarge,
                    modifier = Modifier.padding(end = TecnocableSpacing.sm),
                )
            }
            TopNavTab.entries.forEach { tab ->
                TvNavPill(
                    label = tab.label(),
                    selected = currentTab == tab,
                    onClick = { onTabSelected(tab) },
                    compact = compact,
                    modifier = Modifier.testTag("home-tab-${tab.name.lowercase()}"),
                )
            }
            Spacer(Modifier.weight(1f))
            ProfileButton(profileName, onProfileClick, Modifier.testTag("home-account"), compact)
        }
    }
}

@Composable
fun TvNavPill(label: String, selected: Boolean, onClick: () -> Unit, modifier: Modifier = Modifier, compact: Boolean = false) {
    Card(
        onClick = onClick,
        modifier = modifier.height(40.dp).semantics { this.selected = selected }.drawWithContent {
            drawContent()
            if (selected) drawLine(TecnocableColors.Cyan300, Offset(8.dp.toPx(), size.height - 2.dp.toPx()), Offset(size.width - 8.dp.toPx(), size.height - 2.dp.toPx()), 3.dp.toPx())
        },
        colors = CardDefaults.colors(
            containerColor = Color.Transparent,
            contentColor = if (selected) TecnocableColors.TextPrimary else TecnocableColors.TextSecondary,
            focusedContainerColor = TecnocableColors.StreamingRaised,
            focusedContentColor = TecnocableColors.TextPrimary,
        ),
        scale = CardDefaults.scale(focusedScale = 1f),
        border = CardDefaults.border(
            border = Border(BorderStroke(0.dp, TecnocableColors.StreamingBlack), shape = MaterialTheme.shapes.small),
            focusedBorder = Border(BorderStroke(2.dp, TecnocableColors.Cyan300), shape = MaterialTheme.shapes.small),
        ),
    ) {
        Row(Modifier.padding(horizontal = if (compact) TecnocableSpacing.xs else TecnocableSpacing.sm), verticalAlignment = Alignment.CenterVertically) {
            Text(label, style = MaterialTheme.typography.labelMedium, fontWeight = if (selected) FontWeight.Bold else FontWeight.Normal)
        }
    }
}

@Composable
private fun ProfileButton(name: String, onClick: () -> Unit, modifier: Modifier = Modifier, compact: Boolean = false) {
    val description = stringResource(R.string.home_profile, name)
    Card(
        onClick = onClick,
        modifier = modifier.size(if (compact) 32.dp else 36.dp).semantics { contentDescription = description },
        colors = CardDefaults.colors(
            containerColor = TecnocableColors.Blue700,
            contentColor = TecnocableColors.TextPrimary,
            focusedContainerColor = TecnocableColors.Blue600,
            focusedContentColor = TecnocableColors.TextPrimary,
        ),
        scale = CardDefaults.scale(focusedScale = 1.06f),
        border = CardDefaults.border(focusedBorder = Border(BorderStroke(2.dp, TecnocableColors.Cyan300), shape = MaterialTheme.shapes.extraLarge)),
        shape = CardDefaults.shape(shape = MaterialTheme.shapes.extraLarge),
    ) {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.Center, verticalAlignment = Alignment.CenterVertically) {
            Text(name.trim().firstOrNull()?.uppercase() ?: "P", style = MaterialTheme.typography.labelLarge)
        }
    }
}

@Composable
internal fun TopNavTab.label() = stringResource(when (this) {
    TopNavTab.HOME -> R.string.home_tab_home
    TopNavTab.MOVIES -> R.string.home_tab_movies
    TopNavTab.SERIES -> R.string.home_tab_series
    TopNavTab.LIVE -> R.string.home_tab_live
    TopNavTab.MYLIST -> R.string.home_tab_mylist
})
