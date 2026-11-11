package com.tecnocable.go.presentation.screens.home

import androidx.lifecycle.SavedStateHandle
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Category
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.domain.model.Trailer
import com.tecnocable.go.domain.model.TrailerProvider
import com.tecnocable.go.domain.model.RankedMovie
import com.tecnocable.go.domain.model.ContentType
import com.tecnocable.go.domain.model.PlaybackProgress
import com.tecnocable.go.domain.repository.ChannelRepository
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.CatalogUpdatesRepository
import com.tecnocable.go.domain.repository.FavoritesRepository
import com.tecnocable.go.domain.repository.MovieRepository
import com.tecnocable.go.domain.repository.PlaybackProgressRepository
import com.tecnocable.go.domain.repository.SeriesRepository
import com.tecnocable.go.domain.repository.TopMoviesRepository
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.model.SeriesDetail
import com.tecnocable.go.domain.model.Episode
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.flowOf
import java.time.Instant
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class HomeViewModelTest {
    @get:Rule
    val mainDispatcherRule = MainDispatcherRule()

    @Test
    fun trailerAddedInAdminRefreshesTheCurrentlySelectedMovie() = runTest {
        val movies = FakeMovieRepository(listOf(movie("movie-one")))
        val updates = FakeCatalogUpdatesRepository()
        val viewModel = homeViewModel(categories = emptyList(), channels = emptyList(),
            movieRepository = movies, catalogUpdatesRepository = updates)
        advanceUntilIdle()
        assertEquals(false, requireSuccess(viewModel.uiState.value).heroContent.hasPlayablePreview)

        viewModel.startCatalogSync()
        runCurrent()
        movies.movies = listOf(movie("movie-one").copy(trailer = Trailer(
            TrailerProvider.YOUTUBE, "M7lc1UVf-VE", "https://www.youtube.com/watch?v=M7lc1UVf-VE", "UNCHECKED")))
        updates.changes.emit(Unit)
        advanceUntilIdle()

        val selected = requireSuccess(viewModel.uiState.value).heroContent
        assertEquals("movie-one", selected.id)
        assertEquals(TrailerProvider.YOUTUBE, selected.previewTrailer?.provider)
    }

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
    fun topTenNormalizesRepositoryOrderAndTrimsToTenItems() {
        val normalized = normalizeTopTen(
            (11 downTo 1).map { position ->
                RankedMovie(
                    rank = position * 10,
                    viewCount = position.toLong(),
                    movie = movie("movie-$position"),
                )
            },
        )

        assertEquals((1..10).toList(), normalized.items.map { it.rank })
        assertEquals((11 downTo 2).map { "movie-$it" }, normalized.items.map { it.content.id })
    }

    @Test
    fun topTenLoadsWithTheBaseCatalogForTheActiveProfile() = runTest {
        val viewModel = homeViewModel(
            categories = listOf(category("news")),
            channels = listOf(channel("one", "news")),
            topMoviesRepository = FakeTopMoviesRepository(
                AppResult.Success(
                    listOf(
                        RankedMovie(rank = 42, viewCount = 4_000, movie = movie("most-watched")),
                        RankedMovie(rank = 77, viewCount = 3_000, movie = movie("runner-up")),
                    ),
                ),
            ),
        )

        advanceUntilIdle()

        val topTen = requireSuccess(viewModel.uiState.value).topTen
        assertEquals(listOf(1, 2), topTen.items.map { it.rank })
        assertEquals(listOf("most-watched", "runner-up"), topTen.items.map { it.content.id })
    }

    @Test
    fun topTenFailureKeepsTheBaseCatalogAvailable() = runTest {
        val viewModel = homeViewModel(
            categories = listOf(category("news")),
            channels = listOf(channel("one", "news")),
            topMoviesRepository = FakeTopMoviesRepository(AppResult.Failure(AppError.NetworkUnavailable)),
        )

        advanceUntilIdle()

        val state = requireSuccess(viewModel.uiState.value)
        assertEquals(listOf("live"), state.sections.map { it.id })
        assertEquals(HomeTopTenState.Empty, state.topTen)
    }

    @Test
    fun topTenRefreshesTogetherWithCatalogChanges() = runTest {
        val topMovies = FakeTopMoviesRepository(
            AppResult.Success(listOf(RankedMovie(4, 100, movie("first-top")))),
        )
        val updates = FakeCatalogUpdatesRepository()
        val viewModel = homeViewModel(
            categories = listOf(category("news")),
            channels = listOf(channel("one", "news")),
            topMoviesRepository = topMovies,
            catalogUpdatesRepository = updates,
        )
        advanceUntilIdle()
        assertEquals(listOf("first-top"), requireSuccess(viewModel.uiState.value).topTen.items.map { it.content.id })

        viewModel.startCatalogSync()
        runCurrent()
        topMovies.result = AppResult.Success(listOf(RankedMovie(9, 200, movie("refreshed-top"))))
        updates.changes.emit(Unit)
        advanceUntilIdle()

        assertEquals(listOf("refreshed-top"), requireSuccess(viewModel.uiState.value).topTen.items.map { it.content.id })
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
        assertEquals("movie-one", home.heroContent.id)

        viewModel.onTabSelected(TopNavTab.MOVIES)
        val movies = requireSuccess(viewModel.uiState.value)
        assertEquals(listOf("movie-one", "movie-two"), movies.sections.single().items.map { it.id })
    }

    @Test
    fun movieGenreFilterOnlyShowsMatchingTitlesAndCanBeCleared() = runTest {
        val viewModel = homeViewModel(
            categories = emptyList(),
            channels = emptyList(),
            movies = listOf(movie("action").copy(genres = listOf("Acción")), movie("comedy").copy(genres = listOf("Comedia"))),
        )
        advanceUntilIdle()
        viewModel.onTabSelected(TopNavTab.MOVIES)
        assertEquals(listOf("Acción", "Comedia"), requireSuccess(viewModel.uiState.value).availableGenres)

        viewModel.onGenreSelected("Acción")
        assertEquals(listOf("action"), requireSuccess(viewModel.uiState.value).sections.single().items.map { it.id })
        viewModel.onGenreSelected(null)
        assertEquals(listOf("action", "comedy"), requireSuccess(viewModel.uiState.value).sections.single().items.map { it.id })
    }

    @Test
    fun detailLoadsMovieByIdAndDropsItWhenProfileChanges() = runTest {
        val auth = FakeAuthRepository()
        val repository = ProfileMoviesRepository(mapOf("adult" to listOf(movie("outside-home")), "kids" to emptyList()))
        val detail = ContentDetailViewModel(
            authRepository = auth,
            movieRepository = repository,
            savedStateHandle = SavedStateHandle(mapOf("contentId" to "outside-home")),
        )
        advanceUntilIdle()
        assertEquals("outside-home", (detail.state.value as DetailLoadState.Ready).content.id)

        auth.selectProfile("kids")
        advanceUntilIdle()
        assertEquals(DetailLoadState.Unavailable, detail.state.value)
    }

    @Test
    fun homeAddsStableGenreRowsOnlyForGenresWithEnoughVisibleTitles() = runTest {
        val viewModel = homeViewModel(
            categories = emptyList(),
            channels = emptyList(),
            movies = listOf(
                movie("first").copy(genres = listOf("Acción", "Drama")),
                movie("second").copy(genres = listOf("accion")),
                movie("third").copy(genres = listOf("Acción")),
                movie("fourth").copy(genres = listOf("Comedia")),
            ),
        )
        advanceUntilIdle()

        val rows = requireSuccess(viewModel.uiState.value).sections.filter { it.id.startsWith("genre:") }
        assertEquals(listOf("genre:accion"), rows.map { it.id })
        assertEquals(listOf("first", "second", "third"), rows.single().items.map { it.id })
    }

    @Test
    fun homeTabPrefersFeaturedVodOverLiveFallback() {
        val result = selectHero(
            tab = TopNavTab.HOME,
            movies = listOf(HomeContentItem.VodMovie(movie("movie-one")), HomeContentItem.VodMovie(movie("featured-movie", featured = true))),
            series = listOf(HomeContentItem.VodSeries(series("featured-series", featured = true))),
            fallback = HomeContentItem.Live(channel("live", "news")),
        )

        assertEquals(TopNavTab.HOME, result.tab)
        assertEquals("featured-movie", result.content.id)
    }

    @Test
    fun moviesAndSeriesTabsPreferTheirOwnFeaturedTypeThenFirstItem() {
        val liveFallback = HomeContentItem.Live(channel("live", "news"))
        val movies = listOf(HomeContentItem.VodMovie(movie("movie-one")), HomeContentItem.VodMovie(movie("featured-movie", featured = true)))
        val series = listOf(HomeContentItem.VodSeries(series("series-one")), HomeContentItem.VodSeries(series("featured-series", featured = true)))

        assertEquals("featured-movie", selectHero(TopNavTab.MOVIES, movies, series, liveFallback).content.id)
        assertEquals("featured-series", selectHero(TopNavTab.SERIES, movies, series, liveFallback).content.id)
        assertEquals("movie-one", selectHero(TopNavTab.MOVIES, movies.take(1), series, liveFallback).content.id)
        assertEquals("series-one", selectHero(TopNavTab.SERIES, movies, series.take(1), liveFallback).content.id)
    }

    @Test
    fun liveAndMyListKeepTheirFallbackHero() {
        val fallback = HomeContentItem.Live(channel("live", "news"))

        assertEquals(fallback, selectHero(TopNavTab.LIVE, emptyList(), emptyList(), fallback).content)
        assertEquals(fallback, selectHero(TopNavTab.MYLIST, emptyList(), emptyList(), fallback).content)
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
	fun returningToHomeAfterChangingProfilesDoesNotKeepPreviousProfileContinueWatching() = runTest {
		val profiles = SwitchingProfileRepository()
		val auth = FakeAuthRepository()
		val progress = PlaybackProgress("adult", ContentType.MOVIE, "movie-one", 30, 60, Instant.EPOCH, false)
		val viewModel = homeViewModel(
			categories = emptyList(),
			channels = emptyList(),
			movies = listOf(movie("movie-one")),
			authRepository = auth,
			profileRepository = profiles,
			progressRepository = FakeProgressRepository(listOf(progress)),
		)

		advanceUntilIdle()
		assertEquals("Principal", requireSuccess(viewModel.uiState.value).profileName)
		assertEquals("orange", requireSuccess(viewModel.uiState.value).profileAvatarKey)
		assertEquals("continue-watching", requireSuccess(viewModel.uiState.value).sections.first().id)

		profiles.activeProfileId = "kids"
		auth.selectProfile("kids")
		advanceUntilIdle()

		val state = requireSuccess(viewModel.uiState.value)
		assertEquals("Peques", state.profileName)
		assertEquals("green", state.profileAvatarKey)
		assertEquals(emptyList<String>(), state.sections.map { it.id }.filter { it == "continue-watching" })
	}

	@Test
	fun changingProfilesClearsSavedHomeFocus() = runTest {
		val profiles = SwitchingProfileRepository()
		val auth = FakeAuthRepository()
		val savedState = SavedStateHandle(mapOf(HomeViewModel.FOCUSED_CONTENT_ID_KEY to "movie-one"))
		val viewModel = homeViewModel(
			categories = emptyList(),
			channels = emptyList(),
			authRepository = auth,
			profileRepository = profiles,
			movieRepository = ProfileMoviesRepository(mapOf("adult" to listOf(movie("movie-one")), "kids" to emptyList())),
			savedStateHandle = savedState,
		)

		advanceUntilIdle()
		assertEquals("movie-one", savedState[HomeViewModel.FOCUSED_CONTENT_ID_KEY])

		profiles.activeProfileId = "kids"
		auth.selectProfile("kids")
		advanceUntilIdle()

		assertEquals(HomeUiState.Empty, viewModel.uiState.value)
		assertNull(savedState.get<String>(HomeViewModel.FOCUSED_CONTENT_ID_KEY))
	}

	@Test
	fun lateCatalogRefreshFromPreviousProfileDoesNotOverwriteActiveProfile() = runTest {
		val profiles = SwitchingProfileRepository()
		val auth = FakeAuthRepository()
		val updates = FakeCatalogUpdatesRepository()
		val movies = DelayedRefreshMovieRepository()
		val viewModel = homeViewModel(
			categories = emptyList(),
			channels = emptyList(),
			authRepository = auth,
			profileRepository = profiles,
			movieRepository = movies,
			catalogUpdatesRepository = updates,
		)

		advanceUntilIdle()
		viewModel.startCatalogSync()
		runCurrent()
		updates.changes.tryEmit(Unit)
		runCurrent()
		movies.adultRefreshStarted.await()

		profiles.activeProfileId = "kids"
		auth.selectProfile("kids")
		runCurrent()
		assertEquals("kids", requireSuccess(viewModel.uiState.value).heroContent.id)

		movies.releaseAdultRefresh.complete(Unit)
		advanceUntilIdle()
		assertEquals("kids", requireSuccess(viewModel.uiState.value).heroContent.id)
	}

	@Test
	fun unfinishedEpisodeAppearsInContinueWatchingAndPlaysThatEpisode() = runTest {
		val episode = Episode("episode-one", "season-one", 2, "Segundo", "Sinopsis", 1200, null, "Serie", 1, ageRating = "+18", isAdult = true)
		val progress = PlaybackProgress("adult", ContentType.EPISODE, episode.id, 300, 1200, Instant.EPOCH, false)
		val viewModel = HomeViewModel(
			authRepository = FakeAuthRepository(),
			profileRepository = FakeProfileRepository(),
			channelRepository = FakeChannelRepository(AppResult.Success(emptyList()), AppResult.Success(emptyList())),
			movieRepository = FakeMovieRepository(),
			topMoviesRepository = FakeTopMoviesRepository(),
			seriesRepository = EpisodeResultRepository(episode),
			favoritesRepository = FakeFavoritesRepository(),
			catalogUpdatesRepository = FakeCatalogUpdatesRepository(),
			progressRepository = FakeProgressRepository(listOf(progress)),
			savedStateHandle = SavedStateHandle(),
		)
		advanceUntilIdle()

		val item = requireSuccess(viewModel.uiState.value).sections.first().items.single()
		assertEquals("episode-one", item.id)
		assertEquals("+18", item.ageRating)
		assertEquals(true, item.isAdult)
		assertEquals(com.tecnocable.go.domain.model.PlayableContent.Episode("episode-one"), item.playableContent())
	}

	@Test fun episodeWithoutRatingIsNeverPresentedAsAllAges() {
		val item = HomeContentItem.VodEpisode(Episode("episode", "season", 1, "Piloto", null, 100, null))
		assertEquals("Sin clasificar", item.ageRating)
		assertEquals(false, item.isAdult)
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
			authRepository = FakeAuthRepository(),
			profileRepository = FakeProfileRepository(),
			channelRepository = FakeChannelRepository(AppResult.Success(emptyList()), AppResult.Success(emptyList())),
			movieRepository = FakeMovieRepository(),
			topMoviesRepository = FakeTopMoviesRepository(),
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
            authRepository = FakeAuthRepository(),
            profileRepository = FakeProfileRepository(),
            channelRepository = repository,
            movieRepository = FakeMovieRepository(),
            topMoviesRepository = FakeTopMoviesRepository(),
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
    fun adultChannelsAppearOnlyInsideChannelsTab() = runTest {
        val adult = channel(id = "adult", categoryId = "adultos", isAdult = true)
        val viewModel = homeViewModel(
            categories = listOf(category("adultos", isAdult = true)),
            channels = listOf(adult),
        )

        advanceUntilIdle()
        assertEquals(emptyList<HomeContentSection>(), requireSuccess(viewModel.uiState.value).sections)

        viewModel.onTabSelected(TopNavTab.LIVE)
        advanceUntilIdle()
        val state = requireSuccess(viewModel.uiState.value)
        assertEquals(listOf(adult), state.sections.single().items.map { (it as HomeContentItem.Live).channel })
    }

    @Test
    fun favoritesTabFiltersCategoryRailsWithoutDuplicatingAFavoritesRail() = runTest {
        val favorites = FakeFavoritesRepository()
        val viewModel = HomeViewModel(
            authRepository = FakeAuthRepository(),
            profileRepository = FakeProfileRepository(),
            channelRepository = FakeChannelRepository(
                categoriesResult = AppResult.Success(listOf(category("news"))),
                channelsResult = AppResult.Success(listOf(channel("one", "news"), channel("two", "news"))),
            ),
            movieRepository = FakeMovieRepository(),
            topMoviesRepository = FakeTopMoviesRepository(),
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
            authRepository = FakeAuthRepository(),
            profileRepository = FakeProfileRepository(),
            channelRepository = FakeChannelRepository(
                AppResult.Success(emptyList()),
                AppResult.Success(emptyList()),
            ),
            movieRepository = FakeMovieRepository(listOf(movie("movie-one"))),
            topMoviesRepository = FakeTopMoviesRepository(),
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
    fun savedSeriesWithoutFirstEpisodeRemainsInMyList() = runTest {
        val favorites = FakeFavoritesRepository()
        favorites.ids.value = setOf("series-one")
        val viewModel = homeViewModel(
            categories = emptyList(), channels = emptyList(),
            seriesRepository = FakeSeriesRepository(listOf(series("series-one").copy(firstEpisodeId = null))),
            favoritesRepository = favorites,
        )
        advanceUntilIdle()
        viewModel.onTabSelected(TopNavTab.MYLIST)
        assertEquals(listOf("series-one"), requireSuccess(viewModel.uiState.value).sections.single().items.map { it.id })
    }

    @Test
    fun savingSeriesFromCatalogAppearsInMyList() = runTest {
        val favorites = FakeFavoritesRepository()
        val viewModel = homeViewModel(
            categories = emptyList(), channels = emptyList(),
            seriesRepository = FakeSeriesRepository(listOf(series("series-one"))),
            favoritesRepository = favorites,
        )
        advanceUntilIdle()
        viewModel.toggleFavorite("series-one")
        advanceUntilIdle()
        viewModel.onTabSelected(TopNavTab.MYLIST)
        assertEquals(Triple("adult", "series-one", true), favorites.lastMutation)
        assertEquals(listOf("series-one"), requireSuccess(viewModel.uiState.value).sections.single().items.map { it.id })
    }

    @Test
    fun savedSeriesFromSearchIsResolvedWhenMissingFromHomeCatalog() = runTest {
        val favorites = FakeFavoritesRepository()
        favorites.ids.value = setOf("series-one")
        val viewModel = homeViewModel(
            categories = emptyList(), channels = emptyList(), movies = listOf(movie("movie-one")),
            seriesRepository = FakeSeriesRepository(details = mapOf("series-one" to SeriesDetail(series("series-one"), emptyList()))),
            favoritesRepository = favorites,
        )
        advanceUntilIdle()
        viewModel.onTabSelected(TopNavTab.MYLIST)
        advanceUntilIdle()
        assertEquals(listOf("series-one"), requireSuccess(viewModel.uiState.value).sections.single().items.map { it.id })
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
            authRepository = FakeAuthRepository(),
            profileRepository = FakeProfileRepository(),
            channelRepository = channels,
            movieRepository = FakeMovieRepository(),
            topMoviesRepository = FakeTopMoviesRepository(),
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
        seriesRepository: SeriesRepository = FakeSeriesRepository(),
        favoritesRepository: FavoritesRepository = FakeFavoritesRepository(),
        savedStateHandle: SavedStateHandle = SavedStateHandle(),
		authRepository: AuthRepository = FakeAuthRepository(),
		profileRepository: ProfileRepository = FakeProfileRepository(),
		movieRepository: MovieRepository = FakeMovieRepository(movies),
		progressRepository: PlaybackProgressRepository = FakeProgressRepository(),
		topMoviesRepository: TopMoviesRepository = FakeTopMoviesRepository(),
		catalogUpdatesRepository: CatalogUpdatesRepository = FakeCatalogUpdatesRepository(),
    ) = HomeViewModel(
		authRepository = authRepository,
		profileRepository = profileRepository,
        channelRepository = FakeChannelRepository(AppResult.Success(categories), AppResult.Success(channels)),
		movieRepository = movieRepository,
        topMoviesRepository = topMoviesRepository,
        seriesRepository = seriesRepository,
        favoritesRepository = favoritesRepository,
        catalogUpdatesRepository = catalogUpdatesRepository,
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

    private fun series(id: String, featured: Boolean = false) = Series(
        id = id,
        title = id,
        description = "Sinopsis",
        posterUrl = null,
        backdropUrl = null,
        year = 2026,
        ageRating = "ATP",
        genres = listOf("Drama"),
        cast = emptyList(),
        isAdult = false,
        featured = featured,
        firstEpisodeId = "$id-episode",
    )

    private fun requireSuccess(state: HomeUiState): HomeUiState.Success = state as? HomeUiState.Success
        ?: error("Expected success but was $state")

    private class FakeProfileRepository : ProfileRepository {
        private val adult = Profile("adult", "user", "Principal", ProfileType.ADULT, "")
        override suspend fun getProfiles() = AppResult.Success(listOf(adult))
        override suspend fun getActiveProfile() = AppResult.Success(adult)
        override suspend fun setActiveProfile(profileId: String) = AppResult.Success(Unit)
    }

	private class FakeAuthRepository : AuthRepository {
		private val session = MutableStateFlow<Session?>(
			Session(User("user", "Familia", Plan("family", "Familiar", 2)), "adult"),
		)

		override fun observeSession(): Flow<Session?> = session
		override suspend fun login(dni: String, password: String) = AppResult.Failure(com.tecnocable.go.core.result.AppError.Unauthorized)
		override suspend fun logout() = AppResult.Success(Unit)

		fun selectProfile(profileId: String) {
			session.value = session.value?.copy(activeProfileId = profileId)
		}
	}

	private class SwitchingProfileRepository : ProfileRepository {
		var activeProfileId = "adult"
		private val profiles = mapOf(
			"adult" to Profile("adult", "user", "Principal", ProfileType.ADULT, "orange"),
			"kids" to Profile("kids", "user", "Peques", ProfileType.KIDS, "green"),
		)

		override suspend fun getProfiles() = AppResult.Success(profiles.values.toList())
		override suspend fun getActiveProfile() = AppResult.Success(profiles.getValue(activeProfileId))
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
        override suspend fun setFavorite(profileId: String, contentId: String, favorite: Boolean): AppResult<Unit> {
            lastMutation = Triple(profileId, contentId, favorite)
            ids.value = if (favorite) ids.value + contentId else ids.value - contentId
            return AppResult.Success(Unit)
        }
    }

    private class FakeMovieRepository(var movies: List<Movie> = emptyList()) : MovieRepository {
        override suspend fun getMovies(profileId: String) = AppResult.Success(movies)
        override suspend fun getMovie(profileId: String, movieId: String) = movies.firstOrNull { it.id == movieId }
            ?.let { AppResult.Success(it) }
            ?: AppResult.Failure(AppError.ContentUnavailable)
    }

	private class ProfileMoviesRepository(private val movies: Map<String, List<Movie>>) : MovieRepository {
		override suspend fun getMovies(profileId: String) = AppResult.Success(movies[profileId].orEmpty())
		override suspend fun getMovie(profileId: String, movieId: String) = movies[profileId].orEmpty()
			.firstOrNull { it.id == movieId }
			?.let { AppResult.Success(it) }
			?: AppResult.Failure(AppError.ContentUnavailable)
	}

	private inner class DelayedRefreshMovieRepository : MovieRepository {
		val adultRefreshStarted = CompletableDeferred<Unit>()
		val releaseAdultRefresh = CompletableDeferred<Unit>()
		private var adultCalls = 0

		override suspend fun getMovies(profileId: String): AppResult<List<Movie>> = when (profileId) {
			"adult" -> {
				adultCalls++
				if (adultCalls > 1) {
					adultRefreshStarted.complete(Unit)
					releaseAdultRefresh.await()
				}
				AppResult.Success(listOf(movie("adult")))
			}
			"kids" -> AppResult.Success(listOf(movie("kids")))
			else -> AppResult.Success(emptyList())
		}

		override suspend fun getMovie(profileId: String, movieId: String) = AppResult.Failure(AppError.ContentUnavailable)
	}

    private class FakeTopMoviesRepository(
        var result: AppResult<List<RankedMovie>> = AppResult.Success(emptyList()),
    ) : TopMoviesRepository {
        override suspend fun getTopMovies(profileId: String) = result
    }
    private class FakeSeriesRepository(
        private val series: List<Series> = emptyList(),
        private val details: Map<String, SeriesDetail> = emptyMap(),
    ) : SeriesRepository {
        override suspend fun getSeries(profileId: String) = AppResult.Success(series)
        override suspend fun getSeriesDetail(profileId: String, seriesId: String) = details[seriesId]?.let { AppResult.Success(it) }
            ?: AppResult.Failure(AppError.ContentUnavailable)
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
