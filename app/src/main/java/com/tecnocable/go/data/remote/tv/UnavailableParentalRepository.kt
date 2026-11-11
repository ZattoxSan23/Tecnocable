package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.model.ParentalSettings
import com.tecnocable.go.domain.repository.ParentalRepository
import javax.inject.Inject

class UnavailableParentalRepository @Inject constructor() : ParentalRepository {
    override suspend fun authorize(pin: String): AppResult<ParentalGrant> = AppResult.Failure(AppError.PlaybackFailed)
    override suspend fun getSettings(): AppResult<ParentalSettings> = AppResult.Failure(AppError.PlaybackFailed)
    override suspend fun updateSettings(settings: ParentalSettings): AppResult<Unit> = AppResult.Failure(AppError.PlaybackFailed)
    override fun currentGrantTokenForPlayback(): String? = null
    override fun clearGrant() = Unit
}
