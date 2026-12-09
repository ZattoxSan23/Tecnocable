package com.tecnocable.go.data.remote.tv

import android.content.Context
import com.tecnocable.go.BuildConfig
import com.tecnocable.go.data.remote.auth.TokenStore
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.repository.AudienceEvent
import com.tecnocable.go.domain.repository.AuthorizationResponse
import com.tecnocable.go.domain.repository.ConfirmRequest
import com.tecnocable.go.domain.repository.Opportunity
import com.tecnocable.go.domain.repository.OpportunityRequest
import com.tecnocable.go.domain.repository.PlaybackSignalsRepository
import dagger.hilt.android.qualifiers.ApplicationContext
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull

@Serializable internal data class PendingAdAction(val accountId: String, val profileId: String, val id: String, val kind: String, val observedAt: String? = null, val rejectedStatus: Int? = null)
internal fun PendingAdAction.belongsTo(accountId: String, profileId: String) = this.accountId == accountId && this.profileId == profileId

@Singleton
class RemotePlaybackSignalsRepository @Inject constructor(
    private val api: PlaybackSignalsApi,
    private val tokens: TokenStore,
    private val json: Json,
    @ApplicationContext context: Context,
) : PlaybackSignalsRepository {
    private val queue = context.getSharedPreferences("pending_playback_ads", Context.MODE_PRIVATE)
    private val mutex = Mutex()
    private val durable = DurableAdQueue(
        { json.decodeFromString<List<PendingAdAction>>(queue.getString("actions", "[]") ?: "[]") },
        { check(queue.edit().putString("actions", json.encodeToString(it)).commit()) },
    )

    private suspend fun bearer(): String = "Bearer ${tokens.accessToken() ?: error("No active session")}" 

    override suspend fun audience(event: AudienceEvent): Boolean = safely(false) {
        api.audience(bearer(), event.profileId, event).isSuccessful
    }

    override suspend fun opportunity(profile: Profile, playbackId: String): Opportunity? = safely(null) {
        val response = api.opportunity(bearer(), profile.id, OpportunityRequest(playbackId))
        if (!response.isSuccessful) return@safely null
        response.body()?.item?.let { item ->
            val url = if (item.imageUrl.startsWith("/assets/")) BuildConfig.API_BASE_URL.toHttpUrl().resolve(item.imageUrl)
                else item.imageUrl.toHttpUrlOrNull()
            if (url == null) {
                enqueueFinish(profile, item.id)
                null
            } else item.copy(imageUrl = url.toString())
        }
    }

    override suspend fun authorize(profile: Profile, id: String): AuthorizationResponse? = safely(null) {
        val response = api.authorize(bearer(), profile.id, id)
        if (response.isSuccessful) response.body() else null
    }

    override suspend fun visible(profile: Profile, id: String): Boolean = safely(false) {
        api.visible(bearer(), profile.id, id).isSuccessful
    }

    // Persist synchronously before returning to the screen. Network flushing is separate,
    // so destroying a ViewModel cannot cancel the durable write.
    override fun enqueueConfirm(profile: Profile, id: String, observedAt: String) {
        durable.append(PendingAdAction(profile.userId, profile.id, id, "confirm", observedAt))
    }

    override fun enqueueFinish(profile: Profile, id: String) {
        durable.append(PendingAdAction(profile.userId, profile.id, id, "finish"))
    }

    override suspend fun flush(profile: Profile) = mutex.withLock {
        val blocked = mutableSetOf<String>()
        for (action in durable.batch(profile.userId, profile.id)) {
            if (action.id in blocked) continue
            val status = safely(0) {
                val response = if (action.kind == "confirm") api.confirm(bearer(), profile.id, action.id, ConfirmRequest(2_000L, requireNotNull(action.observedAt)))
                    else api.finish(bearer(), profile.id, action.id)
                response.code()
            }
            when {
                status in 200..299 -> durable.remove(action)
                status in setOf(400, 404, 410, 422) -> durable.reject(action, status)
                else -> blocked += action.id
            }
        }
    }

    private suspend fun <T> safely(fallback: T, block: suspend () -> T): T = try { block() }
        catch (error: CancellationException) { throw error }
        catch (_: Exception) { fallback }
}

/** Each operation reloads disk under one lock, including removals after an HTTP response. */
internal class DurableAdQueue(
    private val read: () -> List<PendingAdAction>,
    private val write: (List<PendingAdAction>) -> Unit,
) {
    @Synchronized fun append(action: PendingAdAction) {
        val pending = read()
        if (pending.any { it.accountId == action.accountId && it.profileId == action.profileId && it.id == action.id && it.kind == action.kind }) return
        write(pending + action)
    }
    @Synchronized fun batch(accountId: String, profileId: String): List<PendingAdAction> =
        read().filter { it.rejectedStatus == null && it.belongsTo(accountId, profileId) }.take(4)
    @Synchronized fun reject(action: PendingAdAction, status: Int) {
        val updated = read().map { if (it == action) it.copy(rejectedStatus = status) else it }
        // Retain the last 100 permanent failures for local diagnosis without blocking delivery.
        write(updated.filter { it.rejectedStatus == null } + updated.filter { it.rejectedStatus != null }.takeLast(100))
    }
    @Synchronized fun remove(action: PendingAdAction) { write(read().filterNot { it == action }) }
}
