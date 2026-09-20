package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.MaturityLevel
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType

data class CreateProfileCommand(
    val name: String,
    val type: ProfileType,
    val avatarKey: String,
    val maturityLevel: MaturityLevel,
)

interface ProfileManagementRepository {
    suspend fun create(command: CreateProfileCommand): AppResult<Profile>

    suspend fun update(profileId: String, command: CreateProfileCommand): AppResult<Profile>

    suspend fun setPin(currentPin: String?, newPin: String): AppResult<Unit>
}
