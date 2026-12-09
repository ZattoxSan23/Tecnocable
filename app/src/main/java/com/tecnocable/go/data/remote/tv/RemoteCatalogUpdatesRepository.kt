package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.BuildConfig
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.data.remote.auth.TokenStore
import com.tecnocable.go.domain.repository.CatalogUpdatesRepository
import java.io.IOException
import java.util.concurrent.TimeUnit
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow
import kotlinx.coroutines.flow.emitAll
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.channels.awaitClose
import okhttp3.Call
import okhttp3.Callback
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.HttpUrl.Companion.toHttpUrl

@Singleton
class RemoteCatalogUpdatesRepository internal constructor(
    client: OkHttpClient,
    private val tokens: TokenStore,
    baseUrl: String,
) : CatalogUpdatesRepository {
    @Inject constructor(client: OkHttpClient, tokens: TokenStore) : this(client, tokens, BuildConfig.API_BASE_URL)

    private val streamingClient = client.newBuilder().readTimeout(0, TimeUnit.MILLISECONDS).build()
    private val eventsUrl = baseUrl.toHttpUrl().resolve("v1/catalog/events")
        ?: error("Invalid catalog events URL")

    override fun observeChanges(): Flow<Unit> = flow {
        var reconnectAttempt = 0
        while (currentCoroutineContext().isActive) {
            val token = tokens.accessToken()
            if (token.isNullOrBlank()) {
                delay(2000)
                continue
            }
            try {
                emitAll(connectOnce(token))
                reconnectAttempt = 0
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (_: RemoteApiException) {
                // Catalog invalidations are opportunistic. A failed SSE connection
                // must never terminate a screen (or active playback).
                reconnectAttempt++
            } catch (_: IOException) {
                reconnectAttempt++
            }
            delay((1_000L shl reconnectAttempt.coerceAtMost(4)).coerceAtMost(30_000L))
        }
    }

    private fun connectOnce(token: String): Flow<Unit> = callbackFlow {
        val request = Request.Builder()
            .url(eventsUrl)
            .header("Authorization", "Bearer $token")
            .header("Accept", "text/event-stream")
            .build()
        val call = streamingClient.newCall(request)
        val producer = this
        call.enqueue(object : Callback {
            override fun onFailure(call: Call, e: IOException) {
                if (!call.isCanceled()) producer.close(e)
            }

            override fun onResponse(call: Call, response: Response) {
                if (!response.isSuccessful) {
                    val status = response.code
                    response.close()
                    producer.close(RemoteApiException(status, "CATALOG_EVENTS_UNAVAILABLE"))
                    return
                }
                producer.launch(Dispatchers.IO) {
                    response.use {
                        val source = it.body.source()
                        var catalogEvent = false
                        while (currentCoroutineContext().isActive) {
                            val line = source.readUtf8Line() ?: break
                            when {
                                line == "event: catalog" -> catalogEvent = true
                                line.isEmpty() && catalogEvent -> {
                                    trySend(Unit)
                                    catalogEvent = false
                                }
                            }
                        }
                    }
                    producer.close()
                }
            }
        })
        awaitClose { call.cancel() }
    }
}
