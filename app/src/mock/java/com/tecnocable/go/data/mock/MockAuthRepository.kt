package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.repository.AuthRepository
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
        sessionStore.saveSession(MockData.defaultSession)
        return AppResult.Success(MockData.defaultSession)
    }

    override suspend fun logout(): AppResult<Unit> {
        sessionStore.clearSession()
        return AppResult.Success(Unit)
    }
}
