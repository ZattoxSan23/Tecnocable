package com.tecnocable.go.domain.model

data class BannerAd(val id: String, val imageUrl: String, val altText: String, val displaySeconds: Int, val repeatAfterSeconds: Int, val heightFraction: Float = .125f)
enum class AdPlacement { CATALOG, PLAYBACK }
data class AdContext(
    val section: String? = null,
    val channelId: String? = null,
    val movieId: String? = null,
    val seriesId: String? = null,
    val seasonId: String? = null,
    val episodeId: String? = null,
)
