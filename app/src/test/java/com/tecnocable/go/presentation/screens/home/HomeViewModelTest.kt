package com.tecnocable.go.presentation.screens.home

import androidx.lifecycle.SavedStateHandle
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Category
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.domain.model.ContentType
import com.tecnocable.go.domain.model.PlaybackProgress
import com.tecnocable.go.domain.repository.ChannelRepository
import com.tecnocable.go.domain.repository.CatalogUpdatesRepository
import com.tecnocable.go.domain.repository.FavoritesRepository
import com.tecnocable.go.domain.repository.MovieRepository
import com.tecnocable.go.domain.repository.PlaybackProgressRepository
import com.tecnocable.go.domain.repository.SeriesRepository
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.model.Episode
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.flowOf
import java.time.Instant
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class HomeViewModelTest {
    @get:Rule
    val mainDispatcherRule = MainDispatcherRule()

    @Test
    fun loadsOrderedDynamicSectionsFromRepositoryCatalog() = runTest {
        val channels = listOf(channel("one", "sports"), channel("two", "news"))
        val viewModel = homeViewModel(
            categories = listOf(category("news"), category("sports"), category("empty")),
            channels = channels,
        )

        advanceUntilIdle()

        val state = requireSuccess(viewModel.uiState.value)
        assertEquals(listOf("live"), state.sections.map { it.id })
        assertEquals(listOf("one", "two"), state.sections.first().items.map { it.id })
        assertEquals("one", state.focusedContentId)
        assertEquals("one", state.heroContent.id)
        assertEquals(TopNavTab.HOME, state.currentTab)
    }

    @Test
    fun emptyCatalogShowsEmpty() = runTest {
        val viewModel = homeViewModel(categories = listOf(category("news")), channels = emptyList())

        advanceUntilIdle()

        assertEquals(HomeUiState.Empty, viewModel.uiState.value)
    }

    @Test
    fun publishedMoviesFeedFeaturedHeroAndMoviesTab() = runTest {
        val featured = movie("movie-one", featured = true)
        val viewModel = homeViewModel(
            categories = listOf(category("news")),
            channels = listOf(channel("channel-one", "news")),
            movies = listOf(featured, movie("movie-two")),
        )
        advanceUntilIdle()

        val home = requireSuccess(viewModel.uiState.value)
        assertEquals(listOf("live", "featured", "movies"), home.sections.map { it.id })
        assertEquals("channel-one", home.heroContent.id)

        viewModel.onTabSelected(TopNavTab.MOVIES)
        val movies = requireSuccess(viewModel.uiState.value)
        assertEquals(listOf("movie-one", "movie-two"), movies.sections.single().items.map { it.id })
    }

    @Test
    fun movieTrailerIsExposedAsMutedHeroPreviewMetadata() = runTest {
        val movie = movie("movie-one").copy(trailerUrl = "https://trailers.example/movie.mp4")
        val viewModel = homeViewModel(categories = emptyList(), channels = emptyList(), movies = listOf(movie))
        advanceUntilIdle()

        val hero = requireSuccess(viewModel.uiState.value).heroContent

        assertEquals("https://trailers.example/movie.mp4", hero.previewUrl)
    }

	@Test
	fun unfinishedMoviesAppearFirstInContinueWatchingWithProgress() = runTest {
		val progress = PlaybackProgress("adult", ContentType.MOVIE, "movie-one", 30, 60, Instant.EPOCH, false)
		val viewModel = homeViewModel(
			categories = emptyList(), channels = emptyList(), movies = listOf(movie("movie-one")),
			progressRepository = FakeProgressRepository(listOf(progress)),
		)
		advanceUntilIdle()

		val state = requireSuccess(viewModel.uiState.value)
		assertEquals("continue-watching", state.sections.first().id)
		assertEquals(listOf("movie-one"), state.sections.first().items.map { it.id })
		assertEquals(.5f, state.progress["movie-one"])
	}

	@Test
	fun unfinishedEpisodeAppearsInContinueWatchingAndPlaysThatEpisode() = runTest {
		val episode = Episode("episode-one", "season-one", 2, "Segundo", "Sinopsis", 1200, null, "Serie", 1)
		val progress = PlaybackProgress("adult", ContentType.EPISODE, episode.id, 300, 1200, Instant.EPOCH, false)
		val viewModel = HomeViewModel(
			profileRepository = FakeProfileRepository(),
			channelRepository = FakeChannelRepository(AppResult.Success(emptyList()), AppResult.Success(emptyList())),
			movieRepository = FakeMovieRepository(),
			seriesRepository = EpisodeResultRepository(episode),
			favoritesRepository = FakeFavoritesRepository(),
			catalogUpdatesRepository = FakeCatalogUpdatesRepository(),
			progressRepository = FakeProgressRepository(listOf(progress)),
			savedStateHandle = SavedStateHandle(),
		)
		advanceUntilIdle()

		val item = requireSuccess(viewModel.uiState.value).sections.first().items.single()
		assertEquals("episode-one", item.id)
		assertEquals(com.tecnocable.go.domain.model.PlayableContent.Episode("episode-one"), item.playableContent())
	}

	@Test
	fun continueWatchingKeepsOnlyTheMostRecentEpisodeOfEachSeries() = runTest {
		val seasonOne = Episode("episode-t1", "season-one", 1, "Piloto", null, 1200, null, "Serie", 1, seriesId = "series-one")
		val seasonTwo = Episode("episode-t2", "season-two", 1, "Regreso", null, 1200, null, "Serie", 2, seriesId = "series-one")
		val progress = listOf(
			PlaybackProgress("adult", ContentType.EPISODE, seasonTwo.id, 300, 1200, Instant.parse("2026-09-08T01:00:00Z"), false),
			PlaybackProgress("adult", ContentType.EPISODE, seasonOne.id, 300, 1200, Instant.parse("2026-09-07T01:00:00Z"), false),
		)
		val viewModel = HomeViewModel(
			profileRepository = FakeProfileRepository(),
			channelRepository = FakeChannelRepository(AppResult.Success(emptyList()), AppResult.Success(emptyList())),
			movieRepository = FakeMovieRepository(),
			seriesRepository = EpisodesResultRepository(mapOf(seasonOne.id to seasonOne, seasonTwo.id to seasonTwo)),
			favoritesRepository = FakeFavoritesRepository(),
			catalogUpdatesRepository = FakeCatalogUpdatesRepository(),
			progressRepository = FakeProgressRepository(progress),
			savedStateHandle = SavedStateHandle(),
		)
		advanceUntilIdle()

		val items = requireSuccess(viewModel.uiState.value).sections.first().items
		assertEquals(listOf("episode-t2"), items.map { it.id })
		assertEquals(com.tecnocable.go.domain.model.PlayableContent.Episode("episode-t2"), items.single().playableContent())
	}

    @Test
    fun failureShowsRecoverableErrorAndRetryReloads() = runTest {
        val repository = FakeChannelRepository(
            categoriesResult = AppResult.Failure(AppError.NetworkUnavailable),
            channelsResult = AppResult.Failure(AppError.NetworkUnavailable),
        )
        val viewModel = HomeViewModel(
            profileRepository = FakeProfileRepository(),
            channelRepository = repository,
            movieRepository = FakeMovieRepository(),
            seriesRepository = FakeSeriesRepository(),
            favoritesRepository = FakeFavoritesRepository(),
            catalogUpdatesRepository = FakeCatalogUpdatesRepository(),
            progressRepository = FakeProgressRepository(),
            savedStateHandle = SavedStateHandle(),
        )
        advanceUntilIdle()

        assertEquals(HomeUiState.Error::class, viewModel.uiState.value::class)

        repository.categoriesResult = AppResult.Success(listOf(category("news")))
        repository.channelsResult = AppResult.Success(listOf(channel("one", "news")))
        viewModel.retry()
        advanceUntilIdle()

        assertEquals(HomeUiState.Success::class, viewModel.uiState.value::class)
        assertEquals(2, repository.categoryCalls)
    }

    @Test
    fun keepsEveryChannelAuthorizedByRepositoryIncludingAdultCatalog() = runTest {
        val adult = channel(id = "adult", categoryId = "adultos", isAdult = true)
        val viewModel = homeViewModel(
            categories = listOf(category("adultos", isAdult = true)),
            channels = listOf(adult),
        )

        advanceUntilIdle()

        val state = requireSuccess(viewModel.uiState.value)
        assertEquals(listOf(adult), state.sections.single().items.map { (it as HomeContentItem.Live).channel })
    }

    @Test
    fun favoritesTabFiltersCategoryRailsWithoutDuplicatingAFavoritesRail() = runTest {
        val favorites = FakeFavoritesRepository()
        val viewModel = HomeViewModel(
            profileRepository = FakeProfileRepository(),
            channelRepository = FakeChannelRepository(
                categoriesResult = AppResult.Success(listOf(category("news"))),
                channelsResult = AppResult.Success(listOf(channel("one", "news"), channel("two", "news"))),
            ),
            movieRepository = FakeMovieRepository(),
            seriesRepository = FakeSeriesRepository(),
            favoritesRepository = favorites,
            catalogUpdatesRepository = FakeCatalogUpdatesRepository(),
            progressRepository = FakeProgressRepository(),
            savedStateHandle = SavedStateHandle(),
        )
        advanceUntilIdle()

        favorites.ids.value = setOf("two")
        advanceUntilIdle()

        val home = requireSuccess(viewModel.uiState.value)
        assertEquals(listOf("live"), home.sections.map { it.id })
        assertEquals(listOf("one", "two"), home.sections.single().items.map { it.id })

        viewModel.onTabSelected(TopNavTab.MYLIST)
        val favoritesOnly = requireSuccess(viewModel.uiState.value)
        assertEquals(TopNavTab.MYLIST, favoritesOnly.currentTab)
        assertEquals(listOf("two"), favoritesOnly.sections.single().items.map { it.id })
        assertEquals("two", favoritesOnly.heroContent.id)

        favorites.ids.value = emptySet()
        advanceUntilIdle()
        val withoutFavorites = requireSuccess(viewModel.uiState.value)
        assertEquals(emptyList<HomeContentSection>(), withoutFavorites.sections)
    }

    @Test
    fun longPressFavoriteTogglesAnyCatalogContentForActiveProfile() = runTest {
        val favorites = FakeFavoritesRepository()
        val viewModel = HomeViewModel(
            profileRepository = FakeProfileRepository(),
            channelRepository = FakeChannelRepository(
                AppResult.Success(emptyList()),
                AppResult.Success(emptyList()),
            ),
            movieRepository = FakeMovieRepository(listOf(movie("movie-one"))),
            seriesRepository = FakeSeriesRepository(),
            favoritesRepository = favorites,
            catalogUpdatesRepository = FakeCatalogUpdatesRepository(),
            progressRepository = FakeProgressRepository(),
            savedStateHandle = SavedStateHandle(),
        )
        advanceUntilIdle()

        viewModel.toggleFavorite("movie-one")
        advanceUntilIdle()

        assertEquals(Triple("adult", "movie-one", true), favorites.lastMutation)
        viewModel.onTabSelected(TopNavTab.MYLIST)
        assertEquals(listOf("movie-one"), requireSuccess(viewModel.uiState.value).sections.single().items.map { it.id })
    }

    @Test
    fun restoresSavedFocusAndFallsBackToFirstChannelWhenSavedIdIsGone() = runTest {
        val saved = SavedStateHandle(mapOf<String, Any?>(HomeViewModel.FOCUSED_CONTENT_ID_KEY to "two"))
        val viewModel = homeViewModel(
            categories = listOf(category("news")),
            channels = listOf(channel("one", "news"), channel("two", "news")),
            savedStateHandle = saved,
        )
        advanceUntilIdle()

        assertEquals("two", requireSuccess(viewModel.uiState.value).focusedContentId)
        viewModel.onContentFocused("one")
        assertEquals("one", saved[HomeViewModel.FOCUSED_CONTENT_ID_KEY])
        assertEquals("one", requireSuccess(viewModel.uiState.value).heroContent.id)

        val missingFocus = homeViewModel(
            categories = listOf(category("news")),
            channels = listOf(channel("one", "news")),
            savedStateHandle = SavedStateHandle(mapOf<String, Any?>(HomeViewModel.FOCUSED_CONTENT_ID_KEY to "gone")),
        )
        advanceUntilIdle()
        assertEquals("one", requireSuccess(missingFocus.uiState.value).focusedContentId)
    }

    @Test
    fun catalogChangeReloadsRealRepositoriesWithoutShowingLoading() = runTest {
        val channels = FakeChannelRepository(
            AppResult.Success(listOf(category("news"))),
            AppResult.Success(listOf(channel("one", "news"))),
        )
        val updates = FakeCatalogUpdatesRepository()
        val viewModel = HomeViewModel(
            profileRepository = FakeProfileRepository(),
            channelRepository = channels,
            movieRepository = FakeMovieRepository(),
            seriesRepository = FakeSeriesRepository(),
            favoritesRepository = FakeFavoritesRepository(),
            catalogUpdatesRepository = updates,
            progressRepository = FakeProgressRepository(),
            savedStateHandle = SavedStateHandle(),
        )
        advanceUntilIdle()
        viewModel.startCatalogSync()
        runCurrent()

        channels.channelsResult = AppResult.Success(listOf(channel("two", "news")))
        updates.changes.emit(Unit)
        advanceUntilIdle()

        val state = requireSuccess(viewModel.uiState.value)
        assertEquals(listOf("two"), state.sections.single().items.map { it.id })
        assertEquals(2, channels.channelCalls)
    }

    private fun homeViewModel(
        categories: List<Category>,
        channels: List<Channel>,
        movies: List<Movie> = emptyList(),
        savedStateHandle: SavedStateHandle = SavedStateHandle(),
		progressRepository: PlaybackProgressRepository = FakeProgressRepository(),
    ) = HomeViewModel(
        profileRepository = FakeProfileRepository(),
        channelRepository = FakeChannelRepository(AppResult.Success(categories), AppResult.Success(channels)),
        movieRepository = FakeMovieRepository(movies),
        seriesRepository = FakeSeriesRepository(),
        favoritesRepository = FakeFavoritesRepository(),
        catalogUpdatesRepository = FakeCatalogUpdatesRepository(),
        progressRepository = progressRepository,
        savedStateHandle = savedStateHandle,
    )

    private fun category(id: String, isAdult: Boolean = false) = Category(id, id, isAdult, isAdult)

    private fun channel(id: String, categoryId: String, isAdult: Boolean = false) = Channel(
        id = id,
        name = id,
        logoKey = "missing_logo",
        categoryId = categoryId,
        isFavorite = false,
        isAdult = isAdult,
        ageRating = if (isAdult) "+18" else "ATP",
        rating = 8.0,
        currentProgram = null,
    )

    private fun movie(id: String, featured: Boolean = false) = Movie(
        id = id,
        title = id,
        description = "Sinopsis",
        posterUrl = null,
        backdropUrl = null,
        year = 2026,
        durationSeconds = 60,
        ageRating = "ATP",
        genres = listOf("Cine"),
        cast = emptyList(),
        director = null,
        isAdult = false,
        featured = featured,
    )

    private fun requireSuccess(state: HomeUiState): HomeUiState.Success = state as? HomeUiState.Success
        ?: error("Expected success but was $state")

    private class FakeProfileRepository : ProfileRepository {
        override suspend fun getProfiles() = AppResult.Success(emptyList<Profile>())
        override suspend fun getActiveProfile() = AppResult.Success(Profile("adult", "user", "Principal", ProfileType.ADULT, ""))
        override suspend fun setActiveProfile(profileId: String) = AppResult.Success(Unit)
    }

    private class FakeChannelRepository(
        var categoriesResult: AppResult<List<Category>>,
        var channelsResult: AppResult<List<Channel>>,
    ) : ChannelRepository {
        var categoryCalls = 0
        var channelCalls = 0
        override suspend fun getChannels(profileId: String): AppResult<List<Channel>> {
            channelCalls++
            return channelsResult
        }
        override suspend fun getCategories(profileId: String): AppResult<List<Category>> {
            categoryCalls++
            return categoriesResult
        }
        override suspend fun getChannel(profileId: String, channelId: String): AppResult<Channel> = AppResult.Failure(AppError.ContentUnavailable)
    }

    private class FakeFavoritesRepository : FavoritesRepository {
        val ids = MutableStateFlow(emptySet<String>())
        var lastMutation: Triple<String, String, Boolean>? = null
        override fun observeFavoriteIds(profileId: String): Flow<Set<String>> = ids
        override suspend fun setFavorite(profileId: String, channelId: String, favorite: Boolean): AppResult<Unit> {
            lastMutation = Triple(profileId, channelId, favorite)
            ids.value = if (favorite) ids.value + channelId else ids.value - channelId
            return AppResult.Success(Unit)
        }
    }

    private class FakeMovieRepository(private val movies: List<Movie> = emptyList()) : MovieRepository {
        override suspend fun getMovies(profileId: String) = AppResult.Success(movies)
        override suspend fun getMovie(profileId: String, movieId: String) = movies.firstOrNull { it.id == movieId }
            ?.let { AppResult.Success(it) }
            ?: AppResult.Failure(AppError.ContentUnavailable)
    }
    private class FakeSeriesRepository : SeriesRepository {
        override suspend fun getSeries(profileId: String) = AppResult.Success(emptyList<Series>())
        override suspend fun getSeriesDetail(profileId: String, seriesId: String) = AppResult.Failure(AppError.ContentUnavailable)
        override suspend fun getEpisode(profileId: String, episodeId: String) = AppResult.Failure(AppError.ContentUnavailable)
        override suspend fun getNextEpisode(profileId: String, episodeId: String) = AppResult.Failure(AppError.ContentUnavailable)
    }
	private class EpisodeResultRepository(private val episode: Episode) : SeriesRepository {
		override suspend fun getSeries(profileId: String) = AppResult.Success(emptyList<Series>())
		override suspend fun getSeriesDetail(profileId: String, seriesId: String) = AppResult.Failure(AppError.ContentUnavailable)
		override suspend fun getEpisode(profileId: String, episodeId: String) = AppResult.Success(episode)
		override suspend fun getNextEpisode(profileId: String, episodeId: String) = AppResult.Failure(AppError.ContentUnavailable)
	}
	private class EpisodesResultRepository(private val episodes: Map<String, Episode>) : SeriesRepository {
		override suspend fun getSeries(profileId: String) = AppResult.Success(emptyList<Series>())
		override suspend fun getSeriesDetail(profileId: String, seriesId: String) = AppResult.Failure(AppError.ContentUnavailable)
		override suspend fun getEpisode(profileId: String, episodeId: String) = episodes[episodeId]?.let { AppResult.Success(it) }
			?: AppResult.Failure(AppError.ContentUnavailable)
		override suspend fun getNextEpisode(profileId: String, episodeId: String) = AppResult.Failure(AppError.ContentUnavailable)
	}

    private class FakeCatalogUpdatesRepository : CatalogUpdatesRepository {
        val changes = MutableSharedFlow<Unit>(extraBufferCapacity = 1)
        override fun observeChanges(): Flow<Unit> = changes
    }

	private class FakeProgressRepository(private val values: List<PlaybackProgress> = emptyList()) : PlaybackProgressRepository {
		override suspend fun getProgress(profileId: String, contentType: ContentType, contentId: String) =
			AppResult.Success(values.firstOrNull { it.profileId == profileId && it.contentType == contentType && it.contentId == contentId })
		override suspend fun saveProgress(progress: PlaybackProgress) = AppResult.Success(Unit)
		override suspend fun listProgress(profileId: String) = AppResult.Success(values.filter { it.profileId == profileId })
		override fun observeProgress(profileId: String) = flowOf(values.filter { it.profileId == profileId })
	}
}
