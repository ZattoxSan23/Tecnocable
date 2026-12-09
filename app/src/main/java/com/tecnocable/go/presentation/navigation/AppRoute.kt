package com.tecnocable.go.presentation.navigation

import com.tecnocable.go.domain.model.PlayableContent
import java.net.URLEncoder
import java.nio.charset.StandardCharsets

sealed interface AppRoute {
    val route: String

    data object Splash : AppRoute { override val route = "splash" }
    data object Login : AppRoute { override val route = "login" }
    data object Profiles : AppRoute { override val route = "profiles" }
    data object ProfileManagement : AppRoute { override val route = "profile-management" }
    data object Home : AppRoute { override val route = "home" }
    data object Account : AppRoute { override val route = "account" }

    data object Search : AppRoute {
        const val TYPE = "type"
        override val route = "search/{$TYPE}"
        fun create(type: String): String = "search/$type"
    }

    data object Series : AppRoute {
        const val SERIES_ID = "seriesId"
        override val route = "series/{$SERIES_ID}"

        fun create(seriesId: String): String {
            val encoded = URLEncoder.encode(seriesId, StandardCharsets.UTF_8.name()).replace("+", "%20")
            return "series/$encoded"
        }
    }

    data object Detail : AppRoute {
        const val CONTENT_ID = "contentId"
        override val route = "detail/{$CONTENT_ID}"

        fun create(contentId: String): String {
            val encoded = URLEncoder.encode(contentId, StandardCharsets.UTF_8.name()).replace("+", "%20")
            return "detail/$encoded"
        }
    }

    data object Trailer : AppRoute {
        const val CONTENT_TYPE = "contentType"
        const val CONTENT_ID = "contentId"
        override val route = "trailer/{$CONTENT_TYPE}/{$CONTENT_ID}"
        fun create(type: String, id: String): String {
            require(type == "movie" || type == "series")
            val encoded = URLEncoder.encode(id, StandardCharsets.UTF_8.name()).replace("+", "%20")
            return "trailer/$type/$encoded"
        }
    }

    data object Player : AppRoute {
        const val CONTENT_TYPE = "contentType"
        const val CONTENT_ID = "contentId"
        override val route = "player/{$CONTENT_TYPE}/{$CONTENT_ID}"

        fun create(content: PlayableContent): String {
            val (type, id) = when (content) {
                is PlayableContent.LiveChannel -> "channel" to content.channelId
                is PlayableContent.Movie -> "movie" to content.movieId
                is PlayableContent.Episode -> "episode" to content.episodeId
            }
            val encoded = URLEncoder.encode(id, StandardCharsets.UTF_8.name()).replace("+", "%20")
            return "player/$type/$encoded"
        }

        fun create(channelId: String): String = create(PlayableContent.LiveChannel(channelId))
        fun createRoute(channelId: String): String = create(channelId)
    }
}
