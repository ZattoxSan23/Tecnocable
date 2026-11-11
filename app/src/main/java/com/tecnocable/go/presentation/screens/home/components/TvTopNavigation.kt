package com.tecnocable.go.presentation.screens.home.components


import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.heightIn
import com.tecnocable.go.presentation.theme.LocalClientLayout

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.focus.onFocusChanged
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
import androidx.compose.ui.graphics.Brush
import androidx.tv.material3.Border
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.home.TopNavTab
import com.tecnocable.go.presentation.screens.profiles.profileInitial
import com.tecnocable.go.presentation.screens.profiles.profileAvatarColors
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import com.tecnocable.go.presentation.theme.TvDimensions
import kotlinx.coroutines.launch

@Composable
fun TvTopNavigation(currentTab: TopNavTab, onTabSelected: (TopNavTab) -> Unit, profileName: String, onProfileClick: () -> Unit, modifier: Modifier = Modifier, onSearchClick: () -> Unit = {}, downFocusRequester: FocusRequester = FocusRequester.Default, profileAvatarKey: String = "cyan") {
    BoxWithConstraints(modifier.fillMaxWidth()) {
        val compact = maxWidth < 760.dp
        val showWordmark = maxWidth >= 1100.dp
        val horizontalPadding = LocalClientLayout.current.horizontalPadding
        val actionsGap = if (maxWidth < 960.dp) 16.dp else 24.dp
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .background(TecnocableColors.StreamingBlack)
        ) {
        Row(
            modifier = Modifier.fillMaxWidth().heightIn(min = 72.dp).padding(horizontal = horizontalPadding),
            horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.compact),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Image(
                painter = painterResource(R.drawable.logoo),
                contentDescription = null,
                modifier = Modifier.size(if (compact) 28.dp else 32.dp),
                contentScale = ContentScale.Fit,
            )
            if (showWordmark) {
                Text(
                    text = stringResource(R.string.home_wordmark),
                    color = TecnocableColors.TextPrimary,
                    style = MaterialTheme.typography.labelLarge,
                    modifier = Modifier.padding(end = TecnocableSpacing.sm),
                )
            }
            if (compact) Spacer(Modifier.weight(1f))
            else NavigationTabs(currentTab, onTabSelected, downFocusRequester, Modifier.weight(1f), compact = false)
            Row(horizontalArrangement = Arrangement.spacedBy(actionsGap), verticalAlignment = Alignment.CenterVertically) {
            TvNavPill(
                label = stringResource(R.string.search_action),
                selected = false,
                onClick = onSearchClick,
                compact = compact,
                modifier = Modifier.focusProperties { down = downFocusRequester }.testTag("home-search"),
            )
            ProfileButton(profileName, profileAvatarKey, onProfileClick, Modifier.focusProperties { down = downFocusRequester }.testTag("home-account"), compact)
            }
        }
        if (compact) {
            NavigationTabs(currentTab, onTabSelected, downFocusRequester,
                Modifier.fillMaxWidth().padding(horizontal = horizontalPadding), compact = true)
        }
        }
    }
}

@Composable
private fun NavigationTabs(currentTab: TopNavTab, onTabSelected: (TopNavTab) -> Unit,
    downFocusRequester: FocusRequester, modifier: Modifier, compact: Boolean) {
    val listState = rememberLazyListState()
    val scope = rememberCoroutineScope()
    LaunchedEffect(currentTab) { listState.animateScrollToItem(currentTab.ordinal) }
    LazyRow(modifier, state = listState, horizontalArrangement = Arrangement.spacedBy(4.dp),
        contentPadding = PaddingValues(vertical = 4.dp)) {
        items(TopNavTab.entries, key = { it.name }) { tab ->
            TvNavPill(
                label = tab.label(), selected = currentTab == tab,
                onClick = { onTabSelected(tab) }, compact = compact,
                modifier = Modifier.focusProperties { down = downFocusRequester }
                    .onFocusChanged { if (it.isFocused) scope.launch { listState.animateScrollToItem(tab.ordinal) } }
                    .testTag("home-tab-${tab.name.lowercase()}"),
            )
        }
    }
}

@Composable
fun TvNavPill(label: String, selected: Boolean, onClick: () -> Unit, modifier: Modifier = Modifier, compact: Boolean = false) {
    Card(
        onClick = onClick,
        modifier = modifier.heightIn(min = 48.dp).semantics { this.selected = selected }.drawWithContent {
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
            Text(label, maxLines = 1, style = MaterialTheme.typography.labelMedium, fontWeight = if (selected) FontWeight.Bold else FontWeight.Normal)
        }
    }
}

@Composable
private fun ProfileButton(name: String, avatarKey: String, onClick: () -> Unit, modifier: Modifier = Modifier, compact: Boolean = false) {
    val description = stringResource(R.string.home_profile, name)
    Card(
        onClick = onClick,
        modifier = modifier.size(48.dp).semantics { contentDescription = description },
        colors = CardDefaults.colors(
            containerColor = Color.Transparent,
            contentColor = TecnocableColors.TextPrimary,
            focusedContainerColor = Color.Transparent,
            focusedContentColor = TecnocableColors.TextPrimary,
        ),
        scale = CardDefaults.scale(focusedScale = 1.06f),
        border = CardDefaults.border(focusedBorder = Border(BorderStroke(2.dp, TecnocableColors.Cyan300), shape = MaterialTheme.shapes.extraLarge)),
        shape = CardDefaults.shape(shape = MaterialTheme.shapes.extraLarge),
    ) {
        Box(Modifier.fillMaxSize().background(Brush.linearGradient(profileAvatarColors(avatarKey))), contentAlignment = Alignment.Center) {
            Text(profileInitial(name), style = MaterialTheme.typography.labelLarge,
                modifier = Modifier.testTag("home-profile-initial"))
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
