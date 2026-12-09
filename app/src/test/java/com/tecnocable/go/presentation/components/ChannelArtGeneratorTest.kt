package com.tecnocable.go.presentation.screens.home.components

import com.tecnocable.go.domain.model.Channel
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Test

class ChannelArtGeneratorTest {
    @Test
    fun placeholderUsesChannelNameInsteadOfInternalCategoryIdentifier() {
        val channel = Channel(
            id = "channel-one",
            name = "Señal Abierta 1",
            logoKey = "",
            categoryId = "30000000-0000-0000-0000-000000000001",
            isFavorite = false,
            isAdult = false,
            ageRating = "ATP",
            rating = null,
            currentProgram = null,
        )

        val label = channelArtLabel(channel)

        assertEquals("SEÑAL ABIERTA 1", label)
        assertFalse(label.contains(channel.categoryId))
    }
}
