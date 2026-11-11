package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import kotlinx.coroutines.flow.Flow

interface FavoritesRepository {
    fun observeFavoriteIds(profileId: String): Flow<Set<String>>

    suspend fun setFavorite(profileId: String, contentId: String, favorite: Boolean): AppResult<Unit>
}
