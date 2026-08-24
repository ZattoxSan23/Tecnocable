package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.FavoritesStore
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.domain.model.Session
import java.io.IOException
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.emptyFlow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Test

class MockPersistenceFailureTest {
    @Test
    fun authReturnsUnknownWhenSessionWriteFailsWithIoException() = runBlocking {
        val error = IOException("write failed")
        val repository = MockAuthRepository(FailingSessionStore(error))

        assertEquals(
            AppResult.Failure(AppError.Unknown(error)),
            repository.login(MockData.MOCK_DNI, MockData.MOCK_PASSWORD),
        )
    }

    @Test
    fun logoutReturnsUnknownWhenSessionClearFailsWithIoException() = runBlocking {
        val error = IOException("clear failed")
        val repository = MockAuthRepository(FailingSessionStore(error))

        assertEquals(
            AppResult.Failure(AppError.Unknown(error)),
            repository.logout(),
        )
    }

    @Test
    fun favoritesReturnsUnknownWhenPersistenceFailsWithIoException() = runBlocking {
        val error = IOException("write failed")
        val repository = MockFavoritesRepository(FailingFavoritesStore(error))

        assertEquals(
            AppResult.Failure(AppError.Unknown(error)),
            repository.setFavorite(MockData.ADULT_PROFILE_ID, "channel-01", true),
        )
    }

    @Test
    fun profileReturnsUnknownWhenActiveProfilePersistenceFailsWithIoException() = runBlocking {
        val error = IOException("write failed")
        val repository = MockProfileRepository(FailingSessionStore(error))

        assertEquals(
            AppResult.Failure(AppError.Unknown(error)),
            repository.setActiveProfile(MockData.KIDS_PROFILE_ID),
        )
    }

    private class FailingSessionStore(
        private val error: IOException,
    ) : SessionStore {
        override fun observeSession(): Flow<Session?> = flowOf(MockData.defaultSession)

        override suspend fun saveSession(session: Session) = throw error

        override suspend fun clearSession() = throw error

        override suspend fun setActiveProfileId(profileId: String) = throw error
    }

    private class FailingFavoritesStore(
        private val error: IOException,
    ) : FavoritesStore {
        override fun observeFavoriteIds(profileId: String): Flow<Set<String>> = emptyFlow()

        override suspend fun setFavorite(profileId: String, channelId: String, favorite: Boolean) = throw error
    }
}
