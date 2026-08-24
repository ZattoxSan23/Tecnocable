package com.tecnocable.go.presentation.navigation

import org.junit.Assert.assertEquals
import org.junit.Test

class AppRouteTest {
    @Test
    fun playerRouteEncodesAndDecodesChannelId() {
        val channelId = "canal/niños 01"

        val route = AppRoute.Player.createRoute(channelId)

        assertEquals(channelId, AppRoute.Player.channelIdFrom(route))
    }
}
