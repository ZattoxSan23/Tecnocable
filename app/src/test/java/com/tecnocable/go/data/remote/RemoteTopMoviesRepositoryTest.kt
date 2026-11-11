package com.tecnocable.go.data.remote

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.tv.CreatePlaybackDto
import com.tecnocable.go.data.remote.tv.RankedMovieDto
import com.tecnocable.go.data.remote.tv.RemoteTopMoviesRepository
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Test

class RemoteTopMoviesRepositoryTest {
    @Test fun top18RatedMovieUsesExplicitAdultFlag() = runTest {
        val repository = RemoteTopMoviesRepository(object : TvRemoteDataSource {
            override suspend fun topMovies(profileId: String, limit: Int) = listOf(RankedMovieDto(1, 5, "m", "Drama", ageRating = "+18"))
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        })
        val movie = (repository.getTopMovies("profile-1") as AppResult.Success).value.single().movie
        assertEquals(false, movie.isAdult)
    }
    @Test fun mapsServerRankAndAggregateViewCountWithoutProfileHistory() = runTest {
        val repository = RemoteTopMoviesRepository(
            object : TvRemoteDataSource {
                override suspend fun topMovies(profileId: String, limit: Int) = listOf(
                    RankedMovieDto(
                        rank = 1,
                        viewCount = 42,
                        id = "movie-1",
                        title = "La película",
                    ),
                )
                override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
                override suspend fun heartbeat(playbackId: String) = Unit
                override suspend fun release(playbackId: String) = Unit
            },
        )

        val top = (repository.getTopMovies("profile-1") as AppResult.Success).value.single()

        assertEquals(1, top.rank)
        assertEquals(42L, top.viewCount)
        assertEquals("movie-1", top.movie.id)
    }
}
