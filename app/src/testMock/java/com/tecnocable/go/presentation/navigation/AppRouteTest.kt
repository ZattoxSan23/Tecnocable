package com.tecnocable.go.presentation.navigation

import java.net.URLDecoder
import java.nio.charset.StandardCharsets
import org.junit.Assert.assertEquals
import org.junit.Test

class AppRouteTest {
    @Test
    fun playerRouteEncodesAndDecodesChannelId() {
        val channelId = "canal/niños 01"

        val route = AppRoute.Player.createRoute(channelId)

        val encodedChannelId = route.substringAfter("player/")
        assertEquals(channelId, URLDecoder.decode(encodedChannelId, StandardCharsets.UTF_8))
    }
}
