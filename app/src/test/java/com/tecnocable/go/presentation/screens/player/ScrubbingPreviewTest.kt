package com.tecnocable.go.presentation.screens.player

import com.tecnocable.go.domain.model.PreviewThumbnailCue
import com.tecnocable.go.presentation.screens.player.components.cueForPosition
import com.tecnocable.go.presentation.screens.player.components.spriteTransform
import org.junit.Assert.assertEquals
import org.junit.Test

class ScrubbingPreviewTest {
    private val cues = listOf(
        PreviewThumbnailCue(0, 10_000, "one.jpg", 0, 0, 320, 180),
        PreviewThumbnailCue(10_000, 20_000, "one.jpg", 320, 0, 320, 180),
    )

    @Test fun findsCueAtSeekPosition() {
        assertEquals(320, cueForPosition(cues, 15_000)?.x)
        assertEquals(320, cueForPosition(cues, 25_000)?.x)
    }

    @Test fun spriteCropUsesRealImageDimensionsInsteadOfFixedGrid() {
        val cue = PreviewThumbnailCue(10_000, 20_000, "one.jpg", 320, 180, 320, 180)

        val transform = spriteTransform(cue, imageWidthPx = 1_600f, imageHeightPx = 900f, viewportWidthPx = 240f)

        assertEquals(0.75f, transform.scale, 0.001f)
        assertEquals(-240f, transform.offsetX, 0.001f)
        assertEquals(-135f, transform.offsetY, 0.001f)
        assertEquals(1_200f, transform.drawWidth, 0.001f)
        assertEquals(675f, transform.drawHeight, 0.001f)
    }
}
