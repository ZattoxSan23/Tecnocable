package com.tecnocable.go.data.remote

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.auth.TokenStore
import com.tecnocable.go.data.remote.tv.InMemoryParentalGrantStore
import com.tecnocable.go.data.remote.tv.RemoteMovieRepository
import com.tecnocable.go.data.remote.tv.RemoteSeriesRepository
import com.tecnocable.go.data.remote.tv.RetrofitTvRemoteDataSource
import com.tecnocable.go.data.remote.tv.TecnocableGoTvApi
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

class RemoteCatalogSearchTest {
    private val server = MockWebServer()
    private val json = Json { ignoreUnknownKeys = true }

    @After fun closeServer() = server.close()

    @Test fun movieSearchSendsProfileAndFiltersAndMapsCursor() = runTest {
        server.enqueue(MockResponse().setBody("""{"items":[{"id":"m1","title":"Spider-Man","age_rating":"13+"}],"next_cursor":"opaque-movie"}""").addHeader("Content-Type", "application/json"))

        val result = RemoteMovieRepository(remote()).searchMovies("profile-a", "spider", "Acción", "previous", 12) as AppResult.Success
        val request = server.takeRequest()

        assertEquals("/v1/movies?q=spider&genre=Acci%C3%B3n&limit=12&cursor=previous", request.path)
        assertEquals("profile-a", request.getHeader("X-Profile-ID"))
        assertEquals("Bearer access", request.getHeader("Authorization"))
        assertEquals("m1", result.value.items.single().id)
        assertEquals("opaque-movie", result.value.nextCursor)
    }

    @Test fun seriesSearchMapsMissingCursorToNoNextPage() = runTest {
        server.enqueue(MockResponse().setBody("""{"items":[{"id":"s1","title":"Merlina"}]}""").addHeader("Content-Type", "application/json"))

        val result = RemoteSeriesRepository(remote()).searchSeries("profile-b", "merlina", null, null, 24) as AppResult.Success
        val request = server.takeRequest()

        assertEquals("/v1/series?q=merlina&limit=24", request.path)
        assertEquals("profile-b", request.getHeader("X-Profile-ID"))
        assertEquals("s1", result.value.items.single().id)
        assertNull(result.value.nextCursor)
    }

    @Test fun movieDetailLoadsByIdEvenWhenHomeListDoesNotContainIt() = runTest {
        server.enqueue(MockResponse().setBody("""{"id":"m-outside-home","title":"Fuera de Inicio","age_rating":"13+"}""").addHeader("Content-Type", "application/json"))

        val result = RemoteMovieRepository(remote()).getMovie("profile-a", "m-outside-home") as AppResult.Success
        val request = server.takeRequest()

        assertEquals("/v1/movies/m-outside-home", request.path)
        assertEquals("profile-a", request.getHeader("X-Profile-ID"))
        assertEquals("m-outside-home", result.value.id)
        assertEquals(1, server.requestCount)
    }

    private fun remote(): RetrofitTvRemoteDataSource {
        val api = Retrofit.Builder().baseUrl(server.url("/"))
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build().create(TecnocableGoTvApi::class.java)
        val tokens = object : TokenStore {
            override suspend fun save(accessToken: String, refreshToken: String) = Unit
            override suspend fun accessToken() = "access"
            override suspend fun refreshToken(): String? = null
            override suspend fun clear() = Unit
        }
        return RetrofitTvRemoteDataSource(api, tokens, json, InMemoryParentalGrantStore())
    }
}
