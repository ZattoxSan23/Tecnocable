package com.tecnocable.go.presentation.screens.home.components

/**
 * Catalog previews are intentionally off while the app uses Surface-backed video.
 *
 * The primary player owns the only allowed video surface. Re-enabling catalog
 * previews requires a single, lifecycle-aware coordinator instead of composing a
 * player for each visible or focused card.
 */
internal object PreviewPlaybackPolicy {
    const val catalogPreviewsEnabled = false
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
): Boolean = previewsEnabled && isFocused && surface == PreviewSurface.HERO
