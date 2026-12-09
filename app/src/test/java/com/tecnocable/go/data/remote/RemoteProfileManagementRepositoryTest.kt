package com.tecnocable.go.data.remote

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.remote.auth.ProfileDto
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.data.remote.tv.CreatePlaybackDto
import com.tecnocable.go.data.remote.tv.AdultPinGenerationDto
import com.tecnocable.go.data.remote.tv.CreateProfileDto
import com.tecnocable.go.data.remote.tv.ProfileTemplateDto
import com.tecnocable.go.data.remote.tv.InMemoryParentalGrantStore
import com.tecnocable.go.data.remote.tv.RemoteProfileManagementRepository
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.domain.model.MaturityLevel
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.ProfileTemplate
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.repository.CreateProfileCommand
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class RemoteProfileManagementRepositoryTest {
    @Test fun missingManagementEndpointIsNotReportedAsBadCredentials() = runTest {
        val remote = object : TvRemoteDataSource {
            override suspend fun authenticateProfileManagement(dni: String, password: String): com.tecnocable.go.data.remote.tv.ProfileUnlockDto =
                throw RemoteApiException(404, null)
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        }
        val result = RemoteProfileManagementRepository(remote, InMemoryParentalGrantStore(), SessionWithUser())
            .authenticateManagement("12345678", "valid-password")
        assertEquals(AppResult.Failure(AppError.ProfileManagementUnavailable), result)
    }
    @Test fun forgottenAdultPinRegeneratesOnlyAfterTvAccountReauthentication() = runTest {
        val remote = object : TvRemoteDataSource {
            var credentials: Pair<String, String>? = null
            override suspend fun regenerateAdultPin(profileId: String, dni: String, password: String): AdultPinGenerationDto {
                assertEquals("adult-b", profileId)
                credentials = dni to password
                return AdultPinGenerationDto("DEV_ONLY_NOT_SENT", "0042")
            }
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        }
        val repository = RemoteProfileManagementRepository(remote, InMemoryParentalGrantStore(), SessionWithUser())
        assertEquals("0042", (repository.regenerateAdultPin("adult-b", "12345678", "secreta") as AppResult.Success).value.devOnlyPin)
        assertEquals("12345678" to "secreta", remote.credentials)
    }
    @Test fun adultPinChangeTargetsExactlyTheSelectedAdultProfile() = runTest {
        val remote = object : TvRemoteDataSource {
            var target: String? = null
            override suspend fun setAdultPin(profileId: String, request: com.tecnocable.go.data.remote.tv.SetParentalPinDto) {
                target = profileId
            }
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        }
        val repository = RemoteProfileManagementRepository(remote, InMemoryParentalGrantStore(), SessionWithUser())
        assertEquals(AppResult.Success(Unit), repository.setAdultPin("adult-b", "1111", "2222"))
        assertEquals("adult-b", remote.target)
    }
    @Test fun profileEntryPinUsesItsOwnEndpointAndNeverChangesAdultPin() = runTest {
        val remote = object : TvRemoteDataSource {
            var profilePin: Pair<String, String>? = null
            override suspend fun setProfilePin(profileId: String, currentPin: String?, newPin: String) {
                profilePin = profileId to newPin
            }
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        }
        val repository = RemoteProfileManagementRepository(remote, InMemoryParentalGrantStore(), SessionWithUser())
        assertEquals(AppResult.Success(Unit), repository.setProfilePin("kids", null, "1234"))
        assertEquals("kids" to "1234", remote.profilePin)
    }
    @Test fun generatedPinReportsDevOnlyInsteadOfClaimingWhatsAppDelivery() = runTest {
        val remote = object : TvRemoteDataSource {
            override suspend fun generateAdultPin(profileId: String): AdultPinGenerationDto {
                assertEquals("profile", profileId)
                return AdultPinGenerationDto("DEV_ONLY_NOT_SENT", "0042")
            }
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        }
        val result = RemoteProfileManagementRepository(remote, InMemoryParentalGrantStore(), SessionWithUser()).generateAdultPin()
        assertEquals("DEV_ONLY_NOT_SENT", (result as AppResult.Success).value.delivery)
        assertEquals("0042", result.value.devOnlyPin)
    }

    @Test fun firstTimeSetupCanGenerateUsingItsPrincipalAdultBeforeProfileSelection() = runTest {
        val remote = object : TvRemoteDataSource {
            override suspend fun profiles() = listOf(ProfileDto("main", "Principal", "ADULT", "cyan", principal = true, maturityLevel = 18))
            override suspend fun generateAdultPin(profileId: String): AdultPinGenerationDto {
                assertEquals("main", profileId)
                return AdultPinGenerationDto("DEV_ONLY_NOT_SENT", "0042")
            }
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        }
        val sessions = object : SessionStore {
            override fun observeSession(): Flow<Session?> = flowOf(Session(User("customer", "Cliente", Plan("plan", "Plan", 2)), ""))
            override suspend fun saveSession(session: Session) = Unit
            override suspend fun clearSession() = Unit
            override suspend fun setActiveProfileId(profileId: String) = Unit
        }
        val result = RemoteProfileManagementRepository(remote, InMemoryParentalGrantStore(), sessions).generateAdultPin()
        assertEquals("0042", (result as AppResult.Success).value.devOnlyPin)
    }
    @Test fun mapsTheServerTemplatesToImmutableDomainModels() = runTest {
        val repository = RemoteProfileManagementRepository(TemplateRemote(), InMemoryParentalGrantStore(), SessionWithUser())

        assertEquals(
            AppResult.Success(listOf(ProfileTemplate("kids-id", "kids", "Infantil", ProfileType.KIDS, MaturityLevel.SEVEN, "cyan", 2))),
            repository.templates(),
        )
    }

    @Test fun templateCreateSendsOnlyTemplateIdAndName() = runTest {
        val remote = TemplateRemote()
        val repository = RemoteProfileManagementRepository(remote, InMemoryParentalGrantStore(), SessionWithUser())

        val result = repository.create(CreateProfileCommand(name = "Mia", templateId = "kids-id"))

        assertEquals(CreateProfileDto(name = "Mia", templateId = "kids-id"), remote.lastCreate)
        assertEquals(ProfileType.KIDS, (result as AppResult.Success).value.type)
        assertEquals(MaturityLevel.SEVEN, result.value.maturityLevel)
    }

    @Test fun mapsPrincipalAdultFlagForTvPinManagement() = runTest {
        val remote = object : TvRemoteDataSource {
            override suspend fun createProfile(parentalGrant: String?, request: CreateProfileDto) =
                ProfileDto("main", "Principal", "ADULT", "cyan", principal = true, maturityLevel = 18)
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        }
        val result = RemoteProfileManagementRepository(remote, InMemoryParentalGrantStore(), SessionWithUser())
            .create(CreateProfileCommand("Principal", ProfileType.ADULT, "cyan", MaturityLevel.ADULT))
        assertTrue((result as AppResult.Success).value.isPrincipal)
    }

    @Test fun templateCreateIgnoresMutableTypeMaturityAndAvatarOverrides() = runTest {
        val remote = TemplateRemote()
        val repository = RemoteProfileManagementRepository(remote, InMemoryParentalGrantStore(), SessionWithUser())

        repository.create(CreateProfileCommand("Mia", ProfileType.ADULT, "red", MaturityLevel.ADULT, "kids-id"))

        assertEquals(CreateProfileDto(name = "Mia", templateId = "kids-id"), remote.lastCreate)
    }

    @Test fun rejectsUnknownTemplateTypesAndMaturityLevels() = runTest {
        val remote = TemplateRemote()
        val repository = RemoteProfileManagementRepository(remote, InMemoryParentalGrantStore(), SessionWithUser())
        remote.template = remote.template.copy(type = "STAFF")
        assertEquals(AppResult.Failure(AppError.ProfileValidationFailed), repository.templates())
        remote.template = remote.template.copy(type = "KIDS", maturityLevel = 99)
        assertEquals(AppResult.Failure(AppError.ProfileValidationFailed), repository.templates())
    }

    @Test fun rejectsAnUnknownMutatedProfileTypeInsteadOfEscalatingItToAdult() = runTest {
        val repository = RemoteProfileManagementRepository(
            remote = object : TvRemoteDataSource {
                override suspend fun createProfile(parentalGrant: String?, request: com.tecnocable.go.data.remote.tv.CreateProfileDto) =
                    ProfileDto("profile-unknown", "Desconocido", "STAFF", null, false, maturityLevel = 18)
                override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
                override suspend fun heartbeat(playbackId: String) = Unit
                override suspend fun release(playbackId: String) = Unit
            },
            grants = InMemoryParentalGrantStore(),
            sessions = SessionWithUser(),
        )

        val result = repository.create(
            CreateProfileCommand("Nombre", ProfileType.KIDS, "cyan", MaturityLevel.SEVEN),
        )

        assertEquals(AppResult.Failure(AppError.ProfileValidationFailed), result)
    }

    @Test fun mapsParentalSetupRequiredBeforeTheGenericForbiddenFallback() = runTest {
        val repository = RemoteProfileManagementRepository(
            remote = object : TvRemoteDataSource {
                override suspend fun createProfile(parentalGrant: String?, request: com.tecnocable.go.data.remote.tv.CreateProfileDto): ProfileDto {
                    throw RemoteApiException(403, "PARENTAL_SETUP_REQUIRED")
                }
                override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
                override suspend fun heartbeat(playbackId: String) = Unit
                override suspend fun release(playbackId: String) = Unit
            },
            grants = InMemoryParentalGrantStore(),
            sessions = SessionWithUser(),
        )

        val result = repository.create(
            CreateProfileCommand("Nombre", ProfileType.KIDS, "cyan", MaturityLevel.SEVEN),
        )

        assertEquals(AppResult.Failure(AppError.ParentalSetupRequired), result)
    }

    private class TemplateRemote : TvRemoteDataSource {
        var template = ProfileTemplateDto("kids-id", "kids", "Infantil", "KIDS", 7, "cyan", 2)
        var lastCreate: CreateProfileDto? = null
        override suspend fun profileTemplates() = listOf(template)
        override suspend fun createProfile(parentalGrant: String?, request: CreateProfileDto): ProfileDto {
            lastCreate = request
            return ProfileDto("profile-kids", request.name, "KIDS", null, false, maturityLevel = 7)
        }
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
