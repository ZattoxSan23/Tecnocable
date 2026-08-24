package com.tecnocable.go.data.local

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.core.intPreferencesKey
import androidx.datastore.preferences.core.stringPreferencesKey
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.map

class PreferencesSessionStore @Inject constructor(
    private val dataStore: DataStore<Preferences>,
) : SessionStore {
    override fun observeSession(): Flow<Session?> = dataStore.data
        .catch { error ->
            if (error is IOException) emit(emptyPreferences()) else throw error
        }
        .map(::sessionFrom)

    override suspend fun saveSession(session: Session) {
        dataStore.edit { preferences ->
            preferences[USER_ID] = session.user.id
            preferences[DISPLAY_NAME] = session.user.displayName
            preferences[PLAN_ID] = session.user.plan.id
            preferences[PLAN_NAME] = session.user.plan.name
            preferences[PLAN_MAX_STREAMS] = session.user.plan.maxConcurrentStreams
            preferences[ACTIVE_PROFILE_ID] = session.activeProfileId
        }
    }

    override suspend fun clearSession() {
        dataStore.edit { preferences ->
            preferences.remove(USER_ID)
            preferences.remove(DISPLAY_NAME)
            preferences.remove(PLAN_ID)
            preferences.remove(PLAN_NAME)
            preferences.remove(PLAN_MAX_STREAMS)
            preferences.remove(ACTIVE_PROFILE_ID)
        }
    }

    override suspend fun setActiveProfileId(profileId: String) {
        dataStore.edit { preferences ->
            if (preferences[USER_ID] != null) preferences[ACTIVE_PROFILE_ID] = profileId
        }
    }

    private fun sessionFrom(preferences: Preferences): Session? {
        val userId = preferences[USER_ID] ?: return null
        val displayName = preferences[DISPLAY_NAME] ?: return null
        val planId = preferences[PLAN_ID] ?: return null
        val planName = preferences[PLAN_NAME] ?: return null
        val maxStreams = preferences[PLAN_MAX_STREAMS] ?: return null
        val activeProfileId = preferences[ACTIVE_PROFILE_ID] ?: return null
        return Session(
            user = User(userId, displayName, Plan(planId, planName, maxStreams)),
            activeProfileId = activeProfileId,
        )
    }

    private companion object {
        val USER_ID = stringPreferencesKey("session_user_id")
        val DISPLAY_NAME = stringPreferencesKey("session_display_name")
        val PLAN_ID = stringPreferencesKey("session_plan_id")
        val PLAN_NAME = stringPreferencesKey("session_plan_name")
        val PLAN_MAX_STREAMS = intPreferencesKey("session_plan_max_streams")
        val ACTIVE_PROFILE_ID = stringPreferencesKey("session_active_profile_id")
    }
}
