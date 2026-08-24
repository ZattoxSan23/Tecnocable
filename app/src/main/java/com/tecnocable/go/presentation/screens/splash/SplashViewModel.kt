package com.tecnocable.go.presentation.screens.splash

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.domain.usecase.ObserveSessionUseCase
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

enum class SplashDestination { Login, Home }

@HiltViewModel
class SplashViewModel @Inject constructor(
    observeSession: ObserveSessionUseCase,
) : ViewModel() {
    private val _destination = MutableStateFlow<SplashDestination?>(null)
    val destination = _destination.asStateFlow()

    init {
        viewModelScope.launch {
            _destination.value = if (observeSession().first() == null) {
                SplashDestination.Login
            } else {
                SplashDestination.Home
            }
        }
    }
}
