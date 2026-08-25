package com.tecnocable.go.presentation.screens.home

import androidx.lifecycle.SavedStateHandle
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Category
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.repository.ChannelRepository
import com.tecnocable.go.domain.repository.FavoritesRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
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
        assertEquals(listOf("news", "sports"), state.sections.map { it.id })
        assertEquals(listOf("two"), state.sections.first().channels.map { it.id })
        assertEquals("two", state.focusedChannelId)
    }

    @Test
    fun emptyCatalogShowsEmpty() = runTest {
        val viewModel = homeViewModel(categories = listOf(category("news")), channels = emptyList())

        advanceUntilIdle()

        assertEquals(HomeUiState.Empty, viewModel.uiState.value)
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
            favoritesRepository = FakeFavoritesRepository(),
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
        assertEquals(listOf(adult), state.sections.single().channels)
    }

    @Test
    fun favoriteIdsCreateAndUpdateFavoriteSection() = runTest {
        val favorites = FakeFavoritesRepository()
        val viewModel = HomeViewModel(
            profileRepository = FakeProfileRepository(),
            channelRepository = FakeChannelRepository(
                categoriesResult = AppResult.Success(listOf(category("news"))),
                channelsResult = AppResult.Success(listOf(channel("one", "news"), channel("two", "news"))),
            ),
            favoritesRepository = favorites,
            savedStateHandle = SavedStateHandle(),
        )
        advanceUntilIdle()

        favorites.ids.value = setOf("two")
        advanceUntilIdle()

        val withFavorite = requireSuccess(viewModel.uiState.value)
        assertEquals(listOf("favorites", "news"), withFavorite.sections.map { it.id })
        assertEquals(listOf("two"), withFavorite.sections.first().channels.map { it.id })

        favorites.ids.value = emptySet()
        advanceUntilIdle()
        val withoutFavorite = requireSuccess(viewModel.uiState.value)
        assertEquals(listOf("news"), withoutFavorite.sections.map { it.id })
    }

    @Test
    fun restoresSavedFocusAndFallsBackToFirstChannelWhenSavedIdIsGone() = runTest {
        val saved = SavedStateHandle(mapOf<String, Any?>(HomeViewModel.FOCUSED_CHANNEL_ID_KEY to "two"))
        val viewModel = homeViewModel(
            categories = listOf(category("news")),
            channels = listOf(channel("one", "news"), channel("two", "news")),
            savedStateHandle = saved,
        )
        advanceUntilIdle()

        assertEquals("two", requireSuccess(viewModel.uiState.value).focusedChannelId)
        viewModel.onChannelFocused("one")
        assertEquals("one", saved[HomeViewModel.FOCUSED_CHANNEL_ID_KEY])

        val missingFocus = homeViewModel(
            categories = listOf(category("news")),
            channels = listOf(channel("one", "news")),
            savedStateHandle = SavedStateHandle(mapOf<String, Any?>(HomeViewModel.FOCUSED_CHANNEL_ID_KEY to "gone")),
        )
        advanceUntilIdle()
        assertEquals("one", requireSuccess(missingFocus.uiState.value).focusedChannelId)
    }

    private fun homeViewModel(
        categories: List<Category>,
        channels: List<Channel>,
        savedStateHandle: SavedStateHandle = SavedStateHandle(),
    ) = HomeViewModel(
        profileRepository = FakeProfileRepository(),
        channelRepository = FakeChannelRepository(AppResult.Success(categories), AppResult.Success(channels)),
        favoritesRepository = FakeFavoritesRepository(),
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
        currentProgram = null,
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
        override suspend fun getChannels(profileId: String): AppResult<List<Channel>> = channelsResult
        override suspend fun getCategories(profileId: String): AppResult<List<Category>> {
            categoryCalls++
            return categoriesResult
        }
        override suspend fun getChannel(profileId: String, channelId: String): AppResult<Channel> = AppResult.Failure(AppError.ContentUnavailable)
    }

    private class FakeFavoritesRepository : FavoritesRepository {
        val ids = MutableStateFlow(emptySet<String>())
        override fun observeFavoriteIds(profileId: String): Flow<Set<String>> = ids
        override suspend fun setFavorite(profileId: String, channelId: String, favorite: Boolean) = AppResult.Success(Unit)
    }
}
