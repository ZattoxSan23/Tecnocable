package com.tecnocable.go.presentation.screens.profiles

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.MaturityLevel
import com.tecnocable.go.domain.model.ParentalGrant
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
    fun invalidDraftAndMalformedUnlockPinNeverRunAMutation() = runTest {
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
        var editing = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(PinMode.UNLOCK, editing.pinMode)
        assertEquals(0, editing.pinDigitCount)

        viewModel.appendPinDigit(1)
        viewModel.appendPinDigit(2)
        viewModel.appendPinDigit(3)
        viewModel.submitPin()
        advanceUntilIdle()

        editing = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(PinMode.UNLOCK, editing.pinMode)
        assertEquals(3, editing.pinDigitCount)
        assertEquals(0, management.createCalls)
    }

    @Test
    fun invalidUnlockPinClearsItsDigitsAndNeverResumesTheMutation() = runTest {
        val profiles = FakeProfiles()
        val management = FakeManagement()
        val parental = FakeParental(
            authorizationResult = AppResult.Failure(AppError.ParentalPinInvalid),
        )
        val viewModel = ProfileManagementViewModel(profiles, management, parental)
        advanceUntilIdle()

        viewModel.startCreate()
        viewModel.updateName("Nora")
        viewModel.submitDraft()
        enterPin(viewModel, "1234")
        viewModel.submitPin()
        advanceUntilIdle()

        val editing = viewModel.uiState.value as ProfileManagementUiState.Editing
        assertEquals(PinMode.UNLOCK, editing.pinMode)
        assertEquals(0, editing.pinDigitCount)
        assertEquals(ProfileManagementMessage.InvalidPin, editing.message)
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
    ) : ProfileManagementRepository {
        var createCalls = 0
        val setPinCalls = mutableListOf<Pair<String?, String>>()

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
    }

    private class FakeParental(
        hasGrant: Boolean = false,
        private val authorizationResult: AppResult<ParentalGrant>? = null,
    ) : ParentalRepository {
        private var grant = if (hasGrant) "existing-grant" else null
        val authorizeCalls = mutableListOf<String>()
        var grantWasCleared = false

        override suspend fun authorize(pin: String): AppResult<ParentalGrant> {
            authorizeCalls += pin
            authorizationResult?.let { return it }
            grant = "new-grant"
            return AppResult.Success(ParentalGrant(grant!!, Instant.parse("2026-09-16T00:15:00Z")))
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
