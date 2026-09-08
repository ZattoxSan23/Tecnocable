package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.DeviceAuthorization
import com.tecnocable.go.domain.model.DeviceAuthorizationStatus

interface DeviceAuthorizationRepository {
    suspend fun begin(deviceName: String): AppResult<DeviceAuthorization>
    suspend fun exchange(deviceCode: String): DeviceAuthorizationStatus
}
