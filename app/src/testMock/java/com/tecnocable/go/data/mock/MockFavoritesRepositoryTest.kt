package com.tecnocable.go.data.mock

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.PreferencesFavoritesStore
import java.io.File
import java.nio.file.Files
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Test

class MockFavoritesRepositoryTest {
    @Test
    fun favoritesAreIdempotentIsolatedByProfileAndPersistAfterRepositoryRecreation() = runBlocking {
        val fixture = PreferencesFixture()
        val repository = MockFavoritesRepository(PreferencesFavoritesStore(fixture.dataStore()))

        assertEquals(AppResult.Success(Unit), repository.setFavorite(MockData.ADULT_PROFILE_ID, "channel-01", true))
        assertEquals(AppResult.Success(Unit), repository.setFavorite(MockData.ADULT_PROFILE_ID, "channel-01", true))
        assertEquals(setOf("channel-01"), repository.observeFavoriteIds(MockData.ADULT_PROFILE_ID).first())
        assertEquals(emptySet<String>(), repository.observeFavoriteIds(MockData.KIDS_PROFILE_ID).first())

        fixture.restart()
        val recreated = MockFavoritesRepository(PreferencesFavoritesStore(fixture.dataStore()))
        assertEquals(setOf("channel-01"), recreated.observeFavoriteIds(MockData.ADULT_PROFILE_ID).first())
        assertEquals(AppResult.Success(Unit), recreated.setFavorite(MockData.ADULT_PROFILE_ID, "channel-01", false))
        assertEquals(emptySet<String>(), recreated.observeFavoriteIds(MockData.ADULT_PROFILE_ID).first())
        fixture.close()
    }

    private class PreferencesFixture {
        private val file = File(Files.createTempDirectory("tecnocable-favorites-test").toFile(), "preferences.preferences_pb")
        private var scope = newScope()
        private var currentStore = createStore(scope)

        fun dataStore(): DataStore<Preferences> = currentStore

        fun restart() {
            scope.cancel()
            scope = newScope()
            currentStore = createStore(scope)
        }

        fun close() {
            scope.cancel()
        }

        private fun newScope() = CoroutineScope(SupervisorJob() + Dispatchers.IO)

        private fun createStore(scope: CoroutineScope) = PreferenceDataStoreFactory.create(
            scope = scope,
            produceFile = { file },
        )
    }
}
