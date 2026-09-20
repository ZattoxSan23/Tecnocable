package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.ParentalGrant

interface ParentalRepository {
    /** Creates the account-scoped, short-lived grant after a successful PIN check. */
    suspend fun authorize(pin: String): AppResult<ParentalGrant>

    /** Returns a live opaque grant exclusively for the playback transport. */
    fun currentGrantTokenForPlayback(): String?

    /** Removes the local volatile grant, for example after a PIN change or logout. */
    fun clearGrant()

    @Deprecated("Use authorize(pin); grants are scoped to the account, not a profile")
    suspend fun validatePin(profileId: String, pin: String): AppResult<ParentalGrant> = authorize(pin)
}
