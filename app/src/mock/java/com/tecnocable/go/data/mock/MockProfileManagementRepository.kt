package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.repository.CreateProfileCommand
import com.tecnocable.go.domain.repository.ProfileManagementRepository
import javax.inject.Inject
import kotlinx.coroutines.flow.first

class MockProfileManagementRepository @Inject constructor(
    private val sessions: SessionStore,
    private val profiles: MockProfileStore,
    private val parental: MockParentalRepository,
) : ProfileManagementRepository {
    override suspend fun create(command: CreateProfileCommand): AppResult<Profile> {
        val userId = sessions.observeSession().first()?.user?.id ?: return AppResult.Failure(AppError.Unauthorized)
        if (!hasGrant()) return AppResult.Failure(AppError.ParentalAuthorizationRequired)
        if (!valid(command)) return AppResult.Failure(AppError.ProfileValidationFailed)
        if (profiles.list().size >= MAX_PROFILES) return AppResult.Failure(AppError.ProfileLimitReached)
        return AppResult.Success(profiles.create(userId, command))
    }

    override suspend fun update(profileId: String, command: CreateProfileCommand): AppResult<Profile> {
        if (!hasGrant()) return AppResult.Failure(AppError.ParentalAuthorizationRequired)
        if (!valid(command)) return AppResult.Failure(AppError.ProfileValidationFailed)
        return profiles.update(profileId, command)?.let(AppResult::Success)
            ?: AppResult.Failure(AppError.ProfileValidationFailed)
    }

    override suspend fun setPin(currentPin: String?, newPin: String): AppResult<Unit> = parental.setPin(currentPin, newPin)

    private fun hasGrant() = parental.currentGrantTokenForPlayback() != null

    private fun valid(command: CreateProfileCommand) = command.name.trim().isNotEmpty() && command.name.length <= 40

    private companion object {
        const val MAX_PROFILES = 5
    }
}
