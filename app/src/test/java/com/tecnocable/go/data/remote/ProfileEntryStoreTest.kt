package com.tecnocable.go.data.remote

import com.tecnocable.go.data.remote.tv.InMemoryProfileEntryStore
import com.tecnocable.go.data.remote.tv.ProfileUnlockDto
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import java.time.Instant

class ProfileEntryStoreTest {
    @Test fun proofIsScopedToItsProfileAndExpires() {
        val store = InMemoryProfileEntryStore()
        store.save("adult-a", ProfileUnlockDto("proof-a", Instant.now().plusSeconds(60).toString()))
        assertEquals("proof-a", store.tokenFor("adult-a"))
        assertNull(store.tokenFor("adult-b"))
        store.save("adult-b", ProfileUnlockDto("expired", Instant.now().minusSeconds(1).toString()))
        assertNull(store.tokenFor("adult-b"))
        store.clear("adult-a")
        assertNull(store.tokenFor("adult-a"))
    }
}
