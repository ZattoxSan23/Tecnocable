package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.RankedMovie
import com.tecnocable.go.domain.repository.TopMoviesRepository
import javax.inject.Inject

/** The mock catalog has no VOD fixtures yet, so its Top 10 is intentionally empty. */
class MockTopMoviesRepository @Inject constructor() : TopMoviesRepository {
    override suspend fun getTopMovies(profileId: String): AppResult<List<RankedMovie>> =
        if (MockData.profileById(profileId) == null) AppResult.Failure(AppError.Unauthorized)
        else AppResult.Success(emptyList())
}
