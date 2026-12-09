package com.tecnocable.go.data.remote.auth

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class LoginRequestDto(val dni: String, val password: String)

@Serializable
data class DeviceAuthorizationRequestDto(
    @SerialName("device_name") val deviceName: String,
    val platform: String,
)

@Serializable
data class DeviceAuthorizationDto(
    @SerialName("device_code") val deviceCode: String,
    @SerialName("user_code") val userCode: String,
    @SerialName("verification_uri_complete") val verificationUriComplete: String,
    @SerialName("expires_in_seconds") val expiresInSeconds: Long,
    @SerialName("interval_seconds") val intervalSeconds: Long,
)

@Serializable
data class DeviceTokenRequestDto(@SerialName("device_code") val deviceCode: String)

@Serializable
data class AuthSessionDto(
    @SerialName("access_token") val accessToken: String,
    @SerialName("refresh_token") val refreshToken: String,
    @SerialName("session_id") val sessionId: String = "",
    @SerialName("expires_in_seconds") val expiresInSeconds: Long,
    val customer: CustomerDto,
    val profiles: List<ProfileDto>,
)

@Serializable
data class CustomerDto(
    @SerialName("customer_ref") val customerRef: String,
    @SerialName("display_name") val displayName: String,
    @SerialName("service_status") val serviceStatus: String,
    val plan: PlanDto,
)

@Serializable
data class PlanDto(
    val code: String,
    val name: String,
    @SerialName("max_concurrent_streams") val maxConcurrentStreams: Int,
)

@Serializable
data class ProfileDto(
    val id: String,
    val name: String,
    val type: String,
    @SerialName("avatar_key") val avatarKey: String? = null,
    val principal: Boolean = false,
    @SerialName("maturity_level") val maturityLevel: Int? = null,
    @SerialName("has_profile_pin") val hasProfilePin: Boolean = false,
    @SerialName("adult_pin_configured") val adultPinConfigured: Boolean = false,
)

@Serializable
data class ApiErrorEnvelope(val error: ApiErrorDto)

@Serializable
data class ApiErrorDto(val code: String, val message: String)
