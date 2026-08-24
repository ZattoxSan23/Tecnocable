package com.tecnocable.go.data.local

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import com.tecnocable.go.data.mock.MockData
import java.io.IOException
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertSame
import org.junit.Assert.fail
import org.junit.Test

class PreferencesStoreFailureTest {
    @Test
    fun sessionStoreTreatsReadIoExceptionAsEmptySession() = runBlocking {
        val store = PreferencesSessionStore(ThrowingPreferencesDataStore(IOException("disk unavailable")))

        assertEquals(null, store.observeSession().first())
    }

    @Test
    fun favoritesStoreTreatsReadIoExceptionAsEmptyFavorites() = runBlocking {
        val store = PreferencesFavoritesStore(ThrowingPreferencesDataStore(IOException("disk unavailable")))

        assertEquals(emptySet<String>(), store.observeFavoriteIds(MockData.ADULT_PROFILE_ID).first())
    }

    @Test
    fun sessionStoreRethrowsNonIoReadFailures() = runBlocking {
        val expected = IllegalStateException("invalid preferences")
        val store = PreferencesSessionStore(ThrowingPreferencesDataStore(expected))

        try {
            store.observeSession().first()
            fail("Expected non-I/O failure to be rethrown")
        } catch (actual: IllegalStateException) {
            assertSame(expected, actual)
        }
    }

    private class ThrowingPreferencesDataStore(
        private val error: Throwable,
    ) : DataStore<Preferences> {
        override val data: Flow<Preferences> = flow { throw error }

        override suspend fun updateData(transform: suspend (Preferences) -> Preferences): Preferences = throw error
    }
}
