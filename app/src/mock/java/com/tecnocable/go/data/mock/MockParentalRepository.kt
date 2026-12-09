package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.repository.ParentalRepository
import java.time.Instant
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class MockParentalRepository @Inject constructor() : ParentalRepository {
    private var grant: ParentalGrant? = null
    private var pin = MockData.MOCK_PIN

    override suspend fun authorize(pin: String): AppResult<ParentalGrant> {
        if (pin != this.pin) {
            return AppResult.Failure(AppError.ParentalPinInvalid)
        }
        return AppResult.Success(
            ParentalGrant(MOCK_GRANT_TOKEN, Instant.now().plusSeconds(GRANT_DURATION_SECONDS)).also { value ->
                synchronized(this) { grant = value }
            },
        )
    }

    override fun currentGrantTokenForPlayback(): String? = synchronized(this) {
        val current = grant ?: return null
        if (!current.expiresAt.isAfter(Instant.now())) {
            grant = null
            return null
        }
        current.token
    }

    override fun clearGrant() {
        synchronized(this) { grant = null }
    }

    fun hasValidGrant(profileId: String): Boolean = currentGrantTokenForPlayback() != null

    fun setPin(currentPin: String?, newPin: String): AppResult<Unit> = synchronized(this) {
        if (currentPin != pin || newPin.length != 4 || newPin.any { !it.isDigit() }) {
            return AppResult.Failure(AppError.ParentalPinInvalid)
        }
        pin = newPin
        grant = null
        AppResult.Success(Unit)
    }

    private companion object {
        const val GRANT_DURATION_SECONDS = 5 * 60L
        const val MOCK_GRANT_TOKEN = "mock-parental-grant"
    }
}
