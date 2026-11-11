package com.tecnocable.go.domain.model

data class Movie(
    val id: String,
    val title: String,
    val description: String?,
    val posterUrl: String?,
    val backdropUrl: String?,
    val year: Int?,
    val durationSeconds: Long?,
    val ageRating: String?,
    val genres: List<String>,
    val cast: List<String>,
    val director: String?,
    val isAdult: Boolean,
    val rating: Double? = null,
    val featured: Boolean = false,
    val trailerUrl: String? = null,
    val trailerPreviewUrl: String? = null,
    val trailer: Trailer? = null,
    val advisories: List<ContentAdvisory> = emptyList(),
    val videoPresentation: VideoPresentation? = null,
) {
    init {
        require(year == null || year >= 0) { "year cannot be negative" }
        require(durationSeconds == null || durationSeconds >= 0) { "durationSeconds cannot be negative" }
        require(rating == null || rating in 0.0..10.0) { "rating must be between 0 and 10" }
    }
}
