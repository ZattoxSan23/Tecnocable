package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.model.ParentalSettings

interface ParentalRepository {
    /** Creates the account-scoped, short-lived grant after a successful PIN check. */
    suspend fun authorize(pin: String): AppResult<ParentalGrant>

    suspend fun authorize(profileId: String, pin: String): AppResult<ParentalGrant> = authorize(pin)

    suspend fun getSettings(): AppResult<ParentalSettings> = error("parental settings not implemented")

    suspend fun updateSettings(settings: ParentalSettings): AppResult<Unit> = error("parental settings not implemented")

    /** Returns a live opaque grant exclusively for the playback transport. */
    fun currentGrantTokenForPlayback(): String?

    fun currentGrantTokenForPlayback(profileId: String): String? = currentGrantTokenForPlayback()

    /** Removes the local volatile grant, for example after a PIN change or logout. */
    fun clearGrant()
    /** Best-effort server revocation; the local token is removed even when offline. */
    suspend fun revokeGrant(profileId: String) { clearGrant() }

    @Deprecated("Use authorize(profileId, pin)")
    suspend fun validatePin(profileId: String, pin: String): AppResult<ParentalGrant> = authorize(profileId, pin)
}
