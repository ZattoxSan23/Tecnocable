package com.tecnocable.go.domain.model

data class PlayerMetadata(
    val year: Int?,
    val genres: List<String>,
    val ageRating: String?,
    val advisories: List<ContentAdvisory>,
    val videoPresentation: VideoPresentation?,
) {
    fun primaryLine() = buildList {
        year?.toString()?.let(::add)
        addAll(genres.filter(String::isNotBlank))
        videoPresentation?.resolutionLabel?.takeIf(String::isNotBlank)?.let(::add)
        videoPresentation?.dynamicRangeLabel?.takeIf(String::isNotBlank)?.let(::add)
    }.joinToString(" · ")

    fun advisoryLine() = buildList {
        ageRating?.takeIf(String::isNotBlank)?.let(::add)
        addAll(advisories.map(ContentAdvisory::label).filter(String::isNotBlank))
    }.joinToString(" · ")
}
