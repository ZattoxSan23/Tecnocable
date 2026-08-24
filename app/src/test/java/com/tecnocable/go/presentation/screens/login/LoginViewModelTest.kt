package com.tecnocable.go.presentation.screens.login

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.usecase.LoginUseCase
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.emptyFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class LoginViewModelTest {
    @get:Rule
    val mainDispatcherRule = MainDispatcherRule()

    @Test
    fun validSubmitMovesFromLoadingToSuccessAndUsesProvidedCredentials() = runTest {
        val repository = FakeAuthRepository { AppResult.Success(session()) }
        val viewModel = LoginViewModel(LoginUseCase(repository))

        viewModel.submit("12345678", "123456")

        assertEquals(LoginUiState.Loading, viewModel.uiState.value)
        mainDispatcherRule.dispatcher.scheduler.advanceUntilIdle()
        runCurrent()

        assertEquals("12345678" to "123456", repository.lastCredentials)
        assertEquals(LoginUiState.Idle, viewModel.uiState.value)
        assertTrue(viewModel.pendingNavigation.value)
    }

    @Test
    fun invalidCredentialsExposeGenericCredentialError() = runTest {
        val viewModel = LoginViewModel(LoginUseCase(FakeAuthRepository { AppResult.Failure(AppError.InvalidCredentials) }))

        viewModel.submit("12345678", "incorrecta")
        mainDispatcherRule.dispatcher.scheduler.advanceUntilIdle()

        assertEquals(LoginUiState.InvalidCredentials, viewModel.uiState.value)
    }

    @Test
    fun unavailableOrUnknownFailureExposesNetworkError() = runTest {
        val unavailable = LoginViewModel(LoginUseCase(FakeAuthRepository { AppResult.Failure(AppError.NetworkUnavailable) }))
        val unknown = LoginViewModel(LoginUseCase(FakeAuthRepository { AppResult.Failure(AppError.Unknown(IllegalStateException())) }))

        unavailable.submit("12345678", "123456")
        unknown.submit("12345678", "123456")
        mainDispatcherRule.dispatcher.scheduler.advanceUntilIdle()

        assertEquals(LoginUiState.NetworkError, unavailable.uiState.value)
        assertEquals(LoginUiState.NetworkError, unknown.uiState.value)
    }

    @Test
    fun repeatedSubmitWhileLoadingInvokesLoginOnlyOnce() = runTest {
        val response = CompletableDeferred<AppResult<Session>>()
        val repository = FakeAuthRepository { response.await() }
        val viewModel = LoginViewModel(LoginUseCase(repository))

        viewModel.submit("12345678", "123456")
        viewModel.submit("12345678", "123456")
        mainDispatcherRule.dispatcher.scheduler.advanceUntilIdle()

        assertEquals(1, repository.loginCalls)
        response.complete(AppResult.Success(session()))
        mainDispatcherRule.dispatcher.scheduler.advanceUntilIdle()
    }

    @Test
    fun successfulLoginKeepsNavigationPendingUntilRouteHandlesIt() = runTest {
        val repository = FakeAuthRepository { AppResult.Success(session()) }
        val viewModel = LoginViewModel(LoginUseCase(repository))

        viewModel.submit("12345678", "123456")
        mainDispatcherRule.dispatcher.scheduler.advanceUntilIdle()

        assertTrue(viewModel.pendingNavigation.value)

        var recreatedRouteObservedPendingNavigation = false
        val collector = backgroundScope.launch {
            viewModel.pendingNavigation.collect { pending ->
                if (pending) recreatedRouteObservedPendingNavigation = true
            }
        }
        runCurrent()

        assertTrue(recreatedRouteObservedPendingNavigation)
        viewModel.navigationHandled()
        assertFalse(viewModel.pendingNavigation.value)
        collector.cancel()
    }

    @Test
    fun submitDoesNotDuplicateLoginWhileNavigationIsPending() = runTest {
        val repository = FakeAuthRepository { AppResult.Success(session()) }
        val viewModel = LoginViewModel(LoginUseCase(repository))

        viewModel.submit("12345678", "123456")
        mainDispatcherRule.dispatcher.scheduler.advanceUntilIdle()
        viewModel.submit("12345678", "123456")
        mainDispatcherRule.dispatcher.scheduler.advanceUntilIdle()

        assertEquals(1, repository.loginCalls)
        assertTrue(viewModel.pendingNavigation.value)
    }

    private fun session() = Session(
        user = User("user", "Cliente", Plan("plan", "Familiar", 2)),
        activeProfileId = "adult",
    )

    private class FakeAuthRepository(
        private val loginResult: suspend () -> AppResult<Session>,
    ) : AuthRepository {
        var loginCalls = 0
        var lastCredentials: Pair<String, String>? = null

        override fun observeSession(): Flow<Session?> = emptyFlow()

        override suspend fun login(dni: String, password: String): AppResult<Session> {
            loginCalls++
            lastCredentials = dni to password
            return loginResult()
        }

        override suspend fun logout(): AppResult<Unit> = AppResult.Success(Unit)
    }
}
