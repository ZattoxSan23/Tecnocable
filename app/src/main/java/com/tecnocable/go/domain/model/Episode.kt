package com.tecnocable.go.domain.model

data class Episode(
    val id: String,
    val seasonId: String,
    val number: Int,
    val title: String,
    val description: String?,
    val durationSeconds: Long?,
    val thumbnailUrl: String?,
) {
    init {
        require(number >= 0) { "number cannot be negative" }
        require(durationSeconds == null || durationSeconds >= 0) { "durationSeconds cannot be negative" }
    }
}
