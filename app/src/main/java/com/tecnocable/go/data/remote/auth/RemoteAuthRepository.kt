package com.tecnocable.go.data.remote.auth

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.remote.tv.InMemoryParentalGrantStore
import com.tecnocable.go.data.remote.tv.InMemoryProfileEntryStore
import com.tecnocable.go.data.remote.tv.InMemoryProfileManagementGrantStore
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.repository.AuthRepository
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.first

class RemoteAuthRepository @Inject constructor(
    private val remote: AuthRemoteDataSource,
    private val sessions: SessionStore,
    private val tokens: TokenStore,
    private val grants: InMemoryParentalGrantStore,
    private val tvRemote: TvRemoteDataSource,
    private val entry: InMemoryProfileEntryStore = InMemoryProfileEntryStore(),
    private val management: InMemoryProfileManagementGrantStore = InMemoryProfileManagementGrantStore(),
) : AuthRepository {
    override fun observeSession(): Flow<Session?> = sessions.observeSession()

    override suspend fun login(dni: String, password: String): AppResult<Session> = try {
        val response = remote.login(dni, password)
        val session = response.toSession() ?: return AppResult.Failure(AppError.Unauthorized)
        entry.clearAll()
        management.clear()
        grants.clear()
        tokens.save(response.accessToken, response.refreshToken, response.sessionId)
        sessions.saveSession(session)
        AppResult.Success(session)
    } catch (error: CancellationException) {
        throw error
        } catch (error: AuthRemoteException) {
            AppResult.Failure(
                when {
                    error.errorCode == "INVALID_CREDENTIALS" -> AppError.InvalidCredentials
                    error.errorCode == "CUSTOMER_INACTIVE" -> AppError.CustomerInactive
                    error.errorCode == "SERVICE_SUSPENDED" -> AppError.ServiceSuspended
                    error.errorCode == "SERVICE_CANCELLED" -> AppError.ServiceCancelled
                    error.errorCode == "SERVICE_EXPIRED" -> AppError.ServiceExpired
                    error.statusCode >= 500 || error.errorCode == null -> AppError.NetworkUnavailable
                    else -> AppError.Unauthorized
                },
            )
    } catch (_: IOException) {
        AppResult.Failure(AppError.NetworkUnavailable)
    } catch (error: Throwable) {
        AppResult.Failure(AppError.Unknown(error))
    }

    override suspend fun logout(): AppResult<Unit> = try {
        val profileId = sessions.observeSession().first()?.activeProfileId.orEmpty()
        val grantToken = grants.currentTokenForPlayback(profileId)
        grants.clear()
        val entryToken = entry.tokenFor(profileId)
        if (profileId.isNotBlank() && grantToken != null) {
            try {
                tvRemote.revokeParentalGrant(profileId, grantToken)
            } catch (error: CancellationException) {
                throw error
            } catch (_: Exception) {
                // Logout still clears the local credential when the network is unavailable.
            }
        }
        if (profileId.isNotBlank() && entryToken != null) {
            try {
                tvRemote.revokeProfileUnlock(profileId)
            } catch (error: CancellationException) {
                throw error
            } catch (_: Exception) {
                // Local proof is already gone; expiration handles offline revocation.
            }
        }
        entry.clearAll()
        try {
            tvRemote.revokeProfileManagement()
        } catch (error: CancellationException) {
            throw error
        } catch (_: Exception) {
            // Local management authorization is cleared even if the network is unavailable.
        }
        management.clear()
        tokens.clear()
        sessions.clearSession()
        AppResult.Success(Unit)
    } catch (error: CancellationException) {
        throw error
    } catch (error: Throwable) {
        AppResult.Failure(AppError.Unknown(error))
    }
}
