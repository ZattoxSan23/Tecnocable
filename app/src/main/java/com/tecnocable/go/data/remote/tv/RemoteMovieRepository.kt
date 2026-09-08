package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.domain.model.ContentAdvisory
import com.tecnocable.go.domain.model.VideoPresentation
import com.tecnocable.go.domain.repository.MovieRepository
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.CancellationException

class RemoteMovieRepository @Inject constructor(private val remote: TvRemoteDataSource) : MovieRepository {
    override suspend fun getMovies(profileId: String): AppResult<List<Movie>> = result {
        remote.movies(profileId).map { it.toDomain() }
    }

    override suspend fun getMovie(profileId: String, movieId: String): AppResult<Movie> = when (val movies = getMovies(profileId)) {
        is AppResult.Failure -> movies
        is AppResult.Success -> movies.value.firstOrNull { it.id == movieId }
            ?.let { AppResult.Success(it) }
            ?: AppResult.Failure(AppError.ContentUnavailable)
    }

    private fun MovieDto.toDomain() = Movie(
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
        isAdult = ageRating.contains("18"),
        rating = imdbRating,
        featured = featured,
        trailerUrl = trailerUrl,
        advisories = contentAdvisories.filter(String::isNotBlank).map { label -> ContentAdvisory(label, label) },
        videoPresentation = videoPresentation.toDomain(),
    )

    private fun VideoPresentationDto?.toDomain() = this?.let { presentation ->
        val resolution = presentation.resolution?.takeIf(String::isNotBlank)
        val dynamicRange = presentation.dynamicRange?.takeIf(String::isNotBlank)
        if (resolution == null && dynamicRange == null) null else VideoPresentation(resolution, dynamicRange)
    }

    private suspend fun <T> result(block: suspend () -> T): AppResult<T> = try {
        AppResult.Success(block())
    } catch (error: CancellationException) {
        throw error
    } catch (_: IOException) {
        AppResult.Failure(AppError.NetworkUnavailable)
    } catch (error: RemoteApiException) {
        AppResult.Failure(if (error.statusCode == 401) AppError.Unauthorized else AppError.Unknown(error))
    } catch (error: Throwable) {
        AppResult.Failure(AppError.Unknown(error))
    }
}
