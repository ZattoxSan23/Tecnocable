package com.tecnocable.go.domain.model

data class Plan(
    val id: String,
    val name: String,
    val maxConcurrentStreams: Int,
) {
    init {
        require(maxConcurrentStreams >= 1) { "maxConcurrentStreams must be positive" }
    }
}
