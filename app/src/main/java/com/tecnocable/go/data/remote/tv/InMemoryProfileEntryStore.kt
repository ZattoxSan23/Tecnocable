package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.data.remote.auth.AndroidKeystoreTokenStore
import java.time.Instant
import javax.inject.Singleton
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class ProfileUnlockDto(
    val token: String,
    @SerialName("expires_at") val expiresAt: String,
    @SerialName("session_id") val sessionId: String = "",
)

@Serializable
data class ProfilePinRequestDto(val pin: String)

@Serializable
data class RemoveProfilePinDto(@SerialName("current_pin") val currentPin: String)

@Serializable
data class ProfileManagementLoginDto(val dni: String, val password: String)

@Singleton
class InMemoryProfileEntryStore {
    private var secureStore: AndroidKeystoreTokenStore? = null
    private val entries = mutableMapOf<String, ProfileUnlockDto>()

    fun attachSecureStore(store: AndroidKeystoreTokenStore) {
        secureStore = store
    }

    @Synchronized fun save(profileId: String, value: ProfileUnlockDto) {
        val store = secureStore
        if (store == null) entries[profileId] = value
        else {
            val sessionId = value.sessionId.ifBlank { store.sessionId().orEmpty() }
            store.saveProfileUnlock(profileId, sessionId, value.token)
        }
    }

    @Synchronized fun tokenFor(profileId: String): String? {
        val store = secureStore
        if (store != null) return store.sessionId()?.let { store.profileUnlock(profileId, it) }
        return entries[profileId]?.takeIf(::notExpired)?.token
    }

    @Synchronized fun tokenFor(profileId: String, sessionId: String): String? {
        val store = secureStore
        if (store != null) return store.profileUnlock(profileId, sessionId)
        return entries[profileId]?.takeIf { notExpired(it) && (it.sessionId.isBlank() || it.sessionId == sessionId) }?.token
    }

    @Synchronized fun clear(profileId: String) {
        secureStore?.clearProfileUnlock(profileId) ?: entries.remove(profileId)
    }

    @Synchronized fun hasLiveProof(): Boolean = secureStore?.hasProfileUnlock()
        ?: entries.values.any(::notExpired)

    @Synchronized fun clearAll() {
        if (secureStore != null) secureStore?.clearProfileUnlocks() else entries.clear()
    }

    private fun notExpired(value: ProfileUnlockDto): Boolean =
        runCatching { Instant.parse(value.expiresAt).isAfter(Instant.now()) }.getOrDefault(false)
}
