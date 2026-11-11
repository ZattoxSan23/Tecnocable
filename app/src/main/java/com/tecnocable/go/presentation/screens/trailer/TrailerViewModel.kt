package com.tecnocable.go.presentation.screens.trailer

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Trailer
import com.tecnocable.go.domain.repository.MovieRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.repository.SeriesRepository
import com.tecnocable.go.presentation.navigation.AppRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.Job

sealed interface TrailerUiState {
    data object Loading : TrailerUiState
    data object Unavailable : TrailerUiState
    data class Ready(val title: String, val trailer: Trailer, val lifecycle: TrailerLifecycle) : TrailerUiState
}

@HiltViewModel
class TrailerViewModel @Inject constructor(
    private val profiles: ProfileRepository,
    private val movies: MovieRepository,
    private val series: SeriesRepository,
    savedStateHandle: SavedStateHandle,
    private val telemetry: com.tecnocable.go.domain.repository.TrailerTelemetry,
) : ViewModel() {
    private val type = savedStateHandle.get<String>(AppRoute.Trailer.CONTENT_TYPE).orEmpty()
    private val id = savedStateHandle.get<String>(AppRoute.Trailer.CONTENT_ID).orEmpty()
    private val _state = MutableStateFlow<TrailerUiState>(TrailerUiState.Loading)
    val state = _state.asStateFlow()

    private var reloadJob: Job? = null

    init { reload() }

    suspend fun authorizeExternal(): Boolean {
        val previous = (_state.value as? TrailerUiState.Ready)?.trailer ?: return false
        val profile = (profiles.getActiveProfile() as? AppResult.Success)?.value ?: return false
        val current = when (type) {
            "movie" -> (movies.getMovie(profile.id, id) as? AppResult.Success)?.value?.trailer
            "series" -> (series.getSeriesDetail(profile.id, id) as? AppResult.Success)?.value?.series?.trailer
            else -> null
        }
        return current == previous && (profiles.getActiveProfile() as? AppResult.Success)?.value?.id == profile.id
    }

    fun start() {
        if (_state.value == TrailerUiState.Unavailable) reload()
    }

    fun close() {
        reloadJob?.cancel()
        (_state.value as? TrailerUiState.Ready)?.lifecycle?.close()
        _state.value = TrailerUiState.Unavailable
    }

    override fun onCleared() {
        (_state.value as? TrailerUiState.Ready)?.lifecycle?.close()
        super.onCleared()
    }

    fun reload() {
        (_state.value as? TrailerUiState.Ready)?.lifecycle?.close()
        reloadJob?.cancel()
        reloadJob = viewModelScope.launch {
            _state.value = TrailerUiState.Loading
            val profile = (profiles.getActiveProfile() as? AppResult.Success)?.value
            if (profile == null || id.isBlank()) { _state.value = TrailerUiState.Unavailable; return@launch }
            val result = when (type) {
                "movie" -> (movies.getMovie(profile.id, id) as? AppResult.Success)?.value?.let { it.title to it.trailer }
                "series" -> (series.getSeriesDetail(profile.id, id) as? AppResult.Success)?.value?.series?.let { it.title to it.trailer }
                else -> null
            }
            if ((profiles.getActiveProfile() as? AppResult.Success)?.value?.id != profile.id) {
                _state.value = TrailerUiState.Unavailable
                return@launch
            }
            _state.value = result?.second?.let {
                val session = java.util.UUID.randomUUID().toString()
                val lifecycle = TrailerLifecycle { kind, code ->
                    telemetry.enqueue(profile.id, com.tecnocable.go.domain.repository.TrailerEvent(session, type.uppercase(), id, kind, code))
                }
                lifecycle.open()
                TrailerUiState.Ready(result.first, it, lifecycle)
            } ?: TrailerUiState.Unavailable
        }
    }
}
