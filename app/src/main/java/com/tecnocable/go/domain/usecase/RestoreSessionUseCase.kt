package com.tecnocable.go.domain.usecase

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import kotlinx.coroutines.flow.first

class RestoreSessionUseCase(
    private val authRepository: AuthRepository,
    private val profileRepository: ProfileRepository,
) {
    suspend operator fun invoke(): Boolean {
        if (authRepository.observeSession().first() == null) return false
        return when (val profiles = profileRepository.getProfiles()) {
            is AppResult.Success -> true
            is AppResult.Failure -> if (profiles.error == AppError.Unauthorized) {
                authRepository.logout()
                false
            } else {
                true
            }
        }
    }
}
