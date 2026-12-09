package com.tecnocable.go.presentation.screens.player

import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType

enum class PlayerInteractionMode { PLAYBACK, SCRUBBING, OPTIONS, SETTINGS, EXIT_DETAILS }

data class PlayerInteractionState(
    val mode: PlayerInteractionMode = PlayerInteractionMode.PLAYBACK,
    val controlsVisible: Boolean = false,
    val optionsSection: PlayerOptionsSection? = null,
)

fun PlayerInteractionState.openSettings(section: PlayerOptionsSection): PlayerInteractionState =
    PlayerInteractionState(
        mode = PlayerInteractionMode.SETTINGS,
        controlsVisible = true,
        optionsSection = section,
    )

sealed interface PlayerKeyDecision {
    data object Consumed : PlayerKeyDecision
    data object PassThrough : PlayerKeyDecision
    data object ShowControls : PlayerKeyDecision
    data object HideControls : PlayerKeyDecision
    data object EnterOptions : PlayerKeyDecision
    data object ReturnToPlayback : PlayerKeyDecision
    data object OpenSettings : PlayerKeyDecision
    data object CloseSettings : PlayerKeyDecision
    data object TogglePlay : PlayerKeyDecision
    data object CommitScrub : PlayerKeyDecision
    data object CancelScrub : PlayerKeyDecision
    data object Exit : PlayerKeyDecision
    data object OpenExitDetails : PlayerKeyDecision
    data class BeginScrub(val deltaMs: Long) : PlayerKeyDecision
    data class MoveScrub(val deltaMs: Long) : PlayerKeyDecision
}

fun reducePlayerKey(
    state: PlayerInteractionState,
    key: Key,
    seekable: Boolean,
    isLive: Boolean,
): PlayerKeyDecision {
    if (key.isPlayerBackKey()) return when (state.mode) {
        PlayerInteractionMode.SCRUBBING -> PlayerKeyDecision.CancelScrub
        PlayerInteractionMode.SETTINGS -> PlayerKeyDecision.CloseSettings
        PlayerInteractionMode.OPTIONS -> PlayerKeyDecision.ReturnToPlayback
        PlayerInteractionMode.EXIT_DETAILS -> PlayerKeyDecision.ReturnToPlayback
        PlayerInteractionMode.PLAYBACK -> when {
            state.controlsVisible -> PlayerKeyDecision.HideControls
            else -> PlayerKeyDecision.Exit
        }
    }
    return when (state.mode) {
        PlayerInteractionMode.SCRUBBING -> when {
            key == Key.DirectionLeft || key == Key.MediaRewind -> PlayerKeyDecision.MoveScrub(-10_000L)
            key == Key.DirectionRight || key == Key.MediaFastForward -> PlayerKeyDecision.MoveScrub(10_000L)
            key == Key.DirectionCenter || key == Key.Enter || key == Key.NumPadEnter -> PlayerKeyDecision.CommitScrub
            key == Key.DirectionDown -> PlayerKeyDecision.HideControls
            key == Key.DirectionUp -> PlayerKeyDecision.Consumed
            else -> PlayerKeyDecision.PassThrough
        }
        PlayerInteractionMode.OPTIONS -> when (key) {
            Key.DirectionDown -> PlayerKeyDecision.ReturnToPlayback
            else -> PlayerKeyDecision.PassThrough
        }
        PlayerInteractionMode.SETTINGS -> PlayerKeyDecision.PassThrough
        PlayerInteractionMode.EXIT_DETAILS -> when (key) {
            Key.DirectionCenter,
            Key.Enter,
            Key.NumPadEnter,
            Key.MediaPlayPause,
            -> PlayerKeyDecision.ReturnToPlayback
            else -> PlayerKeyDecision.PassThrough
        }
        PlayerInteractionMode.PLAYBACK -> when {
            state.controlsVisible && key.isPlayerChromeNavigationKey() -> PlayerKeyDecision.PassThrough
            key == Key.DirectionLeft || key == Key.MediaRewind ->
                if (seekable && !isLive) PlayerKeyDecision.BeginScrub(-10_000L) else PlayerKeyDecision.Consumed
            key == Key.DirectionRight || key == Key.MediaFastForward ->
                if (seekable && !isLive) PlayerKeyDecision.BeginScrub(10_000L) else PlayerKeyDecision.Consumed
            key == Key.DirectionUp -> PlayerKeyDecision.ShowControls
            key == Key.DirectionDown -> PlayerKeyDecision.HideControls
            key == Key.DirectionCenter || key == Key.Enter || key == Key.NumPadEnter || key == Key.MediaPlayPause ->
                PlayerKeyDecision.TogglePlay
            else -> PlayerKeyDecision.PassThrough
        }
    }
}

internal fun Key.isPlayerChromeNavigationKey(): Boolean = when (this) {
    Key.DirectionLeft,
    Key.DirectionRight,
    Key.DirectionUp,
    Key.DirectionDown,
    Key.DirectionCenter,
    Key.Enter,
    Key.NumPadEnter,
    -> true
    else -> false
}

internal fun shouldPassConfirmationToMarker(markerFocused: Boolean, key: Key): Boolean =
    markerFocused && (key == Key.DirectionCenter || key == Key.Enter || key == Key.NumPadEnter)

internal fun shouldResetChromeAutoHide(state: PlayerInteractionState, key: Key, type: KeyEventType): Boolean =
    state.mode == PlayerInteractionMode.PLAYBACK && state.controlsVisible &&
        type == KeyEventType.KeyDown && key.isPlayerChromeNavigationKey()

data class PlayerControlCapabilities(
    val showSeek: Boolean,
    val showSpeed: Boolean,
    val showLiveBadge: Boolean,
)

data class PlayerControlHeader(
    val context: String?,
    val title: String,
    val presentationBadges: List<String>,
)

fun playerControlHeader(content: PlayerContent): PlayerControlHeader {
    val context = content.seriesTitle
        ?.takeIf(String::isNotBlank)
        ?.let { seriesTitle ->
            val season = content.seasonNumber
            val episode = content.episodeNumber
            if (season != null && episode != null) "$seriesTitle · T$season:E$episode" else seriesTitle
        }
    val badges = listOfNotNull(
        content.videoPresentation?.resolutionLabel?.takeIf(String::isNotBlank),
        content.videoPresentation?.dynamicRangeLabel?.takeIf(String::isNotBlank),
    )
    return PlayerControlHeader(context = context, title = content.title, presentationBadges = badges)
}

fun playerControlCapabilities(isLive: Boolean, isSeekable: Boolean) = PlayerControlCapabilities(
    showSeek = !isLive && isSeekable,
    showSpeed = !isLive && isSeekable,
    showLiveBadge = isLive,
)

data class PlayerOverlayState(
    val controlsVisible: Boolean = false,
) {
    fun reduce(command: PlayerOverlayCommand): PlayerOverlayState = when (command) {
        PlayerOverlayCommand.ToggleControls -> copy(controlsVisible = !controlsVisible)
        PlayerOverlayCommand.ShowControls -> PlayerOverlayState(controlsVisible = true)
        PlayerOverlayCommand.HideAll -> PlayerOverlayState()
        PlayerOverlayCommand.Seek -> this
    }
}

enum class PlayerOverlayCommand { ToggleControls, ShowControls, HideAll, Seek }

data class PlayerScrubState(
    val originMs: Long,
    val targetMs: Long,
    val durationMs: Long,
    val resumeAfterCommit: Boolean,
    val startedAtMs: Long,
    val lastInputAtMs: Long = startedAtMs,
    val direction: Int = 0,
) {
    fun moveBy(deltaMs: Long): PlayerScrubState = copy(
        targetMs = (targetMs + deltaMs).coerceIn(0L, durationMs),
    )

    fun moveForInput(direction: Int, nowMs: Long): PlayerScrubState {
        val continuous = direction == this.direction && nowMs - lastInputAtMs <= SEEK_REPEAT_GAP_MS
        val sequenceStartedAt = if (continuous) startedAtMs else nowMs
        val step = scrubStepForHold(if (continuous) nowMs - sequenceStartedAt else 0L)
        return copy(
            targetMs = (targetMs + if (direction < 0) -step else step).coerceIn(0L, durationMs),
            startedAtMs = sequenceStartedAt,
            lastInputAtMs = nowMs,
            direction = direction,
        )
    }
}

fun beginScrubbing(
    currentPositionMs: Long,
    durationMs: Long,
    wasPlaying: Boolean,
    deltaMs: Long,
    startedAtMs: Long = 0L,
): PlayerScrubState {
    val safeDuration = durationMs.coerceAtLeast(0L)
    val origin = currentPositionMs.coerceIn(0L, safeDuration)
    return PlayerScrubState(
        originMs = origin,
        targetMs = (origin + deltaMs).coerceIn(0L, safeDuration),
        durationMs = safeDuration,
        resumeAfterCommit = wasPlaying,
        startedAtMs = startedAtMs,
        direction = if (deltaMs < 0) -1 else 1,
    )
}

fun scrubStepForHold(elapsedMs: Long): Long = when {
    elapsedMs >= 3_000L -> 60_000L
    elapsedMs >= 1_000L -> 30_000L
    else -> 10_000L
}

private const val SEEK_REPEAT_GAP_MS = 350L

fun shouldShowBufferingMessage(elapsedMs: Long): Boolean = elapsedMs >= 700L

fun shouldPollPlayerChrome(controlsVisible: Boolean): Boolean = controlsVisible
