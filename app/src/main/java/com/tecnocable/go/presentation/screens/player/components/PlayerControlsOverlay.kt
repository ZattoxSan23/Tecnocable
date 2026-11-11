package com.tecnocable.go.presentation.screens.player.components

import com.tecnocable.go.presentation.theme.LocalClientLayout
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Pause
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material.icons.outlined.Forward10
import androidx.compose.material.icons.outlined.MoreHoriz
import androidx.compose.material.icons.outlined.Replay10
import androidx.compose.material.icons.outlined.SkipNext
import androidx.compose.material.icons.outlined.Speed
import androidx.compose.material.icons.outlined.Subtitles
import androidx.compose.material.icons.outlined.VideoLibrary
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.media3.common.C
import androidx.media3.common.Player
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.Icon
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.player.PlayerContent
import com.tecnocable.go.presentation.screens.player.PlayerSecondaryAction
import com.tecnocable.go.presentation.screens.player.canOfferPlaybackSpeed
import com.tecnocable.go.presentation.screens.player.chromeCapabilities
import com.tecnocable.go.presentation.screens.player.secondaryActionsFor
import com.tecnocable.go.presentation.screens.player.shouldPollPlayerChrome
import com.tecnocable.go.presentation.theme.TecnocableColors
import kotlinx.coroutines.delay
import kotlin.math.max
import kotlin.math.min

@Composable
fun PlayerControlsOverlay(
    player: Player,
    content: PlayerContent,
    showControls: Boolean,
    interactionKey: Long,
    controlsLocked: Boolean,
    onBack: () -> Unit,
    onOpenSpeed: () -> Unit,
    onOpenAudioAndSubtitles: () -> Unit,
    onOpenMoreOptions: () -> Unit,
    onOpenEpisodes: () -> Unit,
    onPlayNextEpisode: () -> Unit,
    onPaused: () -> Unit,
    onDismiss: () -> Unit,
    scrubPositionMs: Long? = null,
    autoHideDelayMs: Long = 5_000,
    onScrubRequested: ((Long) -> Unit)? = null,
) {
    var positionMs by remember(player) { mutableLongStateOf(0L) }
    var durationMs by remember(player) { mutableLongStateOf(0L) }
    var isPlaying by remember(player) { mutableStateOf(player.isPlaying) }
    var isSeekable by remember(player) { mutableStateOf(player.isCurrentMediaItemSeekable) }
    val playFocusRequester = remember(player) { FocusRequester() }
    val capabilities = content.chromeCapabilities()
    val availableActions = secondaryActionsFor(capabilities).filter {
        it != PlayerSecondaryAction.Speed || canOfferPlaybackSpeed(
            content.isLive,
            player.isCommandAvailable(Player.COMMAND_SET_SPEED_AND_PITCH),
        )
    }
    val secondaryFocusRequesters = remember(player) {
        PlayerSecondaryAction.entries.associateWith { FocusRequester() }
    }
    val firstSecondaryFocusRequester = availableActions.firstOrNull()
        ?.let(secondaryFocusRequesters::getValue) ?: playFocusRequester
    var returnToAction by remember(player) { mutableStateOf<PlayerSecondaryAction?>(null) }

    LaunchedEffect(player, showControls) {
        if (!shouldPollPlayerChrome(showControls)) return@LaunchedEffect
        while (true) {
            positionMs = player.currentPosition.coerceAtLeast(0L)
            durationMs = player.duration.takeUnless { it == C.TIME_UNSET }?.coerceAtLeast(0L) ?: 0L
            isPlaying = player.isPlaying
            isSeekable = player.isCurrentMediaItemSeekable
            delay(500)
        }
    }
    LaunchedEffect(showControls, controlsLocked, scrubPositionMs == null) {
        if (showControls && !controlsLocked && scrubPositionMs == null) {
            val target = returnToAction?.takeIf(availableActions::contains)
                ?.let(secondaryFocusRequesters::getValue) ?: playFocusRequester
            runCatching { target.requestFocus() }
            returnToAction = null
        }
    }
    LaunchedEffect(player, showControls, interactionKey, controlsLocked, isPlaying, scrubPositionMs) {
        if (!showControls || controlsLocked || !isPlaying || scrubPositionMs != null) return@LaunchedEffect
        delay(autoHideDelayMs)
        if (player.isPlaying) onDismiss()
    }

    if (!controlsLocked) AnimatedVisibility(
        visible = showControls,
        enter = fadeIn(tween(160)),
        exit = fadeOut(tween(160)),
    ) {
        Box(
            modifier = Modifier.fillMaxSize().background(playerChromeGradient()),
            contentAlignment = Alignment.Center,
        ) {
            PlayerTopChrome(content = content, onBack = onBack, backEnabled = scrubPositionMs == null)
            if (scrubPositionMs == null) CenterTransport(
                isPlaying = isPlaying,
                enabled = capabilities.showProgress && isSeekable,
                onPlayPause = {
                    if (player.isPlaying) {
                        player.pause()
                        onPaused()
                    } else {
                        if (player.playbackState == Player.STATE_ENDED) player.seekTo(0L)
                        player.play()
                    }
                },
                onReplay = {
                    if (onScrubRequested != null) onScrubRequested(-10_000L)
                    else player.seekTo(max(0L, player.currentPosition - 10_000L))
                },
                onForward = {
                    val end = player.duration.takeUnless { it == C.TIME_UNSET }?.coerceAtLeast(0L) ?: Long.MAX_VALUE
                    if (onScrubRequested != null) onScrubRequested(10_000L)
                    else player.seekTo(min(end, player.currentPosition + 10_000L))
                },
                playFocusRequester = playFocusRequester,
                firstSecondaryFocusRequester = firstSecondaryFocusRequester,
            )
            PlayerBottomChrome(
                content = content,
                actions = availableActions,
                positionMs = scrubPositionMs ?: positionMs,
                durationMs = durationMs,
                isScrubbing = scrubPositionMs != null,
                onOpenSpeed = { returnToAction = PlayerSecondaryAction.Speed; onOpenSpeed() },
                onOpenAudioAndSubtitles = { returnToAction = PlayerSecondaryAction.AudioAndSubtitles; onOpenAudioAndSubtitles() },
                onOpenMoreOptions = { returnToAction = PlayerSecondaryAction.MoreOptions; onOpenMoreOptions() },
                onOpenEpisodes = onOpenEpisodes,
                onPlayNextEpisode = onPlayNextEpisode,
                playFocusRequester = playFocusRequester,
                secondaryFocusRequesters = secondaryFocusRequesters,
            )
        }
    }
}

private fun playerChromeGradient() = Brush.verticalGradient(
    0f to Color.Black.copy(alpha = .46f),
    .18f to Color.Transparent,
    .58f to Color.Black.copy(alpha = .16f),
    .78f to Color.Black.copy(alpha = .52f),
    1f to Color.Black.copy(alpha = .90f),
)

@Composable
private fun PlayerTopChrome(content: PlayerContent, onBack: () -> Unit, backEnabled: Boolean) {
    Box(
        modifier = Modifier.fillMaxWidth().padding(start = LocalClientLayout.current.horizontalPadding, end = LocalClientLayout.current.horizontalPadding, top = LocalClientLayout.current.verticalPadding).testTag("player-top-chrome"),
    ) {
        PlayerIconButton(
            label = stringResource(R.string.player_control_back),
            icon = Icons.AutoMirrored.Filled.ArrowBack,
            tag = "player-back",
            enabled = backEnabled,
            modifier = Modifier.align(Alignment.CenterStart),
            onClick = onBack,
        )
        Text(
            text = topChromeTitle(content),
            color = TecnocableColors.TextPrimary.copy(alpha = .96f),
            style = MaterialTheme.typography.labelLarge.copy(fontWeight = FontWeight.Medium),
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            textAlign = TextAlign.Center,
            modifier = Modifier.align(Alignment.Center).widthIn(max = 520.dp).fillMaxWidth(.55f),
        )
    }
}

@Composable
private fun topChromeTitle(content: PlayerContent): String = when {
    content.isLive -> listOfNotNull(stringResource(R.string.player_live), content.title.takeIf(String::isNotBlank)).joinToString(" · ")
    !content.seriesId.isNullOrBlank() && content.seasonNumber != null && content.episodeNumber != null -> stringResource(
        R.string.player_top_episode_format,
        content.seasonNumber,
        content.episodeNumber,
        content.title,
    )
    else -> content.title
}

@Composable
private fun CenterTransport(
    isPlaying: Boolean,
    enabled: Boolean,
    onPlayPause: () -> Unit,
    onReplay: () -> Unit,
    onForward: () -> Unit,
    playFocusRequester: FocusRequester,
    firstSecondaryFocusRequester: FocusRequester,
) {
    BoxWithConstraints(
        modifier = Modifier.fillMaxSize().padding(horizontal = LocalClientLayout.current.horizontalPadding).testTag("player-center-transport"),
    ) {
        val controlOffset = 32.dp
        PlayerIconButton(
            label = stringResource(R.string.player_control_seek_back),
            icon = Icons.Outlined.Replay10,
            tag = "player-seek-back",
            enabled = enabled,
            modifier = Modifier.align(Alignment.CenterStart).offset(x = maxWidth * .25f - controlOffset),
            ring = true,
            onClick = onReplay,
        )
        PlayerIconButton(
            label = if (isPlaying) stringResource(R.string.player_control_pause) else stringResource(R.string.player_control_play),
            icon = if (isPlaying) Icons.Filled.Pause else Icons.Filled.PlayArrow,
            tag = "player-play-pause",
            modifier = Modifier
                .align(Alignment.Center)
                .focusRequester(playFocusRequester)
                .focusProperties { down = firstSecondaryFocusRequester },
            iconSize = 32.dp,
            onClick = onPlayPause,
        )
        PlayerIconButton(
            label = stringResource(R.string.player_control_seek_forward),
            icon = Icons.Outlined.Forward10,
            tag = "player-seek-forward",
            enabled = enabled,
            modifier = Modifier.align(Alignment.CenterStart).offset(x = maxWidth * .75f - controlOffset),
            ring = true,
            onClick = onForward,
        )
    }
}

@Composable
private fun BoxScope.PlayerBottomChrome(
    content: PlayerContent,
    actions: List<PlayerSecondaryAction>,
    positionMs: Long,
    durationMs: Long,
    isScrubbing: Boolean,
    onOpenSpeed: () -> Unit,
    onOpenAudioAndSubtitles: () -> Unit,
    onOpenMoreOptions: () -> Unit,
    onOpenEpisodes: () -> Unit,
    onPlayNextEpisode: () -> Unit,
    playFocusRequester: FocusRequester,
    secondaryFocusRequesters: Map<PlayerSecondaryAction, FocusRequester>,
) {
    val capabilities = content.chromeCapabilities()
    Column(
        modifier = Modifier.align(Alignment.BottomCenter).widthIn(max = 1_200.dp).fillMaxWidth().padding(start = LocalClientLayout.current.horizontalPadding, end = LocalClientLayout.current.horizontalPadding, bottom = LocalClientLayout.current.verticalPadding),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        if (capabilities.showProgress && durationMs > 0L) {
            PlaybackProgress(positionMs, durationMs, isScrubbing)
        } else if (capabilities.showLiveStatus) {
            Text(
                text = stringResource(R.string.player_live),
                color = TecnocableColors.TextPrimary,
                style = MaterialTheme.typography.labelMedium.copy(fontWeight = FontWeight.Medium),
                modifier = Modifier.testTag("player-live-status"),
            )
        }
        if (!isScrubbing) SecondaryActionsRow(
            actions = actions,
            onOpenSpeed = onOpenSpeed,
            onOpenAudioAndSubtitles = onOpenAudioAndSubtitles,
            onOpenMoreOptions = onOpenMoreOptions,
            onOpenEpisodes = onOpenEpisodes,
            onPlayNextEpisode = onPlayNextEpisode,
            playFocusRequester = playFocusRequester,
            secondaryFocusRequesters = secondaryFocusRequesters,
        )
    }
}

@Composable
private fun PlaybackProgress(positionMs: Long, durationMs: Long, isScrubbing: Boolean) {
    val progress = positionMs.toFloat().div(durationMs).coerceIn(0f, 1f)
    val trackHeight = if (isScrubbing) 6.dp else 4.dp
    Column(modifier = Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
            Text(formatTime(positionMs), color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.labelMedium)
            Text(formatTime(durationMs), color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.labelMedium)
        }
        Box(
            modifier = Modifier.fillMaxWidth().height(trackHeight).clip(MaterialTheme.shapes.extraSmall)
                .background(TecnocableColors.TextPrimary.copy(alpha = .28f)),
        ) {
            Box(Modifier.fillMaxWidth(progress).height(trackHeight).background(TecnocableColors.Cyan400))
        }
    }
}

@Composable
private fun SecondaryActionsRow(
    actions: List<PlayerSecondaryAction>,
    onOpenSpeed: () -> Unit,
    onOpenAudioAndSubtitles: () -> Unit,
    onOpenMoreOptions: () -> Unit,
    onOpenEpisodes: () -> Unit,
    onPlayNextEpisode: () -> Unit,
    playFocusRequester: FocusRequester,
    secondaryFocusRequesters: Map<PlayerSecondaryAction, FocusRequester>,
) {
    Row(
        horizontalArrangement = Arrangement.spacedBy(20.dp),
        verticalAlignment = Alignment.CenterVertically,
        modifier = Modifier.horizontalScroll(rememberScrollState()).padding(vertical = 6.dp).testTag("player-secondary-actions"),
    ) {
        actions.forEach { action ->
            val label = when (action) {
                PlayerSecondaryAction.Speed -> stringResource(R.string.player_control_speed)
                PlayerSecondaryAction.Episodes -> stringResource(R.string.player_control_episodes)
                PlayerSecondaryAction.AudioAndSubtitles -> stringResource(R.string.player_control_audio_subtitles)
                PlayerSecondaryAction.NextEpisode -> stringResource(R.string.player_control_next_episode)
                PlayerSecondaryAction.MoreOptions -> stringResource(R.string.player_control_more_options)
            }
            val icon = when (action) {
                PlayerSecondaryAction.Speed -> Icons.Outlined.Speed
                PlayerSecondaryAction.Episodes -> Icons.Outlined.VideoLibrary
                PlayerSecondaryAction.AudioAndSubtitles -> Icons.Outlined.Subtitles
                PlayerSecondaryAction.NextEpisode -> Icons.Outlined.SkipNext
                PlayerSecondaryAction.MoreOptions -> Icons.Outlined.MoreHoriz
            }
            PlayerSecondaryButton(
                label = label,
                icon = icon,
                tag = "player-secondary-${action.name}",
                modifier = Modifier
                    .focusRequester(secondaryFocusRequesters.getValue(action))
                    .focusProperties { up = playFocusRequester },
                onClick = when (action) {
                    PlayerSecondaryAction.Speed -> onOpenSpeed
                    PlayerSecondaryAction.AudioAndSubtitles -> onOpenAudioAndSubtitles
                    PlayerSecondaryAction.MoreOptions -> onOpenMoreOptions
                    PlayerSecondaryAction.Episodes -> onOpenEpisodes
                    PlayerSecondaryAction.NextEpisode -> onPlayNextEpisode
                },
            )
        }
    }
}

@Composable
private fun PlayerIconButton(
    label: String,
    icon: ImageVector,
    tag: String,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    ring: Boolean = false,
    iconSize: Dp = 32.dp,
    onClick: () -> Unit,
) {
    var focused by remember { mutableStateOf(false) }
    Button(
        onClick = onClick,
        enabled = enabled,
        modifier = modifier
            .size(56.dp)
            .onFocusChanged { focused = it.isFocused }
            .then(
                if (focused) {
                    Modifier
                        .background(TecnocableColors.Cyan400.copy(alpha = .18f), CircleShape)
                        .border(2.dp, TecnocableColors.Cyan400, CircleShape)
                } else {
                    Modifier
                },
            )
            .testTag(tag),
        colors = ButtonDefaults.colors(
            containerColor = Color.Transparent,
            contentColor = TecnocableColors.TextPrimary.copy(alpha = .94f),
            focusedContainerColor = Color.Transparent,
            focusedContentColor = TecnocableColors.TextPrimary,
            disabledContainerColor = Color.Transparent,
            disabledContentColor = TecnocableColors.TextPrimary.copy(alpha = .38f),
        ),
    ) { Icon(imageVector = icon, contentDescription = label, modifier = Modifier.size(iconSize)) }
}

@Composable
private fun PlayerSecondaryButton(
    label: String,
    icon: ImageVector,
    tag: String,
    modifier: Modifier = Modifier,
    onClick: () -> Unit,
) {
    var focused by remember { mutableStateOf(false) }
    Button(
        onClick = onClick,
        modifier = modifier
            .height(52.dp)
            .onFocusChanged { focused = it.isFocused }
            .then(
                if (focused) {
                    Modifier
                        .background(TecnocableColors.Cyan400.copy(alpha = .18f), MaterialTheme.shapes.small)
                        .border(2.dp, TecnocableColors.Cyan400, MaterialTheme.shapes.small)
                } else {
                    Modifier
                },
            )
            .testTag(tag),
        colors = ButtonDefaults.colors(
            containerColor = Color.Transparent,
            contentColor = TecnocableColors.TextPrimary,
            focusedContainerColor = Color.Transparent,
            focusedContentColor = TecnocableColors.TextPrimary,
        ),
    ) {
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(imageVector = icon, contentDescription = null, modifier = Modifier.size(22.dp))
            Text(label, style = MaterialTheme.typography.bodyMedium, maxLines = 1)
        }
    }
}

private fun formatTime(milliseconds: Long): String {
    val seconds = milliseconds.coerceAtLeast(0L) / 1_000L
    val hours = seconds / 3_600L
    val minutes = (seconds % 3_600L) / 60L
    val remainingSeconds = seconds % 60L
    return if (hours > 0) "%d:%02d:%02d".format(hours, minutes, remainingSeconds) else "%d:%02d".format(minutes, remainingSeconds)
}
