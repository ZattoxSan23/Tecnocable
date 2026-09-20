package com.tecnocable.go.presentation.screens.account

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
import org.junit.Assert.assertNull
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class AccountViewModelTest {
    @get:Rule val mainDispatcherRule = MainDispatcherRule()

    @Test
    fun exposesCommercialAccountPlanAndActiveProfile() = runTest {
        val viewModel = AccountViewModel(FakeAuthRepository(), FakeProfileRepository())

        advanceUntilIdle()

        val state = viewModel.uiState.value as AccountUiState.Success
        assertEquals("Familia Santos", state.accountName)
        assertEquals("Plan Familiar", state.planName)
        assertEquals(2, state.maxConcurrentStreams)
        assertEquals("Principal", state.profile.name)
        assertEquals(AccountServiceStatus.Active, state.serviceStatus)
    }

    @Test
    fun logoutClearsSessionAndRequestsLoginNavigation() = runTest {
        val auth = FakeAuthRepository()
        val viewModel = AccountViewModel(auth, FakeProfileRepository())
        advanceUntilIdle()

        viewModel.logout()
        advanceUntilIdle()

        assertNull(auth.session.value)
        assertEquals(AccountDestination.Login, viewModel.pendingDestination.value)
        viewModel.navigationHandled()
        assertNull(viewModel.pendingDestination.value)
    }

    @Test
    fun openProfileManagementRequestsProfileManagementNavigation() = runTest {
        val viewModel = AccountViewModel(FakeAuthRepository(), FakeProfileRepository())
        advanceUntilIdle()

        viewModel.openProfileManagement()

        assertEquals(AccountDestination.ProfileManagement, viewModel.pendingDestination.value)
    }

    private class FakeProfileRepository : ProfileRepository {
        private val profile = Profile("adult", "user", "Principal", ProfileType.ADULT, "avatar_adult")
        override suspend fun getProfiles() = AppResult.Success(listOf(profile))
        override suspend fun getActiveProfile() = AppResult.Success(profile)
        override suspend fun setActiveProfile(profileId: String) = AppResult.Success(Unit)
    }

    private class FakeAuthRepository : AuthRepository {
        val session = MutableStateFlow<Session?>(
            Session(User("user", "Familia Santos", Plan("plan", "Plan Familiar", 2)), "adult"),
        )
        override fun observeSession(): Flow<Session?> = session
        override suspend fun login(dni: String, password: String) = AppResult.Success(requireNotNull(session.value))
        override suspend fun logout(): AppResult<Unit> {
            session.value = null
            return AppResult.Success(Unit)
        }
    }
}
