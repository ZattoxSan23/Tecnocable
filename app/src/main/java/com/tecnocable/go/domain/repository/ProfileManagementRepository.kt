package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.MaturityLevel
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileTemplate
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.model.AdultPinGeneration

data class CreateProfileCommand(
    val name: String,
    val type: ProfileType = ProfileType.KIDS,
    val avatarKey: String = "cyan",
    val maturityLevel: MaturityLevel = MaturityLevel.SEVEN,
    val templateId: String? = null,
)

interface ProfileManagementRepository {
    fun hasManagementGrant(): Boolean = true
    suspend fun authenticateManagement(dni: String, password: String): AppResult<Unit> = AppResult.Success(Unit)
    suspend fun templates(): AppResult<List<ProfileTemplate>> = error("profile templates not implemented")
    suspend fun create(command: CreateProfileCommand): AppResult<Profile>

    suspend fun update(profileId: String, command: CreateProfileCommand): AppResult<Profile>

    suspend fun setPin(currentPin: String?, newPin: String): AppResult<Unit>

    suspend fun setAdultPin(profileId: String, currentPin: String?, newPin: String): AppResult<Unit> = setPin(currentPin, newPin)

    suspend fun generateAdultPin(): AppResult<AdultPinGeneration> = error("adult PIN generation not implemented")
    suspend fun generateAdultPin(profileId: String): AppResult<AdultPinGeneration> = generateAdultPin()
    suspend fun regenerateAdultPin(profileId: String, dni: String, password: String): AppResult<AdultPinGeneration> = error("adult PIN recovery not implemented")

    suspend fun setProfilePin(profileId: String, currentPin: String?, newPin: String): AppResult<Unit> = error("profile PIN not implemented")

    suspend fun removeProfilePin(profileId: String, currentPin: String): AppResult<Unit> = error("profile PIN not implemented")
}
