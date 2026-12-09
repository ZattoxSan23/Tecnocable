package com.tecnocable.go.data.mock

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import com.tecnocable.go.BuildConfig
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.PreferencesSessionStore
import java.io.File
import java.nio.file.Files
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.Job
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Test

class MockAuthRepositoryTest {
    @Test
    fun validLoginPersistsOnlySessionDataAndLogoutClearsIt() = runBlocking {
        val fixture = temporaryPreferences()
        try {
            val store = PreferencesSessionStore(fixture.dataStore)
            val repository = MockAuthRepository(store)

            assertEquals(
                AppResult.Success(MockData.defaultSession),
                repository.login(MockData.MOCK_DNI, MockData.MOCK_PASSWORD),
            )
            assertEquals(MockData.defaultSession, repository.observeSession().first())

            val persistedText = fixture.dataStore.data.first().asMap().toString()
            assertFalse(persistedText.contains(MockData.MOCK_DNI))
            assertFalse(persistedText.contains(MockData.MOCK_PASSWORD))
            assertFalse(persistedText.contains(MockData.MOCK_PIN))
            assertFalse(persistedText.contains(BuildConfig.MOCK_HLS_URL))
            assertFalse(persistedText.lowercase().contains("token"))

            assertEquals(AppResult.Success(Unit), repository.logout())
            assertNull(repository.observeSession().first())
        } finally {
            fixture.close()
        }
    }

    @Test
    fun invalidCredentialsDoNotCreateASession() = runBlocking {
        val fixture = temporaryPreferences()
        try {
            val repository = MockAuthRepository(PreferencesSessionStore(fixture.dataStore))

            assertEquals(
                AppResult.Failure(AppError.InvalidCredentials),
                repository.login(MockData.MOCK_DNI, "incorrect"),
            )
            assertNull(repository.observeSession().first())
        } finally {
            fixture.close()
        }
    }

    @Test
    fun observeSessionSurvivesRepositoryRecreation() = runBlocking {
        val fixture = temporaryPreferences()
        try {
            MockAuthRepository(PreferencesSessionStore(fixture.dataStore)).login(MockData.MOCK_DNI, MockData.MOCK_PASSWORD)

            val recreatedRepository = MockAuthRepository(PreferencesSessionStore(fixture.dataStore))
            assertEquals(MockData.defaultSession, recreatedRepository.observeSession().first())
        } finally {
            fixture.close()
        }
    }

    private fun temporaryPreferences(): PreferencesFixture {
        val directory = Files.createTempDirectory("tecnocable-auth-test").toFile()
        val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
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
