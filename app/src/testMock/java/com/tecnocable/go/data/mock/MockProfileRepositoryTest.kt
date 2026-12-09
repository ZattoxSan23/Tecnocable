package com.tecnocable.go.data.mock

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.PreferencesSessionStore
import com.tecnocable.go.domain.model.ProfileType
import java.io.File
import java.nio.file.Files
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.Job
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Test

class MockProfileRepositoryTest {
    @Test
    fun profilesExposeAdultAndKidsAndPersistTheChosenActiveProfile() = runBlocking {
        val fixture = temporaryPreferences()
        try {
            val store = PreferencesSessionStore(fixture.dataStore)
            MockAuthRepository(store).login(MockData.MOCK_DNI, MockData.MOCK_PASSWORD)
            val repository = MockProfileRepository(store)

            val profiles = success(repository.getProfiles())
            assertEquals(listOf(ProfileType.ADULT, ProfileType.KIDS), profiles.map { it.type })
            assertEquals(AppResult.Success(Unit), repository.setActiveProfile(MockData.KIDS_PROFILE_ID))
            assertEquals(MockData.KIDS_PROFILE_ID, success(repository.getActiveProfile()).id)

            assertEquals(MockData.KIDS_PROFILE_ID, success(MockProfileRepository(store).getActiveProfile()).id)
        } finally {
            fixture.close()
        }
    }

    private fun <T> success(result: AppResult<T>): T = (result as AppResult.Success).value

    private fun temporaryPreferences(): PreferencesFixture {
        val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
        val directory = Files.createTempDirectory("tecnocable-profile-test").toFile()
        return PreferencesFixture(
            PreferenceDataStoreFactory.create(
                scope = scope,
                produceFile = { File(directory, "preferences.preferences_pb") },
            ),
            scope,
            directory,
        )
    }

    private class PreferencesFixture(
        val dataStore: DataStore<Preferences>,
        private val scope: CoroutineScope,
        private val directory: File,
    ) {
        suspend fun close() {
            scope.coroutineContext[Job]!!.cancelAndJoin()
            directory.deleteRecursively()
        }
    }
}
