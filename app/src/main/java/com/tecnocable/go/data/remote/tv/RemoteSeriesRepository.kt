package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.domain.model.Episode
import com.tecnocable.go.domain.model.ContentAdvisory
import com.tecnocable.go.domain.model.Season
import com.tecnocable.go.domain.model.SeasonEpisodes
import com.tecnocable.go.domain.model.Trailer
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.model.SeriesDetail
import com.tecnocable.go.domain.model.NextEpisode
import com.tecnocable.go.domain.model.VideoPresentation
import com.tecnocable.go.domain.repository.SeriesRepository
import com.tecnocable.go.domain.repository.CatalogPage
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.CancellationException

class RemoteSeriesRepository @Inject constructor(private val remote: TvRemoteDataSource) : SeriesRepository {
    override suspend fun getSeries(profileId: String) = result {
        remote.series(profileId).map {
            it.toSeries()
        }
    }
    override suspend fun searchSeries(profileId: String, query: String, genre: String?, cursor: String?, limit: Int): AppResult<CatalogPage<Series>> = result {
        remote.searchSeries(profileId, query, genre, cursor, limit).let { page ->
            CatalogPage(page.items.map { it.toSeries() }, page.nextCursor?.takeIf(String::isNotBlank))
        }
    }
    override suspend fun getSeriesDetail(profileId: String, seriesId: String) = result {
        remote.seriesDetail(profileId, seriesId).toDetail()
    }
    override suspend fun getSimilarSeries(profileId: String, seriesId: String) = result {
        remote.similarSeries(profileId, seriesId)
            .asSequence()
            .filter { it.id != seriesId }
            .take(6)
            .map { it.toSeries() }
            .toList()
    }
    override suspend fun getEpisode(profileId: String, episodeId: String) = result {
        remote.episode(profileId, episodeId).toEpisode()
    }
    override suspend fun getNextEpisode(profileId: String, episodeId: String) = result {
        remote.nextEpisode(profileId, episodeId).let {
            NextEpisode(it.id, it.title, it.seasonNumber, it.episodeNumber, it.adult)
        }
    }
    private fun SeriesDto.toSeries() = Series(
        id = id,
        title = title,
        description = description,
        posterUrl = posterUrl,
        backdropUrl = backdropUrl,
        year = year,
        ageRating = ageRating,
        genres = genres,
        cast = cast,
        isAdult = adult,
        featured = featured,
        firstEpisodeId = firstEpisodeId?.takeIf(String::isNotBlank),
        trailerUrl = trailerUrl?.takeIf { url -> url.startsWith("https://") && !url.contains("youtube.com") && !url.contains("youtu.be") },
        trailerPreviewUrl = trailerPreviewUrl?.takeIf { Trailer.fromApi("DIRECT", null, it, "UNCHECKED") != null },
        trailer = trailer?.let { Trailer.fromApi(it.provider, it.videoId, it.url, it.status) },
        advisories = contentAdvisories.toAdvisories(),
        videoPresentation = videoPresentation.toDomain(),
    )
    private fun SeriesDto.toDetail() = SeriesDetail(
        series = toSeries(),
        seasons = seasons.map { season ->
            SeasonEpisodes(
                season = Season(season.id, id, season.seasonNumber, season.title),
                episodes = season.episodes.map { it.toEpisode() },
            )
        },
    )
    private fun EpisodeDto.toEpisode() = Episode(
        id = id,
        seasonId = seasonId.orEmpty(),
        number = episodeNumber,
        title = title,
        description = description,
        durationSeconds = runtimeMinutes?.toLong()?.times(60),
        thumbnailUrl = thumbnailUrl ?: artworkUrl,
        seriesTitle = seriesTitle,
        seasonNumber = seasonNumber,
        introStartSeconds = introStartSeconds,
        introEndSeconds = introEndSeconds,
        creditsStartSeconds = creditsStartSeconds?.takeIf { seconds -> seconds > 0 },
        playable = playable,
        seriesId = seriesId,
        isAdult = adult,
        ageRating = ageRating,
        advisories = contentAdvisories.toAdvisories(),
        videoPresentation = videoPresentation.toDomain(),
    )
    private fun List<String>.toAdvisories() = filter(String::isNotBlank).map { label ->
        ContentAdvisory(label = label, code = label)
    }
    private fun VideoPresentationDto?.toDomain() = this?.let { presentation ->
        val resolution = presentation.resolution?.takeIf(String::isNotBlank)
        val dynamicRange = presentation.dynamicRange?.takeIf(String::isNotBlank)
        if (resolution == null && dynamicRange == null) null else VideoPresentation(resolution, dynamicRange)
    }
    private suspend fun <T> result(block: suspend () -> T): AppResult<T> = try {
        AppResult.Success(block())
    } catch (error: CancellationException) { throw error }
    catch (_: IOException) { AppResult.Failure(AppError.NetworkUnavailable) }
    catch (error: RemoteApiException) { AppResult.Failure(if (error.statusCode == 401) AppError.Unauthorized else AppError.ContentUnavailable) }
    catch (error: Throwable) { AppResult.Failure(AppError.Unknown(error)) }
}
