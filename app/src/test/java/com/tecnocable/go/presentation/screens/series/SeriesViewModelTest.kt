package com.tecnocable.go.presentation.screens.series

import androidx.lifecycle.SavedStateHandle
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Episode
import com.tecnocable.go.domain.model.NextEpisode
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.model.SeriesDetail
import com.tecnocable.go.domain.repository.CatalogUpdatesRepository
import com.tecnocable.go.domain.repository.FavoritesRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.repository.SeriesRepository
import com.tecnocable.go.presentation.navigation.AppRoute
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.emptyFlow
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class SeriesViewModelTest {
    @get:Rule val dispatcher = MainDispatcherRule()

    @Test fun favoriteButtonSavesSeriesIdAndCanRemoveIt() = runTest {
        val favorites = FakeFavorites()
        val viewModel = viewModel(favorites)
        advanceUntilIdle()
        assertFalse(success(viewModel).favorite)

        viewModel.toggleFavorite()
        advanceUntilIdle()
        assertEquals(Triple("adult", "series-one", true), favorites.lastMutation)
        assertTrue(success(viewModel).favorite)
        assertTrue(success(viewModel).favoriteMessage.orEmpty().contains("añadió"))

        viewModel.toggleFavorite()
        advanceUntilIdle()
        assertEquals(Triple("adult", "series-one", false), favorites.lastMutation)
        assertFalse(success(viewModel).favorite)
    }

    @Test fun failedFavoriteWriteKeepsPreviousState() = runTest {
        val favorites = FakeFavorites(fail = true)
        val viewModel = viewModel(favorites)
        advanceUntilIdle()
        viewModel.toggleFavorite()
        advanceUntilIdle()
        assertFalse(success(viewModel).favorite)
        assertFalse(success(viewModel).favoritePending)
        assertTrue(success(viewModel).favoriteMessage.orEmpty().contains("No pudimos"))
    }

    @Test fun repeatedPressWhileSavingWritesOnlyOnce() = runTest {
        val gate = CompletableDeferred<Unit>()
        val favorites = FakeFavorites(gate = gate)
        val viewModel = viewModel(favorites)
        runCurrent()
        viewModel.toggleFavorite()
        runCurrent()
        viewModel.toggleFavorite()
        assertEquals(1, favorites.mutationCount)
        gate.complete(Unit)
        advanceUntilIdle()
        assertTrue(success(viewModel).favorite)
    }

    @Test fun profileChangeDuringWriteDoesNotPublishOldProfileResult() = runTest {
        val gate = CompletableDeferred<Unit>()
        val favorites = FakeFavorites(gate = gate)
        val profiles = FakeProfiles()
        val viewModel = viewModel(favorites, profiles)
        runCurrent()
        viewModel.toggleFavorite()
        runCurrent()
        profiles.activeId = "kids"
        gate.complete(Unit)
        advanceUntilIdle()
        assertEquals(SeriesUiState.Error, viewModel.uiState.value)
    }

    private fun success(viewModel: SeriesViewModel) = viewModel.uiState.value as SeriesUiState.Success

    private fun viewModel(favorites: FavoritesRepository, profiles: ProfileRepository = FakeProfiles()) = SeriesViewModel(
        seriesRepository = FakeSeries(),
        profileRepository = profiles,
        catalogUpdatesRepository = object : CatalogUpdatesRepository {
            override fun observeChanges(): Flow<Unit> = emptyFlow()
        },
        favoritesRepository = favorites,
        savedStateHandle = SavedStateHandle(mapOf(AppRoute.Series.SERIES_ID to "series-one")),
    )

    private class FakeProfiles : ProfileRepository {
        var activeId = "adult"
        override suspend fun getProfiles() = AppResult.Success(listOf(Profile(activeId, "user", activeId, ProfileType.ADULT, "")))
        override suspend fun getActiveProfile() = AppResult.Success(Profile(activeId, "user", activeId, ProfileType.ADULT, ""))
        override suspend fun setActiveProfile(profileId: String): AppResult<Unit> {
            activeId = profileId
            return AppResult.Success(Unit)
        }
    }

    private class FakeFavorites(private val fail: Boolean = false, private val gate: CompletableDeferred<Unit>? = null) : FavoritesRepository {
        val ids = MutableStateFlow(emptySet<String>())
        var lastMutation: Triple<String, String, Boolean>? = null
        var mutationCount = 0
        override fun observeFavoriteIds(profileId: String): Flow<Set<String>> = ids
        override suspend fun setFavorite(profileId: String, contentId: String, favorite: Boolean): AppResult<Unit> {
            lastMutation = Triple(profileId, contentId, favorite)
            mutationCount++
            gate?.await()
            if (fail) return AppResult.Failure(AppError.ContentUnavailable)
            ids.value = if (favorite) ids.value + contentId else ids.value - contentId
            return AppResult.Success(Unit)
        }
    }

    private class FakeSeries : SeriesRepository {
        override suspend fun getSeries(profileId: String) = AppResult.Success(emptyList<Series>())
        override suspend fun getSeriesDetail(profileId: String, seriesId: String) = AppResult.Success(SeriesDetail(
            Series(seriesId, "Serie de prueba", null, null, null, 2026, "ATP", emptyList(), emptyList(), false), emptyList()))
        override suspend fun getEpisode(profileId: String, episodeId: String): AppResult<Episode> = AppResult.Failure(AppError.ContentUnavailable)
        override suspend fun getNextEpisode(profileId: String, episodeId: String): AppResult<NextEpisode> = AppResult.Failure(AppError.ContentUnavailable)
    }
}
