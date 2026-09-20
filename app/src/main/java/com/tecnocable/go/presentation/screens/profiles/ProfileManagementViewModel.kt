package com.tecnocable.go.presentation.screens.profiles

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.MaturityLevel
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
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

private val supportedAvatarKeys = setOf("cyan", "blue", "violet", "orange", "green")

data class ProfileDraft(
    val id: String? = null,
    val name: String = "",
    val type: ProfileType = ProfileType.KIDS,
    val avatarKey: String = "cyan",
    val maturityLevel: MaturityLevel = MaturityLevel.SEVEN,
)

enum class PinMode { SETUP, UNLOCK, CHANGE, NONE }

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
}

sealed interface ProfileManagementUiState {
    data object Loading : ProfileManagementUiState

    data class List(
        val profiles: kotlin.collections.List<Profile>,
        val canCreate: Boolean,
        val focusProfileId: String? = null,
        val message: ProfileManagementMessage? = null,
    ) : ProfileManagementUiState

    data class Editing(
        val draft: ProfileDraft,
        val pinMode: PinMode = PinMode.NONE,
        val pinStep: PinStep = PinStep.NONE,
        val pinDigitCount: Int = 0,
        val isSubmitting: Boolean = false,
        val message: ProfileManagementMessage? = null,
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
    private var pendingMutation: PendingMutation? = null
    private var isSubmitting = false
    private var editorMessage: ProfileManagementMessage? = null

    init {
        reload()
    }

    fun retry() {
        if (isSubmitting) return
        reload()
    }

    fun startCreate() {
        val list = _uiState.value as? ProfileManagementUiState.List ?: return
        if (!list.canCreate) {
            _uiState.value = list.copy(message = ProfileManagementMessage.ProfileLimitReached)
            return
        }
        pendingMutation = null
        clearPinBuffers()
        draft = ProfileDraft()
        pinMode = PinMode.NONE
        pinStep = PinStep.NONE
        editorMessage = null
        publishEditing()
    }

    fun startEdit(profileId: String) {
        val profile = profiles.firstOrNull { it.id == profileId } ?: return
        pendingMutation = null
        clearPinBuffers()
        draft = ProfileDraft(
            id = profile.id,
            name = profile.name,
            type = profile.type,
            avatarKey = profile.avatarKey,
            maturityLevel = profile.maturityLevel,
        )
        pinMode = PinMode.NONE
        pinStep = PinStep.NONE
        editorMessage = null
        publishEditing()
    }

    fun cancelEditing() {
        if (isSubmitting) return
        pendingMutation = null
        clearPinBuffers()
        pinMode = PinMode.NONE
        pinStep = PinStep.NONE
        editorMessage = null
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
        if (parentalRepository.currentGrantTokenForPlayback() == null) {
            pendingMutation = mutation
            beginPinEntry(PinMode.UNLOCK)
            return
        }
        runMutation(mutation)
    }

    fun startPinChange() {
        if (isSubmitting || _uiState.value !is ProfileManagementUiState.List) return
        pendingMutation = null
        clearPinBuffers()
        draft = ProfileDraft()
        pinMode = PinMode.CHANGE
        pinStep = PinStep.CURRENT
        editorMessage = null
        publishEditing()
    }

    fun appendPinDigit(digit: Int) {
        if (digit !in 0..9 || pinMode == PinMode.NONE || isSubmitting || pinInput.length >= PIN_LENGTH) return
        pinInput += digit
        editorMessage = null
        publishEditing()
    }

    fun deletePinDigit() {
        if (pinMode == PinMode.NONE || isSubmitting || pinInput.isEmpty()) return
        pinInput = pinInput.dropLast(1)
        editorMessage = null
        publishEditing()
    }

    fun submitPin() {
        if (pinMode == PinMode.NONE || isSubmitting || pinInput.length != PIN_LENGTH) return
        when (pinMode) {
            PinMode.UNLOCK -> authorizeAndResume(consumePin())
            PinMode.SETUP -> submitSetupPin()
            PinMode.CHANGE -> submitChangedPin()
            PinMode.NONE -> Unit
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
                    when (managementRepository.setPin(currentPin = null, newPin = newPin)) {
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
                    when (val result = managementRepository.setPin(oldPin, newPin)) {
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
            when (val result = parentalRepository.authorize(pin)) {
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
                        beginPinEntry(PinMode.UNLOCK)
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
                    publishList(focusProfileId = focusProfileId)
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
        )
    }

    private fun publishEditing() {
        _uiState.value = ProfileManagementUiState.Editing(
            draft = draft,
            pinMode = pinMode,
            pinStep = pinStep,
            pinDigitCount = pinInput.length,
            isSubmitting = isSubmitting,
            message = editorMessage,
        )
    }

    private fun canEditDraft() =
        !isSubmitting && (_uiState.value as? ProfileManagementUiState.Editing)?.pinMode == PinMode.NONE

    private fun consumePin(): String = pinInput.also { pinInput = "" }

    private fun clearPinBuffers() {
        pinInput = ""
        setupPin = ""
        currentPin = ""
        nextPin = ""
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

private fun allowedMaturityLevels(type: ProfileType): Set<MaturityLevel> = when (type) {
    ProfileType.ADULT -> MaturityLevel.entries.toSet()
    ProfileType.KIDS -> MaturityLevel.entries.filterTo(mutableSetOf()) { it != MaturityLevel.ADULT }
}

private fun AppError.toProfileManagementMessage(): ProfileManagementMessage = when (this) {
    AppError.ProfileLimitReached -> ProfileManagementMessage.ProfileLimitReached
    AppError.ProfileValidationFailed -> ProfileManagementMessage.InvalidProfile
    else -> ProfileManagementMessage.SaveFailed
}
