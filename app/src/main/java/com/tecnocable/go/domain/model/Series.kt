package com.tecnocable.go.domain.model

data class Series(
    val id: String,
    val title: String,
    val description: String?,
    val posterUrl: String?,
    val backdropUrl: String?,
    val year: Int?,
    val ageRating: String?,
    val genres: List<String>,
    val cast: List<String>,
    val isAdult: Boolean,
) {
    init {
        require(year == null || year >= 0) { "year cannot be negative" }
    }
}
