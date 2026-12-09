package com.tecnocable.go.domain.model

sealed interface PlayableContent {
    data class LiveChannel(val channelId: String) : PlayableContent

    sealed interface OnDemand : PlayableContent

    data class Movie(val movieId: String) : OnDemand

    data class Episode(val episodeId: String) : OnDemand
}
