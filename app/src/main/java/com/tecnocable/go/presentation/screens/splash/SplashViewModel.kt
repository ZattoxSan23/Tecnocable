package com.tecnocable.go.presentation.screens.splash

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.domain.usecase.RestoreSessionUseCase
import com.tecnocable.go.domain.repository.AuthRepository
import kotlinx.coroutines.flow.first
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

enum class SplashDestination { Login, Profiles, Home }

@HiltViewModel
class SplashViewModel @Inject constructor(
    restoreSession: RestoreSessionUseCase,
    authRepository: AuthRepository,
) : ViewModel() {
    private val _destination = MutableStateFlow<SplashDestination?>(null)
    val destination = _destination.asStateFlow()

    init {
        viewModelScope.launch {
            _destination.value = when {
                !restoreSession() -> SplashDestination.Login
                else -> SplashDestination.Profiles
            }
        }
    }
}
