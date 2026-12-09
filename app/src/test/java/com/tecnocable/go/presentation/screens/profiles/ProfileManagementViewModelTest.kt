package com.tecnocable.go.presentation.screens.profiles

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.MaturityLevel
import com.tecnocable.go.domain.model.AdultPinGeneration
import com.tecnocable.go.domain.model.ParentalGrant
import com.tecnocable.go.domain.model.ParentalSettings
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.repository.CreateProfileCommand
import com.tecnocable.go.domain.repository.ParentalRepository
import com.tecnocable.go.domain.repository.ProfileManagementRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.testing.MainDispatcherRule
import java.time.Instant
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class ProfileManagementViewModelTest {
    @get:Rule val mainDispatcherRule = MainDispatcherRule()

    @Test fun tvCanRecoverExistingAdultPinOnlyWithAccountCredentials() = runTest {
        val management = FakeManagement()
        val adult = profile("adult").copy(adultPinConfigured = true)
        val viewModel = ProfileManagementViewModel(FakeProfiles(listOf(adult)), management, FakeParental())
        advanceUntilIdle()
        viewModel.startEdit("adult")
        viewModel.regenerateAdultPinForDraft("12345678", "secreta")
        advanceUntilIdle()
        assertEquals("adult", management.regeneratedForProfileId)
        assertEquals("DEV_ONLY_NOT_SENT", (viewModel.uiState.value as ProfileManagementUiState.Editing).adultPinNotice?.delivery)
    }

    @Test fun existingProfilesRequireAccountReauthenticationBeforeTvManagement() = runTest {
        val management = FakeManagement(authorized = false)
        val viewModel = ProfileManagementViewModel(FakeProfiles(listOf(profile("main"))), management, FakeParental())
        advanceUntilIdle()
        assertTrue(viewModel.uiState.value is ProfileManagementUiState.AuthRequired)
        viewModel.authenticateManagement("12345678", "secreta")
        advanceUntilIdle()
        assertTrue(viewModel.uiState.value is ProfileManagementUiState.List)
    }

    @Test fun missingBackendRouteShowsServiceErrorInsteadOfInvalidCredentials() = runTest {
        val management = FakeManagement(authorized = false, authenticationResult = AppResult.Failure(AppError.ProfileManagementUnavailable))
        val viewModel = ProfileManagementViewModel(FakeProfiles(listOf(profile("main"))), management, FakeParental())
        advanceUntilIdle()
        viewModel.authenticateManagement("12345678", "valid-password")
        advanceUntilIdle()
        assertEquals(ProfileManagementAuthError.ServiceUnavailable,
            (viewModel.uiState.value as ProfileManagementUiState.AuthRequired).error)
    }

    @Test fun editingAnotherProfileDoesNotUseContentAdultPinAsManagementCredential() = runTest {
        val parental = FakeParental()
        val principal = profile("main").copy(isPrincipal = true)
        val child = profile("kid", type = ProfileType.KIDS)
        val viewModel = ProfileManagementViewModel(FakeProfiles(listOf(principal, child)), FakeManagement(), parental)
        advanceUntilIdle()
        viewModel.startEdit("kid")
        viewModel.submitDraft()
        advanceUntilIdle()
        assertNull(parental.authorizedProfileId)
    }

    @Test fun tvCanConfigureEntryPinForItsSelectedProfileWithoutAdultPin() = runTest {
        val management = FakeManagement()
        val viewModel = ProfileManagementViewModel(FakeProfiles(listOf(profile("kid", type = ProfileType.KIDS))), management, FakeParental())
        advanceUntilIdle()
        viewModel.startEdit("kid")
        viewModel.startProfilePinSetup()
        enterPin(viewModel, "1234")
        viewModel.submitPin()
        enterPin(viewModel, "1234")
        viewModel.submitPin()
        advanceUntilIdle()
        assertEquals(listOf(Triple("kid", null, "1234")), management.profilePinCalls)
    }

    @Test fun adultPinChangeAcceptsSixDigitsWhileEntryPinRemainsFour() = runTest {
        val management = FakeManagement()
        val viewModel = ProfileManagementViewModel(FakeProfiles(listOf(profile("adult").copy(adultPinConfigured = true))), management, FakeParental())
        advanceUntilIdle()
        viewModel.startEdit("adult")
        viewModel.startAdultPinChangeForDraft()
        enterPin(viewModel, "123456")
        assertEquals(6, (viewModel.uiState.value as ProfileManagementUiState.Editing).pinDigitCount)
        viewModel.submitPin()
        enterPin(viewModel, "654321")
        viewModel.submitPin()
        enterPin(viewModel, "654321")
        viewModel.submitPin()
        advanceUntilIdle()
        assertEquals(listOf("123456" to "654321"), management.setPinCalls)
    }

    @Test fun reauthenticatedTvCanRecoverForgottenEntryPinWithoutOldPin() = runTest {
        val management = FakeManagement()
        val locked = profile("kid", type = ProfileType.KIDS).copy(hasProfilePin = true)
        val viewModel = ProfileManagementViewModel(FakeProfiles(listOf(locked)), management, FakeParental())
        advanceUntilIdle()
        viewModel.startEdit("kid")
        viewModel.startProfilePinRecovery()
        enterPin(viewModel, "5678")
        viewModel.submitPin()
        enterPin(viewModel, "5678")
        viewModel.submitPin()
        advanceUntilIdle()
        assertEquals(listOf(Triple("kid", null, "5678")), management.profilePinCalls)
    }

    @Test fun secondaryAdultCanGenerateItsOwnAdultPinFromTvEditor() = runTest {
        val management = FakeManagement()
        val viewModel = ProfileManagementViewModel(
            FakeProfiles(listOf(profile("main").copy(isPrincipal = true), profile("second"))),
            management,
            FakeParental(),
        )
        advanceUntilIdle()
        viewModel.startEdit("second")
        viewModel.generateAdultPinForDraft()
        advanceUntilIdle()
        assertEquals("second", management.generatedForProfileId)
        assertEquals("DEV_ONLY_NOT_SENT", (viewModel.uiState.value as ProfileManagementUiState.Editing).adultPinNotice?.delivery)
    }

    @Test fun firstTvProfileMustBeAdultAndDoesNotAskForNonexistentGrant() = runTest {
        val management = FakeManagement()
        val viewModel = ProfileManagementViewModel(FakeProfiles(emptyList()), management, FakeParental())
        advanceUntilIdle()
        val initial = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(ProfileType.ADULT, initial.draft.type)
        viewModel.selectType(ProfileType.KIDS)
        assertEquals(ProfileType.ADULT, (viewModel.uiState.value as ProfileManagementUiState.Editing).draft.type)
        viewModel.updateName("Principal")
        viewModel.submitDraft()
        advanceUntilIdle()
        assertEquals(1, management.createCalls)
    }

    @Test fun principalAdultCanGenerateDevOnlyPinWithoutClaimingDelivery() = runTest {
        val management = FakeManagement()
        val adult = profile("adult").copy(isPrincipal = true)
        val viewModel = ProfileManagementViewModel(FakeProfiles(listOf(adult)), management, FakeParental())
        advanceUntilIdle()

        viewModel.generateAdultPin()
        advanceUntilIdle()

        val state = viewModel.uiState.value as ProfileManagementUiState.List
        assertEquals("DEV_ONLY_NOT_SENT", state.adultPinNotice?.delivery)
        assertEquals("0042", state.adultPinNotice?.devOnlyPin)
        assertEquals(1, management.generateCalls)
    }

    @Test fun existingAdultPinCannotBeRegeneratedWithBearerAlone() = runTest {
        val management = FakeManagement()
        val adult = profile("adult").copy(isPrincipal = true)
        val viewModel = ProfileManagementViewModel(FakeProfiles(listOf(adult)), management, FakeParental(pinConfigured = true))
        advanceUntilIdle()
        assertFalse((viewModel.uiState.value as ProfileManagementUiState.List).canGenerateAdultPin)
        viewModel.generateAdultPin()
        advanceUntilIdle()
        assertEquals(0, management.generateCalls)
    }

    @Test fun childProfileCannotGenerateAdultPinFromManagement() = runTest {
        val management = FakeManagement()
        val viewModel = ProfileManagementViewModel(FakeProfiles(listOf(profile("kid", type = ProfileType.KIDS))), management, FakeParental())
        advanceUntilIdle()
        viewModel.generateAdultPin()
        advanceUntilIdle()
        assertEquals(0, management.generateCalls)
    }

    @Test
    fun newKidsDraftDefaultsToCyanAndSevenAndTypeChangesResetTheAge() = runTest {
        val viewModel = viewModel()
        advanceUntilIdle()

        viewModel.startCreate()
        var editing = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(ProfileType.KIDS, editing.draft.type)
        assertEquals("cyan", editing.draft.avatarKey)
        assertEquals(MaturityLevel.SEVEN, editing.draft.maturityLevel)

        viewModel.selectType(ProfileType.ADULT)
        editing = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(MaturityLevel.ADULT, editing.draft.maturityLevel)

        viewModel.selectType(ProfileType.KIDS)
        editing = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(MaturityLevel.SEVEN, editing.draft.maturityLevel)
    }

    @Test
    fun sixthProfileIsBlockedBeforeOpeningTheEditor() = runTest {
        val viewModel = viewModel(profiles = List(5) { index -> profile("profile-$index") })
        advanceUntilIdle()

        viewModel.startCreate()

        val state = viewModel.uiState.value as ProfileManagementUiState.List
        assertFalse(state.canCreate)
        assertEquals(ProfileManagementMessage.ProfileLimitReached, state.message)
    }

    @Test
    fun invalidDraftNeverRunsAMutationAndValidDraftDoesNotRequestAdultPin() = runTest {
        val profiles = FakeProfiles()
        val management = FakeManagement()
        val viewModel = ProfileManagementViewModel(profiles, management, FakeParental())
        advanceUntilIdle()

        viewModel.startCreate()
        viewModel.updateName("   ")
        viewModel.submitDraft()
        assertEquals(0, management.createCalls)

        viewModel.updateName("Nora")
        viewModel.submitDraft()
        advanceUntilIdle()
        assertEquals(1, management.createCalls)
        assertTrue(viewModel.uiState.value is ProfileManagementUiState.List)
    }

    @Test
    fun invalidAccountReauthenticationNeverResumesTheMutation() = runTest {
        val profiles = FakeProfiles()
        val management = FakeManagement(authorized = false)
        val viewModel = ProfileManagementViewModel(profiles, management, FakeParental())
        advanceUntilIdle()
        viewModel.authenticateManagement("", "")
        advanceUntilIdle()
        val state = viewModel.uiState.value as ProfileManagementUiState.AuthRequired
        assertEquals(ProfileManagementAuthError.InvalidCredentials, state.error)
        assertEquals(0, management.createCalls)
    }

    @Test
    fun setupPinThenGrantResumesCreateExactlyOnceAndFocusesTheNewProfile() = runTest {
        val profiles = FakeProfiles()
        val management = FakeManagement(
            createResults = ArrayDeque(
                listOf(
                    AppResult.Failure(AppError.ParentalSetupRequired),
                    AppResult.Success(profile("new-profile", "Nora")),
                ),
            ),
        )
        val parental = FakeParental(hasGrant = true)
        val viewModel = ProfileManagementViewModel(profiles, management, parental)
        advanceUntilIdle()

        viewModel.startCreate()
        viewModel.updateName("Nora")
        viewModel.submitDraft()
        advanceUntilIdle()

        var editing = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(PinMode.SETUP, editing.pinMode)
        assertEquals(PinStep.NEW, editing.pinStep)
        assertEquals(1, management.createCalls)

        enterPin(viewModel, "1234")
        viewModel.submitPin()
        editing = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(PinStep.CONFIRMATION, editing.pinStep)
        assertEquals(0, editing.pinDigitCount)

        enterPin(viewModel, "1234")
        viewModel.submitPin()
        advanceUntilIdle()

        val list = viewModel.uiState.value as ProfileManagementUiState.List
        assertEquals("new-profile", list.focusProfileId)
        assertEquals(2, management.createCalls)
        assertEquals(listOf(null to "1234"), management.setPinCalls)
        assertEquals(listOf("1234"), parental.authorizeCalls)
    }

    @Test
    fun changingPinRequiresCurrentAndConfirmationAndClearsPinUiState() = runTest {
        val management = FakeManagement()
        val parental = FakeParental()
        val viewModel = ProfileManagementViewModel(FakeProfiles(), management, parental)
        advanceUntilIdle()

        viewModel.startPinChange()
        var editing = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(PinMode.CHANGE, editing.pinMode)
        assertEquals(PinStep.CURRENT, editing.pinStep)

        enterPin(viewModel, "1234")
        viewModel.submitPin()
        editing = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(PinStep.NEW, editing.pinStep)
        assertEquals(0, editing.pinDigitCount)

        enterPin(viewModel, "5678")
        viewModel.submitPin()
        editing = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(PinStep.CONFIRMATION, editing.pinStep)

        enterPin(viewModel, "5678")
        viewModel.submitPin()
        advanceUntilIdle()

        assertEquals(listOf("1234" to "5678"), management.setPinCalls)
        assertTrue(parental.grantWasCleared)
        assertTrue(viewModel.uiState.value is ProfileManagementUiState.List)
        assertNull((viewModel.uiState.value as ProfileManagementUiState.List).message)
    }

    @Test
    fun changingPinOnAnAccountWithoutOneSwitchesToSetupInsteadOfShowingASaveError() = runTest {
        val management = FakeManagement(
            setPinResults = ArrayDeque(listOf(AppResult.Failure(AppError.ParentalSetupRequired))),
        )
        val viewModel = ProfileManagementViewModel(FakeProfiles(), management, FakeParental())
        advanceUntilIdle()

        viewModel.startPinChange()
        enterPin(viewModel, "1234")
        viewModel.submitPin()
        enterPin(viewModel, "5678")
        viewModel.submitPin()
        enterPin(viewModel, "5678")
        viewModel.submitPin()
        advanceUntilIdle()

        val editing = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(PinMode.SETUP, editing.pinMode)
        assertEquals(PinStep.NEW, editing.pinStep)
        assertEquals(0, editing.pinDigitCount)
        assertNull(editing.message)
        assertEquals(listOf("1234" to "5678"), management.setPinCalls)
    }

    @Test
    fun directSetupFromPinChangeReturnsToListWithoutCreatingAGrant() = runTest {
        val management = FakeManagement(
            setPinResults = ArrayDeque(
                listOf(
                    AppResult.Failure(AppError.ParentalSetupRequired),
                    AppResult.Success(Unit),
                ),
            ),
        )
        val parental = FakeParental()
        val viewModel = ProfileManagementViewModel(FakeProfiles(), management, parental)
        advanceUntilIdle()

        viewModel.startPinChange()
        enterPin(viewModel, "1234")
        viewModel.submitPin()
        enterPin(viewModel, "5678")
        viewModel.submitPin()
        enterPin(viewModel, "5678")
        viewModel.submitPin()
        advanceUntilIdle()
        assertEquals(PinMode.SETUP, (viewModel.uiState.value as ProfileManagementUiState.Editing).pinMode)

        enterPin(viewModel, "2468")
        viewModel.submitPin()
        enterPin(viewModel, "2468")
        viewModel.submitPin()
        advanceUntilIdle()

        assertTrue(viewModel.uiState.value is ProfileManagementUiState.List)
        assertEquals(emptyList<String>(), parental.authorizeCalls)
        assertTrue(parental.grantWasCleared)
        assertEquals(listOf("1234" to "5678", null to "2468"), management.setPinCalls)
    }

    @Test
    fun cancellingEditorDuringMutationDoesNotReplaceTheSubmittingState() = runTest {
        val createGate = CompletableDeferred<AppResult<Profile>>()
        val management = FakeManagement(createGate = createGate)
        val viewModel = ProfileManagementViewModel(FakeProfiles(), management, FakeParental(hasGrant = true))
        advanceUntilIdle()

        viewModel.startCreate()
        viewModel.updateName("Nora")
        viewModel.submitDraft()
        runCurrent()
        assertTrue((viewModel.uiState.value as ProfileManagementUiState.Editing).isSubmitting)

        viewModel.cancelEditing()
        assertTrue((viewModel.uiState.value as ProfileManagementUiState.Editing).isSubmitting)

        createGate.complete(AppResult.Success(profile("created", "Nora")))
        advanceUntilIdle()
        assertTrue(viewModel.uiState.value is ProfileManagementUiState.List)
    }

    private fun enterPin(viewModel: ProfileManagementViewModel, pin: String) {
        pin.forEach { viewModel.appendPinDigit(it.digitToInt()) }
    }

    private fun viewModel(profiles: List<Profile> = listOf(profile("adult"))) = ProfileManagementViewModel(
        FakeProfiles(profiles),
        FakeManagement(),
        FakeParental(),
    )

    private class FakeProfiles(initialProfiles: List<Profile> = listOf(profile("adult"))) : ProfileRepository {
        var profiles = initialProfiles

        override suspend fun getProfiles() = AppResult.Success(profiles)
        override suspend fun getActiveProfile() = AppResult.Success(profiles.first())
        override suspend fun setActiveProfile(profileId: String) = AppResult.Success(Unit)
    }

    private class FakeManagement(
        private val createResults: ArrayDeque<AppResult<Profile>> = ArrayDeque(),
        private val setPinResults: ArrayDeque<AppResult<Unit>> = ArrayDeque(),
        private val createGate: CompletableDeferred<AppResult<Profile>>? = null,
        private var authorized: Boolean = true,
        private val authenticationResult: AppResult<Unit>? = null,
    ) : ProfileManagementRepository {
        var createCalls = 0
        var generateCalls = 0
        var generatedForProfileId: String? = null
        var regeneratedForProfileId: String? = null
        val setPinCalls = mutableListOf<Pair<String?, String>>()
        val profilePinCalls = mutableListOf<Triple<String, String?, String>>()
        override fun hasManagementGrant() = authorized
        override suspend fun authenticateManagement(dni: String, password: String): AppResult<Unit> {
            authenticationResult?.let { return it }
            authorized = dni.isNotBlank() && password.isNotBlank()
            return if (authorized) AppResult.Success(Unit) else AppResult.Failure(AppError.InvalidCredentials)
        }

        override suspend fun create(command: CreateProfileCommand): AppResult<Profile> {
            createCalls += 1
            createGate?.let { return it.await() }
            return createResults.removeFirstOrNull() ?: AppResult.Success(profile("created", command.name, command.type))
        }

        override suspend fun update(profileId: String, command: CreateProfileCommand) =
            AppResult.Success(profile(profileId, command.name, command.type))

        override suspend fun setPin(currentPin: String?, newPin: String): AppResult<Unit> {
            setPinCalls += currentPin to newPin
            return setPinResults.removeFirstOrNull() ?: AppResult.Success(Unit)
        }
        override suspend fun setProfilePin(profileId: String, currentPin: String?, newPin: String): AppResult<Unit> {
            profilePinCalls += Triple(profileId, currentPin, newPin)
            return AppResult.Success(Unit)
        }

        override suspend fun generateAdultPin(): AppResult<AdultPinGeneration> {
            generateCalls++
            return AppResult.Success(AdultPinGeneration("DEV_ONLY_NOT_SENT", "0042"))
        }
        override suspend fun generateAdultPin(profileId: String): AppResult<AdultPinGeneration> {
            generatedForProfileId = profileId
            return AppResult.Success(AdultPinGeneration("DEV_ONLY_NOT_SENT", "0042"))
        }
        override suspend fun regenerateAdultPin(profileId: String, dni: String, password: String): AppResult<AdultPinGeneration> {
            regeneratedForProfileId = profileId
            return AppResult.Success(AdultPinGeneration("DEV_ONLY_NOT_SENT", "0042"))
        }
    }

    private class FakeParental(
        hasGrant: Boolean = false,
        private val authorizationResult: AppResult<ParentalGrant>? = null,
        private val pinConfigured: Boolean = false,
    ) : ParentalRepository {
        private var grant = if (hasGrant) "existing-grant" else null
        val authorizeCalls = mutableListOf<String>()
        var grantWasCleared = false
        var authorizedProfileId: String? = null

        override suspend fun getSettings() = AppResult.Success(ParentalSettings(pinConfigured, true, false))

        override suspend fun authorize(pin: String): AppResult<ParentalGrant> {
            authorizeCalls += pin
            authorizationResult?.let { return it }
            grant = "new-grant"
            return AppResult.Success(ParentalGrant(grant!!, Instant.parse("2026-09-16T00:15:00Z")))
        }
        override suspend fun authorize(profileId: String, pin: String): AppResult<ParentalGrant> {
            authorizedProfileId = profileId
            return authorize(pin)
        }

        override fun currentGrantTokenForPlayback(): String? = grant

        override fun clearGrant() {
            grantWasCleared = true
            grant = null
        }
    }

    private companion object {
        fun profile(
            id: String,
            name: String = "Principal",
            type: ProfileType = ProfileType.ADULT,
        ) = Profile(id, "user", name, type, "cyan")
    }
}
