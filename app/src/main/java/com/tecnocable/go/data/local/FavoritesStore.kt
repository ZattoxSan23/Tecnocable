package com.tecnocable.go.data.local

import kotlinx.coroutines.flow.Flow

interface FavoritesStore {
    fun observeFavoriteIds(profileId: String): Flow<Set<String>>

    suspend fun setFavorite(profileId: String, channelId: String, favorite: Boolean)
}
