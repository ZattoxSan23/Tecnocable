package com.tecnocable.go.presentation.screens.home

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Category
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.domain.model.Episode
import com.tecnocable.go.domain.model.ContentType
import com.tecnocable.go.domain.model.PlaybackProgress
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.RankedMovie
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.repository.ChannelRepository
import com.tecnocable.go.domain.repository.CatalogUpdatesRepository
import com.tecnocable.go.domain.repository.FavoritesRepository
import com.tecnocable.go.domain.repository.MovieRepository
import com.tecnocable.go.domain.repository.PlaybackProgressRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.repository.SeriesRepository
import com.tecnocable.go.domain.repository.TopMoviesRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.conflate
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.launch

sealed interface HomeContentItem {
    val id: String
    val title: String
    val description: String?
    val ageRating: String
    val artworkUrl: String?
    val posterUrl: String? get() = artworkUrl
    val backdropUrl: String?
    val rating: Double?
    val previewUrl: String?
    val isAdult: Boolean
    val badge: String
    fun playableContent(): PlayableContent?

    data class Live(val channel: Channel) : HomeContentItem {
        override val id = channel.id
        override val title = channel.name
        override val description = channel.currentProgram?.title
        override val ageRating = channel.ageRating
        override val artworkUrl = channel.artKey ?: channel.logoKey
        override val backdropUrl = channel.artKey ?: channel.logoKey
        override val rating = channel.rating
        override val previewUrl: String? = null
        override val isAdult = channel.isAdult
        override val badge = "EN VIVO"
        override fun playableContent() = PlayableContent.LiveChannel(channel.id)
    }

    data class VodMovie(val movie: Movie) : HomeContentItem {
        override val posterUrl = movie.posterUrl ?: movie.backdropUrl
        override val id = movie.id
        override val title = movie.title
        override val description = movie.description
        override val ageRating = movie.ageRating ?: "ATP"
        override val artworkUrl = movie.backdropUrl ?: movie.posterUrl
        override val backdropUrl = movie.backdropUrl ?: movie.posterUrl
        override val rating = movie.rating
        override val previewUrl = movie.trailerUrl
        override val isAdult = movie.isAdult
        override val badge = "PELÍCULA"
        override fun playableContent() = PlayableContent.Movie(movie.id)
    }

    data class VodSeries(val series: Series) : HomeContentItem {
        override val posterUrl = series.posterUrl ?: series.backdropUrl
        override val id = series.id
        override val title = series.title
        override val description = series.description
        override val ageRating = series.ageRating ?: "ATP"
        override val artworkUrl = series.backdropUrl ?: series.posterUrl
        override val backdropUrl = series.backdropUrl ?: series.posterUrl
        override val rating: Double? = null
        override val previewUrl = series.trailerUrl
        override val isAdult = series.isAdult
        override val badge = "SERIE"
        override fun playableContent() = series.firstEpisodeId?.let(PlayableContent::Episode)
    }

	data class VodEpisode(val episode: Episode) : HomeContentItem {
		override val id = episode.id
		override val title = listOf(episode.seriesTitle, episode.title).filter(String::isNotBlank).joinToString(" · ")
		override val description = episode.description
		override val ageRating = "ATP"
		override val artworkUrl = episode.thumbnailUrl
		override val backdropUrl = episode.thumbnailUrl
		override val rating: Double? = null
		override val previewUrl: String? = null
		override val isAdult = false
		override val badge = if (episode.seasonNumber > 0) "T${episode.seasonNumber}:E${episode.number}" else "EPISODIO ${episode.number}"
		override fun playableContent() = PlayableContent.Episode(episode.id)
	}
}

val HomeContentItem.hasPlayablePreview: Boolean
    get() = !previewUrl.isNullOrBlank()

val HomeContentItem.focusGenres: List<String>
    get() = when (this) {
        is HomeContentItem.Live -> emptyList()
        is HomeContentItem.VodMovie -> movie.genres.take(3)
        is HomeContentItem.VodSeries -> series.genres.take(3)
		is HomeContentItem.VodEpisode -> emptyList()
    }

val HomeContentItem.secondaryMetadata: String
    get() = when (this) {
        is HomeContentItem.Live -> channel.currentProgram?.title.orEmpty()
        is HomeContentItem.VodMovie -> listOfNotNull(
            movie.year?.toString(),
            movie.durationSeconds?.let(::formatRuntime),
        ).joinToString(" · ")
        is HomeContentItem.VodSeries -> series.year?.toString().orEmpty()
		is HomeContentItem.VodEpisode -> "T${episode.seasonNumber} · E${episode.number}" + episode.durationSeconds?.let { " · ${formatRuntime(it)}" }.orEmpty()
    }

private fun formatRuntime(seconds: Long): String {
    val minutes = seconds / 60
    val hours = minutes / 60
    val remainingMinutes = minutes % 60
    return when {
        hours > 0 && remainingMinutes > 0 -> "$hours h $remainingMinutes min"
        hours > 0 -> "$hours h"
        else -> "$minutes min"
    }
}

sealed interface HomeUiState {
    data object Loading : HomeUiState
    data class Success(
        val profileName: String,
        val heroContent: HomeContentItem,
        val sections: List<HomeContentSection>,
        val focusedContentId: String,
        val currentTab: TopNavTab = TopNavTab.HOME,
        val favoriteIds: Set<String> = emptySet(),
        val progress: Map<String, Float> = emptyMap(),
        val hero: HomeHero = HomeHero(currentTab, heroContent),
        val topTen: HomeTopTenState = HomeTopTenState.Empty,
    ) : HomeUiState

    data object Empty : HomeUiState
    data object Error : HomeUiState
}

enum class TopNavTab { HOME, MOVIES, SERIES, LIVE, MYLIST }

data class HomeContentSection(val id: String, val title: String, val items: List<HomeContentItem>)

data class HomeHero(
    val tab: TopNavTab,
    val content: HomeContentItem,
)

data class HomeTopTenState(
    val items: List<HomeTopTenItem>,
) {
    val isNotEmpty: Boolean get() = items.isNotEmpty()

    companion object {
        val Empty = HomeTopTenState(emptyList())
    }
}

data class HomeTopTenItem(
    val rank: Int,
    val content: HomeContentItem.VodMovie,
)

internal fun normalizeTopTen(rankedMovies: List<RankedMovie>): HomeTopTenState = HomeTopTenState(
    rankedMovies.take(10).mapIndexed { index, rankedMovie ->
        HomeTopTenItem(rank = index + 1, content = HomeContentItem.VodMovie(rankedMovie.movie))
    },
)

internal fun selectHero(
    tab: TopNavTab,
    movies: List<HomeContentItem.VodMovie>,
    series: List<HomeContentItem.VodSeries>,
    fallback: HomeContentItem,
): HomeHero {
    val content = when (tab) {
        TopNavTab.HOME -> movies.firstOrNull { it.movie.featured }
            ?: series.firstOrNull { it.series.featured }
            ?: movies.firstOrNull()
            ?: series.firstOrNull()
            ?: fallback
        TopNavTab.MOVIES -> movies.firstOrNull { it.movie.featured } ?: movies.firstOrNull() ?: fallback
        TopNavTab.SERIES -> series.firstOrNull { it.series.featured } ?: series.firstOrNull() ?: fallback
        TopNavTab.LIVE, TopNavTab.MYLIST -> fallback
    }
    return HomeHero(tab, content)
}

@HiltViewModel
class HomeViewModel @Inject constructor(
    private val profileRepository: ProfileRepository,
    private val channelRepository: ChannelRepository,
    private val movieRepository: MovieRepository,
    private val topMoviesRepository: TopMoviesRepository,
    private val seriesRepository: SeriesRepository,
    private val favoritesRepository: FavoritesRepository,
    private val catalogUpdatesRepository: CatalogUpdatesRepository,
	private val progressRepository: PlaybackProgressRepository,
    private val savedStateHandle: SavedStateHandle,
) : ViewModel() {
    private val _uiState = MutableStateFlow<HomeUiState>(HomeUiState.Loading)
    val uiState = _uiState.asStateFlow()
    private var favoritesJob: Job? = null
    private var loadJob: Job? = null
    private var catalogUpdatesJob: Job? = null
    private var catalogSyncStartedOnce = false
    private var activeProfileId: String? = null
    private var profileName = ""
    private var categories: List<Category> = emptyList()
    private var channels: List<Channel> = emptyList()
    private var movies: List<Movie> = emptyList()
    private var series: List<Series> = emptyList()
    private var topTen = HomeTopTenState.Empty
    private var favoriteIds: Set<String> = emptySet()
    private var playbackProgress: List<PlaybackProgress> = emptyList()
	private var progressEpisodes: List<Episode> = emptyList()
    private var currentTab = savedStateHandle.get<String>(CURRENT_TAB_KEY)
        ?.let { runCatching { TopNavTab.valueOf(it) }.getOrNull() }
        ?: TopNavTab.HOME

    init { load() }

    fun retry() = load()

    fun startCatalogSync() {
        if (catalogUpdatesJob?.isActive == true) return
        if (catalogSyncStartedOnce && _uiState.value !is HomeUiState.Loading) refreshCatalog()
        catalogSyncStartedOnce = true
        catalogUpdatesJob = viewModelScope.launch {
            catalogUpdatesRepository.observeChanges().conflate().collectLatest {
                refreshCatalogNow()
            }
        }
    }

    fun stopCatalogSync() {
        catalogUpdatesJob?.cancel()
        catalogUpdatesJob = null
    }

    fun onContentFocused(contentId: String) {
        val success = _uiState.value as? HomeUiState.Success ?: return
        val content = success.sections.flatMap { it.items }.firstOrNull { it.id == contentId } ?: return
        if (success.focusedContentId == contentId || !contentBelongsToTab(content, success.currentTab)) return
        savedStateHandle[FOCUSED_CONTENT_ID_KEY] = contentId
        _uiState.value = success.copy(
            focusedContentId = contentId,
            heroContent = content,
            hero = HomeHero(success.currentTab, content),
        )
    }

    fun onTabSelected(tab: TopNavTab) {
        if (currentTab == tab) return
        currentTab = tab
        savedStateHandle[CURRENT_TAB_KEY] = tab.name
        publishCatalog(favoriteIds)
    }

    fun toggleFavorite(contentId: String) {
        val profileId = activeProfileId ?: return
        val shouldBeFavorite = contentId !in favoriteIds
        viewModelScope.launch {
            if (favoritesRepository.setFavorite(profileId, contentId, shouldBeFavorite) is AppResult.Success) {
                publishCatalog(if (shouldBeFavorite) favoriteIds + contentId else favoriteIds - contentId)
            }
        }
    }

    private fun load() {
        loadJob?.cancel()
        favoritesJob?.cancel()
        _uiState.value = HomeUiState.Loading
        loadJob = viewModelScope.launch {
            val profile = (profileRepository.getActiveProfile() as? AppResult.Success)?.value
                ?: return@launch showError()
            activeProfileId = profile.id
            val snapshot = fetchCatalog(profile.id) ?: return@launch showError()
            profileName = profile.name
            applyCatalog(snapshot)
            favoritesJob = viewModelScope.launch {
                favoritesRepository.observeFavoriteIds(profile.id).collect(::publishCatalog)
            }
        }
    }

    private fun refreshCatalog() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch { refreshCatalogNow() }
    }

    private suspend fun refreshCatalogNow() {
        val profileId = activeProfileId ?: return
        val snapshot = fetchCatalog(profileId) ?: return
        applyCatalog(snapshot)
    }

    private suspend fun fetchCatalog(profileId: String): CatalogSnapshot? = coroutineScope {
        val categoriesResult = async { channelRepository.getCategories(profileId) }
        val channelsResult = async { channelRepository.getChannels(profileId) }
        val moviesResult = async { movieRepository.getMovies(profileId) }
        val topMoviesResult = async { topMoviesRepository.getTopMovies(profileId) }
        val seriesResult = async { seriesRepository.getSeries(profileId) }
		val progressResult = async { progressRepository.listProgress(profileId) }
        val loadedCategories = (categoriesResult.await() as? AppResult.Success)?.value ?: return@coroutineScope null
        val loadedChannels = (channelsResult.await() as? AppResult.Success)?.value ?: return@coroutineScope null
        val loadedMovies = (moviesResult.await() as? AppResult.Success)?.value ?: return@coroutineScope null
        val loadedSeries = (seriesResult.await() as? AppResult.Success)?.value ?: return@coroutineScope null
		val loadedTopMovies = (topMoviesResult.await() as? AppResult.Success)?.value.orEmpty()
		val loadedProgress = (progressResult.await() as? AppResult.Success)?.value.orEmpty()
		val loadedEpisodes = loadedProgress.filter { it.contentType == ContentType.EPISODE && !it.completed }
			.map { progress -> async { (seriesRepository.getEpisode(profileId, progress.contentId) as? AppResult.Success)?.value } }
			.awaitAll().filterNotNull()
        CatalogSnapshot(
            loadedCategories,
            loadedChannels,
            loadedMovies,
            loadedSeries,
            normalizeTopTen(loadedTopMovies),
            loadedProgress,
            loadedEpisodes,
        )
    }

    private fun applyCatalog(snapshot: CatalogSnapshot) {
        categories = snapshot.categories
        channels = snapshot.channels
        movies = snapshot.movies
        series = snapshot.series
		topTen = snapshot.topTen
		playbackProgress = snapshot.progress
		progressEpisodes = snapshot.progressEpisodes
        if (channels.isEmpty() && movies.isEmpty() && series.isEmpty()) {
            _uiState.value = HomeUiState.Empty
        } else {
            publishCatalog(favoriteIds)
        }
    }

    private fun publishCatalog(favoriteIds: Set<String>) {
        this.favoriteIds = favoriteIds
        val channelItems = channels.map { HomeContentItem.Live(it.copy(isFavorite = it.id in favoriteIds)) }
        val movieItems = movies.map { HomeContentItem.VodMovie(it) }
        val seriesItems = series.filter { it.firstEpisodeId != null }.map { HomeContentItem.VodSeries(it) }
		val episodeItems = progressEpisodes.map(HomeContentItem::VodEpisode)
		val progressByContent = playbackProgress.associate { it.contentId to it.progressPercent.coerceIn(0f, 1f) }
		val continueWatching = playbackProgress.asSequence()
			.filterNot { it.completed }
			.mapNotNull { progress ->
				when (progress.contentType) {
					ContentType.MOVIE -> movieItems.firstOrNull { it.id == progress.contentId }
					ContentType.EPISODE -> episodeItems.firstOrNull { it.id == progress.contentId }
				}
			}
			.distinctBy { item ->
				(item as? HomeContentItem.VodEpisode)?.episode?.seriesId?.takeIf { it.isNotBlank() } ?: item.id
			}
			.toList()
        val channelSections = categories.mapNotNull { category ->
            channelItems.filter { it.channel.categoryId == category.id }
                .takeIf { it.isNotEmpty() }
                ?.let { HomeContentSection("channels-${category.id}", category.name, it) }
        }
        val sections = when (currentTab) {
            TopNavTab.HOME -> buildList {
				continueWatching.takeIf { it.isNotEmpty() }
					?.let { add(HomeContentSection(CONTINUE_WATCHING_SECTION_ID, "Continuar viendo", it)) }
                channelItems.takeIf { it.isNotEmpty() }
                    ?.let { add(HomeContentSection(LIVE_SECTION_ID, "TV en vivo", it)) }
                (movieItems.filter { it.movie.featured } + seriesItems.filter { it.series.featured } + channelItems.filter { it.channel.featured }).takeIf { it.isNotEmpty() }
                    ?.let { add(HomeContentSection(FEATURED_SECTION_ID, "Destacados", it)) }
                movieItems.takeIf { it.isNotEmpty() }
                    ?.let { add(HomeContentSection(MOVIES_SECTION_ID, "Películas destacadas", it)) }
                seriesItems.takeIf { it.isNotEmpty() }
                    ?.let { add(HomeContentSection(SERIES_SECTION_ID, "Series populares", it)) }
            }
            TopNavTab.MOVIES -> movieItems.takeIf { it.isNotEmpty() }
                ?.let { listOf(HomeContentSection(MOVIES_SECTION_ID, "Películas", it)) }.orEmpty()
            TopNavTab.SERIES -> seriesItems.takeIf { it.isNotEmpty() }
                ?.let { listOf(HomeContentSection(SERIES_SECTION_ID, "Series", it)) }.orEmpty()
            TopNavTab.LIVE -> channelSections
            TopNavTab.MYLIST -> (channelItems + movieItems + seriesItems).filter { it.id in favoriteIds }.takeIf { it.isNotEmpty() }
                ?.let { listOf(HomeContentSection(MY_LIST_SECTION_ID, "Mi lista", it)) }.orEmpty()
        }
        val visible = sections.flatMap { it.items }
        val fallback = visible.firstOrNull() ?: movieItems.firstOrNull() ?: seriesItems.firstOrNull() ?: channelItems.firstOrNull() ?: return
        val existingHero = (_uiState.value as? HomeUiState.Success)?.hero
        val selectedHero = selectHero(currentTab, movieItems, seriesItems, fallback)
        val restoredLiveHero = savedStateHandle.get<String>(FOCUSED_CONTENT_ID_KEY)
            ?.let { restoredId -> visible.firstOrNull { it.id == restoredId } }
            ?.takeIf { currentTab == TopNavTab.HOME && movieItems.isEmpty() && seriesItems.isEmpty() }
            ?.let { HomeHero(currentTab, it) }
        val hero = existingHero
            ?.takeIf { it.tab == currentTab && contentBelongsToTab(it.content, currentTab) }
            ?.let { currentHero -> visible.firstOrNull { it.id == currentHero.content.id }?.let { HomeHero(currentTab, it) } }
            ?: restoredLiveHero
            ?: selectedHero
        savedStateHandle[FOCUSED_CONTENT_ID_KEY] = hero.content.id
        _uiState.value = HomeUiState.Success(
            profileName = profileName,
            heroContent = hero.content,
            sections = sections,
            focusedContentId = hero.content.id,
            currentTab = currentTab,
            favoriteIds = favoriteIds,
            progress = progressByContent,
            hero = hero,
            topTen = topTen,
        )
    }

    private fun contentBelongsToTab(content: HomeContentItem, tab: TopNavTab): Boolean = when (tab) {
        TopNavTab.HOME, TopNavTab.MYLIST -> true
        TopNavTab.MOVIES -> content is HomeContentItem.VodMovie
        TopNavTab.SERIES -> content is HomeContentItem.VodSeries
        TopNavTab.LIVE -> content is HomeContentItem.Live
    }

    private fun showError() {
        favoritesJob?.cancel()
        _uiState.value = HomeUiState.Error
    }

    private data class CatalogSnapshot(
        val categories: List<Category>,
        val channels: List<Channel>,
        val movies: List<Movie>,
        val series: List<Series>,
		val topTen: HomeTopTenState,
		val progress: List<PlaybackProgress>,
		val progressEpisodes: List<Episode>,
    )

    companion object {
        const val FOCUSED_CONTENT_ID_KEY = "focusedContentId"
        const val CURRENT_TAB_KEY = "currentTab"
        const val FEATURED_SECTION_ID = "featured"
        const val LIVE_SECTION_ID = "live"
        const val MOVIES_SECTION_ID = "movies"
        const val SERIES_SECTION_ID = "series"
        const val MY_LIST_SECTION_ID = "my-list"
		const val CONTINUE_WATCHING_SECTION_ID = "continue-watching"
    }
}
