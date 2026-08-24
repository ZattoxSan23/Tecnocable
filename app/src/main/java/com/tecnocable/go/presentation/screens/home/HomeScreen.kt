package com.tecnocable.go.presentation.screens.home

import android.content.Context
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.painter.ColorPainter
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.Border
import androidx.tv.material3.Button
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import coil3.compose.AsyncImage
import com.tecnocable.go.R
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.Program
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import java.time.ZoneId
import java.time.format.FormatStyle
import java.time.format.DateTimeFormatter

@Composable
fun HomeRoute(
    onPlay: (String) -> Unit,
    viewModel: HomeViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    HomeScreen(
        uiState = uiState,
        onChannelFocused = viewModel::onChannelFocused,
        onPlay = onPlay,
        onRetry = viewModel::retry,
    )
}

@Composable
fun HomeScreen(
    uiState: HomeUiState,
    onChannelFocused: (String) -> Unit,
    onPlay: (String) -> Unit,
    onRetry: () -> Unit,
) {
    when (uiState) {
        HomeUiState.Loading -> HomeStatus(stringResource(R.string.home_loading))
        HomeUiState.Empty -> HomeStatus(stringResource(R.string.home_empty))
        HomeUiState.Error -> HomeError(onRetry)
        is HomeUiState.Success -> HomeCatalog(uiState, onChannelFocused, onPlay)
    }
}

@Composable
private fun HomeCatalog(
    state: HomeUiState.Success,
    onChannelFocused: (String) -> Unit,
    onPlay: (String) -> Unit,
) {
    val initialFocusedChannelId = remember { state.focusedChannelId }
    val focusTarget = remember(state.sections, initialFocusedChannelId) {
        state.sections.mapIndexedNotNull { sectionIndex, section ->
            section.channels.indexOfFirst { it.id == initialFocusedChannelId }
                .takeIf { it >= 0 }
                ?.let { channelIndex -> FocusTarget(sectionIndex, channelIndex) }
        }.first()
    }
    val columnState = rememberLazyListState()
    LaunchedEffect(initialFocusedChannelId) {
        columnState.scrollToItem(focusTarget.sectionIndex + HOME_HEADER_ITEMS)
    }
    val focusedChannel = state.sections.asSequence()
        .flatMap { it.channels.asSequence() }
        .firstOrNull { it.id == state.focusedChannelId }
        ?: state.sections.first().channels.first()

    LazyColumn(
        state = columnState,
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .testTag("home-catalog"),
        contentPadding = PaddingValues(horizontal = TecnocableSpacing.xxl, vertical = TecnocableSpacing.xxl),
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.lg),
    ) {
        item(key = "home-header") {
            HomeTopBar(profileName = state.profileName)
        }
        item(key = "home-detail") {
            LiveDetail(channel = focusedChannel)
        }
        items(state.sections.size, key = { state.sections[it].id }) { sectionIndex ->
            val section = state.sections[sectionIndex]
            val isFocusTargetSection = sectionIndex == focusTarget.sectionIndex
            val rowState = rememberLazyListState(
                initialFirstVisibleItemIndex = if (isFocusTargetSection) focusTarget.channelIndex else 0,
            )
            Column(verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm)) {
                Text(
                    text = if (section.isFavorites) stringResource(R.string.home_favorites) else section.title,
                    color = MaterialTheme.colorScheme.onBackground,
                    style = MaterialTheme.typography.titleLarge,
                )
                LazyRow(
                    state = rowState,
                    horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
                    contentPadding = PaddingValues(horizontal = TecnocableSpacing.sm, vertical = TecnocableSpacing.sm),
                ) {
                    items(section.channels, key = { it.id }) { channel ->
                        ChannelCard(
                            channel = channel,
                            shouldRequestFocus = isFocusTargetSection &&
                                section.channels[focusTarget.channelIndex].id == channel.id,
                            onFocused = onChannelFocused,
                            onPlay = onPlay,
                        )
                    }
                }
            }
        }
    }
}

@Composable
private fun HomeTopBar(profileName: String) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(
            text = stringResource(R.string.home_wordmark),
            color = MaterialTheme.colorScheme.primary,
            style = MaterialTheme.typography.titleLarge,
        )
        Text(
            text = profileName,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            style = MaterialTheme.typography.bodyLarge,
        )
    }
}

@Composable
private fun LiveDetail(channel: Channel) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(MaterialTheme.shapes.medium)
            .background(MaterialTheme.colorScheme.surface)
            .padding(TecnocableSpacing.lg)
            .semantics(mergeDescendants = true) {},
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs),
    ) {
        Text(
            text = stringResource(R.string.home_live),
            color = MaterialTheme.colorScheme.primary,
            style = MaterialTheme.typography.labelLarge,
        )
        Text(
            text = channel.name,
            color = MaterialTheme.colorScheme.onSurface,
            style = MaterialTheme.typography.headlineLarge,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
        ProgramDetail(channel.currentProgram)
    }
}

@Composable
private fun ProgramDetail(program: Program?) {
    if (program == null) {
        Text(
            text = stringResource(R.string.home_program_unavailable),
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            style = MaterialTheme.typography.bodyMedium,
        )
        return
    }
    Text(
        text = program.title,
        color = MaterialTheme.colorScheme.onSurface,
        style = MaterialTheme.typography.bodyLarge,
        maxLines = 1,
        overflow = TextOverflow.Ellipsis,
    )
    Text(
        text = program.description,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        style = MaterialTheme.typography.bodyMedium,
        maxLines = 2,
        overflow = TextOverflow.Ellipsis,
    )
    val formatter = remember { DateTimeFormatter.ofLocalizedTime(FormatStyle.SHORT) }
    val schedule = stringResource(
        R.string.home_schedule,
        program.startTime.atZone(ZoneId.systemDefault()).format(formatter),
        program.endTime.atZone(ZoneId.systemDefault()).format(formatter),
    )
    Text(
        text = schedule,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        style = MaterialTheme.typography.labelLarge,
    )
}

@Composable
private fun ChannelCard(
    channel: Channel,
    shouldRequestFocus: Boolean,
    onFocused: (String) -> Unit,
    onPlay: (String) -> Unit,
) {
    val focusRequester = remember(channel.id) { FocusRequester() }
    var isFocused by remember(channel.id) { mutableStateOf(false) }
    LaunchedEffect(channel.id, shouldRequestFocus) {
        if (shouldRequestFocus) focusRequester.requestFocus()
    }
    Card(
        onClick = { onPlay(channel.id) },
        modifier = Modifier
            .size(width = 220.dp, height = 124.dp)
            .focusRequester(focusRequester)
            .onFocusChanged {
                isFocused = it.isFocused
                if (it.isFocused) onFocused(channel.id)
            }
            .semantics { selected = isFocused }
            .testTag("home-channel-${channel.id}"),
        colors = CardDefaults.colors(
            containerColor = MaterialTheme.colorScheme.surfaceVariant,
            contentColor = MaterialTheme.colorScheme.onSurfaceVariant,
            focusedContainerColor = MaterialTheme.colorScheme.surface,
            focusedContentColor = MaterialTheme.colorScheme.onSurface,
            pressedContainerColor = MaterialTheme.colorScheme.primaryContainer,
            pressedContentColor = MaterialTheme.colorScheme.onPrimaryContainer,
        ),
        scale = CardDefaults.scale(focusedScale = 1.04f, pressedScale = 0.98f),
        border = CardDefaults.border(
            focusedBorder = Border(
                border = BorderStroke(TecnocableSpacing.focusBorder, MaterialTheme.colorScheme.border),
                shape = MaterialTheme.shapes.small,
            ),
        ),
    ) {
        ChannelLogo(channel)
    }
}

@Composable
private fun ChannelLogo(channel: Channel) {
    val context = LocalContext.current
    val localDrawableId = remember(channel.logoKey) { context.drawableId(channel.logoKey) }
    Box(
        modifier = Modifier.fillMaxSize(),
        contentAlignment = Alignment.Center,
    ) {
        AsyncImage(
            model = if (localDrawableId != 0) localDrawableId else channel.logoKey,
            contentDescription = null,
            modifier = Modifier.fillMaxSize(),
            contentScale = ContentScale.Fit,
            placeholder = ColorPainter(MaterialTheme.colorScheme.surfaceVariant),
            error = ColorPainter(MaterialTheme.colorScheme.surfaceVariant),
            fallback = ColorPainter(MaterialTheme.colorScheme.surfaceVariant),
        )
        Text(
            text = channel.name,
            color = MaterialTheme.colorScheme.onSurface,
            style = MaterialTheme.typography.labelLarge,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
    }
}

@Composable
private fun HomeStatus(message: String) {
    Box(
        modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background),
        contentAlignment = Alignment.Center,
    ) {
        Text(message, color = MaterialTheme.colorScheme.onBackground, style = MaterialTheme.typography.bodyLarge)
    }
}

@Composable
private fun HomeError(onRetry: () -> Unit) {
    val retryFocusRequester = remember { FocusRequester() }
    LaunchedEffect(Unit) { retryFocusRequester.requestFocus() }
    Column(
        modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md, Alignment.CenterVertically),
    ) {
        Text(
            text = stringResource(R.string.home_error),
            color = MaterialTheme.colorScheme.error,
            style = MaterialTheme.typography.bodyLarge,
        )
        Button(
            onClick = onRetry,
            modifier = Modifier.focusRequester(retryFocusRequester),
        ) {
            Text(stringResource(R.string.home_retry))
        }
    }
}

private fun Context.drawableId(logoKey: String): Int =
    resources.getIdentifier(logoKey, "drawable", packageName)

private data class FocusTarget(val sectionIndex: Int, val channelIndex: Int)

private const val HOME_HEADER_ITEMS = 2
