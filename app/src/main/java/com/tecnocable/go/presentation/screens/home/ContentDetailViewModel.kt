package com.tecnocable.go.presentation.screens.home

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.MovieRepository
import com.tecnocable.go.presentation.navigation.AppRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch

sealed interface DetailLoadState {
    data object Loading : DetailLoadState
    data class Ready(val content: HomeContentItem.VodMovie) : DetailLoadState
    data object Unavailable : DetailLoadState
}

@HiltViewModel
class ContentDetailViewModel @Inject constructor(
    authRepository: AuthRepository,
    private val movieRepository: MovieRepository,
    savedStateHandle: SavedStateHandle,
) : ViewModel() {
    private val contentId = savedStateHandle.get<String>(AppRoute.Detail.CONTENT_ID).orEmpty()
    private val _state = MutableStateFlow<DetailLoadState>(DetailLoadState.Loading)
    val state = _state.asStateFlow()

    init {
        viewModelScope.launch {
            authRepository.observeSession().map { it?.activeProfileId }.distinctUntilChanged().collectLatest { profileId ->
                _state.value = DetailLoadState.Loading
                _state.value = if (profileId.isNullOrBlank() || contentId.isBlank()) {
                    DetailLoadState.Unavailable
                } else {
                    when (val result = movieRepository.getMovie(profileId, contentId)) {
                        is AppResult.Success -> DetailLoadState.Ready(HomeContentItem.VodMovie(result.value))
                        is AppResult.Failure -> DetailLoadState.Unavailable
                    }
                }
            }
        }
    }
}
