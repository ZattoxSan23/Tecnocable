package com.tecnocable.go.data.remote

import com.tecnocable.go.data.remote.tv.InMemoryProfileManagementGrantStore
import com.tecnocable.go.data.remote.tv.ProfileUnlockDto
import java.time.Instant
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ProfileManagementGrantStoreTest {
    @Test fun managementProofIsVolatileAndExpires() {
        val store = InMemoryProfileManagementGrantStore()
        store.save(ProfileUnlockDto("management-proof", Instant.now().plusSeconds(60).toString()))
        assertEquals("management-proof", store.token())
        store.clear()
        assertNull(store.token())
        store.save(ProfileUnlockDto("expired", Instant.now().minusSeconds(1).toString()))
        assertNull(store.token())
    }
}
