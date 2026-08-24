package com.tecnocable.go.presentation.screens.home

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Category
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.repository.ChannelRepository
import com.tecnocable.go.domain.repository.FavoritesRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

sealed interface HomeUiState {
    data object Loading : HomeUiState
    data class Success(
        val profileName: String,
        val sections: List<HomeChannelSection>,
        val focusedChannelId: String,
    ) : HomeUiState

    data object Empty : HomeUiState
    data object Error : HomeUiState
}

data class HomeChannelSection(
    val id: String,
    val title: String,
    val channels: List<Channel>,
    val isFavorites: Boolean = false,
)

@HiltViewModel
class HomeViewModel @Inject constructor(
    private val profileRepository: ProfileRepository,
    private val channelRepository: ChannelRepository,
    private val favoritesRepository: FavoritesRepository,
    private val savedStateHandle: SavedStateHandle,
) : ViewModel() {
    private val _uiState = MutableStateFlow<HomeUiState>(HomeUiState.Loading)
    val uiState = _uiState.asStateFlow()

    private var favoritesJob: Job? = null
    private var profileName: String = ""
    private var categories: List<Category> = emptyList()
    private var channels: List<Channel> = emptyList()

    init {
        load()
    }

    fun retry() {
        load()
    }

    fun onChannelFocused(channelId: String) {
        val success = _uiState.value as? HomeUiState.Success ?: return
        if (success.focusedChannelId == channelId || success.sections.none { section -> section.channels.any { it.id == channelId } }) return
        savedStateHandle[FOCUSED_CHANNEL_ID_KEY] = channelId
        _uiState.value = success.copy(focusedChannelId = channelId)
    }

    private fun load() {
        favoritesJob?.cancel()
        _uiState.value = HomeUiState.Loading
        viewModelScope.launch {
            val profile = (profileRepository.getActiveProfile() as? AppResult.Success)?.value
                ?: return@launch showError()
            val loadedCategories = (channelRepository.getCategories(profile.id) as? AppResult.Success)?.value
                ?: return@launch showError()
            val loadedChannels = (channelRepository.getChannels(profile.id) as? AppResult.Success)?.value
                ?: return@launch showError()

            profileName = profile.name
            categories = loadedCategories
            channels = loadedChannels
            if (channels.isEmpty()) {
                _uiState.value = HomeUiState.Empty
                return@launch
            }
            favoritesJob = viewModelScope.launch {
                favoritesRepository.observeFavoriteIds(profile.id).collect(::publishCatalog)
            }
        }
    }

    private fun publishCatalog(favoriteIds: Set<String>) {
        val categorySections = categories.mapNotNull { category ->
            val categoryChannels = channels.filter { it.categoryId == category.id }
            category.takeIf { categoryChannels.isNotEmpty() }?.let {
                HomeChannelSection(id = category.id, title = category.name, channels = categoryChannels)
            }
        }
        val favoriteChannels = channels.filter { it.id in favoriteIds }
        val sections = buildList {
            if (favoriteChannels.isNotEmpty()) {
                add(HomeChannelSection(id = FAVORITES_SECTION_ID, title = "", channels = favoriteChannels, isFavorites = true))
            }
            addAll(categorySections)
        }
        if (sections.isEmpty()) {
            _uiState.value = HomeUiState.Empty
            return
        }
        val visibleChannelIds = sections.flatMap { it.channels }.mapTo(mutableSetOf()) { it.id }
        val allChannels = channels.filter { it.id in visibleChannelIds }
        val restoredChannelId = savedStateHandle.get<String>(FOCUSED_CHANNEL_ID_KEY)
        val focusedChannelId = restoredChannelId?.takeIf { saved -> allChannels.any { it.id == saved } }
            ?: allChannels.first().id
        savedStateHandle[FOCUSED_CHANNEL_ID_KEY] = focusedChannelId
        _uiState.value = HomeUiState.Success(profileName, sections, focusedChannelId)
    }

    private fun showError() {
        favoritesJob?.cancel()
        _uiState.value = HomeUiState.Error
    }

    companion object {
        const val FOCUSED_CHANNEL_ID_KEY = "focusedChannelId"
        const val FAVORITES_SECTION_ID = "favorites"
    }
}
