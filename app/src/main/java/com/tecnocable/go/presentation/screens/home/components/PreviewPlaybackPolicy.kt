package com.tecnocable.go.presentation.screens.home.components

/** Catalog previews share a single playback slot and require active focus. */
internal object PreviewPlaybackPolicy {
    const val catalogPreviewsEnabled = true
}

internal enum class PreviewSurface {
    HERO,
    DETAIL,
    CHANNEL_CARD,
}

internal fun shouldRenderPreview(
    surface: PreviewSurface,
    isFocused: Boolean,
    previewsEnabled: Boolean = PreviewPlaybackPolicy.catalogPreviewsEnabled,
): Boolean = previewsEnabled && isFocused && (when (surface) {
    PreviewSurface.HERO, PreviewSurface.CHANNEL_CARD -> true
    PreviewSurface.DETAIL -> false
})
