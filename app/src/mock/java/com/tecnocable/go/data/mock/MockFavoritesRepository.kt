package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.FavoritesStore
import com.tecnocable.go.domain.repository.FavoritesRepository
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.flow.Flow

class MockFavoritesRepository @Inject constructor(
    private val favoritesStore: FavoritesStore,
) : FavoritesRepository {
    override fun observeFavoriteIds(profileId: String): Flow<Set<String>> = favoritesStore.observeFavoriteIds(profileId)

    override suspend fun setFavorite(profileId: String, contentId: String, favorite: Boolean): AppResult<Unit> {
        return try {
            favoritesStore.setFavorite(profileId, contentId, favorite)
            AppResult.Success(Unit)
        } catch (error: IOException) {
            AppResult.Failure(AppError.Unknown(error))
        }
    }
}
