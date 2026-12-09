package com.tecnocable.go.presentation.screens.search

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.CatalogPage
import com.tecnocable.go.domain.repository.MovieRepository
import com.tecnocable.go.domain.repository.SeriesRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch

enum class SearchType { ALL, MOVIES, SERIES }

data class SearchSlice<T>(
    val items: List<T> = emptyList(),
    val nextCursor: String? = null,
    val loading: Boolean = false,
    val error: AppError? = null,
)

data class SearchUiState(
    val query: String = "",
    val type: SearchType = SearchType.ALL,
    val genre: String? = null,
    val movies: SearchSlice<Movie> = SearchSlice(),
    val series: SearchSlice<Series> = SearchSlice(),
) {
    val isEmpty: Boolean get() = query.trim().length >= 2 && !movies.loading && !series.loading &&
        movies.error == null && series.error == null && movies.items.isEmpty() && series.items.isEmpty()
}

@HiltViewModel
class SearchViewModel @Inject constructor(
    authRepository: AuthRepository,
    private val movieRepository: MovieRepository,
    private val seriesRepository: SeriesRepository,
) : ViewModel() {
    private val _uiState = MutableStateFlow(SearchUiState())
    val uiState: StateFlow<SearchUiState> = _uiState.asStateFlow()

    private var profileId: String? = null
    private var generation = 0L
    private var debounceJob: Job? = null
    private var movieJob: Job? = null
    private var seriesJob: Job? = null

    init {
        viewModelScope.launch {
            authRepository.observeSession().map { it?.activeProfileId?.takeIf(String::isNotBlank) }
                .distinctUntilChanged().collect { nextProfile ->
                    profileId = nextProfile
                    resetAndSearch()
                }
        }
    }

    fun onQueryChanged(query: String) {
        if (_uiState.value.query == query) return
        _uiState.value = _uiState.value.copy(query = query)
        resetAndSearch(debounce = true)
    }

    fun onTypeSelected(type: SearchType) {
        if (_uiState.value.type == type) return
        _uiState.value = _uiState.value.copy(type = type)
        resetAndSearch()
    }

    fun onGenreSelected(genre: String?) {
        val normalized = genre?.trim()?.takeIf(String::isNotEmpty)
        if (_uiState.value.genre == normalized) return
        _uiState.value = _uiState.value.copy(genre = normalized)
        resetAndSearch()
    }

    fun retry() = resetAndSearch()

    fun loadNextPage() {
        val profile = profileId ?: return
        val current = _uiState.value
        if (current.query.trim().length < 2) return
        val requestGeneration = generation
        if (current.type != SearchType.SERIES && current.movies.nextCursor != null && !current.movies.loading) {
            searchMovies(profile, current.query.trim(), current.genre, current.movies.nextCursor, requestGeneration)
        }
        if (current.type != SearchType.MOVIES && current.series.nextCursor != null && !current.series.loading) {
            searchSeries(profile, current.query.trim(), current.genre, current.series.nextCursor, requestGeneration)
        }
    }

    private fun resetAndSearch(debounce: Boolean = false) {
        generation++
        debounceJob?.cancel()
        movieJob?.cancel()
        seriesJob?.cancel()
        _uiState.value = _uiState.value.copy(movies = SearchSlice(), series = SearchSlice())
        val profile = profileId ?: return
        val query = _uiState.value.query.trim()
        if (query.length < 2) return
        val requestGeneration = generation
        debounceJob = viewModelScope.launch {
            if (debounce) delay(300)
            if (requestGeneration != generation || profileId != profile) return@launch
            val current = _uiState.value
            if (current.type != SearchType.SERIES) searchMovies(profile, query, current.genre, null, requestGeneration)
            if (current.type != SearchType.MOVIES) searchSeries(profile, query, current.genre, null, requestGeneration)
        }
    }

    private fun searchMovies(profile: String, query: String, genre: String?, cursor: String?, requestGeneration: Long) {
        _uiState.value = _uiState.value.copy(movies = _uiState.value.movies.copy(loading = true, error = null))
        movieJob = viewModelScope.launch {
            val result = movieRepository.searchMovies(profile, query, genre, cursor)
            if (requestGeneration != generation || profileId != profile) return@launch
            when (result) {
                is AppResult.Success -> updateMovies(result.value, cursor != null)
                is AppResult.Failure -> failMovies(result.error)
            }
        }
    }

    private fun searchSeries(profile: String, query: String, genre: String?, cursor: String?, requestGeneration: Long) {
        _uiState.value = _uiState.value.copy(series = _uiState.value.series.copy(loading = true, error = null))
        seriesJob = viewModelScope.launch {
            val result = seriesRepository.searchSeries(profile, query, genre, cursor)
            if (requestGeneration != generation || profileId != profile) return@launch
            when (result) {
                is AppResult.Success -> updateSeries(result.value, cursor != null)
                is AppResult.Failure -> failSeries(result.error)
            }
        }
    }

    private fun updateMovies(page: CatalogPage<Movie>, append: Boolean) {
        val existing = if (append) _uiState.value.movies.items else emptyList()
        _uiState.value = _uiState.value.copy(movies = SearchSlice(
            items = (existing + page.items).distinctBy(Movie::id), nextCursor = page.nextCursor,
        ))
    }

    private fun updateSeries(page: CatalogPage<Series>, append: Boolean) {
        val existing = if (append) _uiState.value.series.items else emptyList()
        _uiState.value = _uiState.value.copy(series = SearchSlice(
            items = (existing + page.items).distinctBy(Series::id), nextCursor = page.nextCursor,
        ))
    }

    private fun failMovies(error: AppError) {
        if (error == AppError.Unauthorized) clearForUnauthorized()
        else _uiState.value = _uiState.value.copy(movies = _uiState.value.movies.copy(loading = false, error = error))
    }

    private fun failSeries(error: AppError) {
        if (error == AppError.Unauthorized) clearForUnauthorized()
        else _uiState.value = _uiState.value.copy(series = _uiState.value.series.copy(loading = false, error = error))
    }

    private fun clearForUnauthorized() {
        generation++
        movieJob?.cancel()
        seriesJob?.cancel()
        _uiState.value = _uiState.value.copy(
            movies = SearchSlice(error = AppError.Unauthorized),
            series = SearchSlice(error = AppError.Unauthorized),
        )
    }
}
