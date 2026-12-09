package com.tecnocable.go.presentation.screens.trailer

import java.util.Locale

/** YouTube TV reports this emulator family as unsupported and its WebView renders black video. */
internal fun isUnsupportedYouTubeEmulator(fingerprint: String): Boolean {
    val value = fingerprint.lowercase(Locale.ROOT)
    return value.contains("/emulator_") || value.startsWith("generic/")
}
