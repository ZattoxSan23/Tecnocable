package com.tecnocable.go.presentation.screens.trailer

import androidx.lifecycle.SavedStateHandle
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.*
import com.tecnocable.go.domain.repository.*
import com.tecnocable.go.presentation.navigation.AppRoute
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

@OptIn(kotlinx.coroutines.ExperimentalCoroutinesApi::class)
class TrailerViewModelTest {
    @get:Rule val main = MainDispatcherRule()
    @Test fun profileSwitchWhileDetailSuspendedCannotPublishTrailer() = runTest(main.dispatcher) {
        var active = Profile("adult", "account", "Adult", ProfileType.ADULT, "a")
        val detail = CompletableDeferred<AppResult<Movie>>()
        val profiles = object : ProfileRepository {
            override suspend fun getProfiles() = AppResult.Success(listOf(active))
            override suspend fun getActiveProfile() = AppResult.Success(active)
            override suspend fun setActiveProfile(profileId: String) = AppResult.Success(Unit)
        }
        val movies = object : MovieRepository {
            override suspend fun getMovies(profileId: String) = AppResult.Success(emptyList<Movie>())
            override suspend fun getMovie(profileId: String, movieId: String) = detail.await()
        }
        val series = java.lang.reflect.Proxy.newProxyInstance(SeriesRepository::class.java.classLoader, arrayOf(SeriesRepository::class.java)) { _, _, _ -> error("Unexpected series request") } as SeriesRepository
        val vm = TrailerViewModel(profiles, movies, series, SavedStateHandle(mapOf(AppRoute.Trailer.CONTENT_TYPE to "movie", AppRoute.Trailer.CONTENT_ID to "movie")), TrailerTelemetry { _, _ -> })
        runCurrent()
        assertEquals(TrailerUiState.Loading, vm.state.value)
        active = active.copy(id = "kid", type = ProfileType.KIDS)
        detail.complete(AppResult.Success(Movie("movie", "Adult title", null, null, null, null, null, "18+", emptyList(), emptyList(), null, true, trailer = Trailer(TrailerProvider.DIRECT, null, "https://cdn.test/trailer.mp4", "UNCHECKED"))))
        runCurrent()
        assertEquals(TrailerUiState.Unavailable, vm.state.value)
    }
    @Test fun lifecycleStartReusesInitialLoadAndReloadsAfterStop() = runTest(main.dispatcher) {
        val profile = Profile("adult", "account", "Adult", ProfileType.ADULT, "a")
        val profiles = object : ProfileRepository {
            override suspend fun getProfiles() = AppResult.Success(listOf(profile))
            override suspend fun getActiveProfile() = AppResult.Success(profile)
            override suspend fun setActiveProfile(profileId: String) = AppResult.Success(Unit)
        }
        val movie = Movie("movie", "Title", null, null, null, null, null, "ATP", emptyList(), emptyList(), null, false,
            trailer = Trailer(TrailerProvider.DIRECT, null, "https://cdn.test/trailer.mp4", "UNCHECKED"))
        var loads = 0
        val movies = object : MovieRepository {
            override suspend fun getMovies(profileId: String) = AppResult.Success(emptyList<Movie>())
            override suspend fun getMovie(profileId: String, movieId: String): AppResult<Movie> { loads++; return AppResult.Success(movie) }
        }
        val series = java.lang.reflect.Proxy.newProxyInstance(SeriesRepository::class.java.classLoader, arrayOf(SeriesRepository::class.java)) { _, _, _ -> error("Unexpected series request") } as SeriesRepository
        val events = mutableListOf<String>()
        val vm = TrailerViewModel(profiles, movies, series, SavedStateHandle(mapOf(AppRoute.Trailer.CONTENT_TYPE to "movie", AppRoute.Trailer.CONTENT_ID to "movie")), TrailerTelemetry { _, event -> events += event.kind })
        runCurrent()
        vm.start()
        runCurrent()
        assertEquals(1, loads)
        assertEquals(listOf("OPEN"), events)
        vm.close()
        vm.start()
        runCurrent()
        assertEquals(2, loads)
        assertEquals(listOf("OPEN", "ERROR", "OPEN"), events)
    }

}
