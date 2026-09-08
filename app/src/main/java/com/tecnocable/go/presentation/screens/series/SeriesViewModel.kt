package com.tecnocable.go.presentation.screens.series

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Episode
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.SeasonEpisodes
import com.tecnocable.go.domain.model.SeriesDetail
import com.tecnocable.go.domain.repository.CatalogUpdatesRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.repository.SeriesRepository
import com.tecnocable.go.presentation.navigation.AppRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.conflate
import kotlinx.coroutines.launch

sealed interface SeriesUiState {
    data object Loading : SeriesUiState
    data object Error : SeriesUiState
    data class Success(
        val detail: SeriesDetail,
        val selectedSeasonId: String,
        val focusedEpisode: Episode?,
        val previewUrl: String?,
    ) : SeriesUiState {
        val selectedSeason: SeasonEpisodes?
            get() = detail.seasons.firstOrNull { it.season.id == selectedSeasonId } ?: detail.seasons.firstOrNull()
    }
}

@HiltViewModel
class SeriesViewModel @Inject constructor(
    private val seriesRepository: SeriesRepository,
    private val profileRepository: ProfileRepository,
    private val catalogUpdatesRepository: CatalogUpdatesRepository,
    savedStateHandle: SavedStateHandle,
) : ViewModel() {
    private val seriesId = savedStateHandle.get<String>(AppRoute.Series.SERIES_ID).orEmpty()
    private val _uiState = MutableStateFlow<SeriesUiState>(SeriesUiState.Loading)
    val uiState = _uiState.asStateFlow()
    private var profileId: String? = null
    private var catalogJob: Job? = null

    init {
        load()
        catalogJob = viewModelScope.launch {
            catalogUpdatesRepository.observeChanges().conflate().collectLatest { refresh() }
        }
    }

    fun retry() = load()

    fun selectSeason(seasonId: String) {
        val success = _uiState.value as? SeriesUiState.Success ?: return
        if (success.selectedSeasonId == seasonId) return
        val season = success.detail.seasons.firstOrNull { it.season.id == seasonId } ?: return
        _uiState.value = success.copy(
            selectedSeasonId = seasonId,
            focusedEpisode = season.episodes.firstOrNull(),
            previewUrl = success.detail.series.trailerUrl,
        )
    }

    fun onEpisodeFocused(episode: Episode) {
        val success = _uiState.value as? SeriesUiState.Success ?: return
        if (success.focusedEpisode?.id == episode.id) return
        _uiState.value = success.copy(focusedEpisode = episode, previewUrl = success.detail.series.trailerUrl)
    }

    fun playableEpisode(): PlayableContent? {
        val success = _uiState.value as? SeriesUiState.Success ?: return null
        val episode = success.focusedEpisode ?: success.selectedSeason?.episodes?.firstOrNull { it.playable }
        return episode?.takeIf { it.playable }?.let { PlayableContent.Episode(it.id) }
    }

    override fun onCleared() {
        catalogJob?.cancel()
        super.onCleared()
    }

    private fun load() {
        viewModelScope.launch {
            _uiState.value = SeriesUiState.Loading
            val profile = (profileRepository.getActiveProfile() as? AppResult.Success)?.value
                ?: return@launch run { _uiState.value = SeriesUiState.Error }
            profileId = profile.id
            applyDetail(seriesRepository.getSeriesDetail(profile.id, seriesId))
        }
    }

    private suspend fun refresh() {
        val profile = profileId ?: return
        applyDetail(seriesRepository.getSeriesDetail(profile, seriesId), keepSelection = true)
    }

    private fun applyDetail(result: AppResult<SeriesDetail>, keepSelection: Boolean = false) {
        val detail = (result as? AppResult.Success)?.value
        if (detail == null || detail.seasons.isEmpty()) {
            _uiState.value = SeriesUiState.Error
            return
        }
        val previous = _uiState.value as? SeriesUiState.Success
        val seasonId = previous?.selectedSeasonId?.takeIf { id -> keepSelection && detail.seasons.any { it.season.id == id } }
            ?: detail.seasons.first().season.id
        val season = detail.seasons.first { it.season.id == seasonId }
        val focused = previous?.focusedEpisode?.id?.let { id -> season.episodes.firstOrNull { it.id == id } }
            ?: season.episodes.firstOrNull()
        _uiState.value = SeriesUiState.Success(
            detail = detail,
            selectedSeasonId = seasonId,
            focusedEpisode = focused,
            previewUrl = detail.series.trailerUrl,
        )
    }
}
