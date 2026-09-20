package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.data.remote.auth.ProfileDto
import com.tecnocable.go.domain.model.MaturityLevel
import com.tecnocable.go.domain.model.Profile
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
) : ProfileManagementRepository {
    override suspend fun create(command: CreateProfileCommand): AppResult<Profile> {
        val userId = sessions.observeSession().first()?.user?.id ?: return AppResult.Failure(AppError.Unauthorized)
        return result { remote.createProfile(grants.currentTokenForPlayback(), command.toCreateDto()).toDomain(userId) }
    }

    override suspend fun update(profileId: String, command: CreateProfileCommand): AppResult<Profile> {
        val userId = sessions.observeSession().first()?.user?.id ?: return AppResult.Failure(AppError.Unauthorized)
        return result { remote.updateProfile(grants.currentTokenForPlayback(), profileId, command.toUpdateDto()).toDomain(userId) }
    }

    override suspend fun setPin(currentPin: String?, newPin: String): AppResult<Unit> = result {
        remote.setParentalPin(SetParentalPinDto(currentPin, newPin))
        grants.clear()
    }

    private fun CreateProfileCommand.toCreateDto() = CreateProfileDto(
        name = name,
        type = type.name,
        avatarKey = avatarKey,
        maturityLevel = maturityLevel.apiValue,
    )

    private fun CreateProfileCommand.toUpdateDto() = UpdateProfileDto(
        name = name,
        avatarKey = avatarKey,
        maturityLevel = maturityLevel.apiValue,
    )

    private fun ProfileDto.toDomain(userId: String): Profile {
        val profileType = when (type) {
            ProfileType.ADULT.name -> ProfileType.ADULT
            ProfileType.KIDS.name -> ProfileType.KIDS
            else -> throw IllegalArgumentException("Unsupported profile type")
        }
        val maturity = maturityLevel?.let { MaturityLevel.fromApiValue(it) ?: MaturityLevel.ALL }
            ?: MaturityLevel.defaultFor(profileType)
        return Profile(id, userId, name, profileType, avatarUrl.orEmpty(), maturity)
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
                else -> AppError.PlaybackFailed
            },
        )
    } catch (_: Throwable) {
        AppResult.Failure(AppError.PlaybackFailed)
    }
}
