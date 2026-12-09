package com.tecnocable.go.data.remote

import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.remote.tv.CreatePlaybackDto
import com.tecnocable.go.data.remote.tv.InMemoryParentalGrantStore
import com.tecnocable.go.data.remote.tv.InMemoryProfileEntryStore
import com.tecnocable.go.data.remote.tv.InMemoryProfileManagementGrantStore
import com.tecnocable.go.data.remote.tv.ProfileExitCoordinator
import com.tecnocable.go.data.remote.tv.ProfileUnlockDto
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import java.time.Instant
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ProfileExitCoordinatorTest {
    @Test fun closingTvImmediatelyClearsProofsAndRevokesThemForCurrentSession() = runTest {
        val entry = InMemoryProfileEntryStore()
        val management = InMemoryProfileManagementGrantStore()
        val adult = InMemoryParentalGrantStore()
        val expiry = Instant.now().plusSeconds(600)
        entry.save("adult", ProfileUnlockDto("entry-proof", expiry.toString()))
        management.save(ProfileUnlockDto("management-proof", expiry.toString()))
        adult.save(ParentalGrant("adult-proof", expiry, "adult"))
        val remote = RecordingRemote()
        val coordinator = ProfileExitCoordinator(SelectedSession(), remote, entry, management, adult)

        val pending = coordinator.clearLocal()
        assertEquals(true, pending.requiresSelection)
        assertNull(entry.tokenFor("adult"))
        assertNull(management.token())
        assertNull(adult.currentTokenForPlayback("adult"))

        coordinator.revokeRemote(pending)
        assertEquals("adult", remote.entryRevoked)
        assertEquals("adult" to "adult-proof", remote.adultRevoked)
        assertEquals(true, remote.managementRevoked)
    }

    @Test fun leavingUnauthenticatedDeviceLoginDoesNotForceProfileSelection() {
        val coordinator = ProfileExitCoordinator(SelectedSession(), RecordingRemote(),
            InMemoryProfileEntryStore(), InMemoryProfileManagementGrantStore(), InMemoryParentalGrantStore())
        assertEquals(false, coordinator.clearLocal().requiresSelection)
    }

    private class SelectedSession : SessionStore {
        override fun observeSession(): Flow<Session?> = flowOf(Session(User("customer", "Cliente", Plan("basic", "Basic", 1)), "adult"))
        override suspend fun saveSession(session: Session) = Unit
        override suspend fun clearSession() = Unit
        override suspend fun setActiveProfileId(profileId: String) = Unit
    }

    private class RecordingRemote : TvRemoteDataSource {
        var entryRevoked: String? = null
        var adultRevoked: Pair<String, String>? = null
        var managementRevoked = false
        override suspend fun revokeProfileUnlock(profileId: String) { entryRevoked = profileId }
        override suspend fun revokeParentalGrant(profileId: String, token: String) { adultRevoked = profileId to token }
        override suspend fun revokeProfileManagement() { managementRevoked = true }
        override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
        override suspend fun heartbeat(playbackId: String) = Unit
        override suspend fun release(playbackId: String) = Unit
    }
}
