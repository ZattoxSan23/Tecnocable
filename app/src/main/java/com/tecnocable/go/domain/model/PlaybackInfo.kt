package com.tecnocable.go.domain.model

import java.time.Instant

data class PlaybackInfo(
    val playbackUrl: String,
    val expiresAt: Instant?,
    val streamType: StreamType,
)

enum class StreamType {
    HLS,
    PROGRESSIVE,
    UNKNOWN,
}
