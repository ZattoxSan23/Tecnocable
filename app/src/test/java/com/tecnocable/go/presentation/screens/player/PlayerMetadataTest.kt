package com.tecnocable.go.presentation.screens.player

import com.tecnocable.go.domain.model.ContentAdvisory
import com.tecnocable.go.domain.model.PlayerMetadata
import com.tecnocable.go.domain.model.VideoPresentation
import org.junit.Assert.assertEquals
import org.junit.Test

class PlayerMetadataTest {
    @Test
    fun playerMetadataOmitsEmptyValuesAndKeepsAdvisoryOrder() {
        val metadata = PlayerMetadata(
            year = 2026,
            genres = listOf("Comedia"),
            ageRating = "+16",
            advisories = listOf(
                ContentAdvisory("Violencia", "violence"),
                ContentAdvisory("Lenguaje inapropiado", "language"),
            ),
            videoPresentation = VideoPresentation("4K", "Dolby Vision"),
        )

        assertEquals("2026 · Comedia · 4K · Dolby Vision", metadata.primaryLine())
        assertEquals("+16 · Violencia · Lenguaje inapropiado", metadata.advisoryLine())
    }

    @Test
    fun playerMetadataOmitsBlankValues() {
        val metadata = PlayerMetadata(
            year = null,
            genres = listOf("", "  ", "Comedia"),
            ageRating = " ",
            advisories = listOf(ContentAdvisory("", "unrated")),
            videoPresentation = VideoPresentation("", "Dolby Vision"),
        )

        assertEquals("Comedia · Dolby Vision", metadata.primaryLine())
        assertEquals("", metadata.advisoryLine())
    }
}
