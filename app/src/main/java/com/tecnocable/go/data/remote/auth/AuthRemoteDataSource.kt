package com.tecnocable.go.data.remote.auth

interface AuthRemoteDataSource {
    suspend fun login(dni: String, password: String): AuthSessionDto
    suspend fun beginDeviceAuthorization(deviceName: String): DeviceAuthorizationDto =
        throw UnsupportedOperationException("Device authorization is unavailable")
    suspend fun exchangeDeviceAuthorization(deviceCode: String): AuthSessionDto =
        throw UnsupportedOperationException("Device authorization is unavailable")
}

class AuthRemoteException(
    val statusCode: Int,
    val errorCode: String?,
) : RuntimeException("Tecnocable GO API rejected the authentication request")
