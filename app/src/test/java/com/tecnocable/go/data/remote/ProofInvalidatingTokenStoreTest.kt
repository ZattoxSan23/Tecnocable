package com.tecnocable.go.data.remote

import com.tecnocable.go.data.remote.auth.ProofInvalidatingTokenStore
import com.tecnocable.go.data.remote.auth.TokenStore
import com.tecnocable.go.data.remote.tv.InMemoryParentalGrantStore
import com.tecnocable.go.data.remote.tv.InMemoryProfileEntryStore
import com.tecnocable.go.data.remote.tv.InMemoryProfileManagementGrantStore
import com.tecnocable.go.data.remote.tv.ProfileUnlockDto
import com.tecnocable.go.domain.model.ParentalGrant
import java.time.Instant
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ProofInvalidatingTokenStoreTest {
    @Test fun newJwtDropsEveryPreviousProfileProof() = runTest {
        val raw = MemoryTokenStore()
        val entry = InMemoryProfileEntryStore()
        val management = InMemoryProfileManagementGrantStore()
        val adult = InMemoryParentalGrantStore()
        val store = ProofInvalidatingTokenStore(raw, entry, management, adult)
        val expiry = Instant.now().plusSeconds(600)
        store.save("jwt-a", "refresh-a")
        entry.save("adult", ProfileUnlockDto("entry-a", expiry.toString()))
        management.save(ProfileUnlockDto("management-a", expiry.toString()))
        adult.save(ParentalGrant("adult-a", expiry, "adult"))

        store.save("jwt-b", "refresh-b")

        assertNull(entry.tokenFor("adult"))
        assertNull(management.token())
        assertNull(adult.currentTokenForPlayback("adult"))
        assertEquals("jwt-b", store.accessToken())
    }

    private class MemoryTokenStore : TokenStore {
        private var access: String? = null
        private var refresh: String? = null
        override suspend fun save(accessToken: String, refreshToken: String) { access = accessToken; refresh = refreshToken }
        override suspend fun accessToken() = access
        override suspend fun refreshToken() = refresh
        override suspend fun clear() { access = null; refresh = null }
    }
}
