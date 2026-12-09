package com.tecnocable.go.domain.model

import java.time.Instant

data class PlaybackInfo(
    val playbackUrl: String,
    val expiresAt: Instant?,
    val streamType: StreamType,
    val playbackId: String? = null,
    val heartbeatIntervalSeconds: Long? = null,
    val initialPositionMs: Long = 0,
    val previewThumbnails: List<PreviewThumbnailCue> = emptyList(),
    val previewManifestUrl: String? = null,
    val previewIntervalSeconds: Int? = null,
    val videoPresentation: VideoPresentation? = null,
    val subtitleTracks: List<SubtitleTrack> = emptyList(),
) {
    fun requiresReauthorization(now: Instant): Boolean =
        expiresAt?.let { !it.isAfter(now) } == true
}

data class PreviewThumbnailCue(
    val startMs: Long,
    val endMs: Long,
    val imageUrl: String,
    val x: Int,
    val y: Int,
    val width: Int,
    val height: Int,
    val sheetWidth: Int = width,
    val sheetHeight: Int = height,
)

enum class StreamType {
    HLS,
    DASH,
    PROGRESSIVE,
    UNKNOWN,
}
