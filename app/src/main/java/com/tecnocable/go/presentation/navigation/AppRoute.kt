package com.tecnocable.go.presentation.navigation

import java.net.URLDecoder
import java.net.URLEncoder
import java.nio.charset.StandardCharsets

sealed interface AppRoute {
    val route: String

    data object Splash : AppRoute { override val route = "splash" }
    data object Login : AppRoute { override val route = "login" }
    data object Home : AppRoute { override val route = "home" }

    data object Player : AppRoute {
        const val CHANNEL_ID = "channelId"
        override val route = "player/{$CHANNEL_ID}"

        fun create(channelId: String): String = createRoute(channelId)

        fun createRoute(channelId: String): String {
            val encoded = URLEncoder.encode(channelId, StandardCharsets.UTF_8).replace("+", "%20")
            return "player/$encoded"
        }

        fun channelIdFrom(route: String): String =
            URLDecoder.decode(route.substringAfter("player/"), StandardCharsets.UTF_8)
    }
}
