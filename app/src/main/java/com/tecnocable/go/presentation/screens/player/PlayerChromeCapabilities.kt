package com.tecnocable.go.presentation.screens.player

enum class PlayerContentKind { MOVIE, SERIES_EPISODE, LIVE_CHANNEL }

data class PlayerChromeCapabilities(
    val kind: PlayerContentKind,
    val showProgress: Boolean,
    val showSpeed: Boolean,
    val showEpisodes: Boolean,
    val showNextEpisode: Boolean,
    val showMoreOptions: Boolean,
    val showLiveStatus: Boolean,
    val showExitDetails: Boolean,
)

enum class PlayerSecondaryAction { Speed, Episodes, AudioAndSubtitles, NextEpisode, MoreOptions }

fun PlayerContent.chromeCapabilities(): PlayerChromeCapabilities = when {
    isLive -> PlayerChromeCapabilities(
        kind = PlayerContentKind.LIVE_CHANNEL,
        showProgress = false,
        showSpeed = false,
        showEpisodes = false,
        showNextEpisode = false,
        showMoreOptions = false,
        showLiveStatus = true,
        showExitDetails = false,
    )
    !seriesId.isNullOrBlank() -> PlayerChromeCapabilities(
        kind = PlayerContentKind.SERIES_EPISODE,
        showProgress = durationSeconds != null,
        showSpeed = true,
        showEpisodes = true,
        showNextEpisode = nextEpisode != null,
        showMoreOptions = true,
        showLiveStatus = false,
        showExitDetails = true,
    )
    else -> PlayerChromeCapabilities(
        kind = PlayerContentKind.MOVIE,
        showProgress = durationSeconds != null,
        showSpeed = true,
        showEpisodes = false,
        showNextEpisode = false,
        showMoreOptions = true,
        showLiveStatus = false,
        showExitDetails = true,
    )
}

fun secondaryActionsFor(capabilities: PlayerChromeCapabilities): List<PlayerSecondaryAction> = buildList {
    if (capabilities.showSpeed) add(PlayerSecondaryAction.Speed)
    if (capabilities.showEpisodes) add(PlayerSecondaryAction.Episodes)
    add(PlayerSecondaryAction.AudioAndSubtitles)
    if (capabilities.showNextEpisode) add(PlayerSecondaryAction.NextEpisode)
    if (capabilities.showMoreOptions) add(PlayerSecondaryAction.MoreOptions)
}

fun canShowNextEpisodeCard(capabilities: PlayerChromeCapabilities, requested: Boolean): Boolean =
    requested && capabilities.kind == PlayerContentKind.SERIES_EPISODE && capabilities.showNextEpisode
