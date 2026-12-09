package com.tecnocable.go.domain.model

data class Episode(
    val id: String,
    val seasonId: String,
    val number: Int,
    val title: String,
    val description: String?,
    val durationSeconds: Long?,
    val thumbnailUrl: String?,
    val seriesTitle: String = "",
    val seasonNumber: Int = 0,
    val introStartSeconds: Long = 0,
    val introEndSeconds: Long = 0,
    val creditsStartSeconds: Long? = null,
    val playable: Boolean = true,
    val seriesId: String? = null,
    val isAdult: Boolean = false,
    val year: Int? = null,
    val genres: List<String> = emptyList(),
    val ageRating: String? = null,
    val advisories: List<ContentAdvisory> = emptyList(),
    val videoPresentation: VideoPresentation? = null,
) {
    init {
        require(number >= 0) { "number cannot be negative" }
        require(durationSeconds == null || durationSeconds >= 0) { "durationSeconds cannot be negative" }
        require(introStartSeconds >= 0 && introEndSeconds >= introStartSeconds) { "intro range is invalid" }
    }
}
