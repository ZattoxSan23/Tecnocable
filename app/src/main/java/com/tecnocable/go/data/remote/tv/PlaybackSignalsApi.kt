package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.domain.repository.AudienceEvent
import com.tecnocable.go.domain.repository.AuthorizationResponse
import com.tecnocable.go.domain.repository.ConfirmRequest
import com.tecnocable.go.domain.repository.OpportunityRequest
import com.tecnocable.go.domain.repository.OpportunityResponse
import kotlinx.serialization.Serializable
import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.Header
import retrofit2.http.POST
import retrofit2.http.Path

@Serializable data class EmptyAdBody(val unused: String? = null)
@Serializable data class AudienceAck(val accepted: Boolean = false)

interface PlaybackSignalsApi {
    @POST("v1/trailers/events") suspend fun trailer(@Header("Authorization") bearer: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") grant: String?, @Body event: com.tecnocable.go.domain.repository.TrailerEvent): Response<Unit>
    @POST("v1/audience/events") suspend fun audience(@Header("Authorization") bearer: String, @Header("X-Profile-ID") profileId: String, @Body event: AudienceEvent): Response<AudienceAck>
    @POST("v1/ads/opportunities") suspend fun opportunity(@Header("Authorization") bearer: String, @Header("X-Profile-ID") profileId: String, @Body request: OpportunityRequest): Response<OpportunityResponse>
    @POST("v1/ads/opportunities/{id}/authorize") suspend fun authorize(@Header("Authorization") bearer: String, @Header("X-Profile-ID") profileId: String, @Path("id") id: String, @Body body: EmptyAdBody = EmptyAdBody()): Response<AuthorizationResponse>
    @POST("v1/ads/opportunities/{id}/visible") suspend fun visible(@Header("Authorization") bearer: String, @Header("X-Profile-ID") profileId: String, @Path("id") id: String, @Body body: EmptyAdBody = EmptyAdBody()): Response<Unit>
    @POST("v1/ads/opportunities/{id}/confirm") suspend fun confirm(@Header("Authorization") bearer: String, @Header("X-Profile-ID") profileId: String, @Path("id") id: String, @Body request: ConfirmRequest): Response<Unit>
    @POST("v1/ads/opportunities/{id}/finish") suspend fun finish(@Header("Authorization") bearer: String, @Header("X-Profile-ID") profileId: String, @Path("id") id: String, @Body body: EmptyAdBody = EmptyAdBody()): Response<Unit>
}
