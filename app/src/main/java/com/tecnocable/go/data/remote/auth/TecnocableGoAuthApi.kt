package com.tecnocable.go.data.remote.auth

import kotlinx.serialization.json.Json
import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.POST

interface TecnocableGoAuthApi {
    @POST("v1/auth/login")
    suspend fun login(@Body request: LoginRequestDto): Response<AuthSessionDto>

    @POST("v1/auth/device/authorizations")
    suspend fun beginDeviceAuthorization(@Body request: DeviceAuthorizationRequestDto): Response<DeviceAuthorizationDto>

    @POST("v1/auth/device/token")
    suspend fun exchangeDeviceAuthorization(@Body request: DeviceTokenRequestDto): Response<AuthSessionDto>
}

class RetrofitAuthRemoteDataSource(
    private val api: TecnocableGoAuthApi,
    private val json: Json,
) : AuthRemoteDataSource {
    override suspend fun login(dni: String, password: String): AuthSessionDto {
        val response = api.login(LoginRequestDto(dni, password))
        response.body()?.takeIf { response.isSuccessful }?.let { return it }
        val code = response.errorBody()?.string()?.let { body ->
            runCatching { json.decodeFromString<ApiErrorEnvelope>(body).error.code }.getOrNull()
        }
        throw AuthRemoteException(response.code(), code)
    }

    override suspend fun beginDeviceAuthorization(deviceName: String): DeviceAuthorizationDto =
        api.beginDeviceAuthorization(DeviceAuthorizationRequestDto(deviceName, "ANDROID_TV")).requireBody()

    override suspend fun exchangeDeviceAuthorization(deviceCode: String): AuthSessionDto =
        api.exchangeDeviceAuthorization(DeviceTokenRequestDto(deviceCode)).requireBody()

    private fun <T> Response<T>.requireBody(): T {
        body()?.takeIf { isSuccessful }?.let { return it }
        val code = errorBody()?.string()?.let { body ->
            runCatching { json.decodeFromString<ApiErrorEnvelope>(body).error.code }.getOrNull()
        }
        throw AuthRemoteException(this.code(), code)
    }
}
