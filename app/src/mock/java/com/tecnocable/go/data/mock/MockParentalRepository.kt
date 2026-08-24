package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.repository.ParentalRepository
import java.time.Instant
import java.util.concurrent.ConcurrentHashMap
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class MockParentalRepository @Inject constructor() : ParentalRepository {
    private val grants = ConcurrentHashMap<String, ParentalGrant>()

    override suspend fun validatePin(profileId: String, pin: String): AppResult<ParentalGrant> {
        if (MockData.profileById(profileId) == null || pin != MockData.MOCK_PIN) {
            return AppResult.Failure(AppError.ParentalPinInvalid)
        }
        return AppResult.Success(ParentalGrant(Instant.now().plusSeconds(GRANT_DURATION_SECONDS)).also { grants[profileId] = it })
    }

    fun hasValidGrant(profileId: String): Boolean = grants[profileId]?.expiresAt?.isAfter(Instant.now()) == true

    private companion object {
        const val GRANT_DURATION_SECONDS = 5 * 60L
    }
}
