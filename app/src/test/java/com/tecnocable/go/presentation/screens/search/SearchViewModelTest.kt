package com.tecnocable.go.presentation.screens.search

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.CatalogPage
import com.tecnocable.go.domain.repository.MovieRepository
import com.tecnocable.go.domain.repository.SeriesRepository
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.withContext
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class SearchViewModelTest {
    @get:Rule val dispatcherRule = MainDispatcherRule()

    @Test fun shortQueryNeverStartsNetworkRequest() = runTest {
        val movies = Movies()
        val vm = SearchViewModel(Auth(), movies, SeriesRepo())
        runCurrent()
        vm.onQueryChanged("s")
        advanceUntilIdle()
        assertEquals("s", vm.uiState.value.query)
        assertEquals(0, movies.calls.size)
    }

    @Test fun fastTypingCancelsOldRequestAndOnlySearchesLatestText() = runTest {
        val movies = Movies()
        val vm = SearchViewModel(Auth(), movies, SeriesRepo())
        runCurrent()
        vm.onTypeSelected(SearchType.MOVIES)
        vm.onQueryChanged("spi")
        advanceTimeBy(150)
        vm.onQueryChanged("spider")
        advanceTimeBy(300)
        runCurrent()
        assertEquals(listOf("spider"), movies.calls.map { it.query })
    }

    @Test fun oldProfileLateResponseCannotRepopulateNewProfile() = runTest {
        val auth = Auth()
        val old = CompletableDeferred<AppResult<CatalogPage<Movie>>>()
        val movies = Movies { profile, _, _, _, _ ->
            if (profile == "a") withContext(NonCancellable) { old.await() }
            else AppResult.Success(CatalogPage(listOf(movie("new")), null))
        }
        val vm = SearchViewModel(auth, movies, SeriesRepo())
        runCurrent()
        vm.onTypeSelected(SearchType.MOVIES)
        vm.onQueryChanged("spider")
        advanceTimeBy(300)
        runCurrent()
        auth.session.value = session("b")
        runCurrent()
        old.complete(AppResult.Success(CatalogPage(listOf(movie("old")), null)))
        advanceUntilIdle()
        assertEquals(listOf("new"), vm.uiState.value.movies.items.map { it.id })
        assertEquals(listOf("a", "b"), movies.calls.map { it.profile })
    }

    @Test fun unauthorizedClearsPreviouslyVisibleResults() = runTest {
        val movies = Movies { _, _, _, _, cursor ->
            if (cursor == null) AppResult.Success(CatalogPage(listOf(movie("m1")), "next"))
            else AppResult.Failure(AppError.Unauthorized)
        }
        val vm = SearchViewModel(Auth(), movies, SeriesRepo())
        runCurrent()
        vm.onTypeSelected(SearchType.MOVIES)
        vm.onQueryChanged("spider")
        advanceTimeBy(300)
        runCurrent()
        vm.loadNextPage()
        advanceUntilIdle()
        assertEquals(emptyList<Movie>(), vm.uiState.value.movies.items)
        assertEquals(AppError.Unauthorized, vm.uiState.value.movies.error)
    }

    @Test fun nextPageDeduplicatesIds() = runTest {
        val movies = Movies { _, _, _, _, cursor ->
            if (cursor == null) AppResult.Success(CatalogPage(listOf(movie("m1")), "next"))
            else AppResult.Success(CatalogPage(listOf(movie("m1"), movie("m2")), null))
        }
        val vm = SearchViewModel(Auth(), movies, SeriesRepo())
        runCurrent()
        vm.onTypeSelected(SearchType.MOVIES)
        vm.onQueryChanged("spider")
        advanceTimeBy(300)
        runCurrent()
        vm.loadNextPage()
        advanceUntilIdle()
        assertEquals(listOf("m1", "m2"), vm.uiState.value.movies.items.map { it.id })
    }

    @Test fun allSearchesMoviesAndSeriesConcurrently() = runTest {
        val movieResult = CompletableDeferred<AppResult<CatalogPage<Movie>>>()
        val movies = Movies { _, _, _, _, _ -> movieResult.await() }
        val series = SeriesRepo()
        val vm = SearchViewModel(Auth(), movies, series)
        runCurrent()
        vm.onQueryChanged("star")
        advanceTimeBy(300)
        runCurrent()
        assertEquals(1, movies.calls.size)
        assertEquals(1, series.calls.size)
        assertTrue(vm.uiState.value.movies.loading)
        assertFalse(vm.uiState.value.series.loading)
        movieResult.complete(AppResult.Success(CatalogPage(listOf(movie("m1")), null)))
        advanceUntilIdle()
        assertEquals("m1", vm.uiState.value.movies.items.single().id)
        assertEquals("s1", vm.uiState.value.series.items.single().id)
    }

    @Test fun changingTypeClearsOldResultsAndIgnoresLateMovieResponse() = runTest {
        val pending = CompletableDeferred<AppResult<CatalogPage<Movie>>>()
        val movies = Movies { _, _, _, _, _ -> withContext(NonCancellable) { pending.await() } }
        val series = SeriesRepo()
        val vm = SearchViewModel(Auth(), movies, series)
        runCurrent()
        vm.onTypeSelected(SearchType.MOVIES)
        vm.onQueryChanged("star")
        advanceTimeBy(300)
        runCurrent()

        vm.onTypeSelected(SearchType.SERIES)
        runCurrent()
        pending.complete(AppResult.Success(CatalogPage(listOf(movie("stale")), null)))
        advanceUntilIdle()

        assertEquals(emptyList<Movie>(), vm.uiState.value.movies.items)
        assertEquals("s1", vm.uiState.value.series.items.single().id)
        assertEquals(1, series.calls.size)
    }

    @Test fun newQueryReplacesLateResponseOfOldQuery() = runTest {
        val pending = CompletableDeferred<AppResult<CatalogPage<Movie>>>()
        val movies = Movies { _, query, _, _, _ ->
            if (query == "spider") withContext(NonCancellable) { pending.await() }
            else AppResult.Success(CatalogPage(listOf(movie("new")), null))
        }
        val vm = SearchViewModel(Auth(), movies, SeriesRepo())
        runCurrent()
        vm.onTypeSelected(SearchType.MOVIES)
        vm.onQueryChanged("spider")
        advanceTimeBy(300)
        runCurrent()
        vm.onQueryChanged("merlina")
        advanceTimeBy(300)
        runCurrent()
        pending.complete(AppResult.Success(CatalogPage(listOf(movie("old")), null)))
        advanceUntilIdle()

        assertEquals(listOf("new"), vm.uiState.value.movies.items.map { it.id })
        assertEquals(listOf("spider", "merlina"), movies.calls.map { it.query })
    }

    private fun movie(id: String) = Movie(id, id, null, null, null, null, null, "ATP", emptyList(), emptyList(), null, false)
    private fun session(profile: String) = Session(User("customer", "User", Plan("p", "Plan", 2)), profile)
    private inner class Auth : AuthRepository {
        val session = MutableStateFlow(session("a"))
        override fun observeSession() = session
        override suspend fun login(dni: String, password: String) = AppResult.Success(session.value)
        override suspend fun logout() = AppResult.Success(Unit)
    }
    private data class Call(val profile: String, val query: String, val genre: String?, val limit: Int, val cursor: String?)
    private inner class Movies(
        val respond: suspend (String, String, String?, Int, String?) -> AppResult<CatalogPage<Movie>> = { _, _, _, _, _ -> AppResult.Success(CatalogPage(emptyList(), null)) },
    ) : MovieRepository {
        val calls = mutableListOf<Call>()
        override suspend fun searchMovies(profileId: String, query: String, genre: String?, cursor: String?, limit: Int): AppResult<CatalogPage<Movie>> {
            calls += Call(profileId, query, genre, limit, cursor)
            return respond(profileId, query, genre, limit, cursor)
        }
        override suspend fun getMovies(profileId: String) = AppResult.Success(emptyList<Movie>())
        override suspend fun getMovie(profileId: String, movieId: String) = AppResult.Failure(AppError.ContentUnavailable)
    }
    private inner class SeriesRepo : SeriesRepository {
        val calls = mutableListOf<Call>()
        override suspend fun searchSeries(profileId: String, query: String, genre: String?, cursor: String?, limit: Int): AppResult<CatalogPage<Series>> {
            calls += Call(profileId, query, genre, limit, cursor)
            return AppResult.Success(CatalogPage(listOf(Series("s1", "Star", null, null, null, null, "ATP", emptyList(), emptyList(), false)), null))
        }
        override suspend fun getSeries(profileId: String) = AppResult.Success(emptyList<Series>())
        override suspend fun getSeriesDetail(profileId: String, seriesId: String) = AppResult.Failure(AppError.ContentUnavailable)
        override suspend fun getEpisode(profileId: String, episodeId: String) = AppResult.Failure(AppError.ContentUnavailable)
        override suspend fun getNextEpisode(profileId: String, episodeId: String) = AppResult.Failure(AppError.ContentUnavailable)
    }
}
