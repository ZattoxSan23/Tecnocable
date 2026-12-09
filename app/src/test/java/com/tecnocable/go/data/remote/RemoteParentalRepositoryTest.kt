package com.tecnocable.go.data.remote

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.data.remote.tv.CreatePlaybackDto
import com.tecnocable.go.data.remote.tv.InMemoryParentalGrantStore
import com.tecnocable.go.data.remote.tv.ParentalGrantDto
import com.tecnocable.go.data.remote.tv.ParentalSettingsDto
import com.tecnocable.go.data.remote.tv.UpdateParentalSettingsDto
import com.tecnocable.go.data.remote.tv.RemoteParentalRepository
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.model.ParentalSettings
import java.time.Instant
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Test

class RemoteParentalRepositoryTest {
    @Test fun profileSwitchRevokesServerGrantAndAlwaysClearsLocalToken() = runTest {
        val remote = object : TvRemoteDataSource {
            var revoked: Pair<String, String>? = null
            var offline = false
            override suspend fun revokeParentalGrant(profileId: String, token: String) {
                revoked = profileId to token
                if (offline) throw java.io.IOException("offline")
            }
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        }
        val store = InMemoryParentalGrantStore()
        val repository = RemoteParentalRepository(remote, store)
        store.save(ParentalGrant("token-1", Instant.now().plusSeconds(60), "adult"))
        repository.revokeGrant("adult")
        assertEquals("adult" to "token-1", remote.revoked)
        assertNull(repository.currentGrantTokenForPlayback())
        store.save(ParentalGrant("token-2", Instant.now().plusSeconds(60), "adult"))
        remote.offline = true
        repository.revokeGrant("adult")
        assertNull(repository.currentGrantTokenForPlayback())
    }

    @Test fun settingsMapsWithoutAPinValue() = runTest {
        val repository = RemoteParentalRepository(SettingsRemote(), InMemoryParentalGrantStore())

        assertEquals(AppResult.Success(ParentalSettings(true, true, true)), repository.getSettings())
        assertEquals(
            setOf("pinConfigured", "adultContentEnabled", "lockAdultProfile"),
            ParentalSettings::class.java.declaredFields
                .filterNot { it.isSynthetic || it.name.startsWith("$") }
                .map { it.name }
                .toSet(),
        )
    }

    @Test fun settingsUpdateUsesTheLiveGrantAndClearsItWhenAdultContentIsDisabled() = runTest {
        val remote = SettingsRemote()
        val store = InMemoryParentalGrantStore()
        store.save(ParentalGrant("opaque-grant", Instant.now().plusSeconds(60)))
        val repository = RemoteParentalRepository(remote, store)

        assertEquals(AppResult.Success(Unit), repository.updateSettings(ParentalSettings(true, true, false)))
        assertEquals("opaque-grant", remote.lastGrant)
        assertEquals(UpdateParentalSettingsDto(true, false), remote.lastSettings)
        assertEquals("opaque-grant", repository.currentGrantTokenForPlayback())

        assertEquals(AppResult.Success(Unit), repository.updateSettings(ParentalSettings(true, false, false)))
        assertNull(repository.currentGrantTokenForPlayback())
    }

    @Test fun settingsMapsBothParentalForbiddenCodesPrecisely() = runTest {
        val remote = SettingsRemote()
        val store = InMemoryParentalGrantStore()
        val repository = RemoteParentalRepository(remote, store)
        for ((code, expected) in listOf(
            "PARENTAL_SETUP_REQUIRED" to AppError.ParentalSetupRequired,
            "PARENTAL_AUTHORIZATION_REQUIRED" to AppError.ParentalAuthorizationRequired,
        )) {
            remote.failure = RemoteApiException(403, code)
            assertEquals(AppResult.Failure(expected), repository.getSettings())
            assertEquals(AppResult.Failure(expected), repository.updateSettings(ParentalSettings(true, true, true)))
        }
    }

    @Test fun settingsTransportFailuresStayDistinctFromPinErrors() = runTest {
        val remote = SettingsRemote()
        val repository = RemoteParentalRepository(remote, InMemoryParentalGrantStore())
        remote.failure = java.io.IOException("offline")
        assertEquals(AppResult.Failure(AppError.NetworkUnavailable), repository.getSettings())
        remote.failure = RemoteApiException(401, "UNAUTHORIZED")
        assertEquals(AppResult.Failure(AppError.Unauthorized), repository.getSettings())
    }

    @Test fun grantStoreMakesTheOpaqueTokenUnavailableAtItsExactExpiry() {
        var now = Instant.parse("2026-09-16T18:00:00Z")
        val store = InMemoryParentalGrantStore { now }
        store.save(ParentalGrant("opaque-grant", now.plusSeconds(60)))

        assertEquals("opaque-grant", store.currentTokenForPlayback())
        now = now.plusSeconds(60)

        assertNull(store.currentTokenForPlayback())
    }

    @Test fun grantStoreHasNoPersistentStorageDependency() {
        assertFalse(
            InMemoryParentalGrantStore::class.java.declaredFields.any { field ->
                field.type.name.contains("DataStore") || field.type.name.contains("Preferences")
            },
        )
    }

    @Test fun authorizingKeepsTheGrantOnlyInMemoryAndClearRevokesIt() = runTest {
        val store = InMemoryParentalGrantStore()
        val expiry = Instant.now().plusSeconds(15 * 60).toString()
        val repository = RemoteParentalRepository(
            remote = object : TvRemoteDataSource {
                override suspend fun createParentalGrant(pin: String) =
                    ParentalGrantDto("opaque-grant", expiry)
                override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
                override suspend fun heartbeat(playbackId: String) = Unit
                override suspend fun release(playbackId: String) = Unit
            },
            grants = store,
        )

        val result = repository.authorize("1234")

        assertEquals("opaque-grant", (result as AppResult.Success).value.token)
        assertEquals("opaque-grant", repository.currentGrantTokenForPlayback())
        repository.clearGrant()
        assertNull(repository.currentGrantTokenForPlayback())
    }

    @Test fun authorizationSendsAndRetainsTheOwningProfileId() = runTest {
        val remote = object : TvRemoteDataSource {
            var profileId: String? = null
            override suspend fun createParentalGrant(profileId: String, pin: String): ParentalGrantDto {
                this.profileId = profileId
                return ParentalGrantDto("opaque-grant", Instant.now().plusSeconds(60).toString())
            }
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        }
        val repository = RemoteParentalRepository(remote, InMemoryParentalGrantStore())

        val result = repository.authorize("adult-profile", "1234")

        assertEquals("adult-profile", remote.profileId)
        assertEquals("adult-profile", (result as AppResult.Success).value.profileId)
    }

    @Test fun rejectsBlankOrExpiredServerGrantsWithoutStoringThem() = runTest {
        var now = Instant.parse("2026-09-16T18:00:00Z")
        val store = InMemoryParentalGrantStore { now }
        val remote = object : TvRemoteDataSource {
            var response = ParentalGrantDto("", now.plusSeconds(60).toString())
            override suspend fun createParentalGrant(pin: String) = response
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        }
        val repository = RemoteParentalRepository(remote, store)

        assertEquals(AppResult.Failure(com.tecnocable.go.core.result.AppError.PlaybackFailed), repository.authorize("1234"))
        assertNull(store.currentTokenForPlayback())

        remote.response = ParentalGrantDto("opaque-grant", now.toString())
        assertEquals(AppResult.Failure(com.tecnocable.go.core.result.AppError.PlaybackFailed), repository.authorize("1234"))
        assertNull(store.currentTokenForPlayback())
    }

    @Test fun parentalSetupErrorIsNotReportedAsAnInvalidPin() = runTest {
        val repository = RemoteParentalRepository(
            remote = object : TvRemoteDataSource {
                override suspend fun createParentalGrant(pin: String): ParentalGrantDto {
                    throw RemoteApiException(403, "PARENTAL_SETUP_REQUIRED")
                }
                override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
                override suspend fun heartbeat(playbackId: String) = Unit
                override suspend fun release(playbackId: String) = Unit
            },
            grants = InMemoryParentalGrantStore(),
        )

        assertEquals(AppResult.Failure(AppError.ParentalSetupRequired), repository.authorize("1234"))
    }

    @Test fun parentalAuthorizationErrorIsNotReportedAsAnInvalidPin() = runTest {
        val repository = RemoteParentalRepository(
            remote = object : TvRemoteDataSource {
                override suspend fun createParentalGrant(profileId: String, pin: String): ParentalGrantDto {
                    throw RemoteApiException(403, "PARENTAL_AUTHORIZATION_REQUIRED")
                }
                override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
                override suspend fun heartbeat(playbackId: String) = Unit
                override suspend fun release(playbackId: String) = Unit
            },
            grants = InMemoryParentalGrantStore(),
        )

        assertEquals(AppResult.Failure(AppError.ParentalAuthorizationRequired), repository.authorize("adult", "1234"))
    }

    private class SettingsRemote : TvRemoteDataSource {
        var failure: Exception? = null
        var lastGrant: String? = null
        var lastSettings: UpdateParentalSettingsDto? = null
        override suspend fun parentalSettings(): ParentalSettingsDto {
            failure?.let { throw it }
            return ParentalSettingsDto(true, true, true)
        }
        override suspend fun updateParentalSettings(parentalGrant: String?, request: UpdateParentalSettingsDto) {
            failure?.let { throw it }
            lastGrant = parentalGrant
            lastSettings = request
        }
        override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
        override suspend fun heartbeat(playbackId: String) = Unit
        override suspend fun release(playbackId: String) = Unit
    }
}
