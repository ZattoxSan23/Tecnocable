package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.domain.model.ParentalGrant
import java.time.Instant
import javax.inject.Inject
import javax.inject.Singleton

/**
 * Holds the server-issued parental grant only for the running process. It is
 * deliberately independent of DataStore, SavedStateHandle, and logging.
 */
@Singleton
class InMemoryParentalGrantStore @Inject constructor() {
    private var now: () -> Instant = Instant::now
    private var grant: ParentalGrant? = null

    internal constructor(now: () -> Instant) : this() {
        this.now = now
    }

    @Synchronized
    fun save(value: ParentalGrant) {
        grant = value
    }

    @Synchronized
    fun canStore(value: ParentalGrant): Boolean =
        value.token.isNotBlank() && value.expiresAt.isAfter(now())

    @Synchronized
    fun currentTokenForPlayback(): String? {
        val current = grant ?: return null
        if (!current.expiresAt.isAfter(now())) {
            grant = null
            return null
        }
        return current.token
    }

    @Synchronized
    fun currentTokenForPlayback(profileId: String): String? {
        val current = grant ?: return null
        if (current.profileId != null && current.profileId != profileId) return null
        return currentTokenForPlayback()
    }

    @Synchronized
    fun clear() {
        grant = null
    }
}
