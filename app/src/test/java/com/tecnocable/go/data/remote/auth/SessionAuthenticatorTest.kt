package com.tecnocable.go.data.remote.auth

import kotlinx.serialization.json.Json
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.Assert.*
import org.junit.Test

class SessionAuthenticatorTest {
    private class Tokens : TokenStore {
        var access: String? = "expired"
        var refresh: String? = "refresh-old"
        override suspend fun accessToken() = access
        override suspend fun refreshToken() = refresh
        override suspend fun save(accessToken: String, refreshToken: String) { access = accessToken; refresh = refreshToken }
        override suspend fun clear() { access = null; refresh = null }
    }
    @Test fun expiredSessionRefreshesOnceAndRetriesWithoutOldProfileProof() {
        MockWebServer().use { server ->
            server.enqueue(MockResponse().setResponseCode(401))
            server.enqueue(MockResponse().setBody("""{"access_token":"fresh","refresh_token":"refresh-new","expires_in_seconds":900}"""))
            server.enqueue(MockResponse().setBody("ok"))
            server.start()
            val tokens = Tokens()
            val client = OkHttpClient.Builder().authenticator(SessionAuthenticator(tokens, Json, server.url("/"))).build()
            client.newCall(Request.Builder().url(server.url("/v1/profiles")).header("Authorization","Bearer expired").header("X-Profile-Unlock","old-proof").build()).execute().use { assertEquals(200,it.code) }
            server.takeRequest()
            assertEquals("/v1/auth/refresh",server.takeRequest().path)
            val retry = server.takeRequest()
            assertEquals("Bearer fresh",retry.getHeader("Authorization"))
            assertNull(retry.getHeader("X-Profile-Unlock"))
            assertEquals("refresh-new",tokens.refresh)
        }
    }
    @Test fun invalidRefreshDoesNotLoopOrDiscardPendingSessionOnNetworkFailure() {
        MockWebServer().use { server ->
            server.enqueue(MockResponse().setResponseCode(401))
            server.enqueue(MockResponse().setResponseCode(503))
            server.start()
            val tokens = Tokens()
            val client = OkHttpClient.Builder().authenticator(SessionAuthenticator(tokens, Json, server.url("/"))).build()
            assertThrows(java.io.IOException::class.java) {
                client.newCall(Request.Builder().url(server.url("/v1/profiles")).header("Authorization","Bearer expired").build()).execute().close()
            }
            assertEquals(2,server.requestCount)
            assertEquals("refresh-old",tokens.refresh)
        }
    }
}
