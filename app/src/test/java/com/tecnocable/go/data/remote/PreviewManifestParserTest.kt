package com.tecnocable.go.data.remote

import com.tecnocable.go.data.remote.tv.parsePreviewManifest
import org.junit.Assert.assertEquals
import org.junit.Test

class PreviewManifestParserTest {
    @Test
    fun parsesSpriteCoordinatesAndResolvesRelativeUrls() {
        val vtt = """WEBVTT

00:00:10.000 --> 00:00:20.000
/assets/previews/sprite-001.jpg#xywh=320,180,320,180
"""

        val cues = parsePreviewManifest(vtt, "http://10.0.2.2:8088/assets/previews/index.vtt")

        assertEquals(1, cues.size)
        assertEquals(10_000L, cues.single().startMs)
        assertEquals("http://10.0.2.2:8088/assets/previews/sprite-001.jpg", cues.single().imageUrl)
        assertEquals(320, cues.single().x)
        assertEquals(180, cues.single().y)
    }

    @Test
    fun infersSharedSpriteDimensionsFromAllCues() {
        val vtt = """WEBVTT

00:00:00.000 --> 00:00:10.000
sprite-001.jpg#xywh=0,0,320,180

00:00:10.000 --> 00:00:20.000
sprite-001.jpg#xywh=1280,720,320,180
"""

        val cues = parsePreviewManifest(vtt, "http://10.0.2.2:8088/assets/previews/index.vtt")

        assertEquals(1600, cues.first().sheetWidth)
        assertEquals(900, cues.first().sheetHeight)
        assertEquals(1600, cues.last().sheetWidth)
        assertEquals(900, cues.last().sheetHeight)
    }
}
