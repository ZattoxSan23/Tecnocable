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
import com.tecnocable.go.domain.model.Trailer
import com.tecnocable.go.domain.model.TrailerProvider
import com.tecnocable.go.domain.repository.ChannelRepository
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.CatalogUpdatesRepository
import com.tecnocable.go.domain.repository.FavoritesRepository
import com.tecnocable.go.domain.repository.MovieRepository
import com.tecnocable.go.domain.repository.PlaybackProgressRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.repository.SeriesRepository
import com.tecnocable.go.domain.repository.TopMoviesRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import java.text.Normalizer
import java.util.Locale
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.conflate
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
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
        override val badge = if (channel.isLocked) "18+ · Protegido" else "EN VIVO"
        override fun playableContent() = PlayableContent.LiveChannel(channel.id)
    }

    data class VodMovie(val movie: Movie) : HomeContentItem {
        override val posterUrl = movie.posterUrl ?: movie.backdropUrl
        override val id = movie.id
        override val title = movie.title
        override val description = movie.description
        override val ageRating = movie.ageRating ?: "Sin clasificar"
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
        override val ageRating = series.ageRating ?: "Sin clasificar"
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
		override val ageRating = episode.ageRating ?: "Sin clasificar"
		override val artworkUrl = episode.thumbnailUrl
		override val backdropUrl = episode.thumbnailUrl
		override val rating: Double? = null
		override val previewUrl: String? = null
		override val isAdult = episode.isAdult
		override val badge = if (episode.seasonNumber > 0) "T${episode.seasonNumber}:E${episode.number}" else "EPISODIO ${episode.number}"
		override fun playableContent() = PlayableContent.Episode(episode.id)
	}
}

val HomeContentItem.hasPlayablePreview: Boolean
    get() = previewTrailer != null

val HomeContentItem.previewTrailer: Trailer?
    get() = previewClipUrl?.let { Trailer.fromApi("DIRECT", null, it, "UNCHECKED") } ?: when (this) {
        is HomeContentItem.VodMovie -> movie.trailer
        is HomeContentItem.VodSeries -> series.trailer
        else -> null
    } ?: previewUrl?.takeIf(String::isNotBlank)?.let {
        Trailer(TrailerProvider.DIRECT, null, it, "LEGACY")
    }

val HomeContentItem.previewFallbackTrailer: Trailer?
    get() = when (this) {
        is HomeContentItem.VodMovie -> movie.trailer
        is HomeContentItem.VodSeries -> series.trailer
        else -> null
    }?.takeUnless { it.url == previewTrailer?.url }

private val HomeContentItem.previewClipUrl: String?
    get() = when (this) {
        is HomeContentItem.VodMovie -> movie.trailerPreviewUrl
        is HomeContentItem.VodSeries -> series.trailerPreviewUrl
        else -> null
    }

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
        val profileAvatarKey: String = "cyan",
        val heroContent: HomeContentItem,
        val sections: List<HomeContentSection>,
        val focusedContentId: String,
        val currentTab: TopNavTab = TopNavTab.HOME,
        val favoriteIds: Set<String> = emptySet(),
        val favoritePendingIds: Set<String> = emptySet(),
        val favoriteMessage: String? = null,
        val favoriteMessageContentId: String? = null,
        val progress: Map<String, Float> = emptyMap(),
        val hero: HomeHero = HomeHero(currentTab, heroContent),
        val topTen: HomeTopTenState = HomeTopTenState.Empty,
        val availableGenres: List<String> = emptyList(),
        val selectedGenre: String? = null,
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
    private val authRepository: AuthRepository,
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
    private var resolveFavoritesJob: Job? = null
    private var loadJob: Job? = null
    private var catalogUpdatesJob: Job? = null
    private var catalogSyncStartedOnce = false
    private var activeProfileId: String? = null
    private var profileName = ""
    private var profileAvatarKey = "cyan"
    private var categories: List<Category> = emptyList()
    private var channels: List<Channel> = emptyList()
    private var movies: List<Movie> = emptyList()
    private var series: List<Series> = emptyList()
    private var resolvedFavoriteSeries: List<Series> = emptyList()
    private var resolvedFavoriteMovies: List<Movie> = emptyList()
    private var topTen = HomeTopTenState.Empty
    private var favoriteIds: Set<String> = emptySet()
    private var favoritePendingIds: Set<String> = emptySet()
    private var favoriteMessage: String? = null
    private var favoriteMessageContentId: String? = null
    private var playbackProgress: List<PlaybackProgress> = emptyList()
    private var progressEpisodes: List<Episode> = emptyList()
    private var movieGenre: String? = null
    private var seriesGenre: String? = null
    private var currentTab = savedStateHandle.get<String>(CURRENT_TAB_KEY)
        ?.let { runCatching { TopNavTab.valueOf(it) }.getOrNull() }
        ?: TopNavTab.HOME

    init {
        viewModelScope.launch {
            authRepository.observeSession()
                .map { session -> session?.activeProfileId }
                .distinctUntilChanged()
                .collectLatest { profileId ->
                    if (profileId == null) showError() else load(profileId)
                }
        }
    }

    fun retry() {
        activeProfileId?.let(::load)
    }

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

    fun onGenreSelected(genre: String?) {
        when (currentTab) {
            TopNavTab.MOVIES -> movieGenre = genre
            TopNavTab.SERIES -> seriesGenre = genre
            else -> return
        }
        publishCatalog(favoriteIds)
    }

    fun toggleFavorite(contentId: String) {
        val profileId = activeProfileId ?: return
        if (contentId in favoritePendingIds) return
        val shouldBeFavorite = contentId !in favoriteIds
        favoritePendingIds += contentId
        favoriteMessage = null
        favoriteMessageContentId = null
        publishCatalog(favoriteIds)
        viewModelScope.launch {
            val result = favoritesRepository.setFavorite(profileId, contentId, shouldBeFavorite)
            if (activeProfileId != profileId) return@launch
            favoritePendingIds -= contentId
            favoriteMessage = if (result is AppResult.Success) {
                if (shouldBeFavorite) "Se añadió a Mi lista" else "Se quitó de Mi lista"
            } else "No pudimos actualizar Mi lista. Inténtalo otra vez."
            favoriteMessageContentId = contentId
            publishCatalog(if (result is AppResult.Success) {
                if (shouldBeFavorite) favoriteIds + contentId else favoriteIds - contentId
            } else favoriteIds)
        }
    }

    private fun load(profileId: String) {
        loadJob?.cancel()
        favoritesJob?.cancel()
        resolveFavoritesJob?.cancel()
        if (activeProfileId != null && activeProfileId != profileId) clearProfileState()
        activeProfileId = profileId
        _uiState.value = HomeUiState.Loading
        loadJob = viewModelScope.launch {
            val profiles = (profileRepository.getProfiles() as? AppResult.Success)?.value
                ?: return@launch showError(profileId)
            val profile = profiles.firstOrNull { it.id == profileId }
                ?: return@launch showError(profileId)
            val snapshot = fetchCatalog(profileId) ?: return@launch showError(profileId)
            if (activeProfileId != profileId) return@launch
            profileName = profile.name
            profileAvatarKey = profile.avatarKey
            applyCatalog(snapshot)
            favoritesJob = viewModelScope.launch {
                favoritesRepository.observeFavoriteIds(profileId).collect { favorites ->
                    if (activeProfileId == profileId) {
                        publishCatalog(favorites)
                        resolveMissingFavorites(profileId, favorites)
                    }
                }
            }
        }
    }

    private fun clearProfileState() {
        profileName = ""
        profileAvatarKey = "cyan"
        categories = emptyList()
        channels = emptyList()
        movies = emptyList()
        series = emptyList()
        resolvedFavoriteSeries = emptyList()
        resolvedFavoriteMovies = emptyList()
        topTen = HomeTopTenState.Empty
        favoriteIds = emptySet()
        favoritePendingIds = emptySet()
        favoriteMessage = null
        favoriteMessageContentId = null
        playbackProgress = emptyList()
        progressEpisodes = emptyList()
        movieGenre = null
        seriesGenre = null
        currentTab = TopNavTab.HOME
        savedStateHandle.remove<String>(FOCUSED_CONTENT_ID_KEY)
        savedStateHandle[CURRENT_TAB_KEY] = currentTab.name
    }

    private fun refreshCatalog() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch { refreshCatalogNow() }
    }

    private suspend fun refreshCatalogNow() {
        val profileId = activeProfileId ?: return
        val snapshot = fetchCatalog(profileId) ?: return
        if (activeProfileId != profileId) return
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
        resolvedFavoriteSeries = emptyList()
        resolvedFavoriteMovies = emptyList()
		topTen = snapshot.topTen
		playbackProgress = snapshot.progress
		progressEpisodes = snapshot.progressEpisodes
        if (channels.isEmpty() && movies.isEmpty() && series.isEmpty() && favoriteIds.isEmpty()) {
            _uiState.value = HomeUiState.Empty
        } else {
            publishCatalog(favoriteIds)
            activeProfileId?.let { resolveMissingFavorites(it, favoriteIds) }
        }
    }

    private fun resolveMissingFavorites(profileId: String, ids: Set<String>) {
        resolveFavoritesJob?.cancel()
        val knownIds = (channels.map { it.id } + movies.map { it.id } + series.map { it.id }).toSet()
        val missingIds = ids - knownIds
        if (missingIds.isEmpty()) return
        resolveFavoritesJob = viewModelScope.launch {
            val seriesFound = mutableListOf<Series>()
            val moviesFound = mutableListOf<Movie>()
            missingIds.forEach { id ->
                val seriesDetail = (seriesRepository.getSeriesDetail(profileId, id) as? AppResult.Success)?.value
                if (seriesDetail != null) seriesFound += seriesDetail.series
                else (movieRepository.getMovie(profileId, id) as? AppResult.Success)?.value?.let(moviesFound::add)
            }
            if (activeProfileId != profileId || favoriteIds != ids) return@launch
            resolvedFavoriteSeries = seriesFound
            resolvedFavoriteMovies = moviesFound
            publishCatalog(ids)
        }
    }

    private fun publishCatalog(favoriteIds: Set<String>) {
        this.favoriteIds = favoriteIds
        val channelItems = channels.map { HomeContentItem.Live(it.copy(isFavorite = it.id in favoriteIds)) }
        val normalChannelItems = channelItems.filterNot { it.channel.isAdult }
        val movieItems = movies.map { HomeContentItem.VodMovie(it) }
        val seriesItems = series.map { HomeContentItem.VodSeries(it) }
        val savedMovieItems = resolvedFavoriteMovies.map { HomeContentItem.VodMovie(it) }
        val savedSeriesItems = resolvedFavoriteSeries.map { HomeContentItem.VodSeries(it) }
        val availableGenres = when (currentTab) {
            TopNavTab.MOVIES -> movies.flatMap { it.genres }
            TopNavTab.SERIES -> seriesItems.flatMap { it.series.genres }
            else -> emptyList()
        }.map(String::trim).filter(String::isNotEmpty).distinctBy(::genreKey).sortedBy(::genreKey)
        val selectedGenre = when (currentTab) {
            TopNavTab.MOVIES -> movieGenre
            TopNavTab.SERIES -> seriesGenre
            else -> null
        }?.let { genre -> availableGenres.firstOrNull { genreKey(it) == genreKey(genre) } }
        if (currentTab == TopNavTab.MOVIES) movieGenre = selectedGenre
        if (currentTab == TopNavTab.SERIES) seriesGenre = selectedGenre
        val visibleMovieItems = movieItems.filter { selectedGenre == null || it.movie.genres.any { genre -> genreKey(genre) == genreKey(selectedGenre) } }
        val visibleSeriesItems = seriesItems.filter { selectedGenre == null || it.series.genres.any { genre -> genreKey(genre) == genreKey(selectedGenre) } }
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
        val channelSections = categories.sortedBy { it.isAdult }.mapNotNull { category ->
            channelItems.filter { it.channel.categoryId == category.id }
                .takeIf { it.isNotEmpty() }
                ?.let { HomeContentSection("channels-${category.id}", category.name, it) }
        }
        val sections = when (currentTab) {
            TopNavTab.HOME -> buildList {
				continueWatching.takeIf { it.isNotEmpty() }
					?.let { add(HomeContentSection(CONTINUE_WATCHING_SECTION_ID, "Continuar viendo", it)) }
                normalChannelItems.takeIf { it.isNotEmpty() }
                    ?.let { add(HomeContentSection(LIVE_SECTION_ID, "TV en vivo", it)) }
                (movieItems.filter { it.movie.featured } + seriesItems.filter { it.series.featured } + normalChannelItems.filter { it.channel.featured }).takeIf { it.isNotEmpty() }
                    ?.let { add(HomeContentSection(FEATURED_SECTION_ID, "Destacados", it)) }
                movieItems.takeIf { it.isNotEmpty() }
                    ?.let { add(HomeContentSection(MOVIES_SECTION_ID, "Películas destacadas", it)) }
                seriesItems.takeIf { it.isNotEmpty() }
                    ?.let { add(HomeContentSection(SERIES_SECTION_ID, "Series populares", it)) }
                addAll(homeGenreSections(movieItems + seriesItems))
            }
            TopNavTab.MOVIES -> visibleMovieItems.takeIf { it.isNotEmpty() }
                ?.let { listOf(HomeContentSection(MOVIES_SECTION_ID, "Películas", it)) }.orEmpty()
            TopNavTab.SERIES -> visibleSeriesItems.takeIf { it.isNotEmpty() }
                ?.let { listOf(HomeContentSection(SERIES_SECTION_ID, "Series", it)) }.orEmpty()
            TopNavTab.LIVE -> channelSections
            TopNavTab.MYLIST -> (normalChannelItems + movieItems + savedMovieItems + seriesItems + savedSeriesItems)
                .distinctBy { it.id }.filter { it.id in favoriteIds }.takeIf { it.isNotEmpty() }
                ?.let { listOf(HomeContentSection(MY_LIST_SECTION_ID, "Mi lista", it)) }.orEmpty()
        }
        val visible = sections.flatMap { it.items }
        val fallback = visible.firstOrNull() ?: movieItems.firstOrNull() ?: seriesItems.firstOrNull() ?: channelItems.firstOrNull()
            ?: savedMovieItems.firstOrNull() ?: savedSeriesItems.firstOrNull() ?: return
        val existingHero = (_uiState.value as? HomeUiState.Success)?.hero
        val selectedHero = selectHero(currentTab, visibleMovieItems, visibleSeriesItems, fallback)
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
            profileAvatarKey = profileAvatarKey,
            heroContent = hero.content,
            sections = sections,
            focusedContentId = hero.content.id,
            currentTab = currentTab,
            favoriteIds = favoriteIds,
            favoritePendingIds = favoritePendingIds,
            favoriteMessage = favoriteMessage,
            favoriteMessageContentId = favoriteMessageContentId,
            progress = progressByContent,
            hero = hero,
            topTen = topTen,
            availableGenres = availableGenres,
            selectedGenre = selectedGenre,
        )
    }

    private fun contentBelongsToTab(content: HomeContentItem, tab: TopNavTab): Boolean = when (tab) {
        TopNavTab.HOME, TopNavTab.MYLIST -> true
        TopNavTab.MOVIES -> content is HomeContentItem.VodMovie
        TopNavTab.SERIES -> content is HomeContentItem.VodSeries
        TopNavTab.LIVE -> content is HomeContentItem.Live
    }

    private fun showError(profileId: String? = null) {
        if (profileId != null && activeProfileId != profileId) return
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

private fun genreKey(value: String): String = Normalizer.normalize(value.trim(), Normalizer.Form.NFD)
    .replace(Regex("\\p{M}+"), "")
    .lowercase(Locale.ROOT)

internal fun homeGenreSections(items: List<HomeContentItem>): List<HomeContentSection> {
    val grouped = linkedMapOf<String, Pair<String, MutableList<HomeContentItem>>>()
    items.forEach { item ->
        val genres = when (item) {
            is HomeContentItem.VodMovie -> item.movie.genres
            is HomeContentItem.VodSeries -> item.series.genres
            else -> emptyList()
        }
        genres.map(String::trim).filter(String::isNotEmpty).distinctBy(::genreKey).forEach { genre ->
            val key = genreKey(genre)
            grouped.getOrPut(key) { genre to mutableListOf() }.second.add(item)
        }
    }
    return grouped.entries.asSequence()
        .filter { it.value.second.size >= 3 }
        .sortedWith(compareByDescending<Map.Entry<String, Pair<String, MutableList<HomeContentItem>>>> { it.value.second.size }.thenBy { it.key })
        .take(4)
        .map { (key, value) -> HomeContentSection("genre:$key", value.first, value.second.take(12)) }
        .toList()
}
