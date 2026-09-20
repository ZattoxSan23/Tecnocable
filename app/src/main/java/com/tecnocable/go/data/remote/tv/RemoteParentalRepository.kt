package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.repository.ParentalRepository
import java.io.IOException
import java.time.Instant
import javax.inject.Inject
import kotlinx.coroutines.CancellationException

class RemoteParentalRepository @Inject constructor(
    private val remote: TvRemoteDataSource,
    private val grants: InMemoryParentalGrantStore,
) : ParentalRepository {
    override suspend fun authorize(pin: String): AppResult<ParentalGrant> = try {
        val response = remote.createParentalGrant(pin)
        val expiry = runCatching { Instant.parse(response.expiresAt) }.getOrElse {
            return AppResult.Failure(AppError.PlaybackFailed)
        }
        val grant = ParentalGrant(response.token, expiry)
        if (!grants.canStore(grant)) return AppResult.Failure(AppError.PlaybackFailed)
        grants.save(grant)
        AppResult.Success(grant)
    } catch (error: CancellationException) {
        throw error
    } catch (_: IOException) {
        AppResult.Failure(AppError.NetworkUnavailable)
    } catch (error: RemoteApiException) {
        AppResult.Failure(
            when {
                error.statusCode == 401 || error.errorCode == "UNAUTHORIZED" -> AppError.Unauthorized
                error.errorCode == "PARENTAL_SETUP_REQUIRED" -> AppError.ParentalSetupRequired
                error.statusCode == 400 || error.statusCode == 403 -> AppError.ParentalPinInvalid
                else -> AppError.PlaybackFailed
            },
        )
    } catch (_: Throwable) {
        AppResult.Failure(AppError.PlaybackFailed)
    }

    override fun currentGrantTokenForPlayback(): String? = grants.currentTokenForPlayback()

    override fun clearGrant() {
        grants.clear()
    }
}
