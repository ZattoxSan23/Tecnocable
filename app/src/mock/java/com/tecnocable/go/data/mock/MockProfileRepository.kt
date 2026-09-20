package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.repository.ProfileRepository
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.flow.first

class MockProfileRepository @Inject constructor(
    private val sessionStore: SessionStore,
    private val profiles: MockProfileStore = MockProfileStore(),
) : ProfileRepository {
    override suspend fun getProfiles(): AppResult<List<Profile>> = AppResult.Success(profiles.list())

    override suspend fun getActiveProfile(): AppResult<Profile> {
        val activeId = sessionStore.observeSession().first()?.activeProfileId ?: MockData.ADULT_PROFILE_ID
        return AppResult.Success(profiles.find(activeId) ?: profiles.list().first())
    }

    override suspend fun setActiveProfile(profileId: String): AppResult<Unit> {
        if (profiles.find(profileId) == null) return AppResult.Failure(AppError.Unauthorized)
        return try {
            sessionStore.setActiveProfileId(profileId)
            AppResult.Success(Unit)
        } catch (error: IOException) {
            AppResult.Failure(AppError.Unknown(error))
        }
    }
}
