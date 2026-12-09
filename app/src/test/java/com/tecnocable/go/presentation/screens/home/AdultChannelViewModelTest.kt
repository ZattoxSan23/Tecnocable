package com.tecnocable.go.presentation.screens.home

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.model.ParentalSettings
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.ParentalRepository
import com.tecnocable.go.testing.MainDispatcherRule
import java.time.Instant
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class AdultChannelViewModelTest {
    @get:Rule val mainDispatcherRule = MainDispatcherRule()

    @Test fun grantForAnotherProfileNeverSkipsAdultPin() = runTest {
        val parental = ParentalFake(AppResult.Failure(AppError.ParentalPinInvalid))
        parental.globalGrantToken = "another-profile-grant"
        val viewModel = AdultChannelViewModel(AuthFake(), parental)
        advanceUntilIdle()
        assertTrue(viewModel.needsPin(Channel("adult", "Adulto", "", "cat", false, true, "18+", null, null)))
    }

    @Test fun expiredLocalGrantPromptsEvenWhenCatalogCardWasPreviouslyUnlocked() {
        val parental = ParentalFake(AppResult.Failure(AppError.ParentalPinInvalid))
        val viewModel = AdultChannelViewModel(AuthFake(), parental)
        assertTrue(viewModel.needsPin(Channel("adult", "Adulto", "", "cat", false, true, "18+", null, null)))
    }

    @Test fun validProfileGrantSkipsPinEvenIfCachedAdultCardStillLooksLocked() = runTest {
        val parental = ParentalFake(AppResult.Failure(AppError.ParentalPinInvalid))
        parental.profileGrantToken = "valid-adult-grant"
        val viewModel = AdultChannelViewModel(AuthFake(), parental)
        advanceUntilIdle()
        val lockedCard = Channel("adult", "Adulto", "", "cat", false, true, "18+", null, null, isLocked = true)
        assertEquals(false, viewModel.needsPin(lockedCard))
    }

    @Test fun wrongPinKeepsDialogOpenAndNeverStartsPlayback() = runTest {
        val parental = ParentalFake(AppResult.Failure(AppError.ParentalPinInvalid))
        val viewModel = AdultChannelViewModel(AuthFake(), parental)
        var started = false
        viewModel.open("adult-channel")
        advanceUntilIdle()
        "1234".forEach { viewModel.appendDigit(it.digitToInt()) }
        viewModel.submit { started = true }
        advanceUntilIdle()
        assertEquals("adult", parental.lastProfileId)
        assertEquals(AdultPinError.INVALID, viewModel.prompt.value?.error)
        assertEquals(false, started)
        assertNull(parental.updatedSettings)
    }

    @Test fun correctPinClosesDialogAndAllowsOnlySelectedChannel() = runTest {
        val parental = ParentalFake(AppResult.Success(ParentalGrant("grant", Instant.parse("2030-01-01T00:00:00Z"), "adult")))
        val viewModel = AdultChannelViewModel(AuthFake(), parental)
        var played: String? = null
        viewModel.open("adult-channel")
        advanceUntilIdle()
        "0042".forEach { viewModel.appendDigit(it.digitToInt()) }
        viewModel.submit { played = it }
        advanceUntilIdle()
        assertNull(viewModel.prompt.value)
        assertEquals("adult-channel", played)
    }

    @Test fun sixDigitAdultPinCanAuthorizeSelectedChannel() = runTest {
        val parental = ParentalFake(AppResult.Success(ParentalGrant("grant", Instant.parse("2030-01-01T00:00:00Z"), "adult")))
        val viewModel = AdultChannelViewModel(AuthFake(), parental)
        var played: String? = null
        viewModel.open("adult-channel")
        advanceUntilIdle()
        "123456".forEach { viewModel.appendDigit(it.digitToInt()) }
        assertEquals(6, viewModel.prompt.value?.pinDigitCount)
        viewModel.submit { played = it }
        advanceUntilIdle()
        assertEquals("adult-channel", played)
    }

    @Test fun correctPinEnablesDisabledAdultCatalogBeforeStartingChannel() = runTest {
        val parental = ParentalFake(AppResult.Success(ParentalGrant("grant", Instant.parse("2030-01-01T00:00:00Z"), "adult")))
        parental.settings = ParentalSettings(pinConfigured = true, adultContentEnabled = false, lockAdultProfile = true)
        val viewModel = AdultChannelViewModel(AuthFake(), parental)
        var played: String? = null
        viewModel.open("adult-channel")
        advanceUntilIdle()
        "0042".forEach { viewModel.appendDigit(it.digitToInt()) }
        viewModel.submit { played = it }
        advanceUntilIdle()
        assertEquals("adult-channel", played)
        assertEquals(true, parental.updatedSettings?.adultContentEnabled)
        assertEquals(true, parental.updatedSettings?.lockAdultProfile)
    }

    @Test fun failedCatalogActivationDoesNotStartAdultPlayback() = runTest {
        val parental = ParentalFake(AppResult.Success(ParentalGrant("grant", Instant.parse("2030-01-01T00:00:00Z"), "adult")))
        parental.settings = ParentalSettings(pinConfigured = true, adultContentEnabled = false, lockAdultProfile = true)
        parental.updateResult = AppResult.Failure(AppError.ParentalAuthorizationRequired)
        val viewModel = AdultChannelViewModel(AuthFake(), parental)
        var started = false
        viewModel.open("adult-channel")
        advanceUntilIdle()
        "0042".forEach { viewModel.appendDigit(it.digitToInt()) }
        viewModel.submit { started = true }
        advanceUntilIdle()
        assertEquals(false, started)
        assertEquals(AdultPinError.UNAVAILABLE, viewModel.prompt.value?.error)
    }

    @Test fun changingProfileBeforePinResultCannotStartOldChannel() = runTest {
        val auth = AuthFake()
        val parental = ParentalFake(AppResult.Success(ParentalGrant("grant", Instant.parse("2030-01-01T00:00:00Z"), "adult")))
        val viewModel = AdultChannelViewModel(auth, parental)
        viewModel.open("adult-channel")
        advanceUntilIdle()
        auth.session.value = auth.session.value!!.copy(activeProfileId = "child")
        var played = false
        "0042".forEach { viewModel.appendDigit(it.digitToInt()) }
        viewModel.submit { played = true }
        advanceUntilIdle()
        assertEquals(false, played)
        assertTrue(parental.cleared)
    }

    private class AuthFake : AuthRepository {
        val session = MutableStateFlow<Session?>(Session(User("customer", "Cliente", Plan("plan", "Plan", 2)), "adult"))
        override fun observeSession() = session
        override suspend fun login(dni: String, password: String) = error("unused")
        override suspend fun logout() = error("unused")
    }

    private class ParentalFake(private val result: AppResult<ParentalGrant>) : ParentalRepository {
        var lastProfileId: String? = null
        var cleared = false
        var globalGrantToken: String? = null
        var profileGrantToken: String? = null
        var settings = ParentalSettings(pinConfigured = true, adultContentEnabled = true, lockAdultProfile = true)
        var updatedSettings: ParentalSettings? = null
        var updateResult: AppResult<Unit> = AppResult.Success(Unit)
        override suspend fun authorize(pin: String) = result
        override suspend fun authorize(profileId: String, pin: String): AppResult<ParentalGrant> {
            lastProfileId = profileId
            return result
        }
        override fun currentGrantTokenForPlayback(): String? = globalGrantToken
        override fun currentGrantTokenForPlayback(profileId: String): String? = if (profileId == "adult") profileGrantToken else null
        override fun clearGrant() { cleared = true }
        override suspend fun getSettings(): AppResult<ParentalSettings> = AppResult.Success(settings)
        override suspend fun updateSettings(settings: ParentalSettings): AppResult<Unit> {
            updatedSettings = settings
            if (updateResult is AppResult.Success) this.settings = settings
            return updateResult
        }
    }
}
