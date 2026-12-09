package com.tecnocable.go.presentation.screens.player

import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import android.net.Uri
import android.util.Log
import android.view.WindowManager
import android.os.SystemClock
import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.focusable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Color as ComposeColor
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.error
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.painter.ColorPainter
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.border
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import com.tecnocable.go.BuildConfig
import com.tecnocable.go.presentation.advertising.AuthorizedPlaybackAd
import com.tecnocable.go.presentation.advertising.PlaybackDeliveryViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.media3.common.MediaItem
import androidx.media3.common.C
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.common.Timeline
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.ExoPlayer
import com.tecnocable.go.presentation.screens.player.components.AspectRatioPlayerSurface
import androidx.tv.material3.Button
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import coil3.compose.AsyncImage
import com.tecnocable.go.R
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.presentation.screens.player.components.PlayerControlsOverlay
import com.tecnocable.go.presentation.screens.player.components.PlayerExitDetails
import com.tecnocable.go.presentation.screens.player.components.PlayerMetadataOverlay
import com.tecnocable.go.presentation.screens.player.components.PlayerOptionsSheet
import com.tecnocable.go.presentation.screens.player.components.PlayerSkipMarkerButton
import com.tecnocable.go.presentation.screens.player.components.NextEpisodeCard
import com.tecnocable.go.presentation.screens.player.components.ScrubbingPreview
import com.tecnocable.go.presentation.screens.player.components.cueForPosition
import com.tecnocable.go.presentation.theme.TecnocableColors
import kotlinx.coroutines.delay
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import java.time.Duration
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import kotlin.math.max
import kotlin.math.min
import kotlinx.coroutines.delay

@Composable
fun PlayerRoute(
    onBack: () -> Unit = {},
    onPlayNextEpisode: (String) -> Unit = {},
    onOpenSeries: (String) -> Unit = {},
    onOpenProfileManagement: () -> Unit = {},
    onOpenLogin: () -> Unit = {},
    viewModel: PlayerViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    PlayerScreen(
        uiState = uiState,
        onRetry = viewModel::retry,
        onSubmitParentalPin = viewModel::submitParentalPin,
        onHeartbeat = viewModel::heartbeat,
        onReleasePlayback = viewModel::releasePlayback,
        onPlayNextEpisode = onPlayNextEpisode,
        onOpenSeries = onOpenSeries,
        onOpenProfileManagement = onOpenProfileManagement,
        onOpenLogin = onOpenLogin,
        onBack = onBack,
        viewModel = viewModel,
    )
}

@Composable
fun PlayerScreen(
    uiState: PlayerUiState,
    onRetry: () -> Unit,
    onSubmitParentalPin: (String) -> Unit = {},
    onHeartbeat: () -> Unit = {},
    onReleasePlayback: (String?) -> Unit = {},
    onPlayNextEpisode: (String) -> Unit = {},
    onOpenSeries: (String) -> Unit = {},
    onOpenProfileManagement: () -> Unit = {},
    onOpenLogin: () -> Unit = {},
    onBack: () -> Unit = {},
    viewModel: PlayerViewModel? = null,
) {
    when (uiState) {
        PlayerUiState.Authorizing -> PlayerLoading(stringResource(R.string.player_authorizing))
        is PlayerUiState.Ready -> PlayerReady(
            uiState.content,
            uiState.playbackInfo,
            onRetry,
            onHeartbeat,
            onReleasePlayback,
            onPlayNextEpisode,
            onOpenSeries,
            onBack,
            requireNotNull(viewModel) { "PlayerViewModel is required for a ready player" },
        )
        is PlayerUiState.ParentalUnlock -> ParentalUnlockScreen(uiState, onSubmitParentalPin)
        is PlayerUiState.ParentalSetup -> ParentalSetupScreen(uiState, onOpenProfileManagement, onRetry)
        is PlayerUiState.Denied -> if (uiState.message == PlayerUiMessage.SessionExpired) {
            PlayerFailure(messageText(uiState.message), onOpenLogin, R.string.player_sign_in, "player-sign-in")
        } else PlayerFailure(messageText(uiState.message), onRetry)
        is PlayerUiState.Error -> PlayerFailure(messageText(uiState.message), onRetry)
    }
}

@Composable
private fun ParentalSetupScreen(
    state: PlayerUiState.ParentalSetup,
    onOpenProfileManagement: () -> Unit,
    onRetry: () -> Unit,
) {
    val manageRequester = remember { FocusRequester() }
    val retryRequester = remember { FocusRequester() }
    LaunchedEffect(Unit) { manageRequester.requestFocus() }
    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .padding(horizontal = TecnocableSpacing.xxl, vertical = TecnocableSpacing.xl),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        AgeRatingBadge(state.content.ageRating)
        Spacer(Modifier.height(TecnocableSpacing.sm))
        Text(
            text = stringResource(R.string.player_parental_setup_title),
            color = MaterialTheme.colorScheme.onBackground,
            style = MaterialTheme.typography.displayLarge,
        )
        Spacer(Modifier.height(TecnocableSpacing.xs))
        Text(
            text = state.content.title,
            color = MaterialTheme.colorScheme.primary,
            style = MaterialTheme.typography.titleLarge,
        )
        Spacer(Modifier.height(TecnocableSpacing.xs))
        Text(
            text = stringResource(R.string.player_parental_setup_supporting),
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            style = MaterialTheme.typography.bodyLarge,
        )
        Spacer(Modifier.height(TecnocableSpacing.md))
        Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.md)) {
            Button(
                onClick = onOpenProfileManagement,
                modifier = Modifier.focusRequester(manageRequester).testTag("player-parental-setup"),
            ) {
                Text(stringResource(R.string.player_parental_setup_action))
            }
            Button(
                onClick = onRetry,
                modifier = Modifier.focusRequester(retryRequester).testTag("player-parental-setup-retry"),
                colors = androidx.tv.material3.ButtonDefaults.colors(
                    containerColor = MaterialTheme.colorScheme.surfaceVariant,
                    focusedContainerColor = MaterialTheme.colorScheme.surface,
                ),
            ) {
                Text(stringResource(R.string.player_retry))
            }
        }
    }
}

@Composable
private fun ParentalUnlockScreen(
    state: PlayerUiState.ParentalUnlock,
    onSubmit: (String) -> Unit,
) {
    var pin by remember(state.content.id) { mutableStateOf("") }
    val pinFocus = remember { FocusRequester() }
    val submitFocus = remember { FocusRequester() }
    val pinLength = if (state.profileEntry) 4 else 6
    val canSubmit = (pin.length == pinLength || !state.profileEntry && pin.length == 4) && !state.isSubmitting
    val submit: () -> Unit = {
        if (canSubmit) {
            val transientPin = pin
            pin = ""
            onSubmit(transientPin)
        }
    }
    LaunchedEffect(Unit) { pinFocus.requestFocus() }

    Row(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .padding(horizontal = TecnocableSpacing.xxl, vertical = TecnocableSpacing.xl),
        horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xxl),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(
            modifier = Modifier.weight(1.1f),
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
        ) {
            AgeRatingBadge(state.content.ageRating)
            Text(
                text = if (state.profileEntry) "Desbloquea tu perfil para continuar" else stringResource(R.string.parental_title),
                color = MaterialTheme.colorScheme.onBackground,
                style = MaterialTheme.typography.displayLarge,
            )
            Text(
                text = state.content.title,
                color = MaterialTheme.colorScheme.primary,
                style = MaterialTheme.typography.titleLarge,
            )
            Text(
                text = if (state.profileEntry) "Ingresa el PIN de entrada de este perfil. Tu tiempo de reproducción acumulado se conserva." else stringResource(R.string.parental_supporting),
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                style = MaterialTheme.typography.bodyLarge,
            )
        }
        Column(
            modifier = Modifier.weight(0.9f),
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
        ) {
            Text(
                text = if (state.profileEntry) "PIN del perfil" else stringResource(R.string.parental_pin_label),
                color = MaterialTheme.colorScheme.onBackground,
                style = MaterialTheme.typography.labelLarge,
            )
            BasicTextField(
                value = pin,
                onValueChange = { pin = it.filter(Char::isDigit).take(pinLength) },
                modifier = Modifier
                    .fillMaxWidth()
                    .height(TecnocableSpacing.controlHeight)
                    .focusRequester(pinFocus)
                    .background(MaterialTheme.colorScheme.surfaceVariant, MaterialTheme.shapes.small)
                    .border(
                        TecnocableSpacing.focusBorder,
                        MaterialTheme.colorScheme.border,
                        MaterialTheme.shapes.small,
                    )
                    .padding(horizontal = TecnocableSpacing.sm)
                    .semantics { contentDescription = if (state.profileEntry) "PIN del perfil" else "PIN parental" }
                    .testTag("parental-pin"),
                textStyle = MaterialTheme.typography.bodyLarge.copy(color = MaterialTheme.colorScheme.onSurface),
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.NumberPassword, imeAction = ImeAction.Done),
                keyboardActions = KeyboardActions(onDone = { submit() }),
                visualTransformation = PasswordVisualTransformation(),
                cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
                singleLine = true,
                decorationBox = { innerTextField ->
                    Box(contentAlignment = Alignment.CenterStart) {
                        if (pin.isEmpty()) {
                            Text(
                                text = stringResource(R.string.parental_pin_placeholder),
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                style = MaterialTheme.typography.bodyMedium,
                            )
                        }
                        innerTextField()
                    }
                },
            )
            Button(
                onClick = submit,
                enabled = canSubmit,
                modifier = Modifier
                    .fillMaxWidth()
                    .height(TecnocableSpacing.controlHeight)
                    .focusRequester(submitFocus)
                    .testTag("parental-submit"),
            ) {
                Text(
                    if (state.isSubmitting) {
                        stringResource(R.string.parental_unlocking)
                    } else {
                        stringResource(R.string.parental_unlock)
                    },
                )
            }
            if (state.invalidPin) {
                val message = stringResource(R.string.parental_invalid_pin)
                Text(
                    text = message,
                    color = MaterialTheme.colorScheme.error,
                    style = MaterialTheme.typography.bodyMedium,
                    modifier = Modifier.semantics {
                        liveRegion = LiveRegionMode.Polite
                        error(message)
                    },
                )
            }
        }
    }
}

@Composable
private fun AgeRatingBadge(ageRating: String?) {
    val displayRating = ageRating?.takeIf(String::isNotBlank) ?: return
    Box(
        modifier = Modifier
            .background(MaterialTheme.colorScheme.onBackground, MaterialTheme.shapes.extraSmall)
            .padding(horizontal = TecnocableSpacing.xs, vertical = 4.dp),
    ) {
        Text(
            text = displayRating,
            color = MaterialTheme.colorScheme.background,
            style = MaterialTheme.typography.labelLarge,
        )
    }
}

internal enum class MediaPlaybackState {
    Preparing,
    Buffering,
    Paused,
    Playing,
    Ended,
    PlaybackError,
}

internal fun mediaPlaybackState(state: Int, isPlaying: Boolean, previous: MediaPlaybackState): MediaPlaybackState = when (state) {
    Player.STATE_BUFFERING -> MediaPlaybackState.Buffering
    Player.STATE_READY -> if (isPlaying) MediaPlaybackState.Playing else MediaPlaybackState.Paused
    Player.STATE_ENDED -> MediaPlaybackState.Ended
    else -> previous
}

internal fun shouldRestartAfterEnd(state: Int): Boolean = state == Player.STATE_ENDED

internal fun playerFailureDiagnostic(errorCode: Int, isLive: Boolean, attempt: Int): String =
    "playback_error code=$errorCode live=$isLive attempt=$attempt"

@Composable
@androidx.annotation.OptIn(UnstableApi::class)
private fun PlayerReady(
    content: PlayerContent,
    playbackInfo: PlaybackInfo,
    onRetry: () -> Unit,
    onHeartbeat: () -> Unit,
    onReleasePlayback: (String?) -> Unit,
    onPlayNextEpisode: (String) -> Unit,
    onOpenSeries: (String) -> Unit,
    onBack: () -> Unit,
    viewModel: PlayerViewModel,
) {
	val playbackDelivery: PlaybackDeliveryViewModel = hiltViewModel()
	val offer by playbackDelivery.offer.collectAsStateWithLifecycle()
	val authorizedId by playbackDelivery.authorizedId.collectAsStateWithLifecycle()
	val lifecycleOwner = LocalLifecycleOwner.current
    DisposableEffect(playbackInfo.playbackId) {
        playbackInfo.playbackId?.let(playbackDelivery::open)
        onDispose { playbackDelivery.close() }
    }
    val context = LocalContext.current
    val sessionKey = playerSessionKey(content.id, playbackInfo)
    var player by remember(sessionKey) { mutableStateOf<ExoPlayer?>(null) }
    var playbackState by remember(sessionKey) { mutableStateOf(MediaPlaybackState.Preparing) }
    var bufferingMessageVisible by remember(sessionKey) { mutableStateOf(false) }
    var hasRenderedFirstFrame by remember(sessionKey) { mutableStateOf(false) }
    var showSkipIntro by remember(sessionKey) { mutableStateOf(false) }
    var showSkipCredits by remember(sessionKey) { mutableStateOf(false) }
    var markerFocused by remember(sessionKey) { mutableStateOf(false) }
    var showNextEpisode by remember(sessionKey) { mutableStateOf(false) }
    var nextEpisodeCanceled by remember(sessionKey) { mutableStateOf(false) }
	var markerPositionChange by remember(sessionKey) { mutableIntStateOf(0) }
    var interactionState by remember(sessionKey) { mutableStateOf(PlayerInteractionState()) }
    var controlsInteractionKey by remember(sessionKey) { mutableLongStateOf(0L) }
    var scrubState by remember(sessionKey) { mutableStateOf<PlayerScrubState?>(null) }
    var recoveryAttempts by remember(sessionKey) { mutableIntStateOf(0) }
    var metadataOverlayState by remember(sessionKey) {
        mutableStateOf(PlayerMetadataOverlayState.onPlaybackStarted())
    }
    val exitDetails by viewModel.exitDetails.collectAsStateWithLifecycle()
    val screenFocus = remember(sessionKey) { FocusRequester() }
    val nextEpisodeRef = rememberUpdatedState(content.nextEpisode)
    val nextCanceledRef = rememberUpdatedState(nextEpisodeCanceled)
    val playNextRef = rememberUpdatedState(onPlayNextEpisode)
    val cancelScrubbing = {
        scrubState?.takeIf { it.resumeAfterCommit }?.let { player?.play() }
        scrubState = null
        interactionState = PlayerInteractionState(controlsVisible = true)
    }
    fun startScrubbing(deltaMs: Long) {
        val activePlayer = player ?: return
        val duration = activePlayer.duration.takeUnless { it == C.TIME_UNSET } ?: 0L
        if (content.isLive || !activePlayer.isCurrentMediaItemSeekable || duration <= 0L) return
        scrubState = beginScrubbing(
            currentPositionMs = activePlayer.currentPosition,
            durationMs = duration,
            wasPlaying = activePlayer.isPlaying,
            deltaMs = deltaMs,
            startedAtMs = SystemClock.elapsedRealtime(),
        )
        activePlayer.pause()
        metadataOverlayState = metadataOverlayState.afterTimeout()
        interactionState = PlayerInteractionState(PlayerInteractionMode.SCRUBBING, controlsVisible = true)
        controlsInteractionKey++
        runCatching { screenFocus.requestFocus() }
    }
    BackHandler {
        when (interactionState.mode) {
            PlayerInteractionMode.SCRUBBING -> cancelScrubbing()
            PlayerInteractionMode.SETTINGS -> interactionState = PlayerInteractionState(controlsVisible = true)
            PlayerInteractionMode.OPTIONS -> {
                interactionState = PlayerInteractionState(controlsVisible = true)
                runCatching { screenFocus.requestFocus() }
            }
            PlayerInteractionMode.PLAYBACK -> if (interactionState.controlsVisible) {
                interactionState = PlayerInteractionState()
            } else {
                player?.pause()
                viewModel.onExit(onBack)
            }
            PlayerInteractionMode.EXIT_DETAILS -> {
                player?.play()
                viewModel.clearExitDetails()
                interactionState = PlayerInteractionState(controlsVisible = true)
                runCatching { screenFocus.requestFocus() }
            }
        }
    }

    DisposableEffect(lifecycleOwner, sessionKey) {
        var initialResumePending = !content.isLive && playbackInfo.initialPositionMs > 0L
        fun applyInitialResume() {
            if (!initialResumePending) return
            val activePlayer = player ?: return
            val actualDurationMs = activePlayer.duration
            if (actualDurationMs == C.TIME_UNSET || actualDurationMs <= 0L) return
            initialResumePending = false
            val safePositionMs = safeInitialResumePositionMs(playbackInfo.initialPositionMs, actualDurationMs)
            if (safePositionMs > 0L) activePlayer.seekTo(safePositionMs)
        }
        val listener = object : Player.Listener {
            override fun onRenderedFirstFrame() {
                hasRenderedFirstFrame = true
            }

            override fun onTimelineChanged(timeline: Timeline, reason: Int) {
                applyInitialResume()
            }

            override fun onPlaybackStateChanged(state: Int) {
                playbackDelivery.sample(player?.isPlaying == true, state == Player.STATE_BUFFERING,
                    lifecycleOwner.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED))
                if (state == Player.STATE_READY) applyInitialResume()
                if (state == Player.STATE_ENDED) {
                    playbackDelivery.stopped()
                    viewModel.onPlaybackCompleted()
                    val next = nextEpisodeRef.value
                    if (next != null && !nextCanceledRef.value) {
                        viewModel.onExit { playNextRef.value(next.id) }
                    }
                }
                playbackState = mediaPlaybackState(state, player?.isPlaying == true, playbackState)
                if (state == Player.STATE_ENDED) {
                    interactionState = PlayerInteractionState(controlsVisible = true)
                }
            }

            override fun onIsPlayingChanged(isPlaying: Boolean) {
                playbackDelivery.sample(isPlaying, player?.playbackState == Player.STATE_BUFFERING,
                    lifecycleOwner.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED))
                if (isPlaying) {
                    playbackState = MediaPlaybackState.Playing
                    recoveryAttempts = 0
                } else {
                    playbackState = mediaPlaybackState(player?.playbackState ?: Player.STATE_IDLE, false, playbackState)
                }
            }

			override fun onPositionDiscontinuity(
				oldPosition: Player.PositionInfo,
				newPosition: Player.PositionInfo,
				reason: Int,
			) {
				markerPositionChange++
			}

            override fun onPlayerError(error: PlaybackException) {
                if (BuildConfig.DEBUG) {
                    Log.w("TcGoPlayer", playerFailureDiagnostic(error.errorCode, content.isLive, recoveryAttempts))
                }
                val activePlayer = player
                when (playerRecoveryAction(error.errorCode, content.isLive, recoveryAttempts)) {
                    PlayerRecoveryAction.REJOIN_LIVE_EDGE -> if (activePlayer != null) {
                        recoveryAttempts++
                        playbackState = MediaPlaybackState.Buffering
                        activePlayer.seekToDefaultPosition()
                        activePlayer.prepare()
                        activePlayer.playWhenReady = true
                    } else playbackState = MediaPlaybackState.PlaybackError
                    PlayerRecoveryAction.REPREPARE_CURRENT_POSITION -> if (activePlayer != null) {
                        recoveryAttempts++
                        playbackState = MediaPlaybackState.Buffering
                        activePlayer.prepare()
                        activePlayer.playWhenReady = true
                    } else playbackState = MediaPlaybackState.PlaybackError
                    PlayerRecoveryAction.NONE -> playbackState = MediaPlaybackState.PlaybackError
                }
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
            if (playbackInfo.requiresReauthorization(Instant.now())) {
                onRetry()
                return
            }
            hasRenderedFirstFrame = false
            playbackState = MediaPlaybackState.Preparing
            player = TvPlayerConfig.createPlayer(
                context = context.applicationContext,
                streamType = playbackInfo.streamType,
            ).also { newPlayer ->
                newPlayer.addListener(listener)
				newPlayer.setMediaItem(playbackInfo.toMediaItem())
                newPlayer.prepare()
                newPlayer.playWhenReady = true
            }
        }

        var leaseReleased = false
        val observer = LifecycleEventObserver { _, event ->
            when (event) {
                Lifecycle.Event.ON_START -> if (leaseReleased) onRetry() else createPlayer()
                Lifecycle.Event.ON_STOP -> {
                    playbackDelivery.sample(false, false, false)
                    playbackDelivery.finishCurrent()
                    releasePlayer()
                    onReleasePlayback(playbackInfo.playbackId)
                    leaseReleased = true
                }
                else -> Unit
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        if (lifecycleOwner.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED)) createPlayer()

        onDispose {
            lifecycleOwner.lifecycle.removeObserver(observer)
            releasePlayer()
            onReleasePlayback(playbackInfo.playbackId)
        }
    }

    ProtectPlaybackWindow(active = player != null)
    LaunchedEffect(sessionKey) { screenFocus.requestFocus() }
    LaunchedEffect(metadataOverlayState.generation) {
        delay(4_000)
        metadataOverlayState = metadataOverlayState.afterTimeout()
    }
    LaunchedEffect(playbackState, hasRenderedFirstFrame) {
        bufferingMessageVisible = false
        if (playbackState == MediaPlaybackState.Buffering && hasRenderedFirstFrame) {
            delay(700)
            if (playbackState == MediaPlaybackState.Buffering && hasRenderedFirstFrame && shouldShowBufferingMessage(700L)) {
                bufferingMessageVisible = true
            }
        }
    }
    LaunchedEffect(playbackInfo.playbackId, playbackInfo.heartbeatIntervalSeconds) {
        val interval = playbackInfo.heartbeatIntervalSeconds?.takeIf { it > 0 } ?: return@LaunchedEffect
        while (true) {
            delay(interval * 1_000L)
            if (lifecycleOwner.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED)) onHeartbeat()
        }
    }
    LaunchedEffect(player, content.introStartSeconds, content.introEndSeconds, content.creditsStartSeconds, content.nextEpisode?.id, nextEpisodeCanceled, markerPositionChange) {
        val activePlayer = player ?: return@LaunchedEffect
        while (true) {
            val positionSeconds = activePlayer.currentPosition / 1_000L
            val durationSeconds = activePlayer.duration.takeIf { it > 0 }?.div(1_000L) ?: 0L
            val nextEpisodeAvailable = content.nextEpisode != null && !nextEpisodeCanceled
            val markers = playbackMarkerState(
                positionSeconds = positionSeconds,
                durationSeconds = durationSeconds,
                introStartSeconds = content.introStartSeconds,
                introEndSeconds = content.introEndSeconds,
                creditsStartSeconds = content.creditsStartSeconds,
                nextEpisodeAvailable = nextEpisodeAvailable,
            )
            showSkipIntro = markers.showSkipIntro
            showSkipCredits = markers.showSkipCredits
            if (markers.showNextEpisode) showNextEpisode = true
            val delayMillis = markerPollingDelayMillis(
                positionSeconds = positionSeconds,
                durationSeconds = durationSeconds,
                introStartSeconds = content.introStartSeconds,
                introEndSeconds = content.introEndSeconds,
                creditsStartSeconds = content.creditsStartSeconds,
                nextEpisodeAvailable = nextEpisodeAvailable,
            ) ?: return@LaunchedEffect
            delay(delayMillis)
        }
    }
    val markerActionAvailable = interactionState.mode == PlayerInteractionMode.PLAYBACK &&
        !interactionState.controlsVisible && scrubState == null
    LaunchedEffect(markerActionAvailable, showSkipIntro, showSkipCredits, showNextEpisode) {
        if (!markerActionAvailable || (!showSkipIntro && (!showSkipCredits || showNextEpisode))) {
            if (markerFocused && markerActionAvailable) runCatching { screenFocus.requestFocus() }
            markerFocused = false
        }
    }
    // Progress tracking for resume functionality
    LaunchedEffect(player) {
        val activePlayer = player ?: return@LaunchedEffect
        var durationReported = false
        while (true) {
            val positionMs = activePlayer.currentPosition.coerceAtLeast(0L)
            val durationMs = activePlayer.duration.takeIf { it != C.TIME_UNSET }?.coerceAtLeast(0L) ?: 0L
			if (durationMs > 0) durationReported = true
			viewModel.onPlaybackTick(positionMs, durationMs, activePlayer.isPlaying)
            playbackDelivery.sample(
                isPlaying = activePlayer.isPlaying,
                isBuffering = activePlayer.playbackState == Player.STATE_BUFFERING,
                isForeground = lifecycleOwner.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED),
            )
            delay(1000)
        }
    }
    // Handle lifecycle stop
    DisposableEffect(lifecycleOwner) {
        onDispose {
            viewModel.onPlaybackStopped()
        }
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .focusRequester(screenFocus)
            .onPreviewKeyEvent { event ->
                if (playbackState == MediaPlaybackState.PlaybackError) return@onPreviewKeyEvent false
                if (event.key.isPlayerBackKey()) return@onPreviewKeyEvent false
                if (interactionState.mode == PlayerInteractionMode.EXIT_DETAILS) return@onPreviewKeyEvent false
                if (interactionState.mode == PlayerInteractionMode.SETTINGS) return@onPreviewKeyEvent false
                if (shouldPassConfirmationToMarker(markerFocused, event.key)) return@onPreviewKeyEvent false
                if (interactionState.mode == PlayerInteractionMode.PLAYBACK &&
                    interactionState.controlsVisible &&
                    event.key.isPlayerChromeNavigationKey()
                ) {
                    if (shouldResetChromeAutoHide(interactionState, event.key, event.type)) controlsInteractionKey++
                    return@onPreviewKeyEvent false
                }
                val activePlayer = player
                val rootOwnsHorizontal = event.key == Key.MediaRewind || event.key == Key.MediaFastForward ||
                    interactionState.mode == PlayerInteractionMode.SCRUBBING ||
                    (interactionState.mode == PlayerInteractionMode.PLAYBACK && !interactionState.controlsVisible)
                val horizontalKey = event.key == Key.DirectionLeft || event.key == Key.DirectionRight ||
                    event.key == Key.MediaRewind || event.key == Key.MediaFastForward
                val scrubKey = interactionState.mode == PlayerInteractionMode.SCRUBBING &&
                    (horizontalKey || event.key == Key.DirectionUp || event.key == Key.DirectionDown ||
                        event.key == Key.DirectionCenter || event.key == Key.Enter || event.key == Key.NumPadEnter)
                if (scrubKey || horizontalKey && rootOwnsHorizontal) {
                    if (event.type == KeyEventType.KeyUp) return@onPreviewKeyEvent true
                    if (event.type != KeyEventType.KeyDown) return@onPreviewKeyEvent true
                } else if (event.type != KeyEventType.KeyUp) {
                    return@onPreviewKeyEvent false
                }

                when (val decision = reducePlayerKey(
                    state = interactionState,
                    key = event.key,
                    seekable = activePlayer?.isCurrentMediaItemSeekable == true,
                    isLive = content.isLive,
                )) {
                    is PlayerKeyDecision.BeginScrub -> {
                        startScrubbing(decision.deltaMs)
                        true
                    }
                    is PlayerKeyDecision.MoveScrub -> {
                        val pending = scrubState ?: return@onPreviewKeyEvent true
                        scrubState = pending.moveForInput(
                            direction = if (decision.deltaMs < 0) -1 else 1,
                            nowMs = SystemClock.elapsedRealtime(),
                        )
                        controlsInteractionKey++
                        true
                    }
                    PlayerKeyDecision.CommitScrub -> {
                        val pending = scrubState ?: return@onPreviewKeyEvent true
                        activePlayer?.seekTo(pending.targetMs)
                        if (pending.resumeAfterCommit) activePlayer?.play()
                        scrubState = null
                        interactionState = PlayerInteractionState(controlsVisible = true)
                        true
                    }
                    PlayerKeyDecision.CancelScrub -> {
                        cancelScrubbing()
                        true
                    }
                    PlayerKeyDecision.ShowControls -> {
                        metadataOverlayState = metadataOverlayState.afterTimeout()
                        interactionState = PlayerInteractionState(controlsVisible = true)
                        controlsInteractionKey++
                        true
                    }
                    PlayerKeyDecision.EnterOptions -> {
                        metadataOverlayState = metadataOverlayState.afterTimeout()
                        interactionState = PlayerInteractionState(PlayerInteractionMode.OPTIONS, controlsVisible = true)
                        controlsInteractionKey++
                        true
                    }
                    PlayerKeyDecision.HideControls -> {
                        scrubState?.takeIf { it.resumeAfterCommit }?.let { activePlayer?.play() }
                        scrubState = null
                        interactionState = PlayerInteractionState()
                        runCatching { screenFocus.requestFocus() }
                        true
                    }
                    PlayerKeyDecision.ReturnToPlayback -> {
                        if (interactionState.mode == PlayerInteractionMode.EXIT_DETAILS) {
                            activePlayer?.play()
                            viewModel.clearExitDetails()
                        }
                        interactionState = PlayerInteractionState(controlsVisible = true)
                        runCatching { screenFocus.requestFocus() }
                        true
                    }
                    PlayerKeyDecision.CloseSettings -> {
                        interactionState = PlayerInteractionState(controlsVisible = true)
                        true
                    }
                    PlayerKeyDecision.TogglePlay -> {
                        metadataOverlayState = metadataOverlayState.afterTimeout()
                        activePlayer?.let {
                            if (it.isPlaying) {
                                it.pause()
                                viewModel.onPlaybackPaused()
                            } else {
                                if (shouldRestartAfterEnd(it.playbackState)) it.seekTo(0L)
                                it.play()
                            }
                        }
                        interactionState = interactionState.copy(controlsVisible = true)
                        controlsInteractionKey++
                        true
                    }
                    PlayerKeyDecision.Exit -> {
                        activePlayer?.pause()
                        viewModel.onExit(onBack)
                        true
                    }
                    PlayerKeyDecision.OpenExitDetails -> {
                        activePlayer?.pause()
                        viewModel.onPlaybackPaused()
                        viewModel.loadExitDetails()
                        interactionState = PlayerInteractionState(PlayerInteractionMode.EXIT_DETAILS)
                        true
                    }
                    PlayerKeyDecision.Consumed -> true
                    PlayerKeyDecision.OpenSettings -> true
                    PlayerKeyDecision.PassThrough -> false
                }
            }
            .focusable(),
    ) {
        if (player == null) content.artworkUrl?.let { artworkUrl ->
            val context = LocalContext.current
            val localDrawableId = remember(artworkUrl) {
                context.resources.getIdentifier(artworkUrl, "drawable", context.packageName)
            }
            AsyncImage(
                model = if (localDrawableId != 0) localDrawableId else artworkUrl,
                contentDescription = null,
                modifier = Modifier.fillMaxSize(),
                contentScale = playerStartupArtworkScale(),
                placeholder = ColorPainter(MaterialTheme.colorScheme.background),
                error = ColorPainter(MaterialTheme.colorScheme.background),
                fallback = ColorPainter(MaterialTheme.colorScheme.background),
            )
        }

        player?.let { activePlayer ->
            AspectRatioPlayerSurface(
                player = activePlayer,
                modifier = Modifier.fillMaxSize(),
            )

            PlayerMetadataOverlay(
                content = content.copy(
                    videoPresentation = playbackInfo.videoPresentation ?: content.videoPresentation,
                ),
                visible = metadataOverlayState.visible,
                modifier = Modifier.align(Alignment.TopStart),
            )

            PlayerControlsOverlay(
                player = activePlayer,
                content = content,
                showControls = interactionState.controlsVisible,
                interactionKey = controlsInteractionKey,
                controlsLocked = interactionState.mode == PlayerInteractionMode.SETTINGS,
                onBack = {
                    if (interactionState.controlsVisible) {
                        interactionState = PlayerInteractionState()
                    } else {
                        activePlayer.pause()
                        viewModel.onExit(onBack)
                    }
                },
                onOpenSpeed = {
                    interactionState = interactionState.openSettings(PlayerOptionsSection.SPEED)
                },
                onOpenAudioAndSubtitles = {
                    interactionState = interactionState.openSettings(PlayerOptionsSection.AUDIO_AND_SUBTITLES)
                },
                onOpenMoreOptions = {
                    interactionState = interactionState.openSettings(PlayerOptionsSection.MORE_OPTIONS)
                },
                onOpenEpisodes = {
                    activePlayer.pause()
                    viewModel.onPlaybackPaused()
                    viewModel.loadExitDetails()
                    interactionState = PlayerInteractionState(PlayerInteractionMode.EXIT_DETAILS)
                },
                onPlayNextEpisode = {
                    content.nextEpisode?.let { next -> viewModel.onExit { onPlayNextEpisode(next.id) } }
                },
                onPaused = viewModel::onPlaybackPaused,
                onDismiss = {
                    if (interactionState.mode == PlayerInteractionMode.PLAYBACK) {
                        interactionState = PlayerInteractionState()
                    }
                },
                scrubPositionMs = scrubState?.targetMs,
                onScrubRequested = ::startScrubbing,
            )
			AuthorizedPlaybackAd(
				offer = offer,
                authorizedId = authorizedId,
				eligible = shouldShowPlaybackBanner(
					isPlaying = playbackState == MediaPlaybackState.Playing && activePlayer.isPlaying,
					controlsVisible = interactionState.controlsVisible,
					scrubbing = scrubState != null,
					settingsOrDetails = interactionState.mode != PlayerInteractionMode.PLAYBACK,
					episodeOverlay = showNextEpisode || showSkipIntro || showSkipCredits,
				) && lifecycleOwner.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED),
                onImageReady = playbackDelivery::imageReady,
                onImageError = playbackDelivery::finish,
                onVisibleTick = playbackDelivery::visible,
				modifier = Modifier.align(Alignment.BottomCenter),
			)
            if (interactionState.mode == PlayerInteractionMode.SETTINGS) {
                PlayerOptionsSheet(
                    player = activePlayer,
                    content = content,
                    initialSection = interactionState.optionsSection ?: PlayerOptionsSection.AUDIO_AND_SUBTITLES,
                    onDismiss = {
                        interactionState = PlayerInteractionState(controlsVisible = true)
                    },
                )
            }
        }
        if (interactionState.mode == PlayerInteractionMode.EXIT_DETAILS) {
            exitDetails?.let { details ->
                PlayerExitDetails(
                    state = details,
                    content = content,
                    onResume = {
                        player?.play()
                        viewModel.clearExitDetails()
                        interactionState = PlayerInteractionState(controlsVisible = true)
                        runCatching { screenFocus.requestFocus() }
                    },
                    onEpisode = { episodeId ->
                        viewModel.onExit { onPlayNextEpisode(episodeId) }
                    },
                    onOpenSimilar = { series -> viewModel.onExit { onOpenSeries(series.id) } },
                )
            } ?: PlayerLoading(stringResource(R.string.player_exit_loading), transparentBackground = true)
        }
        scrubState?.targetMs?.let { position ->
            ScrubbingPreview(
                cue = cueForPosition(playbackInfo.previewThumbnails, position),
                fallbackUrl = content.artworkUrl,
                positionMs = position,
                durationMs = scrubState?.durationMs ?: 0L,
                modifier = Modifier.align(Alignment.BottomCenter).padding(bottom = 132.dp),
            )
        }

        when (playbackState) {
            MediaPlaybackState.Preparing -> PlayerLoading(stringResource(R.string.player_buffering), transparentBackground = true)
            MediaPlaybackState.Buffering -> if (!hasRenderedFirstFrame) {
                PlayerLoading(stringResource(R.string.player_buffering), transparentBackground = true)
            } else if (bufferingMessageVisible) {
                PlayerRebufferIndicator(Modifier.align(Alignment.TopEnd).padding(TecnocableSpacing.xl))
            }
            MediaPlaybackState.PlaybackError -> PlayerFailure(
                message = stringResource(R.string.player_playback_failed),
                onRetry = onRetry,
                transparentBackground = true,
            )
			MediaPlaybackState.Paused, MediaPlaybackState.Playing -> if (!hasRenderedFirstFrame) {
                PlayerLoading(stringResource(R.string.player_buffering), transparentBackground = true)
            }
            MediaPlaybackState.Ended -> Unit
        }
        if (showSkipIntro && markerActionAvailable) {
            PlayerSkipMarkerButton(
                label = stringResource(R.string.player_skip_intro),
                tag = "player-skip-intro",
                autoFocus = true,
                onFocused = { markerFocused = it },
                onClick = { player?.seekTo(content.introEndSeconds * 1_000L) },
                modifier = Modifier.align(Alignment.BottomEnd).padding(TecnocableSpacing.xl),
            )
        }
        if (showSkipCredits && !showNextEpisode && markerActionAvailable) {
            PlayerSkipMarkerButton(
                label = stringResource(R.string.player_skip_credits),
                tag = "player-skip-credits",
                autoFocus = true,
                onFocused = { markerFocused = it },
                onClick = { player?.duration?.takeIf { it > 0 }?.let { player?.seekTo(it) } },
                modifier = Modifier.align(Alignment.BottomEnd).padding(TecnocableSpacing.xl),
            )
        }
        content.nextEpisode?.takeIf {
            interactionState.mode == PlayerInteractionMode.PLAYBACK &&
                canShowNextEpisodeCard(content.chromeCapabilities(), requested = showNextEpisode)
        }?.let { next ->
            NextEpisodeCard(
                nextEpisode = next,
                onPlay = { viewModel.onExit { onPlayNextEpisode(next.id) } },
                onCancel = { showNextEpisode = false; nextEpisodeCanceled = true },
                modifier = Modifier.align(Alignment.BottomEnd).padding(TecnocableSpacing.xl),
            )
        }
    }
}

@Composable
private fun AnimatedPlayerOverlay(content: PlayerContent, targetVisible: Boolean) {
    val visibleAnim by animateFloatAsState(
        targetValue = if (targetVisible) 1f else 0f,
        animationSpec = tween(200),
        label = "overlay_visibility",
    )
    val alphaAnim by animateFloatAsState(
        targetValue = if (targetVisible) 1f else 0f,
        animationSpec = tween(200),
        label = "overlay_alpha",
    )

    AnimatedVisibility(
        visible = targetVisible,
        enter = fadeIn(animationSpec = tween(200, easing = { it * it })),
        exit = fadeOut(animationSpec = tween(150, easing = { it * it })),
    ) {
        Box(
            modifier = Modifier
                .fillMaxSize()
                .graphicsLayer { alpha = alphaAnim }
                .background(
                    Brush.verticalGradient(
                        colorStops = arrayOf(
                            0f to Color.Transparent,
                            0.35f to Color.Transparent,
                            0.55f to MaterialTheme.colorScheme.background.copy(alpha = 0.65f),
                            0.75f to MaterialTheme.colorScheme.background.copy(alpha = 0.9f),
                            1f to MaterialTheme.colorScheme.background.copy(alpha = 0.98f),
                        ),
                    ),
                )
                .padding(horizontal = TecnocableSpacing.xxl, vertical = TecnocableSpacing.xl),
            contentAlignment = Alignment.BottomStart,
        ) {
            Column(
                modifier = Modifier.fillMaxWidth(0.82f),
                verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
            ) {
                Row(
                    horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    if (content.isLive) LiveIndicator()
                    ContentLogoSmall(content)
                    Text(
                        text = content.title,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        style = MaterialTheme.typography.labelLarge,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                    AgeRatingBadge(content.ageRating)
                    content.rating?.let { rating ->
                        Text(
                            text = stringResource(R.string.content_rating, rating),
                            color = MaterialTheme.colorScheme.onBackground,
                            style = MaterialTheme.typography.labelLarge,
                        )
                    }
                }

                content.currentProgram?.let { program ->
                    Text(
                        text = program.title,
                        color = MaterialTheme.colorScheme.onBackground,
                        style = MaterialTheme.typography.displayLarge,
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
                    val progress = programProgress(program.startTime, program.endTime, Instant.now())

                    Column(
                        modifier = Modifier.fillMaxWidth(),
                        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs),
                    ) {
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(
                                text = stringResource(
                                    R.string.player_schedule,
                                    program.startTime.atZone(ZoneId.systemDefault()).format(formatter),
                                    program.endTime.atZone(ZoneId.systemDefault()).format(formatter),
                                ),
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                style = MaterialTheme.typography.bodyLarge,
                            )
                            Text(
                                text = stringResource(R.string.player_hide_hint),
                                color = MaterialTheme.colorScheme.onBackground.copy(alpha = 0.7f),
                                style = MaterialTheme.typography.labelLarge,
                            )
                        }

                        Box(
                            modifier = Modifier
                                .fillMaxWidth()
                                .height(6.dp)
                                .background(MaterialTheme.colorScheme.surfaceVariant),
                        ) {
                            Box(
                                modifier = Modifier
                                    .fillMaxWidth(progress)
                                    .height(6.dp)
                                    .background(MaterialTheme.colorScheme.primary)
                                    .clip(MaterialTheme.shapes.extraSmall),
                            )
                            if (progress > 0f && progress < 1f) {
                                Box(
                                    modifier = Modifier
                                        .size(14.dp)
                                        .offset(x = (progress * 100f).dp - 7.dp, y = -4.dp)
                                        .background(MaterialTheme.colorScheme.primary, CircleShape),
                                )
                            }
                        }
                    }
                } ?: content.description?.let { description ->
                    Text(
                        text = content.title,
                        color = MaterialTheme.colorScheme.onBackground,
                        style = MaterialTheme.typography.displayLarge,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                    Text(
                        text = description,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        style = MaterialTheme.typography.bodyMedium,
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
            }
        }
    }
}

@Composable
private fun LiveIndicator() {
    val pulseAnim = remember { mutableStateOf(0.5f) }
    val direction = remember { mutableStateOf(1f) }

    LaunchedEffect(Unit) {
        while (true) {
            val nextValue = pulseAnim.value + direction.value * 0.01f
            if (nextValue >= 1f) {
                pulseAnim.value = 1f
                direction.value = -1f
            } else if (nextValue <= 0.5f) {
                pulseAnim.value = 0.5f
                direction.value = 1f
            } else {
                pulseAnim.value = nextValue
            }
            kotlinx.coroutines.delay(16)
        }
    }

    Box(
        modifier = Modifier
            .size(10.dp)
            .graphicsLayer { alpha = pulseAnim.value },
    ) {
        Box(
            modifier = Modifier
                .size(10.dp)
                .background(MaterialTheme.colorScheme.primary, CircleShape),
        )
        Box(
            modifier = Modifier
                .size(10.dp)
                .background(MaterialTheme.colorScheme.primary.copy(alpha = 0.3f), CircleShape),
        )
    }

    Text(
        text = stringResource(R.string.player_live),
        color = MaterialTheme.colorScheme.primary,
        style = MaterialTheme.typography.labelLarge,
        modifier = Modifier.padding(start = TecnocableSpacing.xs),
    )
}

@Composable
private fun ContentLogoSmall(content: PlayerContent) {
    val context = LocalContext.current
    val source = content.logoUrl ?: content.artworkUrl
    val localDrawableId = remember(source) {
        source?.let { context.resources.getIdentifier(it, "drawable", context.packageName) } ?: 0
    }
    Box(
        modifier = Modifier
            .size(32.dp)
            .clip(MaterialTheme.shapes.extraSmall),
    ) {
        AsyncImage(
            model = if (localDrawableId != 0) localDrawableId else source,
            contentDescription = null,
            modifier = Modifier.fillMaxSize(),
            contentScale = ContentScale.Crop,
            placeholder = ColorPainter(MaterialTheme.colorScheme.surfaceVariant),
            error = ColorPainter(MaterialTheme.colorScheme.surfaceVariant),
            fallback = ColorPainter(MaterialTheme.colorScheme.surfaceVariant),
        )
    }
}

internal fun playerStartupArtworkScale(): ContentScale = ContentScale.Fit

internal fun safeInitialResumePositionMs(requestedMs: Long, actualDurationMs: Long): Long {
    if (requestedMs <= 0L || actualDurationMs <= 0L) return 0L
    val endGuardMs = minOf(15_000L, actualDurationMs / 10L)
    return requestedMs.takeIf { it < actualDurationMs - endGuardMs } ?: 0L
}

internal data class PlayerSessionKey(
    val contentId: String,
    val playbackId: String?,
    val playbackUrl: String,
    val expiresAt: Instant?,
    val initialPositionMs: Long,
    val subtitleTracks: List<com.tecnocable.go.domain.model.SubtitleTrack>,
)

internal fun playerSessionKey(contentId: String, info: PlaybackInfo) = PlayerSessionKey(
    contentId = contentId,
    playbackId = info.playbackId,
    playbackUrl = info.playbackUrl,
    expiresAt = info.expiresAt,
    initialPositionMs = info.initialPositionMs,
    subtitleTracks = info.subtitleTracks,
)

@Composable
private fun PlayerLoading(message: String?, transparentBackground: Boolean = false) {
    val rotation by rememberInfiniteTransition(label = "player_loading_spinner").animateFloat(
        initialValue = 0f,
        targetValue = 360f,
        animationSpec = infiniteRepeatable(tween(durationMillis = 1_000, easing = LinearEasing)),
        label = "player_loading_rotation",
    )
    val indicatorSize = if (transparentBackground) 32.dp else 44.dp
    val accessibilityMessage = message ?: stringResource(R.string.player_buffering)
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
                    .size(indicatorSize)
                    .graphicsLayer { rotationZ = rotation }
                    .semantics { stateDescription = accessibilityMessage },
            ) {
                drawArc(
                    color = indicatorColor,
                    startAngle = -90f,
                    sweepAngle = 250f,
                    useCenter = false,
                    size = Size(size.width, size.height),
                    style = Stroke(width = if (transparentBackground) 3.dp.toPx() else 4.dp.toPx()),
                )
            }
            message?.let {
                Spacer(Modifier.height(TecnocableSpacing.sm))
                Text(text = it, color = MaterialTheme.colorScheme.onBackground, style = MaterialTheme.typography.bodyMedium)
            }
        }
    }
}

@Composable
private fun PlayerRebufferIndicator(modifier: Modifier = Modifier) {
    val message = stringResource(R.string.player_seek_buffering)
    val indicatorColor = MaterialTheme.colorScheme.primary
    val rotation by rememberInfiniteTransition(label = "player_seek_spinner").animateFloat(
        initialValue = 0f,
        targetValue = 360f,
        animationSpec = infiniteRepeatable(tween(durationMillis = 1_000, easing = LinearEasing)),
        label = "player_seek_rotation",
    )
    Row(
        modifier = modifier
            .background(MaterialTheme.colorScheme.surface.copy(alpha = 0.88f), MaterialTheme.shapes.medium)
            .padding(horizontal = TecnocableSpacing.md, vertical = TecnocableSpacing.sm)
            .semantics { stateDescription = message },
        horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Canvas(Modifier.size(20.dp).graphicsLayer { rotationZ = rotation }) {
            drawArc(
                color = indicatorColor,
                startAngle = -90f,
                sweepAngle = 250f,
                useCenter = false,
                size = Size(size.width, size.height),
                style = Stroke(width = 2.dp.toPx()),
            )
        }
        Text(message, color = MaterialTheme.colorScheme.onSurface, style = MaterialTheme.typography.bodyMedium)
    }
}

@Composable
private fun PlayerFailure(
    message: String,
    onRetry: () -> Unit,
    actionLabel: Int = R.string.player_retry,
    actionTag: String = "player-retry",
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
            modifier = Modifier.focusRequester(retryFocus).testTag(actionTag),
        ) {
            Text(stringResource(actionLabel))
        }
    }
}

@Composable
private fun messageText(message: PlayerUiMessage): String = stringResource(
    when (message) {
        PlayerUiMessage.ConcurrentStreamLimit -> R.string.player_concurrent_stream_limit
        PlayerUiMessage.SessionExpired -> R.string.player_session_expired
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

internal fun PlaybackInfo.toMediaItem(): MediaItem = MediaItem.Builder()
    .setUri(playbackUrl)
    .apply {
        playbackMimeType(streamType)?.let { setMimeType(it) }
        if (subtitleTracks.isNotEmpty()) {
            setSubtitleConfigurations(
                subtitleTracks.map { track ->
                    MediaItem.SubtitleConfiguration.Builder(Uri.parse(track.url))
                        .setId(track.id)
                        .setLabel(track.label)
                        .setLanguage(track.language)
                        .setMimeType(track.mimeType)
                        .setSelectionFlags(
                            (if (track.isDefault) C.SELECTION_FLAG_DEFAULT else 0) or
                                (if (track.isForced) C.SELECTION_FLAG_FORCED else 0),
                        )
                        .build()
                },
            )
        }
    }
    .build()

internal fun Key.isTvConfirmationKey(): Boolean =
    this == Key.DirectionCenter || this == Key.Enter || this == Key.NumPadEnter

internal fun Key.isPlayerBackKey(): Boolean = this == Key.Back || this == Key.Escape

internal fun programProgress(startTime: Instant, endTime: Instant, now: Instant): Float {
    val durationMillis = Duration.between(startTime, endTime).toMillis()
    if (durationMillis <= 0L) return 0f
    val elapsedMillis = Duration.between(startTime, now).toMillis()
    return (elapsedMillis.toDouble() / durationMillis).toFloat().coerceIn(0f, 1f)
}

@Composable
private fun ProtectPlaybackWindow(active: Boolean) {
    val activity = LocalContext.current.findActivity()
    DisposableEffect(activity, active) {
        if (active) {
            activity?.window?.addFlags(
                WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON or WindowManager.LayoutParams.FLAG_SECURE,
            )
        }
        onDispose {
            if (active) {
                activity?.window?.clearFlags(
                    WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON or WindowManager.LayoutParams.FLAG_SECURE,
                )
            }
        }
    }
}
