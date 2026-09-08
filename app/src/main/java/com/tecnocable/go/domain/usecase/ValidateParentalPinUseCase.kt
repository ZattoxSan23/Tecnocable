package com.tecnocable.go.domain.usecase

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.repository.ParentalRepository

class ValidateParentalPinUseCase(
    private val parentalRepository: ParentalRepository,
) {
    suspend operator fun invoke(profileId: String, pin: String): AppResult<ParentalGrant> {
        if (pin.length != PIN_LENGTH || pin.any { !it.isDigit() }) {
            return AppResult.Failure(AppError.ParentalPinInvalid)
        }
        return parentalRepository.validatePin(profileId, pin)
    }

    private companion object {
        const val PIN_LENGTH = 4
    }
}
