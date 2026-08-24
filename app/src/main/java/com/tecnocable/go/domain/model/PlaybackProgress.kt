package com.tecnocable.go.domain.model

import java.time.Instant

data class PlaybackProgress(
    val profileId: String,
    val content: PlayableContent.OnDemand,
    val positionSeconds: Long,
    val durationSeconds: Long,
    val updatedAt: Instant,
) {
    init {
        require(positionSeconds >= 0) { "positionSeconds cannot be negative" }
        require(durationSeconds >= 0) { "durationSeconds cannot be negative" }
        require(positionSeconds <= durationSeconds) { "positionSeconds cannot exceed durationSeconds" }
    }
}
