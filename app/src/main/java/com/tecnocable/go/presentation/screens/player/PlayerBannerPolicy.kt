package com.tecnocable.go.presentation.screens.player

internal fun shouldShowPlaybackBanner(
    isPlaying: Boolean,
    controlsVisible: Boolean,
    scrubbing: Boolean,
    settingsOrDetails: Boolean,
    episodeOverlay: Boolean,
): Boolean = isPlaying && !controlsVisible && !scrubbing && !settingsOrDetails && !episodeOverlay
