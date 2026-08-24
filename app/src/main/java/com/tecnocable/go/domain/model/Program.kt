package com.tecnocable.go.domain.model

import java.time.Instant

data class Program(
    val id: String,
    val channelId: String,
    val title: String,
    val description: String,
    val startTime: Instant,
    val endTime: Instant,
) {
    init {
        require(endTime.isAfter(startTime)) { "endTime must be after startTime" }
    }
}
