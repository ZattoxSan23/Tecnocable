package com.tecnocable.go.domain.model

data class Channel(
    val id: String,
    val name: String,
    val logoKey: String,
    val categoryId: String,
    val isFavorite: Boolean,
    val isAdult: Boolean,
    val ageRating: String,
    val rating: Double?,
    val currentProgram: Program?,
    val artKey: String? = null,
    val featured: Boolean = false,
    val isLocked: Boolean = false,
    val requiresAdultPin: Boolean = false,
) {
    init {
        require(ageRating.isNotBlank()) { "ageRating must not be blank" }
        require(rating == null || rating in 0.0..10.0) { "rating must be between 0 and 10" }
    }
}
