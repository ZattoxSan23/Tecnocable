package com.tecnocable.go.data.remote

import com.tecnocable.go.data.remote.tv.PlaybackSignalsApi
import com.tecnocable.go.domain.repository.TrailerEvent
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Test

class TrailerEventContractTest {
    @Test fun trailerUsesSeparateEndpointWithAuthenticatedProfileAndNoWatchTime() = runTest {
        MockWebServer().use { server ->
            server.enqueue(MockResponse().setResponseCode(204))
            val api = Retrofit.Builder().baseUrl(server.url("/"))
                .addConverterFactory(Json { explicitNulls = false }.asConverterFactory("application/json".toMediaType()))
                .build().create(PlaybackSignalsApi::class.java)
            api.trailer("Bearer access", "profile", "parental-proof", TrailerEvent("session", "MOVIE", "parent", "ERROR", "EXIT"))
            val request = server.takeRequest()
            assertEquals("/v1/trailers/events", request.path)
            assertEquals("Bearer access", request.getHeader("Authorization"))
            assertEquals("profile", request.getHeader("X-Profile-ID"))
            assertEquals("parental-proof", request.getHeader("X-Parental-Grant"))
            val body = request.body.readUtf8()
            assertEquals("{\"session_id\":\"session\",\"content_type\":\"MOVIE\",\"content_id\":\"parent\",\"kind\":\"ERROR\",\"error_code\":\"EXIT\"}", body)
            assertFalse(body.contains("watched"))
            assertFalse(body.contains("url"))
        }
    }
}
