package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.RankedMovie

interface TopMoviesRepository {
    suspend fun getTopMovies(profileId: String): AppResult<List<RankedMovie>>
}
