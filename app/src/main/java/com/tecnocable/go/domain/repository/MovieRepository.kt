package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Movie

interface MovieRepository {
    suspend fun getMovies(profileId: String): AppResult<List<Movie>>
    suspend fun getMovie(profileId: String, movieId: String): AppResult<Movie>
}
