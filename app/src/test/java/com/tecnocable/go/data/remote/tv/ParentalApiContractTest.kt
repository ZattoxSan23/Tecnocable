package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.data.remote.auth.TokenStore
import com.tecnocable.go.domain.model.ParentalGrant
import java.time.Instant
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory

class ParentalApiContractTest {
    private val server = MockWebServer()
    private val json = Json { ignoreUnknownKeys = true; explicitNulls = false }
    private var now = Instant.parse("2026-09-20T12:00:00Z")
    private val grants = InMemoryParentalGrantStore { now }

    @After fun closeServer() = server.close()

    @Test fun readsSettingsAndTemplatesFromTheirTypedEndpoints() = runTest {
        val remote = dataSource()
        server.enqueue(MockResponse().setBody("""{"pin_configured":true,"adult_content_enabled":false,"lock_adult_profile":true}"""))
        assertEquals(ParentalSettingsDto(true, false, true), remote.parentalSettings())
        assertEquals("/v1/parental/settings", server.takeRequest().path)

        server.enqueue(MockResponse().setBody("""{"items":[{"id":"kids-id","slug":"kids","name":"Infantil","profile_type":"KIDS","maturity_level":7,"avatar_key":"cyan","display_order":2}]}"""))
        assertEquals(listOf(ProfileTemplateDto("kids-id", "kids", "Infantil", "KIDS", 7, "cyan", 2)), remote.profileTemplates())
        assertEquals("/v1/profile-templates", server.takeRequest().path)
    }

    @Test fun settingsUsesDynamicGrantHeaderAndOnlyMutableFlags() = runTest {
        server.enqueue(MockResponse().setResponseCode(204))
        dataSource().updateParentalSettings("opaque-grant", UpdateParentalSettingsDto(true, false))
        val request = server.takeRequest()
        assertEquals("PUT", request.method)
        assertEquals("/v1/parental/settings", request.path)
        assertEquals("Bearer access-token", request.getHeader("Authorization"))
        assertEquals("opaque-grant", request.getHeader("X-Parental-Grant"))
        assertEquals(json.parseToJsonElement("""{"adult_content_enabled":true,"lock_adult_profile":false}"""), json.parseToJsonElement(request.body.readUtf8()))
    }

    @Test fun templateCreationHasNoMutableOverridesOnTheWire() = runTest {
        server.enqueue(MockResponse().setBody("""{"id":"kids","name":"Mia","type":"KIDS","avatar_url":null,"principal":false,"maturity_level":7}"""))
        dataSource().createProfile(null, CreateProfileDto(name = "Mia", templateId = "kids-id"))
        val request = server.takeRequest()
        assertNull(request.getHeader("X-Parental-Grant"))
        assertEquals(json.parseToJsonElement("""{"name":"Mia","template_id":"kids-id"}"""), json.parseToJsonElement(request.body.readUtf8()))
    }

    @Test fun catalogReadsUseTheCurrentGrantAndStopSendingItAfterExpiryOrClear() = runTest {
        val remote = dataSource()
        val reads: List<suspend () -> Any> = listOf(
            { remote.channels("adult") }, { remote.categories("adult") }, { remote.movies("adult") },
            { remote.series("adult") }, { remote.seriesDetail("adult", "series-id") },
            { remote.similarSeries("adult", "series-id") }, { remote.episode("adult", "episode-id") },
            { remote.nextEpisode("adult", "episode-id") }, { remote.topMovies("adult", 10) },
        )
        for (read in reads) {
            grants.save(ParentalGrant("opaque-grant", now.plusSeconds(60)))
            server.enqueue(MockResponse().setResponseCode(403).setBody("""{"error":{"code":"PARENTAL_AUTHORIZATION_REQUIRED","message":"Required"}}"""))
            assertEquals("PARENTAL_AUTHORIZATION_REQUIRED", (runCatching { read() }.exceptionOrNull() as RemoteApiException).errorCode)
            val request = server.takeRequest()
            assertEquals("opaque-grant", request.getHeader("X-Parental-Grant"))
            assertEquals("adult", request.getHeader("X-Profile-ID"))
        }
        now = now.plusSeconds(60)
        server.enqueue(MockResponse().setBody("""{"items":[]}"""))
        remote.movies("adult")
        assertNull(server.takeRequest().getHeader("X-Parental-Grant"))
        grants.save(ParentalGrant("another-grant", now.plusSeconds(60)))
        grants.clear()
        server.enqueue(MockResponse().setBody("""{"items":[]}"""))
        remote.movies("kids")
        assertNull(server.takeRequest().getHeader("X-Parental-Grant"))
    }

    private fun dataSource(): RetrofitTvRemoteDataSource {
        val tokens = object : TokenStore {
            override suspend fun accessToken() = "access-token"
            override suspend fun refreshToken(): String? = null
            override suspend fun save(accessToken: String, refreshToken: String) = Unit
            override suspend fun clear() = Unit
        }
        val api = Retrofit.Builder().baseUrl(server.url("/"))
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build().create(TecnocableGoTvApi::class.java)
        return RetrofitTvRemoteDataSource(api, tokens, json, grants)
    }
}
