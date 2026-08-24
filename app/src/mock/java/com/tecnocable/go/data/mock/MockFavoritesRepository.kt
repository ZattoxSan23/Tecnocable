package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.FavoritesStore
import com.tecnocable.go.domain.repository.FavoritesRepository
import javax.inject.Inject
import kotlinx.coroutines.flow.Flow

class MockFavoritesRepository @Inject constructor(
    private val favoritesStore: FavoritesStore,
) : FavoritesRepository {
    override fun observeFavoriteIds(profileId: String): Flow<Set<String>> = favoritesStore.observeFavoriteIds(profileId)

    override suspend fun setFavorite(profileId: String, channelId: String, favorite: Boolean): AppResult<Unit> {
        favoritesStore.setFavorite(profileId, channelId, favorite)
        return AppResult.Success(Unit)
    }
}
