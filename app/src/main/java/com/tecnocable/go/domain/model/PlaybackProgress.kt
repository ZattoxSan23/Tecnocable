package com.tecnocable.go.domain.model

import java.time.Instant

data class PlaybackProgress(
    val profileId: String,
    val contentType: ContentType,
    val contentId: String,
    val positionSeconds: Long,
    val durationSeconds: Long,
    val updatedAt: Instant,
    val completed: Boolean,
) {
    init {
        require(profileId.isNotBlank())
        require(contentId.isNotBlank())
        require(durationSeconds > 0)
        require(positionSeconds in 0..durationSeconds)
    }

    val progressPercent: Float
        get() = if (durationSeconds > 0) positionSeconds.toFloat() / durationSeconds else 0f

    val isWatched: Boolean
        get() = progressPercent >= 0.9f
}

enum class ContentType {
    MOVIE,
    EPISODE,
}
