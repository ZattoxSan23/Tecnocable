package com.tecnocable.go.data.remote.auth

import com.tecnocable.go.data.local.SessionStore
import java.io.IOException
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import okhttp3.Authenticator
import okhttp3.HttpUrl
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import okhttp3.Route

/** Serializes refreshes per installation and never sends a refresh token to a media host. */
class SessionAuthenticator(
    private val tokens: TokenStore,
    private val json: Json,
    private val base: HttpUrl,
    private val sessions: SessionStore? = null,
) : Authenticator {
    private val transport = OkHttpClient.Builder().callTimeout(10, TimeUnit.SECONDS)
        .followRedirects(false).followSslRedirects(false).build()
    private var previousAccess: String? = null
    private var refreshedAccess: String? = null
    private var previousSessionId: String? = null
    private var refreshedSessionId: String? = null

    @Synchronized override fun authenticate(route: Route?, response: Response): Request? {
        val request = response.request
        if (response.priorResponse != null || request.url.host != base.host || request.url.port != base.port ||
            request.url.scheme != base.scheme || request.url.encodedPath.startsWith("/v1/auth/")) return null
        val sent = request.header("Authorization")?.removePrefix("Bearer ") ?: return null
        return try { runBlocking {
            val current = tokens.accessToken() ?: return@runBlocking null
            val sentSessionId = tokens.sessionId()
            var preserveEntryProof = false
            val access = if (current != sent) {
                // Another request may already have rotated this exact session. Never replay
                // a stale request using credentials from an unrelated login/account change.
                if (previousAccess != sent || refreshedAccess != current) return@runBlocking null
                preserveEntryProof = previousSessionId != null && previousSessionId == refreshedSessionId &&
                    refreshedSessionId == tokens.sessionId()
                current
            } else {
                val refresh = tokens.refreshToken() ?: run {
                    tokens.clear()
                    runCatching { sessions?.clearSession() }
                    return@runBlocking null
                }
                val body = json.encodeToString(RefreshBody(refresh)).toRequestBody("application/json".toMediaType())
                val renewal = Request.Builder().url(requireNotNull(base.resolve("v1/auth/refresh"))).post(body).build()
                val result = transport.newCall(renewal).execute().use {
                    if (!it.isSuccessful) {
                        if (it.code == 401 || it.code == 403) {
                            tokens.clear()
                            runCatching { sessions?.clearSession() }
                            return@runBlocking null
                        }
                        throw IOException("Session refresh temporarily unavailable (${it.code})")
                    }
                    try {
                        json.decodeFromString<RefreshedTokens>(it.body.string())
                    } catch (error: Exception) {
                        throw IOException("Invalid session refresh response", error)
                    }
                }
                if (tokens.accessToken() != sent) return@runBlocking null
                if (result.accessToken.isBlank() || result.refreshToken.isBlank()) {
                    throw IOException("Incomplete session refresh response")
                }
                try {
                    tokens.save(result.accessToken, result.refreshToken, result.sessionId.takeIf(String::isNotBlank))
                } catch (error: Exception) {
                    throw IOException("Could not persist refreshed session", error)
                }
                previousAccess = sent
                refreshedAccess = result.accessToken
                previousSessionId = sentSessionId
                refreshedSessionId = result.sessionId.takeIf(String::isNotBlank)
                preserveEntryProof = sentSessionId != null && sentSessionId == result.sessionId
                result.accessToken
            }
            val retry = request.newBuilder().header("Authorization", "Bearer $access")
                .removeHeader("X-Parental-Grant")
                .removeHeader("X-Profile-Management")
            if (!preserveEntryProof) retry.removeHeader("X-Profile-Unlock")
            retry.build()
        } } catch (error: IOException) {
            throw error
        } catch (_: Exception) {
            null
        }
    }
}
@Serializable private data class RefreshBody(@SerialName("refresh_token") val refreshToken: String)
@Serializable private data class RefreshedTokens(
    @SerialName("access_token") val accessToken: String,
    @SerialName("refresh_token") val refreshToken: String,
    @SerialName("session_id") val sessionId: String = "",
    @SerialName("expires_in_seconds") val expiresInSeconds: Long,
)
