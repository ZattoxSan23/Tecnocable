package com.tecnocable.go.presentation.screens.home.components

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PreviewPlaybackPolicyTest {
    @Test
    fun focusedCatalogSurfacesPreviewByDefault() {
        assertTrue(shouldRenderPreview(PreviewSurface.HERO, isFocused = true))
        assertTrue(shouldRenderPreview(PreviewSurface.CHANNEL_CARD, isFocused = true))
        assertFalse(shouldRenderPreview(PreviewSurface.DETAIL, isFocused = true))
    }

    @Test
    fun focusedCatalogCardMayPreviewWhenCatalogPreviewsAreEnabled() {
        assertTrue(shouldRenderPreview(PreviewSurface.CHANNEL_CARD, isFocused = true, previewsEnabled = true))
        assertTrue(shouldRenderPreview(PreviewSurface.HERO, isFocused = true, previewsEnabled = true))
    }

    @Test
    fun unfocusedOrUnsupportedContentNeverPreviews() {
        assertFalse(shouldRenderPreview(PreviewSurface.HERO, isFocused = false, previewsEnabled = true))
        assertFalse(shouldRenderPreview(PreviewSurface.CHANNEL_CARD, isFocused = false, previewsEnabled = true))
        assertFalse(shouldRenderPreview(PreviewSurface.DETAIL, isFocused = true, previewsEnabled = true))
    }

    @Test
    fun disabledPreviewsNeverRenderOnAnySurface() {
        PreviewSurface.entries.forEach { surface ->
            assertFalse(shouldRenderPreview(surface, isFocused = true, previewsEnabled = false))
        }
    }
}
