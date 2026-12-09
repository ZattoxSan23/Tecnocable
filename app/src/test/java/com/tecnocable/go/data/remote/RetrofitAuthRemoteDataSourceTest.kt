package com.tecnocable.go.data.remote

import com.tecnocable.go.data.remote.auth.AuthRemoteException
import com.tecnocable.go.data.remote.auth.RetrofitAuthRemoteDataSource
import com.tecnocable.go.data.remote.auth.TecnocableGoAuthApi
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Test
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory
import okhttp3.MediaType.Companion.toMediaType

class RetrofitAuthRemoteDataSourceTest {
    private val server = MockWebServer()
    private val json = Json { ignoreUnknownKeys = true }

    @After
    fun closeServer() = server.close()

    @Test
    fun sendsLoginRequestAndParsesSession() = runTest {
        server.enqueue(
            MockResponse()
                .setResponseCode(200)
                .setBody("""{"access_token":"a","refresh_token":"r","expires_in_seconds":900,"customer":{"customer_ref":"c1","display_name":"Demo","service_status":"ACTIVE","plan":{"code":"FAMILY","name":"Familiar","max_concurrent_streams":3}},"profiles":[{"id":"p1","name":"Principal","type":"ADULT","avatar_url":null,"principal":true}]}""")
                .addHeader("Content-Type", "application/json"),
        )

        val result = dataSource().login("12345678", "secret")

        assertEquals("c1", result.customer.customerRef)
        assertEquals("/v1/auth/login", server.takeRequest().requestUrl?.encodedPath)
    }

    @Test
    fun parsesStableBackendErrorCode() = runTest {
        server.enqueue(
            MockResponse()
                .setResponseCode(401)
                .setBody("""{"error":{"code":"INVALID_CREDENTIALS","message":"DNI o contraseña incorrectos"}}""")
                .addHeader("Content-Type", "application/json"),
        )

        val error = runCatching { dataSource().login("12345678", "bad") }.exceptionOrNull()

        assertEquals("INVALID_CREDENTIALS", (error as AuthRemoteException).errorCode)
        assertEquals(401, error.statusCode)
    }

    private fun dataSource(): RetrofitAuthRemoteDataSource {
        val retrofit = Retrofit.Builder()
            .baseUrl(server.url("/"))
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
        return RetrofitAuthRemoteDataSource(retrofit.create(TecnocableGoAuthApi::class.java), json)
    }
}
