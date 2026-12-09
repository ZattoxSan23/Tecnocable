package com.tecnocable.go.data.remote

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.remote.auth.AuthRemoteDataSource
import com.tecnocable.go.data.remote.auth.AuthRemoteException
import com.tecnocable.go.data.remote.auth.AuthSessionDto
import com.tecnocable.go.data.remote.auth.CustomerDto
import com.tecnocable.go.data.remote.auth.PlanDto
import com.tecnocable.go.data.remote.auth.ProfileDto
import com.tecnocable.go.data.remote.auth.RemoteAuthRepository
import com.tecnocable.go.data.remote.auth.TokenStore
import com.tecnocable.go.data.remote.tv.InMemoryParentalGrantStore
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.data.remote.tv.CreatePlaybackDto
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.model.Session
import java.time.Instant
import java.io.IOException
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class RemoteAuthRepositoryTest {
    @Test fun loginWithNoProfilesKeepsSessionForTvFirstSetup() = runTest {
        val response = validResponse().copy(profiles = emptyList())
        val repository = RemoteAuthRepository(FakeAuthRemoteDataSource(response), FakeSessionStore(), FakeTokenStore(), InMemoryParentalGrantStore(), NoopTvRemote())
        val result = repository.login("12345678", "123456")
        assertEquals("", (result as AppResult.Success).value.activeProfileId)
    }

    @Test
    fun loginPersistsTokensAndMapsThePlatformNeutralSession() = runTest {
        val remote = FakeAuthRemoteDataSource(result = validResponse())
        val sessionStore = FakeSessionStore()
        val tokenStore = FakeTokenStore()
        val repository = RemoteAuthRepository(remote, sessionStore, tokenStore, InMemoryParentalGrantStore(), NoopTvRemote())

        val result = repository.login("12345678", "123456")

        val session = (result as AppResult.Success).value
        assertEquals("customer-123", session.user.id)
        assertEquals("Plan Familiar", session.user.plan.name)
        assertEquals(3, session.user.plan.maxConcurrentStreams)
        assertEquals("profile-adult", session.activeProfileId)
        assertEquals(session, sessionStore.current.value)
        assertEquals("access", tokenStore.accessToken)
        assertEquals("refresh", tokenStore.refreshToken)
    }

    @Test
    fun loginMapsBackendErrorCodesWithoutLeakingTransportDetails() = runTest {
        val repository = RemoteAuthRepository(
            FakeAuthRemoteDataSource(error = AuthRemoteException(401, "INVALID_CREDENTIALS")),
            FakeSessionStore(),
            FakeTokenStore(),
            InMemoryParentalGrantStore(),
            NoopTvRemote(),
        )

        assertEquals(AppResult.Failure(AppError.InvalidCredentials), repository.login("12345678", "bad"))
    }

    @Test
    fun loginMapsGatewayFailuresWithoutJsonToNetworkUnavailable() = runTest {
        val repository = RemoteAuthRepository(
            FakeAuthRemoteDataSource(error = AuthRemoteException(502, null)),
            FakeSessionStore(),
            FakeTokenStore(),
            InMemoryParentalGrantStore(),
            NoopTvRemote(),
        )

        assertEquals(AppResult.Failure(AppError.NetworkUnavailable), repository.login("12345678", "123456"))
    }

    @Test
    fun loginMapsIoFailuresToNetworkUnavailable() = runTest {
        val repository = RemoteAuthRepository(
            FakeAuthRemoteDataSource(error = IOException("offline")),
            FakeSessionStore(),
            FakeTokenStore(),
            InMemoryParentalGrantStore(),
            NoopTvRemote(),
        )

        assertEquals(AppResult.Failure(AppError.NetworkUnavailable), repository.login("12345678", "123456"))
    }

    @Test
    fun logoutClearsTokensAndTheLocalSession() = runTest {
        val sessionStore = FakeSessionStore().apply { saveSession(expectedSession()) }
        val tokenStore = FakeTokenStore().apply { save("access", "refresh") }
        val repository = RemoteAuthRepository(FakeAuthRemoteDataSource(validResponse()), sessionStore, tokenStore, InMemoryParentalGrantStore(), NoopTvRemote())

        assertEquals(AppResult.Success(Unit), repository.logout())
        assertNull(sessionStore.current.value)
        assertNull(tokenStore.accessToken)
        assertNull(tokenStore.refreshToken)
    }

    @Test
    fun logoutAlsoClearsTheProcessOnlyParentalGrant() = runTest {
        val remote = object : TvRemoteDataSource {
            var revoked: Pair<String, String>? = null
            var managementRevoked = false
            override suspend fun revokeParentalGrant(profileId: String, token: String) { revoked = profileId to token }
            override suspend fun revokeProfileManagement() { managementRevoked = true }
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        }
        val grants = InMemoryParentalGrantStore().apply {
            save(ParentalGrant("opaque-grant", Instant.now().plusSeconds(60), "profile-adult"))
        }
        val repository = RemoteAuthRepository(
            FakeAuthRemoteDataSource(validResponse()),
            FakeSessionStore().apply { saveSession(expectedSession()) },
            FakeTokenStore(),
            grants,
            remote,
        )

        assertEquals(AppResult.Success(Unit), repository.logout())

        assertNull(grants.currentTokenForPlayback())
        assertEquals("profile-adult" to "opaque-grant", remote.revoked)
        assertEquals(true, remote.managementRevoked)
    }

    private class FakeAuthRemoteDataSource(
        private val result: AuthSessionDto? = null,
        private val error: Throwable? = null,
    ) : AuthRemoteDataSource {
        override suspend fun login(dni: String, password: String): AuthSessionDto {
            error?.let { throw it }
            return requireNotNull(result)
        }
    }

    private class NoopTvRemote : TvRemoteDataSource {
        override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
        override suspend fun heartbeat(playbackId: String) = Unit
        override suspend fun release(playbackId: String) = Unit
    }

    private class FakeSessionStore : SessionStore {
        val current = MutableStateFlow<Session?>(null)
        override fun observeSession(): Flow<Session?> = current
        override suspend fun saveSession(session: Session) { current.value = session }
        override suspend fun clearSession() { current.value = null }
        override suspend fun setActiveProfileId(profileId: String) {
            current.value = current.value?.copy(activeProfileId = profileId)
        }
    }

    private class FakeTokenStore : TokenStore {
        var accessToken: String? = null
        var refreshToken: String? = null
        override suspend fun save(accessToken: String, refreshToken: String) {
            this.accessToken = accessToken
            this.refreshToken = refreshToken
        }
        override suspend fun accessToken(): String? = accessToken
        override suspend fun refreshToken(): String? = refreshToken
        override suspend fun clear() {
            accessToken = null
            refreshToken = null
        }
    }

    private fun validResponse() = AuthSessionDto(
        accessToken = "access",
        refreshToken = "refresh",
        expiresInSeconds = 900,
        customer = CustomerDto(
            customerRef = "customer-123",
            displayName = "Cliente Demo",
            serviceStatus = "ACTIVE",
            plan = PlanDto("FAMILY", "Plan Familiar", 3),
        ),
        profiles = listOf(ProfileDto("profile-adult", "Principal", "ADULT", null, true)),
    )

    private fun expectedSession() = com.tecnocable.go.domain.model.Session(
        com.tecnocable.go.domain.model.User(
            "customer-123",
            "Cliente Demo",
            com.tecnocable.go.domain.model.Plan("FAMILY", "Plan Familiar", 3),
        ),
        "profile-adult",
    )
}
