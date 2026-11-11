package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.domain.model.Episode
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.model.SeriesDetail
import com.tecnocable.go.domain.model.NextEpisode

interface SeriesRepository {
    suspend fun getSeries(profileId: String): AppResult<List<Series>>
    suspend fun getSeriesDetail(profileId: String, seriesId: String): AppResult<SeriesDetail>
    suspend fun getSimilarSeries(profileId: String, seriesId: String): AppResult<List<Series>> = AppResult.Success(emptyList())
    suspend fun getEpisode(profileId: String, episodeId: String): AppResult<Episode>
    suspend fun getNextEpisode(profileId: String, episodeId: String): AppResult<NextEpisode>
    suspend fun searchSeries(profileId: String, query: String, genre: String?, cursor: String?, limit: Int = 24): AppResult<CatalogPage<Series>> =
        AppResult.Failure(AppError.ContentUnavailable)
}
