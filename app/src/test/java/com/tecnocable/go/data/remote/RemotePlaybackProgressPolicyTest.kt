package com.tecnocable.go.data.remote

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.tv.RemotePlaybackProgressRepository
import com.tecnocable.go.data.remote.tv.SaveProgressDto
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.domain.model.ContentType
import com.tecnocable.go.domain.model.PlaybackProgress
import java.time.Instant
import kotlinx.coroutines.test.runTest
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Test
import retrofit2.Response

class RemotePlaybackProgressPolicyTest {
    @Test fun saveProgressMapsServerPolicyCodes() = runTest {
        val progress = PlaybackProgress("profile", ContentType.MOVIE, "movie", 30, 100, Instant.EPOCH, false)
        for ((status, code, expected) in listOf(
            Triple(403, "PARENTAL_AUTHORIZATION_REQUIRED", AppError.ParentalAuthorizationRequired),
            Triple(403, "PROFILE_UNLOCK_REQUIRED", AppError.ProfileUnlockRequired),
            Triple(403, "PARENTAL_SETUP_REQUIRED", AppError.ParentalSetupRequired),
            Triple(404, "CONTENT_UNAVAILABLE", AppError.ContentUnavailable),
            Triple(401, "UNAUTHORIZED", AppError.Unauthorized),
        )) {
            val remote = object : TvRemoteDataSource {
                override suspend fun saveProgress(request: SaveProgressDto): Response<Unit> =
                    Response.error(status, """{"error":{"code":"$code","message":"denied"}}""".toResponseBody())
                override suspend fun createPlayback(request: com.tecnocable.go.data.remote.tv.CreatePlaybackDto) = error("unused")
                override suspend fun heartbeat(playbackId: String) = Unit
                override suspend fun release(playbackId: String) = Unit
            }
            assertEquals(code, AppResult.Failure(expected), RemotePlaybackProgressRepository(remote).saveProgress(progress))
        }
    }
}
