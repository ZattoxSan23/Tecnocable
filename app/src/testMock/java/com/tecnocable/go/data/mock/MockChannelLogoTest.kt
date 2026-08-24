package com.tecnocable.go.data.mock

import com.tecnocable.go.R
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Test

class MockChannelLogoTest {
    @Test
    fun everyMockChannelUsesTheControlledLocalPlaceholderAsset() {
        assertNotEquals(0, R.drawable.channel_logo_placeholder)
        assertEquals(setOf("channel_logo_placeholder"), MockData.channels.map { it.logoKey }.toSet())
    }
}
