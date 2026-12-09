package com.tecnocable.go.data.remote.auth

import com.tecnocable.go.data.remote.tv.InMemoryParentalGrantStore
import com.tecnocable.go.data.remote.tv.InMemoryProfileEntryStore
import com.tecnocable.go.data.remote.tv.InMemoryProfileManagementGrantStore

/** Profile entry proofs survive access rotation only within the same refresh session. */
class ProofInvalidatingTokenStore(
    private val delegate: TokenStore,
    private val entry: InMemoryProfileEntryStore,
    private val management: InMemoryProfileManagementGrantStore,
    private val adult: InMemoryParentalGrantStore,
) : TokenStore {
    override suspend fun save(accessToken: String, refreshToken: String) {
        save(accessToken, refreshToken, null)
    }

    override suspend fun save(accessToken: String, refreshToken: String, sessionId: String?) {
        if (delegate.accessToken() != accessToken) {
            val sameSession = !sessionId.isNullOrBlank() && delegate.sessionId() == sessionId
            clearProofs(clearEntry = !sameSession)
        }
        delegate.save(accessToken, refreshToken, sessionId)
    }

    override suspend fun accessToken() = delegate.accessToken()
    override suspend fun refreshToken() = delegate.refreshToken()
    override fun sessionId() = delegate.sessionId()

    override suspend fun clear() {
        clearProofs()
        delegate.clear()
    }

    private fun clearProofs(clearEntry: Boolean = true) {
        if (clearEntry) entry.clearAll()
        management.clear()
        adult.clear()
    }
}
