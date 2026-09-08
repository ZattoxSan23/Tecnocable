package com.tecnocable.go.presentation.screens.login

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.DeviceAuthorization
import com.tecnocable.go.domain.model.DeviceAuthorizationStatus
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.DeviceAuthorizationRepository
import com.tecnocable.go.domain.usecase.LoginUseCase
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.emptyFlow
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class DeviceLoginViewModelTest {
    @get:Rule val dispatcherRule = MainDispatcherRule()

    @Test
    fun displaysAuthorizationAndNavigatesAfterBrowserApproval() = runTest {
        val device = FakeDeviceRepository()
        val viewModel = LoginViewModel(LoginUseCase(NoopAuthRepository()), device)

        viewModel.startDeviceLogin()
        runCurrent()

        val awaiting = viewModel.deviceLoginState.value as DeviceLoginUiState.Awaiting
        assertEquals("ABCD-EFGH", awaiting.authorization.userCode)

        device.status = DeviceAuthorizationStatus.Authorized(session())
        advanceTimeBy(3_000)
        runCurrent()

        assertTrue(viewModel.pendingNavigation.value)
    }

    private class FakeDeviceRepository : DeviceAuthorizationRepository {
        var status: DeviceAuthorizationStatus = DeviceAuthorizationStatus.Pending
        override suspend fun begin(deviceName: String) = AppResult.Success(
            DeviceAuthorization("device-code", "ABCD-EFGH", "https://go.example/activate?code=ABCD-EFGH", 600, 3),
        )
        override suspend fun exchange(deviceCode: String) = status
    }

    private class NoopAuthRepository : AuthRepository {
        override fun observeSession(): Flow<Session?> = emptyFlow()
        override suspend fun login(dni: String, password: String) = AppResult.Success(session())
        override suspend fun logout() = AppResult.Success(Unit)
    }

    companion object {
        private fun session() = Session(User("customer", "Cliente", Plan("plan", "Familiar", 2)), "profile")
    }
}
