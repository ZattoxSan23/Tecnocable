package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.data.remote.auth.TokenStore
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import okhttp3.OkHttpClient
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.Assert.assertEquals
import org.junit.Test

class RemoteCatalogUpdatesRepositoryTest {
    @Test
    fun `temporary catalog stream failure reconnects instead of terminating collector`() = runBlocking {
        val server = MockWebServer()
        server.enqueue(MockResponse().setResponseCode(503))
        server.enqueue(
            MockResponse()
                .addHeader("Content-Type", "text/event-stream")
                .setBody("event: catalog\ndata: changed\n\n"),
        )
        server.start()
        try {
            val repository = RemoteCatalogUpdatesRepository(
                OkHttpClient(),
                FakeTokenStore("customer-token"),
                server.url("/").toString(),
            )

            withTimeout(4_000) { repository.observeChanges().first() }

            assertEquals("/v1/catalog/events", server.takeRequest().requestUrl?.encodedPath)
            assertEquals("/v1/catalog/events", server.takeRequest().requestUrl?.encodedPath)
        } finally {
            server.close()
        }
    }

    @Test
    fun `authorized catalog event is emitted without exposing catalog data`() = runBlocking {
        val server = MockWebServer()
        server.enqueue(
            MockResponse()
                .addHeader("Content-Type", "text/event-stream")
                .setBody("retry: 3000\n\nevent: catalog\ndata: changed\n\n"),
        )
        server.start()
        try {
            val repository = RemoteCatalogUpdatesRepository(
                OkHttpClient(),
                FakeTokenStore("customer-token"),
                server.url("/").toString(),
            )

            withTimeout(5_000) { repository.observeChanges().first() }

            val request = server.takeRequest()
            assertEquals("/v1/catalog/events", request.requestUrl?.encodedPath)
            assertEquals("Bearer customer-token", request.getHeader("Authorization"))
        } finally {
            server.close()
        }
    }

    private class FakeTokenStore(private val token: String?) : TokenStore {
        override suspend fun save(accessToken: String, refreshToken: String) = Unit
        override suspend fun accessToken(): String? = token
        override suspend fun refreshToken(): String? = null
        override suspend fun clear() = Unit
    }
}
