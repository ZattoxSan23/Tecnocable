package com.tecnocable.go.domain.repository

import com.tecnocable.go.domain.model.Profile
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class AudienceEvent(
    @SerialName("profile_id") val profileId: String,
    @SerialName("session_id") val sessionId: String,
    val sequence: Long,
    @SerialName("elapsed_realtime_ms") val elapsedRealtimeMs: Long,
    val state: String,
    val foreground: Boolean,
    val section: String? = null,
)

@Serializable data class OpportunityRequest(@SerialName("playback_id") val playbackId: String)
@Serializable data class Opportunity(
    val id: String,
    @SerialName("image_url") val imageUrl: String,
    @SerialName("alt_text") val altText: String = "",
    @SerialName("display_seconds") val displaySeconds: Int,
    @SerialName("height_fraction") val heightFraction: Float = .125f,
)
@Serializable data class OpportunityResponse(val item: Opportunity? = null, @SerialName("server_time") val serverTime: String)
@Serializable data class AuthorizationResponse(val item: Opportunity, @SerialName("server_time") val serverTime: String, @SerialName("start_before") val startBefore: String)
@Serializable data class ConfirmRequest(@SerialName("visible_ms") val visibleMs: Long, @SerialName("observed_at") val observedAt: String)

interface PlaybackSignalsRepository {
    suspend fun audience(event: AudienceEvent): Boolean
    suspend fun opportunity(profile: Profile, playbackId: String): Opportunity?
    suspend fun authorize(profile: Profile, id: String): AuthorizationResponse?
    suspend fun visible(profile: Profile, id: String): Boolean
    fun enqueueConfirm(profile: Profile, id: String, observedAt: String)
    fun enqueueFinish(profile: Profile, id: String)
    suspend fun flush(profile: Profile)
}
