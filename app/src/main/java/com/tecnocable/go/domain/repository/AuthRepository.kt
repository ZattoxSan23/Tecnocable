package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Session
import kotlinx.coroutines.flow.Flow

interface AuthRepository {
    fun observeSession(): Flow<Session?>

    suspend fun login(dni: String, password: String): AppResult<Session>

    suspend fun logout(): AppResult<Unit>
}
