package com.tecnocable.go.domain.model

data class NextEpisode(
    val id: String,
    val title: String,
    val seasonNumber: Int,
    val episodeNumber: Int,
    val isAdult: Boolean = false,
)
