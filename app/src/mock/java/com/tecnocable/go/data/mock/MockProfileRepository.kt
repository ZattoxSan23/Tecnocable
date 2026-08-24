package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.repository.ProfileRepository
import javax.inject.Inject
import kotlinx.coroutines.flow.first

class MockProfileRepository @Inject constructor(
    private val sessionStore: SessionStore,
) : ProfileRepository {
    override suspend fun getProfiles(): AppResult<List<Profile>> = AppResult.Success(MockData.profiles)

    override suspend fun getActiveProfile(): AppResult<Profile> {
        val activeId = sessionStore.observeSession().first()?.activeProfileId ?: MockData.ADULT_PROFILE_ID
        return AppResult.Success(MockData.profileById(activeId) ?: MockData.profiles.first())
    }

    override suspend fun setActiveProfile(profileId: String): AppResult<Unit> {
        if (MockData.profileById(profileId) == null) return AppResult.Failure(AppError.Unauthorized)
        sessionStore.setActiveProfileId(profileId)
        return AppResult.Success(Unit)
    }
}
