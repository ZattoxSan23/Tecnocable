package com.tecnocable.go

import androidx.media3.common.C
import androidx.media3.common.MimeTypes
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.domain.model.SubtitleTrack
import com.tecnocable.go.presentation.screens.player.toMediaItem
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class PlayerMediaItemTest {
    @Test
    fun privateOpaqueUrlsUseCanonicalMimeType() {
        for ((type, mime) in listOf(StreamType.PROGRESSIVE to MimeTypes.VIDEO_MP4, StreamType.HLS to MimeTypes.APPLICATION_M3U8, StreamType.DASH to MimeTypes.APPLICATION_MPD)) {
            val url = "https://api.example/v1/vod/file?ticket=opaque"
            val item = PlaybackInfo(url, null, type).toMediaItem().localConfiguration!!
            assertEquals(url, item.uri.toString())
            assertEquals(mime, item.mimeType)
        }
    }

    @Test
    fun addsExternalSubtitleTracksToThePlaybackMediaItem() {
        val playback = PlaybackInfo(
            playbackUrl = "https://video.example/movie.m3u8",
            expiresAt = null,
            streamType = StreamType.HLS,
            subtitleTracks = listOf(
                SubtitleTrack(
                    id = "es-419",
                    label = "Español (Latinoamérica)",
                    language = "es-419",
                    url = "https://video.example/subtitles/es-419.vtt",
                    mimeType = MimeTypes.TEXT_VTT,
                    isDefault = true,
                ),
                SubtitleTrack(
                    id = "en-forced",
                    label = "English forced",
                    language = "en",
                    url = "https://video.example/subtitles/en-forced.vtt",
                    mimeType = MimeTypes.TEXT_VTT,
                    isForced = true,
                ),
            ),
        )

        val subtitles = playback.toMediaItem().localConfiguration!!.subtitleConfigurations

        assertEquals(2, subtitles.size)
        assertEquals("es-419", subtitles[0].id)
        assertEquals("Español (Latinoamérica)", subtitles[0].label)
        assertEquals("es-419", subtitles[0].language)
        assertEquals(MimeTypes.TEXT_VTT, subtitles[0].mimeType)
        assertEquals(C.SELECTION_FLAG_DEFAULT, subtitles[0].selectionFlags)
        assertEquals(C.SELECTION_FLAG_FORCED, subtitles[1].selectionFlags)
    }
}
