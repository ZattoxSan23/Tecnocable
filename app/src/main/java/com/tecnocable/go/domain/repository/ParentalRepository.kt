package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.ParentalGrant

interface ParentalRepository {
    suspend fun validatePin(profileId: String, pin: String): AppResult<ParentalGrant>
}
