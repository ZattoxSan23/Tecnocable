package com.tecnocable.go.domain.repository

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class TrailerEvent(
    @SerialName("session_id") val sessionId: String,
    @SerialName("content_type") val contentType: String,
    @SerialName("content_id") val contentId: String,
    val kind: String,
    @SerialName("error_code") val errorCode: String? = null,
)
fun interface TrailerTelemetry {
    fun enqueue(profileId: String, event: TrailerEvent)
}
