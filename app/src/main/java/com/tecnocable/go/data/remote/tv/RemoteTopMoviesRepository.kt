package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.domain.model.ContentAdvisory
import com.tecnocable.go.domain.model.Trailer
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.domain.model.RankedMovie
import com.tecnocable.go.domain.model.VideoPresentation
import com.tecnocable.go.domain.repository.TopMoviesRepository
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.CancellationException

class RemoteTopMoviesRepository @Inject constructor(
    private val remote: TvRemoteDataSource,
) : TopMoviesRepository {
    override suspend fun getTopMovies(profileId: String): AppResult<List<RankedMovie>> = try {
        AppResult.Success(remote.topMovies(profileId, TOP_LIMIT).map { item ->
            RankedMovie(item.rank, item.viewCount, item.toMovie())
        })
    } catch (error: CancellationException) {
        throw error
    } catch (_: IOException) {
        AppResult.Failure(AppError.NetworkUnavailable)
    } catch (error: RemoteApiException) {
        AppResult.Failure(if (error.statusCode == 401) AppError.Unauthorized else AppError.ContentUnavailable)
    } catch (_: Throwable) {
        AppResult.Failure(AppError.PlaybackFailed)
    }

    private fun RankedMovieDto.toMovie() = Movie(
        id = id,
        title = title,
        description = description,
        posterUrl = posterUrl,
        backdropUrl = artworkUrl ?: backdropUrl,
        year = year,
        durationSeconds = runtimeMinutes?.toLong()?.times(60),
        ageRating = ageRating,
        genres = genres,
        cast = cast,
        director = director,
        isAdult = adult,
        rating = imdbRating,
        featured = featured,
        trailerUrl = trailerUrl?.takeIf { url -> url.startsWith("https://") && !url.contains("youtube.com") && !url.contains("youtu.be") },
        trailerPreviewUrl = trailerPreviewUrl?.takeIf { Trailer.fromApi("DIRECT", null, it, "UNCHECKED") != null },
        trailer = trailer?.let { Trailer.fromApi(it.provider, it.videoId, it.url, it.status) },
        advisories = contentAdvisories.filter(String::isNotBlank).map { label -> ContentAdvisory(label, label) },
        videoPresentation = videoPresentation.toDomain(),
    )

    private fun VideoPresentationDto?.toDomain() = this?.let { presentation ->
        val resolution = presentation.resolution?.takeIf(String::isNotBlank)
        val dynamicRange = presentation.dynamicRange?.takeIf(String::isNotBlank)
        if (resolution == null && dynamicRange == null) null else VideoPresentation(resolution, dynamicRange)
    }

    private companion object {
        const val TOP_LIMIT = 10
    }
}
