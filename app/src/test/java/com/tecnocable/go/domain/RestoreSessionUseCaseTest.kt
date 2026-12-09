package com.tecnocable.go.domain

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.usecase.RestoreSessionUseCase
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class RestoreSessionUseCaseTest {
    @Test fun missingSessionStaysLoggedOut() = runTest {
        val auth = FakeAuthRepository(null)
        assertFalse(RestoreSessionUseCase(auth, FakeProfileRepository(AppResult.Success(emptyList())))())
    }

    @Test fun serverAcceptedSessionRestoresHome() = runTest {
        val auth = FakeAuthRepository(session())
        assertTrue(RestoreSessionUseCase(auth, FakeProfileRepository(AppResult.Success(listOf(profile()))))())
    }

    @Test fun unauthorizedStoredSessionIsClearedAndReturnsToLogin() = runTest {
        val auth = FakeAuthRepository(session())
        val restored = RestoreSessionUseCase(auth, FakeProfileRepository(AppResult.Failure(AppError.Unauthorized)))()
        assertFalse(restored)
        assertTrue(auth.loggedOut)
    }

    @Test fun temporaryNetworkFailureDoesNotDestroyValidStoredSession() = runTest {
        val auth = FakeAuthRepository(session())
        val restored = RestoreSessionUseCase(auth, FakeProfileRepository(AppResult.Failure(AppError.NetworkUnavailable)))()
        assertTrue(restored)
        assertFalse(auth.loggedOut)
    }

    private class FakeAuthRepository(initial: Session?) : AuthRepository {
        private val session = MutableStateFlow(initial)
        var loggedOut = false
        override fun observeSession(): Flow<Session?> = session
        override suspend fun login(dni: String, password: String) = error("unused")
        override suspend fun logout(): AppResult<Unit> {
            loggedOut = true
            session.value = null
            return AppResult.Success(Unit)
        }
    }

    private class FakeProfileRepository(private val result: AppResult<List<Profile>>) : ProfileRepository {
        override suspend fun getProfiles() = result
        override suspend fun getActiveProfile() = error("unused")
        override suspend fun setActiveProfile(profileId: String) = error("unused")
    }

    private fun session() = Session(User("customer", "Cliente", Plan("plan", "Plan", 2)), "profile")
    private fun profile() = Profile("profile", "customer", "Principal", com.tecnocable.go.domain.model.ProfileType.ADULT, "")
}
