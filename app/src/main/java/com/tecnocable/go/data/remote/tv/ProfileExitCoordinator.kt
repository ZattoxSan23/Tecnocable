package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.data.local.SessionStore
import javax.inject.Inject
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.first

/** Clears process-only permissions before the app leaves the foreground. */
class ProfileExitCoordinator @Inject constructor(
    private val sessions: SessionStore,
    private val remote: TvRemoteDataSource,
    private val entry: InMemoryProfileEntryStore,
    private val management: InMemoryProfileManagementGrantStore,
    private val adult: InMemoryParentalGrantStore,
) {
    class PendingRevocation internal constructor(
        internal val adultToken: String?,
        val requiresSelection: Boolean,
    )

    fun clearLocal(): PendingRevocation {
        val adultToken = adult.currentTokenForPlayback()
        val pending = PendingRevocation(adultToken, adultToken != null || entry.hasLiveProof() || management.token() != null)
        adult.clear()
        entry.clearAll()
        management.clear()
        return pending
    }

    suspend fun revokeRemote(pending: PendingRevocation) {
        val profileId = sessions.observeSession().first()?.activeProfileId.orEmpty()
        if (profileId.isNotBlank()) {
            bestEffort { remote.revokeProfileUnlock(profileId) }
            pending.adultToken?.let { token -> bestEffort { remote.revokeParentalGrant(profileId, token) } }
        }
        bestEffort { remote.revokeProfileManagement() }
    }

    private suspend fun bestEffort(action: suspend () -> Unit) {
        try {
            action()
        } catch (error: CancellationException) {
            throw error
        } catch (_: Exception) {
            // Local proofs are already gone; server TTL bounds an offline revocation.
        }
    }
}
