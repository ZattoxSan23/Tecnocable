package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Profile

interface ProfileRepository {
    suspend fun getProfiles(): AppResult<List<Profile>>

    suspend fun getActiveProfile(): AppResult<Profile>

    suspend fun setActiveProfile(profileId: String): AppResult<Unit>

    suspend fun unlockProfile(profileId: String, pin: String): AppResult<Unit> = AppResult.Failure(com.tecnocable.go.core.result.AppError.ParentalAuthorizationRequired)
}
