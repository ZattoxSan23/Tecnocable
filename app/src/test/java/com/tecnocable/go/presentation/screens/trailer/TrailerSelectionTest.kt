package com.tecnocable.go.presentation.screens.trailer

import com.tecnocable.go.domain.model.Trailer
import com.tecnocable.go.domain.model.TrailerProvider
import com.tecnocable.go.presentation.navigation.AppRoute
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class TrailerSelectionTest {
    @Test fun routeContainsOnlyParentIdentity() {
        assertEquals("trailer/movie/movie-1", AppRoute.Trailer.create("movie", "movie-1"))
        assertEquals("trailer/series/series-1", AppRoute.Trailer.create("series", "series-1"))
    }
    @Test fun disabledYouTubeHasNoPlayableFallback() {
        assertNull(Trailer.fromApi("YOUTUBE", "dQw4w9WgXcQ", "https://www.youtube.com/watch?v=dQw4w9WgXcQ", "DISABLED"))
    }
    @Test fun youtubeRequiresValidVideoId() {
        assertEquals(TrailerProvider.YOUTUBE, Trailer.fromApi("YOUTUBE", "dQw4w9WgXcQ", "https://www.youtube.com/watch?v=dQw4w9WgXcQ", "UNCHECKED")?.provider)
        assertNull(Trailer.fromApi("YOUTUBE", "bad", "https://www.youtube.com/watch?v=bad", "UNCHECKED"))
    }
    @Test fun directRequiresHttpsMediaUrl() {
        assertEquals(TrailerProvider.DIRECT, Trailer.fromApi("DIRECT", null, "https://cdn.example.test/trailer.m3u8?sig=abc", "UNCHECKED")?.provider)
        assertNull(Trailer.fromApi("DIRECT", null, "https://youtube.com/watch?v=dQw4w9WgXcQ", "UNCHECKED"))
    }
}
