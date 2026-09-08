package com.tecnocable.go.domain.model

data class SubtitleTrack(
    val id: String,
    val label: String,
    val language: String?,
    val url: String,
    val mimeType: String,
    val isDefault: Boolean = false,
    val isForced: Boolean = false,
)
