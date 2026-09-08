package com.tecnocable.go.presentation.screens.home.components

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PreviewPlaybackPolicyTest {
    @Test
    fun previewsAreDisabledUntilTheCatalogHasAStableSingleSurfaceCoordinator() {
        assertFalse(shouldRenderPreview(PreviewSurface.HERO, isFocused = true))
        assertFalse(shouldRenderPreview(PreviewSurface.DETAIL, isFocused = true))
        assertFalse(shouldRenderPreview(PreviewSurface.CHANNEL_CARD, isFocused = true))
    }

    @Test
    fun enabledPreviewsWouldStillRequireFocusAndAreRestrictedToTheHero() {
        assertTrue(shouldRenderPreview(PreviewSurface.HERO, isFocused = true, previewsEnabled = true))
        assertFalse(shouldRenderPreview(PreviewSurface.HERO, isFocused = false, previewsEnabled = true))
        assertFalse(shouldRenderPreview(PreviewSurface.DETAIL, isFocused = true, previewsEnabled = true))
        assertFalse(shouldRenderPreview(PreviewSurface.CHANNEL_CARD, isFocused = true, previewsEnabled = true))
    }
}
