package com.tecnocable.go.data.remote

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.remote.tv.CreatePlaybackDto
import com.tecnocable.go.data.remote.tv.InMemoryParentalGrantStore
import com.tecnocable.go.data.remote.tv.ParentalSettingsDto
import com.tecnocable.go.data.remote.tv.RemoteParentalRepository
import com.tecnocable.go.data.remote.tv.UnavailableParentalRepository
import com.tecnocable.go.data.remote.tv.RemoteProfileRepository
import com.tecnocable.go.data.remote.tv.ProfileUnlockDto
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.data.remote.auth.ProfileDto
import com.tecnocable.go.domain.model.MaturityLevel
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Test
import java.time.Instant

class RemoteProfileRepositoryTest {
    @Test fun lockedProfileRequiresIndependentEntryUnlockNotAdultGrant() = runTest {
        val remote = SelectionRemote()
        val sessions = SessionWithUser()
        val grants = InMemoryParentalGrantStore()
        val repository = RemoteProfileRepository(remote, sessions, RemoteParentalRepository(remote, grants))

        assertEquals(AppResult.Failure(AppError.ParentalAuthorizationRequired), repository.setActiveProfile("adult"))
        assertEquals(null, sessions.selectedProfileId)
        assertEquals(AppResult.Success(Unit), repository.unlockProfile("adult", "1234"))
        assertEquals(AppResult.Success(Unit), repository.setActiveProfile("adult"))
        assertEquals("adult", sessions.selectedProfileId)
    }
    @Test fun adultContentGrantNeverUnlocksProfileEntry() = runTest {
        val remote = SelectionRemote()
        val sessions = SessionWithUser()
        var now = Instant.parse("2026-09-20T12:00:00Z")
        val grants = InMemoryParentalGrantStore { now }
        val repository = RemoteProfileRepository(remote, sessions, RemoteParentalRepository(remote, grants))

        assertEquals(AppResult.Failure(AppError.ParentalAuthorizationRequired), repository.setActiveProfile("adult"))
        assertEquals(null, sessions.selectedProfileId)
        grants.save(ParentalGrant("opaque-grant", now.plusSeconds(60)))
        assertEquals(AppResult.Failure(AppError.ParentalAuthorizationRequired), repository.setActiveProfile("adult"))
        assertEquals(null, sessions.selectedProfileId)
        now = now.plusSeconds(60)
        sessions.selectedProfileId = null
        assertEquals(AppResult.Failure(AppError.ParentalAuthorizationRequired), repository.setActiveProfile("adult"))
        assertEquals(null, sessions.selectedProfileId)
    }

    @Test fun adultSelectionDependsOnProfilePinNotAdultContentSettings() = runTest {
        val remote = SelectionRemote()
        val sessions = SessionWithUser()
        val repository = RemoteProfileRepository(remote, sessions, RemoteParentalRepository(remote, InMemoryParentalGrantStore()))
        for (settings in listOf(ParentalSettingsDto(true, false, true), ParentalSettingsDto(true, true, false))) {
            remote.settings = settings
            assertEquals(AppResult.Failure(AppError.ParentalAuthorizationRequired), repository.setActiveProfile("adult"))
        }
    }

    @Test fun kidsSelectionDoesNotDependOnParentalSettingsAvailability() = runTest {
        val remote = SelectionRemote()
        remote.settingsFailure = java.io.IOException("offline")
        val sessions = SessionWithUser()
        val repository = RemoteProfileRepository(remote, sessions, RemoteParentalRepository(remote, InMemoryParentalGrantStore()))

        assertEquals(AppResult.Success(Unit), repository.setActiveProfile("kids"))
        assertEquals(true, remote.managementRevoked)
        assertEquals("kids", sessions.selectedProfileId)
        assertEquals(AppResult.Failure(AppError.ParentalAuthorizationRequired), repository.setActiveProfile("adult"))
        assertEquals("kids", sessions.selectedProfileId)
    }

    @Test fun profile401IsReportedAsUnauthorized() = runTest {
        val repository = RemoteProfileRepository(UnauthorizedRemote(), SessionWithUser(), UnavailableParentalRepository())

        assertEquals(AppResult.Failure(AppError.Unauthorized), repository.getProfiles())
    }

    @Test fun mapsOnlySupportedMaturityLevelsFromTheProfileResponse() = runTest {
        val repository = RemoteProfileRepository(
            object : TvRemoteDataSource {
                override suspend fun profiles() = listOf(
                    ProfileDto("profile-kids", "Peques", "KIDS", null, false, maturityLevel = 7),
                )
                override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
                override suspend fun heartbeat(playbackId: String) = Unit
                override suspend fun release(playbackId: String) = Unit
            },
            SessionWithUser(),
            UnavailableParentalRepository(),
        )

        val profile = (repository.getProfiles() as AppResult.Success).value.single()

        assertEquals(MaturityLevel.SEVEN, profile.maturityLevel)
    }

    @Test fun rejectsAnUnknownProfileTypeInsteadOfEscalatingItToAdult() = runTest {
        val repository = RemoteProfileRepository(
            object : TvRemoteDataSource {
                override suspend fun profiles() = listOf(
                    ProfileDto("profile-unknown", "Desconocido", "STAFF", null, false, maturityLevel = 18),
                )
                override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
                override suspend fun heartbeat(playbackId: String) = Unit
                override suspend fun release(playbackId: String) = Unit
            },
            SessionWithUser(),
            UnavailableParentalRepository(),
        )

        assertEquals(AppResult.Failure(AppError.ProfileValidationFailed), repository.getProfiles())
    }

    private class UnauthorizedRemote : TvRemoteDataSource {
        override suspend fun profiles() = throw RemoteApiException(401, "UNAUTHORIZED")
        override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
        override suspend fun heartbeat(playbackId: String) = Unit
        override suspend fun release(playbackId: String) = Unit
    }

    private class SelectionRemote : TvRemoteDataSource {
        var settings = ParentalSettingsDto(true, true, true)
        var settingsFailure: Exception? = null
        var managementRevoked = false
        override suspend fun revokeProfileManagement() { managementRevoked = true }
        override suspend fun profiles() = listOf(
            ProfileDto("adult", "Adulto", "ADULT", null, false, maturityLevel = 18, hasProfilePin = true),
            ProfileDto("kids", "Infantil", "KIDS", null, false, maturityLevel = 7),
        )
        override suspend fun parentalSettings(): ParentalSettingsDto {
            settingsFailure?.let { throw it }
            return settings
        }
        override suspend fun unlockProfile(profileId: String, pin: String) = ProfileUnlockDto("entry-proof", Instant.now().plusSeconds(3600).toString())
        override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
        override suspend fun heartbeat(playbackId: String) = Unit
        override suspend fun release(playbackId: String) = Unit
    }

    private class SessionWithUser : SessionStore {
        var selectedProfileId: String? = null
        override fun observeSession(): Flow<Session?> = flowOf(Session(User("customer", "Cliente", Plan("plan", "Plan", 2)), "profile"))
        override suspend fun saveSession(session: Session) = Unit
        override suspend fun clearSession() = Unit
        override suspend fun setActiveProfileId(profileId: String) { selectedProfileId = profileId }
    }
}
