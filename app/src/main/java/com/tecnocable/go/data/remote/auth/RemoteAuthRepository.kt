package com.tecnocable.go.data.remote.auth

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.remote.tv.InMemoryParentalGrantStore
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.repository.AuthRepository
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.Flow

class RemoteAuthRepository @Inject constructor(
    private val remote: AuthRemoteDataSource,
    private val sessions: SessionStore,
    private val tokens: TokenStore,
    private val grants: InMemoryParentalGrantStore,
) : AuthRepository {
    override fun observeSession(): Flow<Session?> = sessions.observeSession()

    override suspend fun login(dni: String, password: String): AppResult<Session> = try {
        val response = remote.login(dni, password)
        val session = response.toSession() ?: return AppResult.Failure(AppError.Unauthorized)
        tokens.save(response.accessToken, response.refreshToken)
        sessions.saveSession(session)
        AppResult.Success(session)
    } catch (error: CancellationException) {
        throw error
        } catch (error: AuthRemoteException) {
            AppResult.Failure(
                when {
                    error.errorCode == "INVALID_CREDENTIALS" -> AppError.InvalidCredentials
                    error.errorCode == "CUSTOMER_INACTIVE" -> AppError.CustomerInactive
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
        grants.clear()
        tokens.clear()
        sessions.clearSession()
        AppResult.Success(Unit)
    } catch (error: CancellationException) {
        throw error
    } catch (error: Throwable) {
        AppResult.Failure(AppError.Unknown(error))
    }
}
