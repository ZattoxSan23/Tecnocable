package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.repository.AuthRepository
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.flow.Flow

class MockAuthRepository @Inject constructor(
    private val sessionStore: SessionStore,
) : AuthRepository {
    override fun observeSession(): Flow<Session?> = sessionStore.observeSession()

    override suspend fun login(dni: String, password: String): AppResult<Session> {
        if (dni != MockData.MOCK_DNI || password != MockData.MOCK_PASSWORD) {
            return AppResult.Failure(AppError.InvalidCredentials)
        }
        return try {
            sessionStore.saveSession(MockData.defaultSession)
            AppResult.Success(MockData.defaultSession)
        } catch (error: IOException) {
            AppResult.Failure(AppError.Unknown(error))
        }
    }

    override suspend fun logout(): AppResult<Unit> {
        return try {
            sessionStore.clearSession()
            AppResult.Success(Unit)
        } catch (error: IOException) {
            AppResult.Failure(AppError.Unknown(error))
        }
    }
}
