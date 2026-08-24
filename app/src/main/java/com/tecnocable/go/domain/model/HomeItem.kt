package com.tecnocable.go.domain.model

sealed interface HomeItem {
    data class ChannelItem(val channel: Channel) : HomeItem

    data class MovieItem(val movie: Movie) : HomeItem

    data class SeriesItem(val series: Series) : HomeItem

    data class EpisodeItem(val episode: Episode) : HomeItem
}
