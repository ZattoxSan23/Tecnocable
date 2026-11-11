package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.domain.model.Movie

data class CatalogPage<T>(val items: List<T>, val nextCursor: String?)

interface MovieRepository {
    suspend fun getMovies(profileId: String): AppResult<List<Movie>>
    suspend fun getMovie(profileId: String, movieId: String): AppResult<Movie>
    suspend fun searchMovies(profileId: String, query: String, genre: String?, cursor: String?, limit: Int = 24): AppResult<CatalogPage<Movie>> =
        AppResult.Failure(AppError.ContentUnavailable)
}
