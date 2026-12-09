package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.data.remote.auth.TokenStore
import com.tecnocable.go.domain.repository.TrailerEvent
import com.tecnocable.go.domain.repository.TrailerTelemetry
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeout

/** Best effort, bounded, ordered delivery. The application owns this scope so exit can be sent after the route is destroyed. */
@Singleton
class RemoteTrailerTelemetry @Inject constructor(
    private val api: PlaybackSignalsApi,
    private val tokens: TokenStore,
    private val grants: InMemoryParentalGrantStore,
) : TrailerTelemetry {
    private val queue = Channel<Pair<String, TrailerEvent>>(64)
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    init {
        scope.launch {
            for ((profile, event) in queue) {
                try {
                    withTimeout(5000) {
                        val token = tokens.accessToken() ?: return@withTimeout
                        api.trailer("Bearer $token", profile, grants.currentTokenForPlayback(profile), event)
                    }
                } catch (error: CancellationException) {
                    if (error !is kotlinx.coroutines.TimeoutCancellationException) throw error
                } catch (_: Exception) { /* Telemetry never blocks playback. */ }
            }
        }
    }
    override fun enqueue(profileId: String, event: TrailerEvent) { queue.trySend(profileId to event) }
}
