package com.tecnocable.go.domain.model

data class RankedMovie(
    val rank: Int,
    val viewCount: Long,
    val movie: Movie,
)
