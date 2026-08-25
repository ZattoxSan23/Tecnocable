package com.tecnocable.go.presentation.screens.player

import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import android.view.View
import android.view.WindowManager
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.focusable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.media3.common.MediaItem
import androidx.media3.common.MimeTypes
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.ui.PlayerView
import androidx.tv.material3.Button
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

@Composable
fun PlayerRoute(viewModel: PlayerViewModel = hiltViewModel()) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    PlayerScreen(uiState = uiState, onRetry = viewModel::retry)
}

@Composable
fun PlayerScreen(
    uiState: PlayerUiState,
    onRetry: () -> Unit,
) {
    when (uiState) {
        PlayerUiState.Authorizing -> PlayerLoading(stringResource(R.string.player_authorizing))
        is PlayerUiState.Ready -> PlayerReady(uiState.channel, uiState.playbackInfo, onRetry)
        is PlayerUiState.Denied -> PlayerFailure(messageText(uiState.message), onRetry)
        is PlayerUiState.Error -> PlayerFailure(messageText(uiState.message), onRetry)
    }
}

private enum class MediaPlaybackState {
    Preparing,
    Buffering,
    Playing,
    PlaybackError,
}

@Composable
private fun PlayerReady(
    channel: Channel,
    playbackInfo: PlaybackInfo,
    onRetry: () -> Unit,
) {
    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    var player by remember(playbackInfo.playbackUrl) { mutableStateOf<ExoPlayer?>(null) }
    var playbackState by remember(playbackInfo.playbackUrl) { mutableStateOf(MediaPlaybackState.Preparing) }
    var overlayVisible by remember(playbackInfo.playbackUrl) { mutableStateOf(true) }
    val screenFocus = remember(playbackInfo.playbackUrl) { FocusRequester() }

    DisposableEffect(lifecycleOwner, playbackInfo.playbackUrl) {
        val listener = object : Player.Listener {
            override fun onPlaybackStateChanged(state: Int) {
                playbackState = when (state) {
                    Player.STATE_BUFFERING -> MediaPlaybackState.Buffering
                    Player.STATE_READY -> if (player?.isPlaying == true) {
                        MediaPlaybackState.Playing
                    } else {
                        MediaPlaybackState.Preparing
                    }
                    else -> playbackState
                }
            }

            override fun onIsPlayingChanged(isPlaying: Boolean) {
                if (isPlaying) playbackState = MediaPlaybackState.Playing
            }

            override fun onPlayerError(error: PlaybackException) {
                playbackState = MediaPlaybackState.PlaybackError
            }
        }

        fun releasePlayer() {
            player?.let { activePlayer ->
                activePlayer.removeListener(listener)
                activePlayer.release()
                player = null
            }
        }

        fun createPlayer() {
            if (player != null) return
            playbackState = MediaPlaybackState.Preparing
            player = ExoPlayer.Builder(context.applicationContext).build().also { newPlayer ->
                newPlayer.addListener(listener)
                newPlayer.setMediaItem(playbackInfo.toMediaItem())
                newPlayer.prepare()
                newPlayer.playWhenReady = true
            }
        }

        val observer = LifecycleEventObserver { _, event ->
            when (event) {
                Lifecycle.Event.ON_START -> createPlayer()
                Lifecycle.Event.ON_STOP -> releasePlayer()
                else -> Unit
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        if (lifecycleOwner.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED)) createPlayer()

        onDispose {
            lifecycleOwner.lifecycle.removeObserver(observer)
            releasePlayer()
        }
    }

    KeepScreenOn(active = player != null)
    LaunchedEffect(playbackInfo.playbackUrl) { screenFocus.requestFocus() }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .focusRequester(screenFocus)
            .focusable()
            .onPreviewKeyEvent { event ->
                if (
                    playbackState != MediaPlaybackState.PlaybackError &&
                    event.type == KeyEventType.KeyUp &&
                    event.key.isTvConfirmationKey()
                ) {
                    overlayVisible = !overlayVisible
                    true
                } else {
                    false
                }
            },
    ) {
        AndroidView(
            factory = { playerContext ->
                PlayerView(playerContext).apply {
                    useController = false
                    isFocusable = false
                    importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS
                }
            },
            update = { it.player = player },
            modifier = Modifier.fillMaxSize(),
        )

        when (playbackState) {
            MediaPlaybackState.Preparing,
            MediaPlaybackState.Buffering,
            -> PlayerLoading(stringResource(R.string.player_buffering), transparentBackground = true)
            MediaPlaybackState.PlaybackError -> PlayerFailure(
                message = stringResource(R.string.player_playback_failed),
                onRetry = onRetry,
                transparentBackground = true,
            )
            MediaPlaybackState.Playing -> if (overlayVisible) PlayerOverlay(channel)
        }
    }
}

@Composable
private fun KeepScreenOn(active: Boolean) {
    val activity = LocalContext.current.findActivity()
    DisposableEffect(activity, active) {
        if (active) activity?.window?.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        onDispose {
            if (active) activity?.window?.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        }
    }
}

@Composable
private fun PlayerOverlay(channel: Channel) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(
                Brush.verticalGradient(
                    colors = listOf(Color.Transparent, MaterialTheme.colorScheme.background.copy(alpha = 0.96f)),
                    startY = 240f,
                ),
            )
            .padding(TecnocableSpacing.xxl),
        contentAlignment = Alignment.BottomStart,
    ) {
        Column(
            modifier = Modifier.fillMaxWidth(0.72f),
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs),
        ) {
            Text(
                text = stringResource(R.string.player_live),
                color = MaterialTheme.colorScheme.primary,
                style = MaterialTheme.typography.labelLarge,
            )
            Text(
                text = channel.name,
                color = MaterialTheme.colorScheme.onBackground,
                style = MaterialTheme.typography.displayLarge,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            channel.currentProgram?.let { program ->
                Text(
                    text = program.title,
                    color = MaterialTheme.colorScheme.onBackground,
                    style = MaterialTheme.typography.titleLarge,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                val formatter = remember { DateTimeFormatter.ofLocalizedTime(FormatStyle.SHORT) }
                Text(
                    text = stringResource(
                        R.string.player_schedule,
                        program.startTime.atZone(ZoneId.systemDefault()).format(formatter),
                        program.endTime.atZone(ZoneId.systemDefault()).format(formatter),
                    ),
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    style = MaterialTheme.typography.bodyLarge,
                )
            }
        }
    }
}

@Composable
private fun PlayerLoading(message: String, transparentBackground: Boolean = false) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(
                if (transparentBackground) {
                    MaterialTheme.colorScheme.background.copy(alpha = 0.72f)
                } else {
                    MaterialTheme.colorScheme.background
                },
            ),
        contentAlignment = Alignment.Center,
    ) {
        Column(horizontalAlignment = Alignment.CenterHorizontally) {
            val indicatorColor = MaterialTheme.colorScheme.primary
            Canvas(
                modifier = Modifier
                    .size(32.dp)
                    .semantics { stateDescription = message },
            ) {
                drawArc(
                    color = indicatorColor,
                    startAngle = -90f,
                    sweepAngle = 250f,
                    useCenter = false,
                    size = Size(size.width, size.height),
                    style = Stroke(width = 3.dp.toPx()),
                )
            }
            Spacer(Modifier.height(TecnocableSpacing.sm))
            Text(
                text = message,
                color = MaterialTheme.colorScheme.onBackground,
                style = MaterialTheme.typography.bodyLarge,
            )
        }
    }
}

@Composable
private fun PlayerFailure(
    message: String,
    onRetry: () -> Unit,
    transparentBackground: Boolean = false,
) {
    val retryFocus = remember { FocusRequester() }
    LaunchedEffect(Unit) { retryFocus.requestFocus() }
    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(
                if (transparentBackground) {
                    MaterialTheme.colorScheme.background.copy(alpha = 0.88f)
                } else {
                    MaterialTheme.colorScheme.background
                },
            ),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Text(
            text = message,
            color = MaterialTheme.colorScheme.onBackground,
            style = MaterialTheme.typography.titleLarge,
        )
        Spacer(Modifier.height(TecnocableSpacing.md))
        Button(
            onClick = onRetry,
            modifier = Modifier.focusRequester(retryFocus).testTag("player-retry"),
        ) {
            Text(stringResource(R.string.player_retry))
        }
    }
}

@Composable
private fun messageText(message: PlayerUiMessage): String = stringResource(
    when (message) {
        PlayerUiMessage.ConcurrentStreamLimit -> R.string.player_concurrent_stream_limit
        PlayerUiMessage.ServiceUnauthorized -> R.string.player_service_unauthorized
        PlayerUiMessage.ParentalAuthorizationRequired -> R.string.player_parental_authorization
        PlayerUiMessage.ContentUnavailable -> R.string.player_content_unavailable
        PlayerUiMessage.PlaybackFailed -> R.string.player_playback_failed
    },
)

private tailrec fun Context.findActivity(): Activity? = when (this) {
    is Activity -> this
    is ContextWrapper -> baseContext.findActivity()
    else -> null
}

private fun PlaybackInfo.toMediaItem(): MediaItem = MediaItem.Builder()
    .setUri(playbackUrl)
    .apply {
        if (streamType == StreamType.HLS) setMimeType(MimeTypes.APPLICATION_M3U8)
    }
    .build()

internal fun Key.isTvConfirmationKey(): Boolean =
    this == Key.DirectionCenter || this == Key.Enter || this == Key.NumPadEnter
