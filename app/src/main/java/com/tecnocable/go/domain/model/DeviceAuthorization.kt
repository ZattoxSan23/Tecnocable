package com.tecnocable.go.domain.model

data class DeviceAuthorization(
    val deviceCode: String,
    val userCode: String,
    val verificationUriComplete: String,
    val expiresInSeconds: Long,
    val intervalSeconds: Long,
)

sealed interface DeviceAuthorizationStatus {
    data object Pending : DeviceAuthorizationStatus
    data class Authorized(val session: Session) : DeviceAuthorizationStatus
    data object Expired : DeviceAuthorizationStatus
    data object Failed : DeviceAuthorizationStatus
}
