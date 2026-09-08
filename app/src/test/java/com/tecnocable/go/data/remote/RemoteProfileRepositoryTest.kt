package com.tecnocable.go.data.remote

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.remote.tv.CreatePlaybackDto
import com.tecnocable.go.data.remote.tv.RemoteProfileRepository
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Test

class RemoteProfileRepositoryTest {
    @Test fun profile401IsReportedAsUnauthorized() = runTest {
        val repository = RemoteProfileRepository(UnauthorizedRemote(), SessionWithUser())

        assertEquals(AppResult.Failure(AppError.Unauthorized), repository.getProfiles())
    }

    private class UnauthorizedRemote : TvRemoteDataSource {
        override suspend fun profiles() = throw RemoteApiException(401, "UNAUTHORIZED")
        override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
        override suspend fun heartbeat(playbackId: String) = Unit
        override suspend fun release(playbackId: String) = Unit
    }

    private class SessionWithUser : SessionStore {
        override fun observeSession(): Flow<Session?> = flowOf(Session(User("customer", "Cliente", Plan("plan", "Plan", 2)), "profile"))
        override suspend fun saveSession(session: Session) = Unit
        override suspend fun clearSession() = Unit
        override suspend fun setActiveProfileId(profileId: String) = Unit
    }
}
