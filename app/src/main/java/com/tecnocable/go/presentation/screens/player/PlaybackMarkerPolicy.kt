package com.tecnocable.go.presentation.screens.player

internal data class PlaybackMarkerState(
    val showSkipIntro: Boolean,
    val showSkipCredits: Boolean,
    val showNextEpisode: Boolean,
)

internal fun playbackMarkerState(
    positionSeconds: Long,
    durationSeconds: Long,
    introStartSeconds: Long,
    introEndSeconds: Long,
    creditsStartSeconds: Long?,
    nextEpisodeAvailable: Boolean,
): PlaybackMarkerState {
    val validIntro = introEndSeconds > introStartSeconds
    val atIntro = validIntro && positionSeconds in introStartSeconds until introEndSeconds
    val atCredits = creditsStartSeconds?.let { it > 0 && positionSeconds >= it } == true
    val nearEnd = durationSeconds > nextEpisodeThresholdSeconds &&
        positionSeconds >= durationSeconds - nextEpisodeThresholdSeconds
    return PlaybackMarkerState(
        showSkipIntro = atIntro,
        showSkipCredits = atCredits,
        showNextEpisode = nextEpisodeAvailable && (atCredits || nearEnd),
    )
}

// A marker loop is required only while a verified marker or next-episode
// boundary can still change the UI. Far from the next boundary it wakes at a
// low frequency; close to it it becomes responsive without a permanent 500ms
// polling cost throughout every movie and channel.
internal fun markerPollingDelayMillis(
    positionSeconds: Long,
    durationSeconds: Long,
    introStartSeconds: Long,
    introEndSeconds: Long,
    creditsStartSeconds: Long?,
    nextEpisodeAvailable: Boolean,
): Long? {
    val boundaries = buildList {
        if (introEndSeconds > introStartSeconds) {
            if (positionSeconds < introStartSeconds) add(introStartSeconds)
            else if (positionSeconds < introEndSeconds) add(introEndSeconds)
        }
        creditsStartSeconds?.takeIf { it > positionSeconds }?.let(::add)
        if (nextEpisodeAvailable && durationSeconds > nextEpisodeThresholdSeconds) {
            val nextBoundary = durationSeconds - nextEpisodeThresholdSeconds
            if (nextBoundary > positionSeconds) add(nextBoundary)
        }
    }
    val nextBoundary = boundaries.minOrNull() ?: return null
    val remainingMilliseconds = (nextBoundary - positionSeconds).coerceAtLeast(0L) * 1_000L
	if (remainingMilliseconds <= markerImmediatePollWindowMillis) return markerFastPollMillis
    return remainingMilliseconds.coerceIn(markerFastPollMillis, markerSlowPollMillis)
}

private const val nextEpisodeThresholdSeconds = 8L
private const val markerFastPollMillis = 250L
private const val markerImmediatePollWindowMillis = 1_000L
private const val markerSlowPollMillis = 5_000L
