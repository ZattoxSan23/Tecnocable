package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.data.remote.auth.ApiErrorEnvelope
import com.tecnocable.go.domain.model.ContentType
import com.tecnocable.go.domain.model.PlaybackProgress
import com.tecnocable.go.domain.repository.PlaybackProgressRepository
import java.io.IOException
import java.time.Instant
import javax.inject.Inject
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import retrofit2.Response

@Serializable
data class ProgressDto(
    val profile_id: String,
    val content_type: String,
    val content_id: String,
    val position_seconds: Long,
    val duration_seconds: Long,
    val updated_at: String,
    val completed: Boolean,
    val progress_pct: Double,
)

@Serializable data class ProgressListDto(val items: List<ProgressDto>)

@Serializable
data class SaveProgressDto(
    val profile_id: String,
    val content_type: String,
    val content_id: String,
    val position_seconds: Long,
    val duration_seconds: Long,
)

class RemotePlaybackProgressRepository @Inject constructor(
    private val remote: TvRemoteDataSource,
) : PlaybackProgressRepository {
    private val cache = MutableStateFlow<List<PlaybackProgress>>(emptyList())

    override suspend fun getProgress(profileId: String, contentType: ContentType, contentId: String): AppResult<PlaybackProgress?> = request {
        val response = remote.getProgress(profileId, contentType.name, contentId)
        if (response.code() == 204) return@request null
        if (!response.isSuccessful) throw response.apiError()
        response.body()?.toDomain() ?: throw IllegalStateException("Empty progress response")
    }

    override suspend fun saveProgress(progress: PlaybackProgress): AppResult<Unit> = request {
        val response = remote.saveProgress(
            SaveProgressDto(
                profile_id = progress.profileId,
                content_type = progress.contentType.name,
                content_id = progress.contentId,
                position_seconds = progress.positionSeconds,
                duration_seconds = progress.durationSeconds,
            ),
        )
        if (!response.isSuccessful) throw response.apiError()
        cache.update { values -> values.filterNot { it.profileId == progress.profileId && it.contentType == progress.contentType && it.contentId == progress.contentId } + progress }
    }

    override suspend fun listProgress(profileId: String): AppResult<List<PlaybackProgress>> = request {
        val response = remote.listProgress(profileId)
        if (!response.isSuccessful) throw response.apiError()
        val values = response.body()?.items?.map { it.toDomain() } ?: emptyList()
        cache.update { current -> current.filterNot { it.profileId == profileId } + values }
        values
    }

    override fun observeProgress(profileId: String): Flow<List<PlaybackProgress>> =
        cache.map { values -> values.filter { it.profileId == profileId } }

    private fun ProgressDto.toDomain() = PlaybackProgress(
        profileId = profile_id,
        contentType = ContentType.valueOf(content_type),
        contentId = content_id,
        positionSeconds = position_seconds,
        durationSeconds = duration_seconds,
        updatedAt = Instant.parse(updated_at),
        completed = completed,
    )

    private fun Response<*>.apiError(): RemoteApiException {
        val code = errorBody()?.string()?.let { body ->
            runCatching { Json.decodeFromString<ApiErrorEnvelope>(body).error.code }.getOrNull()
        }
        return RemoteApiException(code(), code)
    }

    private suspend fun <T> request(block: suspend () -> T): AppResult<T> = try {
        AppResult.Success(block())
    } catch (error: CancellationException) {
        throw error
    } catch (_: IOException) {
        AppResult.Failure(AppError.NetworkUnavailable)
    } catch (error: RemoteApiException) {
        AppResult.Failure(when {
            error.statusCode == 401 -> AppError.Unauthorized
            error.errorCode == "PARENTAL_AUTHORIZATION_REQUIRED" -> AppError.ParentalAuthorizationRequired
            error.errorCode == "PROFILE_UNLOCK_REQUIRED" -> AppError.ProfileUnlockRequired
            error.errorCode == "PARENTAL_SETUP_REQUIRED" -> AppError.ParentalSetupRequired
            error.errorCode == "CONTENT_UNAVAILABLE" || error.errorCode == "CONTENT_NOT_FOUND" -> AppError.ContentUnavailable
            else -> AppError.Unknown(error)
        })
    } catch (error: Throwable) {
        AppResult.Failure(AppError.Unknown(error))
    }
}
