package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.data.remote.auth.ProfileDto
import com.tecnocable.go.domain.model.MaturityLevel
import com.tecnocable.go.domain.model.AdultPinGeneration
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileTemplate
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.repository.CreateProfileCommand
import com.tecnocable.go.domain.repository.ProfileManagementRepository
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.first

class RemoteProfileManagementRepository @Inject constructor(
    private val remote: TvRemoteDataSource,
    private val grants: InMemoryParentalGrantStore,
    private val sessions: SessionStore,
    private val management: InMemoryProfileManagementGrantStore = InMemoryProfileManagementGrantStore(),
    private val entry: InMemoryProfileEntryStore = InMemoryProfileEntryStore(),
) : ProfileManagementRepository {
    override fun hasManagementGrant(): Boolean = management.token() != null

    override suspend fun authenticateManagement(dni: String, password: String): AppResult<Unit> = result {
        management.save(remote.authenticateProfileManagement(dni, password))
    }
    override suspend fun templates(): AppResult<List<ProfileTemplate>> = result {
        remote.profileTemplates().map { template ->
            val type = template.type.toProfileType()
            val maturity = MaturityLevel.fromApiValue(template.maturityLevel)
                ?: throw IllegalArgumentException("Unsupported maturity level")
            ProfileTemplate(template.id, template.slug, template.name, type, maturity, template.avatarKey, template.displayOrder)
        }
    }

    override suspend fun create(command: CreateProfileCommand): AppResult<Profile> {
        val userId = sessions.observeSession().first()?.user?.id ?: return AppResult.Failure(AppError.Unauthorized)
        return result { remote.createProfile(grants.currentTokenForPlayback(), command.toCreateDto()).toDomain(userId) }
    }

    override suspend fun update(profileId: String, command: CreateProfileCommand): AppResult<Profile> {
        val userId = sessions.observeSession().first()?.user?.id ?: return AppResult.Failure(AppError.Unauthorized)
        return result { remote.updateProfile(grants.currentTokenForPlayback(), profileId, command.toUpdateDto()).toDomain(userId) }
    }

    override suspend fun setPin(currentPin: String?, newPin: String): AppResult<Unit> = result {
        val profileId = selectedAdultProfileId()
        remote.setAdultPin(profileId, SetParentalPinDto(currentPin, newPin))
        grants.clear()
    }

    override suspend fun setAdultPin(profileId: String, currentPin: String?, newPin: String): AppResult<Unit> = result {
        remote.setAdultPin(profileId, SetParentalPinDto(currentPin, newPin))
        grants.clear()
    }

    override suspend fun setProfilePin(profileId: String, currentPin: String?, newPin: String): AppResult<Unit> = result {
        remote.setProfilePin(profileId, currentPin, newPin)
        entry.clear(profileId)
    }

    override suspend fun removeProfilePin(profileId: String, currentPin: String): AppResult<Unit> = result {
        remote.removeProfilePin(profileId, currentPin)
        entry.clear(profileId)
    }

    override suspend fun generateAdultPin(): AppResult<AdultPinGeneration> = result {
        val profileId = selectedAdultProfileId()
        val response = remote.generateAdultPin(profileId)
        grants.clear()
        AdultPinGeneration(response.delivery, response.devOnlyPin)
    }

    override suspend fun generateAdultPin(profileId: String): AppResult<AdultPinGeneration> = result {
        val response = remote.generateAdultPin(profileId)
        grants.clear()
        AdultPinGeneration(response.delivery, response.devOnlyPin)
    }

    override suspend fun regenerateAdultPin(profileId: String, dni: String, password: String): AppResult<AdultPinGeneration> = result {
        val response = remote.regenerateAdultPin(profileId, dni, password)
        grants.clear()
        AdultPinGeneration(response.delivery, response.devOnlyPin)
    }

    private suspend fun selectedAdultProfileId(): String {
        val session = sessions.observeSession().first() ?: throw RemoteApiException(401, "UNAUTHORIZED")
        return session.activeProfileId.takeIf(String::isNotBlank)
            ?: remote.profiles().singleOrNull { it.principal && it.type == ProfileType.ADULT.name }?.id
            ?: throw RemoteApiException(403, "PARENTAL_AUTHORIZATION_REQUIRED")
    }

    private fun CreateProfileCommand.toCreateDto() = CreateProfileDto(
        name = name,
        templateId = templateId,
        type = type.name.takeIf { templateId == null },
        avatarKey = avatarKey.takeIf { templateId == null },
        maturityLevel = maturityLevel.apiValue.takeIf { templateId == null },
    )

    private fun CreateProfileCommand.toUpdateDto() = UpdateProfileDto(
        name = name,
        avatarKey = avatarKey,
        maturityLevel = maturityLevel.apiValue,
    )

    private fun ProfileDto.toDomain(userId: String): Profile {
        val profileType = type.toProfileType()
        val maturity = maturityLevel?.let { MaturityLevel.fromApiValue(it) ?: MaturityLevel.ALL }
            ?: MaturityLevel.defaultFor(profileType)
        return Profile(id, userId, name, profileType, avatarKey.orEmpty(), maturity, principal, hasProfilePin, adultPinConfigured)
    }

    private fun String.toProfileType(): ProfileType = when (this) {
            ProfileType.ADULT.name -> ProfileType.ADULT
            ProfileType.TEEN.name -> ProfileType.TEEN
            ProfileType.KIDS.name -> ProfileType.KIDS
            else -> throw IllegalArgumentException("Unsupported profile type")
        }

    private suspend fun <T> result(block: suspend () -> T): AppResult<T> = try {
        AppResult.Success(block())
    } catch (error: CancellationException) {
        throw error
    } catch (_: IOException) {
        AppResult.Failure(AppError.NetworkUnavailable)
    } catch (_: IllegalArgumentException) {
        AppResult.Failure(AppError.ProfileValidationFailed)
    } catch (error: RemoteApiException) {
        AppResult.Failure(
            when {
                error.errorCode == "UNAUTHORIZED" || error.statusCode == 401 -> AppError.Unauthorized
                error.errorCode == "PARENTAL_SETUP_REQUIRED" -> AppError.ParentalSetupRequired
                error.errorCode == "PARENTAL_AUTHORIZATION_REQUIRED" || error.statusCode == 403 -> AppError.ParentalAuthorizationRequired
                error.errorCode == "PROFILE_LIMIT" || error.statusCode == 409 -> AppError.ProfileLimitReached
                error.errorCode == "INVALID_REQUEST" || error.errorCode == "PROFILE_NOT_FOUND" || error.statusCode == 400 -> AppError.ProfileValidationFailed
                error.statusCode == 404 || error.statusCode >= 500 -> AppError.ProfileManagementUnavailable
                else -> AppError.PlaybackFailed
            },
        )
    } catch (_: Throwable) {
        AppResult.Failure(AppError.PlaybackFailed)
    }
}
