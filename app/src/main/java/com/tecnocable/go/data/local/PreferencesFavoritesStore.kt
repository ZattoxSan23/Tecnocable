package com.tecnocable.go.data.local

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.core.stringSetPreferencesKey
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.map

class PreferencesFavoritesStore @Inject constructor(
    private val dataStore: DataStore<Preferences>,
) : FavoritesStore {
    override fun observeFavoriteIds(profileId: String): Flow<Set<String>> =
        dataStore.data
            .catch { error ->
                if (error is IOException) emit(emptyPreferences()) else throw error
            }
            .map { preferences -> preferences[favoriteIdsKey(profileId)].orEmpty() }

    override suspend fun setFavorite(profileId: String, channelId: String, favorite: Boolean) {
        dataStore.edit { preferences ->
            val ids = preferences[favoriteIdsKey(profileId)].orEmpty().toMutableSet()
            if (favorite) ids += channelId else ids -= channelId
            preferences[favoriteIdsKey(profileId)] = ids
        }
    }

    private fun favoriteIdsKey(profileId: String) = stringSetPreferencesKey("favorite_channel_ids_$profileId")
}
