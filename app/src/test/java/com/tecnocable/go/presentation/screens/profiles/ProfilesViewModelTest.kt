package com.tecnocable.go.presentation.screens.profiles

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class ProfilesViewModelTest {
    @get:Rule val mainDispatcherRule = MainDispatcherRule()

    @Test fun accountWithoutProfilesCanEnterTvSetupInsteadOfError() = runTest {
        val viewModel = ProfilesViewModel(FakeAuthRepository(), FakeProfileRepository(emptyList()))
        advanceUntilIdle()
        assertTrue((viewModel.uiState.value as ProfilesUiState.Success).profiles.isEmpty())
    }

    @Test
    fun loadsOnlyRepositoryProfilesAndMarksCurrentSelection() = runTest {
        val profiles = listOf(profile("adult", "Principal", ProfileType.ADULT), profile("kids", "Peques", ProfileType.KIDS))
        val viewModel = ProfilesViewModel(FakeAuthRepository(), FakeProfileRepository(profiles))

        advanceUntilIdle()

        val state = viewModel.uiState.value as ProfilesUiState.Success
        assertEquals("Familia Santos", state.accountName)
        assertEquals(profiles, state.profiles)
        assertEquals("adult", state.selectedProfileId)
        assertFalse(viewModel.pendingHome.value)
    }

    @Test
    fun selectingProfilePersistsItAndRequestsHomeNavigationOnce() = runTest {
        val repository = FakeProfileRepository(listOf(profile("adult", "Principal", ProfileType.ADULT), profile("kids", "Peques", ProfileType.KIDS)))
        val viewModel = ProfilesViewModel(FakeAuthRepository(), repository)
        advanceUntilIdle()

        viewModel.selectProfile("kids")
        advanceUntilIdle()

        assertEquals("kids", repository.activeProfileId)
        assertTrue(viewModel.pendingHome.value)
        viewModel.navigationHandled()
        assertFalse(viewModel.pendingHome.value)
    }

    @Test
    fun lockedProfilePromptsForItsOwnPinBeforeEntering() = runTest {
        val repository = FakeProfileRepository(listOf(profile("adult", "Principal", ProfileType.ADULT).copy(hasProfilePin = true)))
        val viewModel = ProfilesViewModel(FakeAuthRepository(), repository)
        advanceUntilIdle()

        viewModel.selectProfile("adult")
        advanceUntilIdle()
        assertEquals("adult", (viewModel.uiState.value as ProfilesUiState.Success).pendingPinProfileId)
        assertFalse(viewModel.pendingHome.value)

        viewModel.submitProfilePin("1234")
        advanceUntilIdle()
        assertEquals("1234", repository.lastUnlockedPin)
        assertTrue(viewModel.pendingHome.value)
    }

    private fun profile(id: String, name: String, type: ProfileType) = Profile(id, "user", name, type, "avatar_$id")

    private class FakeProfileRepository(private val profiles: List<Profile>) : ProfileRepository {
        var activeProfileId = "adult"
        var lastUnlockedPin: String? = null
        override suspend fun getProfiles() = AppResult.Success(profiles)
        override suspend fun getActiveProfile() = AppResult.Success(profiles.first { it.id == activeProfileId })
        override suspend fun setActiveProfile(profileId: String): AppResult<Unit> {
            activeProfileId = profileId
            return AppResult.Success(Unit)
        }
        override suspend fun unlockProfile(profileId: String, pin: String): AppResult<Unit> {
            lastUnlockedPin = pin
            return AppResult.Success(Unit)
        }
    }

    private class FakeAuthRepository : AuthRepository {
        private val session = MutableStateFlow(
            Session(User("user", "Familia Santos", Plan("plan", "Plan Familiar", 2)), "adult"),
        )
        override fun observeSession(): Flow<Session?> = session
        override suspend fun login(dni: String, password: String) = AppResult.Success(session.value)
        override suspend fun logout() = AppResult.Success(Unit)
    }
}
