package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.model.ParentalSettings
import com.tecnocable.go.domain.repository.ParentalRepository
import java.io.IOException
import java.time.Instant
import javax.inject.Inject
import kotlinx.coroutines.CancellationException

class RemoteParentalRepository @Inject constructor(
    private val remote: TvRemoteDataSource,
    private val grants: InMemoryParentalGrantStore,
) : ParentalRepository {
    override suspend fun authorize(profileId: String, pin: String): AppResult<ParentalGrant> = authorizeInternal(profileId, pin)

    override suspend fun getSettings(): AppResult<ParentalSettings> = apiResult {
        remote.parentalSettings().let { ParentalSettings(it.pinConfigured, it.adultContentEnabled, it.lockAdultProfile) }
    }

    override suspend fun updateSettings(settings: ParentalSettings): AppResult<Unit> = apiResult {
        remote.updateParentalSettings(
            grants.currentTokenForPlayback(),
            UpdateParentalSettingsDto(settings.adultContentEnabled, settings.lockAdultProfile),
        )
        if (!settings.adultContentEnabled) grants.clear()
    }

    override suspend fun authorize(pin: String): AppResult<ParentalGrant> = authorizeInternal(null, pin)

    private suspend fun authorizeInternal(profileId: String?, pin: String): AppResult<ParentalGrant> = try {
        val response = if (profileId == null) remote.createParentalGrant(pin) else remote.createParentalGrant(profileId, pin)
        val expiry = runCatching { Instant.parse(response.expiresAt) }.getOrElse {
            return AppResult.Failure(AppError.PlaybackFailed)
        }
        val grant = ParentalGrant(response.token, expiry, profileId)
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
                error.errorCode == "PARENTAL_PIN_INVALID" -> AppError.ParentalPinInvalid
                error.errorCode == "PARENTAL_AUTHORIZATION_REQUIRED" -> AppError.ParentalAuthorizationRequired
                error.statusCode == 400 -> AppError.ParentalPinInvalid
                else -> AppError.PlaybackFailed
            },
        )
    } catch (_: Throwable) {
        AppResult.Failure(AppError.PlaybackFailed)
    }

    override fun currentGrantTokenForPlayback(): String? = grants.currentTokenForPlayback()

    override fun currentGrantTokenForPlayback(profileId: String): String? = grants.currentTokenForPlayback(profileId)

    override fun clearGrant() {
        grants.clear()
    }

    override suspend fun revokeGrant(profileId: String) {
        val token = grants.currentTokenForPlayback(profileId)
        grants.clear()
        if (token != null) {
            try {
                remote.revokeParentalGrant(profileId, token)
            } catch (error: CancellationException) {
                throw error
            } catch (_: Exception) {
                // The local grant is gone; a server-side grant expires at its short TTL.
            }
        }
    }

    private suspend fun <T> apiResult(block: suspend () -> T): AppResult<T> = try {
        AppResult.Success(block())
    } catch (error: CancellationException) {
        throw error
    } catch (_: IOException) {
        AppResult.Failure(AppError.NetworkUnavailable)
    } catch (error: RemoteApiException) {
        AppResult.Failure(
            when {
                error.statusCode == 401 || error.errorCode == "UNAUTHORIZED" -> AppError.Unauthorized
                error.errorCode == "PARENTAL_SETUP_REQUIRED" -> AppError.ParentalSetupRequired
                error.errorCode == "PARENTAL_AUTHORIZATION_REQUIRED" -> AppError.ParentalAuthorizationRequired
                else -> AppError.PlaybackFailed
            },
        )
    } catch (_: Throwable) {
        AppResult.Failure(AppError.PlaybackFailed)
    }
}
