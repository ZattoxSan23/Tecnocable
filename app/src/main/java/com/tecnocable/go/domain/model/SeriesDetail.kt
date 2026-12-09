package com.tecnocable.go.domain.model

data class SeasonEpisodes(
    val season: Season,
    val episodes: List<Episode>,
)

data class SeriesDetail(
    val series: Series,
    val seasons: List<SeasonEpisodes>,
)
