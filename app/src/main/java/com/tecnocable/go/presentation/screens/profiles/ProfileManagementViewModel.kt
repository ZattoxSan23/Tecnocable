package com.tecnocable.go.presentation.screens.profiles

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.MaturityLevel
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.model.AdultPinGeneration
import com.tecnocable.go.domain.repository.CreateProfileCommand
import com.tecnocable.go.domain.repository.ParentalRepository
import com.tecnocable.go.domain.repository.ProfileManagementRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

private const val MAX_PROFILES = 5
private const val PIN_LENGTH = 4
private const val ADULT_PIN_LENGTH = 6

private val supportedAvatarKeys = setOf("cyan", "blue", "violet", "orange", "green")

data class ProfileDraft(
    val id: String? = null,
    val name: String = "",
    val type: ProfileType = ProfileType.KIDS,
    val avatarKey: String = "cyan",
    val maturityLevel: MaturityLevel = MaturityLevel.SEVEN,
    val hasProfilePin: Boolean = false,
    val adultPinConfigured: Boolean = false,
)

enum class PinMode { SETUP, UNLOCK, CHANGE, ENTRY_SETUP, ENTRY_CHANGE, ENTRY_REMOVE, ENTRY_RECOVER, NONE }

/** The current prompt only; pin values themselves are intentionally never exposed to UI state. */
enum class PinStep { NONE, ENTER, CURRENT, NEW, CONFIRMATION }

enum class ProfileManagementMessage {
    LoadFailed,
    InvalidProfile,
    ProfileLimitReached,
    InvalidPin,
    PinConfirmationMismatch,
    PinUpdateFailed,
    SaveFailed,
    InvalidCredentials,
}

enum class ProfileManagementAuthError { InvalidCredentials, ServiceUnavailable, SessionExpired }

sealed interface ProfileManagementUiState {
    data object Loading : ProfileManagementUiState

    data class AuthRequired(val submitting: Boolean = false, val error: ProfileManagementAuthError? = null) : ProfileManagementUiState

    data class List(
        val profiles: kotlin.collections.List<Profile>,
        val canCreate: Boolean,
        val focusProfileId: String? = null,
        val message: ProfileManagementMessage? = null,
        val canGenerateAdultPin: Boolean = false,
        val generatingAdultPin: Boolean = false,
        val adultPinNotice: AdultPinGeneration? = null,
    ) : ProfileManagementUiState

    data class Editing(
        val draft: ProfileDraft,
        val pinMode: PinMode = PinMode.NONE,
        val pinStep: PinStep = PinStep.NONE,
        val pinDigitCount: Int = 0,
        val pinRequiredDigits: Int = PIN_LENGTH,
        val acceptsLegacyAdultPin: Boolean = false,
        val isSubmitting: Boolean = false,
        val message: ProfileManagementMessage? = null,
        val generatingAdultPin: Boolean = false,
        val adultPinNotice: AdultPinGeneration? = null,
    ) : ProfileManagementUiState

    data class Error(val message: ProfileManagementMessage) : ProfileManagementUiState
}

@HiltViewModel
class ProfileManagementViewModel @Inject constructor(
    private val profileRepository: ProfileRepository,
    private val managementRepository: ProfileManagementRepository,
    private val parentalRepository: ParentalRepository,
) : ViewModel() {
    private val _uiState = MutableStateFlow<ProfileManagementUiState>(ProfileManagementUiState.Loading)
    val uiState = _uiState.asStateFlow()

    private var profiles: List<Profile> = emptyList()
    private var draft = ProfileDraft()
    private var pinMode = PinMode.NONE
    private var pinStep = PinStep.NONE
    private var pinInput = ""
    private var setupPin = ""
    private var currentPin = ""
    private var nextPin = ""
    private var entryPinInput = ""
    private var entryCurrentPin = ""
    private var entryNextPin = ""
    private var pendingMutation: PendingMutation? = null
    private var isSubmitting = false
    private var editorMessage: ProfileManagementMessage? = null
    private var canGenerateAdultPin = false
    private var editorGeneratingAdultPin = false
    private var editorAdultPinNotice: AdultPinGeneration? = null
    private var targetAdultProfileId: String? = null

    init {
        reload()
    }

    fun retry() {
        if (isSubmitting) return
        reload()
    }

    fun authenticateManagement(dni: String, password: String) {
        val state = _uiState.value as? ProfileManagementUiState.AuthRequired ?: return
        if (state.submitting) return
        if (dni.isBlank() || password.isBlank()) {
            _uiState.value = state.copy(error = ProfileManagementAuthError.InvalidCredentials)
            return
        }
        _uiState.value = state.copy(submitting = true, error = null)
        viewModelScope.launch {
            when (val result = managementRepository.authenticateManagement(dni.trim(), password)) {
                is AppResult.Success -> {
                    val mutation = pendingMutation
                    pendingMutation = null
                    if (mutation == null) publishList() else runMutation(mutation)
                }
                is AppResult.Failure -> _uiState.value = ProfileManagementUiState.AuthRequired(error = when (result.error) {
                    AppError.ProfileManagementUnavailable, AppError.NetworkUnavailable, AppError.PlaybackFailed -> ProfileManagementAuthError.ServiceUnavailable
                    AppError.Unauthorized -> ProfileManagementAuthError.SessionExpired
                    else -> ProfileManagementAuthError.InvalidCredentials
                })
            }
        }
    }

    fun startCreate() {
        val list = _uiState.value as? ProfileManagementUiState.List ?: return
        if (!list.canCreate) {
            _uiState.value = list.copy(message = ProfileManagementMessage.ProfileLimitReached)
            return
        }
        pendingMutation = null
        targetAdultProfileId = null
        editorGeneratingAdultPin = false
        clearPinBuffers()
        draft = if (profiles.isEmpty()) ProfileDraft(type = ProfileType.ADULT, maturityLevel = MaturityLevel.ADULT) else ProfileDraft()
        pinMode = PinMode.NONE
        pinStep = PinStep.NONE
        editorMessage = null
        editorAdultPinNotice = null
        publishEditing()
    }

    fun startEdit(profileId: String) {
        val profile = profiles.firstOrNull { it.id == profileId } ?: return
        pendingMutation = null
        targetAdultProfileId = null
        editorGeneratingAdultPin = false
        clearPinBuffers()
        draft = ProfileDraft(
            id = profile.id,
            name = profile.name,
            type = profile.type,
            avatarKey = profile.avatarKey,
            maturityLevel = profile.maturityLevel,
            hasProfilePin = profile.hasProfilePin,
            adultPinConfigured = profile.adultPinConfigured,
        )
        pinMode = PinMode.NONE
        pinStep = PinStep.NONE
        editorMessage = null
        editorAdultPinNotice = null
        publishEditing()
    }

    fun cancelEditing() {
        if (isSubmitting) return
        pendingMutation = null
        targetAdultProfileId = null
        editorGeneratingAdultPin = false
        clearPinBuffers()
        pinMode = PinMode.NONE
        pinStep = PinStep.NONE
        editorMessage = null
        editorAdultPinNotice = null
        publishList()
    }

    fun updateName(name: String) {
        if (!canEditDraft()) return
        draft = draft.copy(name = name)
        editorMessage = null
        publishEditing()
    }

    fun selectType(type: ProfileType) {
        if (!canEditDraft() || draft.id != null) return
        if (profiles.isEmpty() && type != ProfileType.ADULT) return
        draft = draft.copy(type = type, maturityLevel = MaturityLevel.defaultFor(type))
        editorMessage = null
        publishEditing()
    }

    fun selectAvatar(avatarKey: String) {
        if (!canEditDraft() || avatarKey !in supportedAvatarKeys) return
        draft = draft.copy(avatarKey = avatarKey)
        editorMessage = null
        publishEditing()
    }

    fun selectMaturity(level: MaturityLevel) {
        if (!canEditDraft() || level !in allowedMaturityLevels(draft.type)) return
        draft = draft.copy(maturityLevel = level)
        editorMessage = null
        publishEditing()
    }

    fun submitDraft() {
        if (!canEditDraft()) return
        val command = draft.toCommandOrNull()
        if (command == null) {
            editorMessage = ProfileManagementMessage.InvalidProfile
            publishEditing()
            return
        }
        if (draft.id == null && profiles.size >= MAX_PROFILES) {
            editorMessage = ProfileManagementMessage.ProfileLimitReached
            publishEditing()
            return
        }

        val profileId = draft.id
        val mutation = if (profileId == null) {
            PendingMutation.Create(command)
        } else {
            PendingMutation.Update(profileId, command)
        }
        if (profiles.isNotEmpty() && !managementRepository.hasManagementGrant()) {
            pendingMutation = mutation
            _uiState.value = ProfileManagementUiState.AuthRequired()
            return
        }
        runMutation(mutation)
    }

    fun startPinChange() {
        if (isSubmitting || _uiState.value !is ProfileManagementUiState.List) return
        pendingMutation = null
        clearPinBuffers()
        draft = ProfileDraft()
        targetAdultProfileId = null
        pinMode = PinMode.CHANGE
        pinStep = PinStep.CURRENT
        editorMessage = null
        publishEditing()
    }

    fun startAdultPinChangeForDraft() {
        if (isSubmitting || !canEditDraft() || draft.type != ProfileType.ADULT || draft.id == null) return
        targetAdultProfileId = draft.id
        clearPinBuffers()
        pinMode = if (draft.adultPinConfigured) PinMode.CHANGE else PinMode.SETUP
        pinStep = if (draft.adultPinConfigured) PinStep.CURRENT else PinStep.NEW
        editorMessage = null
        publishEditing()
    }

    fun generateAdultPinForDraft() {
        val profileId = draft.id ?: return
        if (isSubmitting || editorGeneratingAdultPin || !canEditDraft() || draft.type != ProfileType.ADULT || draft.adultPinConfigured) return
        editorGeneratingAdultPin = true
        editorAdultPinNotice = null
        publishEditing()
        viewModelScope.launch {
            val result = managementRepository.generateAdultPin(profileId)
            editorGeneratingAdultPin = false
            when (result) {
                is AppResult.Success -> {
                    draft = draft.copy(adultPinConfigured = true)
                    editorAdultPinNotice = result.value
                    editorMessage = null
                }
                is AppResult.Failure -> editorMessage = ProfileManagementMessage.PinUpdateFailed
            }
            publishEditing()
        }
    }

    fun regenerateAdultPinForDraft(dni: String, password: String) {
        val profileId = draft.id ?: return
        if (isSubmitting || editorGeneratingAdultPin || !canEditDraft() || draft.type != ProfileType.ADULT || !draft.adultPinConfigured) return
        if (dni.isBlank() || password.isBlank()) {
            editorMessage = ProfileManagementMessage.InvalidCredentials
            publishEditing()
            return
        }
        editorGeneratingAdultPin = true
        editorAdultPinNotice = null
        publishEditing()
        viewModelScope.launch {
            val result = managementRepository.regenerateAdultPin(profileId, dni.trim(), password)
            editorGeneratingAdultPin = false
            when (result) {
                is AppResult.Success -> {
                    editorAdultPinNotice = result.value
                    editorMessage = null
                }
                is AppResult.Failure -> editorMessage = ProfileManagementMessage.InvalidCredentials
            }
            publishEditing()
        }
    }

    fun startProfilePinSetup() {
        if (isSubmitting || draft.id == null || draft.hasProfilePin || !canEditDraft()) return
        clearPinBuffers()
        pinMode = PinMode.ENTRY_SETUP
        pinStep = PinStep.NEW
        publishEditing()
    }

    fun startProfilePinChange() {
        if (isSubmitting || draft.id == null || !draft.hasProfilePin || !canEditDraft()) return
        clearPinBuffers()
        pinMode = PinMode.ENTRY_CHANGE
        pinStep = PinStep.CURRENT
        publishEditing()
    }

    fun startProfilePinRemove() {
        if (isSubmitting || draft.id == null || !draft.hasProfilePin || !canEditDraft()) return
        clearPinBuffers()
        pinMode = PinMode.ENTRY_REMOVE
        pinStep = PinStep.CURRENT
        publishEditing()
    }

    fun startProfilePinRecovery() {
        if (isSubmitting || draft.id == null || !draft.hasProfilePin || !canEditDraft()) return
        clearPinBuffers()
        pinMode = PinMode.ENTRY_RECOVER
        pinStep = PinStep.NEW
        publishEditing()
    }

    fun generateAdultPin() {
        val current = _uiState.value as? ProfileManagementUiState.List ?: return
        if (!current.canGenerateAdultPin || current.generatingAdultPin) return
        _uiState.value = current.copy(generatingAdultPin = true, adultPinNotice = null, message = null)
        viewModelScope.launch {
            val result = managementRepository.generateAdultPin()
            val list = _uiState.value as? ProfileManagementUiState.List ?: return@launch
            _uiState.value = when (result) {
                is AppResult.Success -> list.copy(generatingAdultPin = false, adultPinNotice = result.value)
                is AppResult.Failure -> list.copy(generatingAdultPin = false, message = ProfileManagementMessage.PinUpdateFailed)
            }
        }
    }

    fun appendPinDigit(digit: Int) {
        if (digit !in 0..9 || pinMode == PinMode.NONE || isSubmitting) return
        if (pinMode.isProfileEntry()) {
            if (entryPinInput.length >= PIN_LENGTH) return
            entryPinInput += digit
        } else {
            if (pinInput.length >= requiredPinDigits()) return
            pinInput += digit
        }
        editorMessage = null
        publishEditing()
    }

    fun deletePinDigit() {
        if (pinMode == PinMode.NONE || isSubmitting) return
        if (pinMode.isProfileEntry()) {
            if (entryPinInput.isEmpty()) return
            entryPinInput = entryPinInput.dropLast(1)
        } else {
            if (pinInput.isEmpty()) return
            pinInput = pinInput.dropLast(1)
        }
        editorMessage = null
        publishEditing()
    }

    fun submitPin() {
        if (pinMode == PinMode.NONE || isSubmitting) return
        val enteredLength = (if (pinMode.isProfileEntry()) entryPinInput else pinInput).length
        if (enteredLength != requiredPinDigits() && !(targetAdultProfileId != null && pinStep == PinStep.CURRENT && enteredLength == PIN_LENGTH)) return
        when (pinMode) {
            PinMode.UNLOCK -> authorizeAndResume(consumePin())
            PinMode.SETUP -> submitSetupPin()
            PinMode.CHANGE -> submitChangedPin()
            PinMode.ENTRY_SETUP, PinMode.ENTRY_CHANGE, PinMode.ENTRY_REMOVE, PinMode.ENTRY_RECOVER -> submitProfileEntryPin()
            PinMode.NONE -> Unit
        }
    }

    private fun submitProfileEntryPin() {
        val profileId = draft.id ?: return
        when (pinStep) {
            PinStep.CURRENT -> {
                entryCurrentPin = entryPinInput.also { entryPinInput = "" }
                if (pinMode == PinMode.ENTRY_REMOVE) {
                    isSubmitting = true
                    publishEditing()
                    viewModelScope.launch {
                        val result = managementRepository.removeProfilePin(profileId, entryCurrentPin)
                        finishProfileEntryPin(result, profileId)
                    }
                } else {
                    pinStep = PinStep.NEW
                    publishEditing()
                }
            }
            PinStep.NEW -> {
                entryNextPin = entryPinInput.also { entryPinInput = "" }
                pinStep = PinStep.CONFIRMATION
                publishEditing()
            }
            PinStep.CONFIRMATION -> {
                val confirmation = entryPinInput.also { entryPinInput = "" }
                if (confirmation != entryNextPin) {
                    entryNextPin = ""
                    pinStep = if (pinMode == PinMode.ENTRY_CHANGE) PinStep.CURRENT else PinStep.NEW
                    editorMessage = ProfileManagementMessage.PinConfirmationMismatch
                    publishEditing()
                    return
                }
                val current = entryCurrentPin.takeIf { pinMode == PinMode.ENTRY_CHANGE }
                val next = entryNextPin
                isSubmitting = true
                publishEditing()
                viewModelScope.launch {
                    val result = managementRepository.setProfilePin(profileId, current, next)
                    finishProfileEntryPin(result, profileId)
                }
            }
            else -> Unit
        }
    }

    private fun finishProfileEntryPin(result: AppResult<Unit>, profileId: String) {
        isSubmitting = false
        clearPinBuffers()
        when (result) {
            is AppResult.Success -> {
                pinMode = PinMode.NONE
                pinStep = PinStep.NONE
                editorMessage = null
                reload(profileId)
            }
            is AppResult.Failure -> {
                pinStep = if (pinMode == PinMode.ENTRY_SETUP || pinMode == PinMode.ENTRY_RECOVER) PinStep.NEW else PinStep.CURRENT
                editorMessage = ProfileManagementMessage.InvalidPin
                publishEditing()
            }
        }
    }

    fun cancelPinEntry() {
        if (pinMode == PinMode.NONE || isSubmitting) return
        clearPinBuffers()
        pinMode = PinMode.NONE
        pinStep = PinStep.NONE
        pendingMutation = null
        editorMessage = null
        publishEditing()
    }

    fun focusTargetHandled() {
        val list = _uiState.value as? ProfileManagementUiState.List ?: return
        if (list.focusProfileId != null) _uiState.value = list.copy(focusProfileId = null)
    }

    override fun onCleared() {
        clearPinBuffers()
        pendingMutation = null
        super.onCleared()
    }

    private fun submitSetupPin() {
        when (pinStep) {
            PinStep.NEW -> {
                setupPin = consumePin()
                pinStep = PinStep.CONFIRMATION
                publishEditing()
            }
            PinStep.CONFIRMATION -> {
                val confirmation = consumePin()
                if (confirmation != setupPin) {
                    clearPinBuffers()
                    pinStep = PinStep.NEW
                    editorMessage = ProfileManagementMessage.PinConfirmationMismatch
                    publishEditing()
                    return
                }
                val newPin = setupPin
                clearPinBuffers()
                isSubmitting = true
                publishEditing()
                viewModelScope.launch {
                    when (targetAdultProfileId?.let { managementRepository.setAdultPin(it, currentPin = null, newPin = newPin) }
                        ?: managementRepository.setPin(currentPin = null, newPin = newPin)) {
                        is AppResult.Success -> {
                            // This path is also used when an account without a PIN chose
                            // "change PIN". In that case there is no profile mutation to
                            // resume, so a temporary grant is neither useful nor expected.
                            if (pendingMutation == null) {
                                parentalRepository.clearGrant()
                                isSubmitting = false
                                pinMode = PinMode.NONE
                                pinStep = PinStep.NONE
                                editorMessage = null
                                reload()
                            } else {
                                authorizeAndResume(newPin, alreadySubmitting = true)
                            }
                        }
                        is AppResult.Failure -> {
                            isSubmitting = false
                            pinMode = PinMode.SETUP
                            pinStep = PinStep.NEW
                            editorMessage = ProfileManagementMessage.PinUpdateFailed
                            publishEditing()
                        }
                    }
                }
            }
            else -> Unit
        }
    }

    private fun submitChangedPin() {
        when (pinStep) {
            PinStep.CURRENT -> {
                currentPin = consumePin()
                pinStep = PinStep.NEW
                publishEditing()
            }
            PinStep.NEW -> {
                nextPin = consumePin()
                pinStep = PinStep.CONFIRMATION
                publishEditing()
            }
            PinStep.CONFIRMATION -> {
                val confirmation = consumePin()
                if (confirmation != nextPin) {
                    clearPinBuffers()
                    pinStep = PinStep.CURRENT
                    editorMessage = ProfileManagementMessage.PinConfirmationMismatch
                    publishEditing()
                    return
                }
                val oldPin = currentPin
                val newPin = nextPin
                clearPinBuffers()
                isSubmitting = true
                publishEditing()
                viewModelScope.launch {
                    when (val result = targetAdultProfileId?.let { managementRepository.setAdultPin(it, oldPin, newPin) }
                        ?: managementRepository.setPin(oldPin, newPin)) {
                        is AppResult.Success -> {
                            parentalRepository.clearGrant()
                            isSubmitting = false
                            pinMode = PinMode.NONE
                            pinStep = PinStep.NONE
                            editorMessage = null
                            reload()
                        }
                        is AppResult.Failure -> {
                            isSubmitting = false
                            if (result.error == AppError.ParentalSetupRequired) {
                                beginPinEntry(PinMode.SETUP)
                            } else {
                                pinMode = PinMode.CHANGE
                                pinStep = PinStep.CURRENT
                                editorMessage = ProfileManagementMessage.PinUpdateFailed
                                publishEditing()
                            }
                        }
                    }
                }
            }
            else -> Unit
        }
    }

    private fun authorizeAndResume(pin: String, alreadySubmitting: Boolean = false) {
        if (isSubmitting && !alreadySubmitting) return
        isSubmitting = true
        publishEditing()
        viewModelScope.launch {
            val principalId = profiles.firstOrNull { it.isPrincipal && it.type == ProfileType.ADULT }?.id
                ?: profiles.firstOrNull { it.type == ProfileType.ADULT }?.id
            val result = if (principalId == null) AppResult.Failure(AppError.ParentalAuthorizationRequired)
                else parentalRepository.authorize(principalId, pin)
            when (result) {
                is AppResult.Success -> {
                    val mutation = pendingMutation
                    pendingMutation = null
                    if (mutation == null) {
                        isSubmitting = false
                        pinMode = PinMode.NONE
                        pinStep = PinStep.NONE
                        publishEditing()
                    } else {
                        executeMutation(mutation)
                    }
                }
                is AppResult.Failure -> handleAuthorizationFailure(result.error)
            }
        }
    }

    private fun handleAuthorizationFailure(error: AppError) {
        clearPinBuffers()
        isSubmitting = false
        when (error) {
            AppError.ParentalSetupRequired -> beginPinEntry(PinMode.SETUP)
            else -> {
                pinMode = PinMode.UNLOCK
                pinStep = PinStep.ENTER
                editorMessage = if (error == AppError.ParentalPinInvalid) {
                    ProfileManagementMessage.InvalidPin
                } else {
                    ProfileManagementMessage.SaveFailed
                }
                publishEditing()
            }
        }
    }

    private fun runMutation(mutation: PendingMutation) {
        if (isSubmitting) return
        isSubmitting = true
        editorMessage = null
        publishEditing()
        viewModelScope.launch { executeMutation(mutation) }
    }

    private suspend fun executeMutation(mutation: PendingMutation) {
        val result = when (mutation) {
            is PendingMutation.Create -> managementRepository.create(mutation.command)
            is PendingMutation.Update -> managementRepository.update(mutation.profileId, mutation.command)
        }
        when (result) {
            is AppResult.Success -> {
                clearPinBuffers()
                isSubmitting = false
                pinMode = PinMode.NONE
                pinStep = PinStep.NONE
                editorMessage = null
                reload(result.value.id)
            }
            is AppResult.Failure -> {
                isSubmitting = false
                when (result.error) {
                    AppError.ParentalSetupRequired -> {
                        pendingMutation = mutation
                        beginPinEntry(PinMode.SETUP)
                    }
                    AppError.ParentalAuthorizationRequired -> {
                        pendingMutation = mutation
                        _uiState.value = ProfileManagementUiState.AuthRequired()
                    }
                    AppError.ProfileLimitReached -> {
                        pendingMutation = null
                        editorMessage = ProfileManagementMessage.ProfileLimitReached
                        publishEditing()
                    }
                    else -> {
                        pendingMutation = null
                        editorMessage = result.error.toProfileManagementMessage()
                        publishEditing()
                    }
                }
            }
        }
    }

    private fun beginPinEntry(mode: PinMode) {
        clearPinBuffers()
        pinMode = mode
        pinStep = when (mode) {
            PinMode.SETUP -> PinStep.NEW
            PinMode.UNLOCK -> PinStep.ENTER
            PinMode.CHANGE -> PinStep.CURRENT
            PinMode.ENTRY_SETUP -> PinStep.NEW
            PinMode.ENTRY_RECOVER -> PinStep.NEW
            PinMode.ENTRY_CHANGE, PinMode.ENTRY_REMOVE -> PinStep.CURRENT
            PinMode.NONE -> PinStep.NONE
        }
        editorMessage = null
        publishEditing()
    }

    private fun reload(focusProfileId: String? = null) {
        _uiState.value = ProfileManagementUiState.Loading
        viewModelScope.launch {
            when (val result = profileRepository.getProfiles()) {
                is AppResult.Success -> {
                    profiles = result.value
                    val active = if (profiles.isEmpty()) null else (profileRepository.getActiveProfile() as? AppResult.Success)?.value
                    canGenerateAdultPin = profiles.any { profile ->
                        profile.isPrincipal && profile.type == ProfileType.ADULT &&
                            (active?.id == profile.id || (active == null && profiles.size == 1))
                    } && (parentalRepository.getSettings() as? AppResult.Success)?.value?.pinConfigured == false
                    if (profiles.isEmpty()) {
                        draft = ProfileDraft(type = ProfileType.ADULT, maturityLevel = MaturityLevel.ADULT)
                        pinMode = PinMode.NONE
                        publishEditing()
                    } else {
                        if (managementRepository.hasManagementGrant()) publishList(focusProfileId = focusProfileId)
                        else _uiState.value = ProfileManagementUiState.AuthRequired()
                    }
                }
                is AppResult.Failure -> _uiState.value = ProfileManagementUiState.Error(ProfileManagementMessage.LoadFailed)
            }
        }
    }

    private fun publishList(
        focusProfileId: String? = null,
        message: ProfileManagementMessage? = null,
    ) {
        _uiState.value = ProfileManagementUiState.List(
            profiles = profiles,
            canCreate = profiles.size < MAX_PROFILES,
            focusProfileId = focusProfileId,
            message = message,
            canGenerateAdultPin = canGenerateAdultPin,
        )
    }

    private fun publishEditing() {
        _uiState.value = ProfileManagementUiState.Editing(
            draft = draft,
            pinMode = pinMode,
            pinStep = pinStep,
            pinDigitCount = if (pinMode.isProfileEntry()) entryPinInput.length else pinInput.length,
            pinRequiredDigits = requiredPinDigits(),
            acceptsLegacyAdultPin = targetAdultProfileId != null && pinStep == PinStep.CURRENT,
            isSubmitting = isSubmitting,
            message = editorMessage,
            generatingAdultPin = editorGeneratingAdultPin,
            adultPinNotice = editorAdultPinNotice,
        )
    }

    private fun requiredPinDigits() = if (targetAdultProfileId != null && !pinMode.isProfileEntry()) ADULT_PIN_LENGTH else PIN_LENGTH

    private fun canEditDraft() =
        !isSubmitting && (_uiState.value as? ProfileManagementUiState.Editing)?.pinMode == PinMode.NONE

    private fun consumePin(): String = pinInput.also { pinInput = "" }

    private fun clearPinBuffers() {
        pinInput = ""
        setupPin = ""
        currentPin = ""
        nextPin = ""
        entryPinInput = ""
        entryCurrentPin = ""
        entryNextPin = ""
    }

    private fun ProfileDraft.toCommandOrNull(): CreateProfileCommand? {
        val trimmedName = name.trim()
        if (trimmedName.length !in 1..40 || avatarKey !in supportedAvatarKeys || maturityLevel !in allowedMaturityLevels(type)) {
            return null
        }
        return CreateProfileCommand(trimmedName, type, avatarKey, maturityLevel)
    }

    private sealed interface PendingMutation {
        data class Create(val command: CreateProfileCommand) : PendingMutation
        data class Update(val profileId: String, val command: CreateProfileCommand) : PendingMutation
    }
}

private fun PinMode.isProfileEntry() = this == PinMode.ENTRY_SETUP || this == PinMode.ENTRY_CHANGE || this == PinMode.ENTRY_REMOVE || this == PinMode.ENTRY_RECOVER

private fun allowedMaturityLevels(type: ProfileType): Set<MaturityLevel> = when (type) {
    ProfileType.ADULT -> MaturityLevel.entries.toSet()
    ProfileType.TEEN -> MaturityLevel.entries.filterTo(mutableSetOf()) { it.apiValue <= MaturityLevel.SIXTEEN.apiValue }
    ProfileType.KIDS -> MaturityLevel.entries.filterTo(mutableSetOf()) { it != MaturityLevel.ADULT }
}

private fun AppError.toProfileManagementMessage(): ProfileManagementMessage = when (this) {
    AppError.ProfileLimitReached -> ProfileManagementMessage.ProfileLimitReached
    AppError.ProfileValidationFailed -> ProfileManagementMessage.InvalidProfile
    else -> ProfileManagementMessage.SaveFailed
}
