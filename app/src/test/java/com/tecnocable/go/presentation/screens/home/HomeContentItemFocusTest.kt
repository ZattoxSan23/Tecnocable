package com.tecnocable.go.presentation.screens.home

import com.tecnocable.go.domain.model.Movie
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class HomeContentItemFocusTest {
    @Test
    fun movieFocusUsesRealTrailerAndLimitsGenresToThree() {
        val content = HomeContentItem.VodMovie(
            Movie(
                id = "movie",
                title = "Interstellar",
                description = "Viaje espacial",
                posterUrl = "https://cdn.example/poster.jpg",
                backdropUrl = "https://cdn.example/backdrop.jpg",
                year = 2014,
                durationSeconds = 10_140,
                ageRating = "+12",
                genres = listOf("Ciencia ficción", "Drama", "Aventura", "Misterio"),
                cast = emptyList(),
                director = null,
                isAdult = false,
                trailerUrl = "https://cdn.example/trailer.mp4",
            ),
        )

        assertTrue(content.hasPlayablePreview)
        assertEquals("https://cdn.example/poster.jpg", content.posterUrl)
        assertEquals("https://cdn.example/backdrop.jpg", content.artworkUrl)
        assertEquals(listOf("Ciencia ficción", "Drama", "Aventura"), content.focusGenres)
        assertEquals("2014 · 2 h 49 min", content.secondaryMetadata)
    }

    @Test
    fun itemWithoutTrailerNeverStartsCardPreview() {
        val content = HomeContentItem.VodMovie(
            Movie(
                id = "movie",
                title = "Sin trailer",
                description = null,
                posterUrl = null,
                backdropUrl = null,
                year = null,
                durationSeconds = null,
                ageRating = null,
                genres = emptyList(),
                cast = emptyList(),
                director = null,
                isAdult = false,
            ),
        )

        assertFalse(content.hasPlayablePreview)
        assertTrue(content.focusGenres.isEmpty())
        assertEquals("", content.secondaryMetadata)
    }
}
