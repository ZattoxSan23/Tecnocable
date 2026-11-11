package com.tecnocable.go.presentation

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.usecase.RestoreSessionUseCase
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.presentation.navigation.AppRoute
import com.tecnocable.go.presentation.screens.splash.SplashDestination
import com.tecnocable.go.presentation.screens.splash.SplashViewModel
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class SplashViewModelTest {
    @get:Rule
    val mainDispatcherRule = MainDispatcherRule()

    @Test
    fun missingSessionNavigatesToLogin() = runTest {
        val repository = FakeAuthRepository(null)
        val viewModel = viewModel(repository)

        advanceUntilIdle()

        assertEquals(SplashDestination.Login, viewModel.destination.value)
    }

    @Test
    fun activeSessionReturnsToSelectorSoProfileLockCannotBeSkipped() = runTest {
        val repository = FakeAuthRepository(session())
        val viewModel = viewModel(repository)

        advanceUntilIdle()

        assertEquals(SplashDestination.Profiles, viewModel.destination.value)
    }

    @Test fun authenticatedAccountWithoutProfileReturnsToTvSetup() = runTest {
        val repository = FakeAuthRepository(session().copy(activeProfileId = ""))
        val viewModel = viewModel(repository, AppResult.Success(emptyList()))
        advanceUntilIdle()
        assertEquals(SplashDestination.Profiles, viewModel.destination.value)
    }

    @Test
    fun onlyFirstSessionEmissionDecidesNavigation() = runTest {
        val repository = FakeAuthRepository(null)
        val viewModel = viewModel(repository)
        advanceUntilIdle()

        repository.sessions.value = session()
        advanceUntilIdle()

        assertEquals(SplashDestination.Login, viewModel.destination.value)
    }

    @Test
    fun playerRouteCarriesOnlyChannelId() {
        assertEquals("player/channel/channel-25", AppRoute.Player.create("channel-25"))
    }

    @Test
    fun unauthorizedStoredSessionIsClearedBeforeNavigating() = runTest {
        val repository = FakeAuthRepository(session())
        val viewModel = viewModel(repository, AppResult.Failure(com.tecnocable.go.core.result.AppError.Unauthorized))
        advanceUntilIdle()

        assertEquals(SplashDestination.Login, viewModel.destination.value)
        assertEquals(null, repository.sessions.value)
    }

    private fun viewModel(
        repository: FakeAuthRepository,
        profiles: AppResult<List<Profile>> = AppResult.Success(listOf(Profile("adult", "user", "Principal", ProfileType.ADULT, ""))),
    ) = SplashViewModel(RestoreSessionUseCase(repository, FakeProfileRepository(profiles)), repository)

    private fun session() = Session(
        user = User("user", "Cliente", Plan("plan", "Familiar", 2)),
        activeProfileId = "adult",
    )

    private class FakeAuthRepository(initial: Session?) : AuthRepository {
        val sessions = MutableStateFlow(initial)

        override fun observeSession(): Flow<Session?> = sessions
        override suspend fun login(dni: String, password: String) = AppResult.Success(session())
        override suspend fun logout(): AppResult<Unit> {
            sessions.value = null
            return AppResult.Success(Unit)
        }

        private fun session() = Session(
            user = User("user", "Cliente", Plan("plan", "Familiar", 2)),
            activeProfileId = "adult",
        )
    }

    private class FakeProfileRepository(private val result: AppResult<List<Profile>>) : ProfileRepository {
        override suspend fun getProfiles() = result
        override suspend fun getActiveProfile() = error("unused")
        override suspend fun setActiveProfile(profileId: String) = error("unused")
    }
}
