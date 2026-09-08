package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.RemoteApiException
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
        if (!response.isSuccessful) throw RemoteApiException(response.code(), response.errorBody()?.string())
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
        if (!response.isSuccessful) throw RemoteApiException(response.code(), response.errorBody()?.string())
        cache.update { values -> values.filterNot { it.profileId == progress.profileId && it.contentType == progress.contentType && it.contentId == progress.contentId } + progress }
    }

    override suspend fun listProgress(profileId: String): AppResult<List<PlaybackProgress>> = request {
        val response = remote.listProgress(profileId)
        if (!response.isSuccessful) throw RemoteApiException(response.code(), response.errorBody()?.string())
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

    private suspend fun <T> request(block: suspend () -> T): AppResult<T> = try {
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
