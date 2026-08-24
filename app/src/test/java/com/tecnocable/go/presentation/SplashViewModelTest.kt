package com.tecnocable.go.presentation

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.usecase.ObserveSessionUseCase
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
        val viewModel = SplashViewModel(ObserveSessionUseCase(repository))

        advanceUntilIdle()

        assertEquals(SplashDestination.Login, viewModel.destination.value)
    }

    @Test
    fun activeSessionNavigatesToHome() = runTest {
        val repository = FakeAuthRepository(session())
        val viewModel = SplashViewModel(ObserveSessionUseCase(repository))

        advanceUntilIdle()

        assertEquals(SplashDestination.Home, viewModel.destination.value)
    }

    @Test
    fun onlyFirstSessionEmissionDecidesNavigation() = runTest {
        val repository = FakeAuthRepository(null)
        val viewModel = SplashViewModel(ObserveSessionUseCase(repository))
        advanceUntilIdle()

        repository.sessions.value = session()
        advanceUntilIdle()

        assertEquals(SplashDestination.Login, viewModel.destination.value)
    }

    @Test
    fun playerRouteCarriesOnlyChannelId() {
        assertEquals("player/channel-25", AppRoute.Player.create("channel-25"))
    }

    private fun session() = Session(
        user = User("user", "Cliente", Plan("plan", "Familiar", 2)),
        activeProfileId = "adult",
    )

    private class FakeAuthRepository(initial: Session?) : AuthRepository {
        val sessions = MutableStateFlow(initial)

        override fun observeSession(): Flow<Session?> = sessions
        override suspend fun login(dni: String, password: String) = AppResult.Success(session())
        override suspend fun logout() = AppResult.Success(Unit)

        private fun session() = Session(
            user = User("user", "Cliente", Plan("plan", "Familiar", 2)),
            activeProfileId = "adult",
        )
    }
}
