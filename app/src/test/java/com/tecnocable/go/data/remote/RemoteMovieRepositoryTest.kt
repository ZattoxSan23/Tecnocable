package com.tecnocable.go.data.remote

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.tv.MovieDto
import com.tecnocable.go.data.remote.tv.RemoteMovieRepository
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.data.remote.tv.VideoPresentationDto
import java.io.IOException
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Test

class RemoteMovieRepositoryTest {
    @Test fun ordinary18RatingDoesNotBecomeExplicitAdultContent() = runTest {
        val repository = RemoteMovieRepository(FakeTvRemote(listOf(MovieDto("rated-18", "Drama", ageRating = "+18"))))
        val movie = (repository.getMovies("profile-1") as AppResult.Success).value.single()
        assertEquals(false, movie.isAdult)
    }
    @Test
    fun mapsPublishedCatalogMetadataWithoutPlaybackSource() = runTest {
        val repository = RemoteMovieRepository(
            FakeTvRemote(
                listOf(
                    MovieDto(
                        id = "movie-1",
                        title = "Interstellar",
                        description = "Exploración espacial",
                        year = 2014,
                        runtimeMinutes = 169,
                        ageRating = "+13",
                        genres = listOf("Ciencia ficción"),
                        cast = listOf("Matthew McConaughey"),
                        director = "Christopher Nolan",
                        posterUrl = "https://images.example/poster.jpg",
                        backdropUrl = "https://images.example/backdrop.jpg",
                        trailerUrl = "https://trailers.example/interstellar.mp4",
                        imdbRating = 8.7,
                        featured = true,
                    ),
                ),
            ),
        )

        val movie = (repository.getMovies("profile-1") as AppResult.Success).value.single()

        assertEquals("Interstellar", movie.title)
        assertEquals(10_140L, movie.durationSeconds)
        assertEquals(listOf("Ciencia ficción"), movie.genres)
        assertEquals(8.7, movie.rating)
        assertEquals(true, movie.featured)
        assertEquals("https://trailers.example/interstellar.mp4", movie.trailerUrl)
    }

    @Test
    fun mapsNetworkFailure() = runTest {
        val repository = RemoteMovieRepository(FakeTvRemote(error = IOException("offline")))

        assertEquals(AppResult.Failure(AppError.NetworkUnavailable), repository.getMovies("profile-1"))
    }

    @Test
    fun mapsOptionalPlayerMetadata() = runTest {
        val repository = RemoteMovieRepository(
            FakeTvRemote(
                listOf(
                    MovieDto(
                        id = "movie-1", title = "Interstellar",
                        contentAdvisories = listOf("Temas intensos"),
                        videoPresentation = VideoPresentationDto("HD", "HDR10"),
                    ),
                ),
            ),
        )

        val movie = (repository.getMovies("profile-1") as AppResult.Success).value.single()

        assertEquals(listOf("Temas intensos"), movie.advisories.map { it.label })
        assertEquals("HD", movie.videoPresentation?.resolutionLabel)
        assertEquals("HDR10", movie.videoPresentation?.dynamicRangeLabel)
    }

    private class FakeTvRemote(
        private val values: List<MovieDto> = emptyList(),
        private val error: Throwable? = null,
    ) : TvRemoteDataSource {
        override suspend fun movies(profileId: String): List<MovieDto> {
            error?.let { throw it }
            return values
        }

        override suspend fun createPlayback(request: com.tecnocable.go.data.remote.tv.CreatePlaybackDto) = error("unused")
        override suspend fun heartbeat(playbackId: String) = Unit
        override suspend fun release(playbackId: String) = Unit
    }
}
