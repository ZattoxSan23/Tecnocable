package com.tecnocable.go.data.remote.auth

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.domain.model.DeviceAuthorization
import com.tecnocable.go.domain.model.DeviceAuthorizationStatus
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.repository.DeviceAuthorizationRepository
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.CancellationException

class RemoteDeviceAuthorizationRepository @Inject constructor(
    private val remote: AuthRemoteDataSource,
    private val sessions: SessionStore,
    private val tokens: TokenStore,
) : DeviceAuthorizationRepository {
    override suspend fun begin(deviceName: String): AppResult<DeviceAuthorization> = try {
        val value = remote.beginDeviceAuthorization(deviceName)
        AppResult.Success(DeviceAuthorization(value.deviceCode, value.userCode, value.verificationUriComplete, value.expiresInSeconds, value.intervalSeconds))
    } catch (error: CancellationException) {
        throw error
    } catch (_: IOException) {
        AppResult.Failure(AppError.NetworkUnavailable)
    } catch (error: Throwable) {
        AppResult.Failure(AppError.Unknown(error))
    }

    override suspend fun exchange(deviceCode: String): DeviceAuthorizationStatus = try {
        val response = remote.exchangeDeviceAuthorization(deviceCode)
        val session = response.toSession() ?: return DeviceAuthorizationStatus.Failed
        tokens.save(response.accessToken, response.refreshToken, response.sessionId)
        sessions.saveSession(session)
        DeviceAuthorizationStatus.Authorized(session)
    } catch (error: CancellationException) {
        throw error
    } catch (error: AuthRemoteException) {
        when (error.errorCode) {
            "AUTHORIZATION_PENDING" -> DeviceAuthorizationStatus.Pending
            "AUTHORIZATION_EXPIRED", "AUTHORIZATION_CONSUMED" -> DeviceAuthorizationStatus.Expired
            else -> DeviceAuthorizationStatus.Failed
        }
    } catch (_: Throwable) {
        DeviceAuthorizationStatus.Failed
    }
}

internal fun AuthSessionDto.toSession(): Session? {
    val profile = profiles.firstOrNull { it.principal } ?: profiles.firstOrNull()
    return Session(
        user = User(
            id = customer.customerRef,
            displayName = customer.displayName,
            plan = Plan(customer.plan.code, customer.plan.name, customer.plan.maxConcurrentStreams),
        ),
        activeProfileId = profile?.id.orEmpty(),
    )
}
