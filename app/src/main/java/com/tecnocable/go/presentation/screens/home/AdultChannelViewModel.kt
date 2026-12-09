package com.tecnocable.go.presentation.screens.home

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.ParentalRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.launch

enum class AdultPinError { INVALID, SETUP_REQUIRED, NETWORK, UNAVAILABLE }

data class AdultChannelPrompt(
    val channelId: String,
    val profileId: String,
    val submitting: Boolean = false,
    val error: AdultPinError? = null,
    val pinDigitCount: Int = 0,
)

@HiltViewModel
class AdultChannelViewModel @Inject constructor(
    private val auth: AuthRepository,
    private val parental: ParentalRepository,
) : ViewModel() {
    private val _prompt = MutableStateFlow<AdultChannelPrompt?>(null)
    val prompt = _prompt.asStateFlow()
    private var digits = ""
    private val activeProfileId = auth.observeSession()
        .map { it?.activeProfileId }
        .stateIn(viewModelScope, SharingStarted.Eagerly, null)

    fun needsPin(channel: Channel): Boolean =
        channel.isAdult && activeProfileId.value?.let(parental::currentGrantTokenForPlayback) == null

    fun open(channelId: String) {
        digits = ""
        viewModelScope.launch {
            val profileId = auth.observeSession().first()?.activeProfileId?.takeIf(String::isNotBlank) ?: return@launch
            _prompt.value = AdultChannelPrompt(channelId, profileId)
        }
    }

    fun dismiss() {
        digits = ""
        _prompt.value = null
    }

    fun appendDigit(digit: Int) {
        val current = _prompt.value ?: return
        if (current.submitting || digit !in 0..9 || digits.length >= 6) return
        digits += digit
        _prompt.value = current.copy(pinDigitCount = digits.length, error = null)
    }

    fun deleteDigit() {
        val current = _prompt.value ?: return
        if (current.submitting || digits.isEmpty()) return
        digits = digits.dropLast(1)
        _prompt.value = current.copy(pinDigitCount = digits.length)
    }

    fun submit(onAuthorized: (String) -> Unit) {
        val current = _prompt.value ?: return
        if (current.submitting) return
        if (digits.length != 4 && digits.length != 6) {
            _prompt.value = current.copy(error = AdultPinError.INVALID)
            return
        }
        val pin = digits
        digits = ""
        _prompt.value = current.copy(submitting = true, error = null, pinDigitCount = 0)
        viewModelScope.launch {
            val before = auth.observeSession().first()?.activeProfileId
            if (before != current.profileId) {
                parental.clearGrant()
                dismiss()
                return@launch
            }
            val result = parental.authorize(current.profileId, pin)
            if (_prompt.value?.channelId != current.channelId || auth.observeSession().first()?.activeProfileId != current.profileId) {
                parental.revokeGrant(current.profileId)
                dismiss()
                return@launch
            }
            when (result) {
                is AppResult.Success -> {
                    // PIN verification can succeed while the account-wide adult catalog
                    // remains disabled. Only the verified principal grant may enable it.
                    val settings = parental.getSettings()
                    val activation = when (settings) {
                        is AppResult.Failure -> settings
                        is AppResult.Success -> if (settings.value.adultContentEnabled) AppResult.Success(Unit)
                            else parental.updateSettings(settings.value.copy(adultContentEnabled = true))
                    }
                    if (activation is AppResult.Failure) {
                        parental.revokeGrant(current.profileId)
                        _prompt.value = current.copy(
                            error = if (activation.error == AppError.NetworkUnavailable) AdultPinError.NETWORK else AdultPinError.UNAVAILABLE,
                            pinDigitCount = 0,
                        )
                        return@launch
                    }
                    if (_prompt.value?.channelId != current.channelId || auth.observeSession().first()?.activeProfileId != current.profileId) {
                        parental.revokeGrant(current.profileId)
                        dismiss()
                        return@launch
                    }
                    dismiss()
                    onAuthorized(current.channelId)
                }
                is AppResult.Failure -> {
                    val error = when (result.error) {
                        AppError.ParentalPinInvalid -> AdultPinError.INVALID
                        AppError.ParentalSetupRequired -> AdultPinError.SETUP_REQUIRED
                        AppError.NetworkUnavailable -> AdultPinError.NETWORK
                        else -> AdultPinError.UNAVAILABLE
                    }
                    _prompt.value = current.copy(error = error, pinDigitCount = 0)
                }
            }
        }
    }
}
