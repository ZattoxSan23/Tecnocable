package com.tecnocable.go.data.local

import com.tecnocable.go.domain.model.Session
import kotlinx.coroutines.flow.Flow

interface SessionStore {
    fun observeSession(): Flow<Session?>

    suspend fun saveSession(session: Session)

    suspend fun clearSession()

    suspend fun setActiveProfileId(profileId: String)
}
