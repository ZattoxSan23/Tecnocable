package com.tecnocable.go.presentation.advertising

import android.os.SystemClock
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.repository.Opportunity
import com.tecnocable.go.domain.repository.PlaybackSignalsRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import java.time.Instant
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

@HiltViewModel
class PlaybackDeliveryViewModel @Inject constructor(
    private val signals: PlaybackSignalsRepository,
    private val profiles: ProfileRepository,
) : ViewModel() {
    private val _offer = MutableStateFlow<Opportunity?>(null)
    val offer = _offer.asStateFlow()
    private val _authorizedId = MutableStateFlow<String?>(null)
    val authorizedId = _authorizedId.asStateFlow()
    private val serial = Mutex()
    private var profile: Profile? = null
    private var session: AudienceSession? = null
    private var playbackId: String? = null
    private var state = "STOPPED"
    private var foreground = false
    private var lastSignalMs = 0L
    private var lastOpportunityMs = -30_000L
    private var deliveryJob: Job? = null
    private var authorizationAnchorMs = 0L
    private var serverTime: Instant? = null
    private var authorizationRoundTripMs = 0L
    private var startBefore: Instant? = null
    private var authorized = false
    private var consumed = mutableSetOf<String>()
    private val visibility = AdVisibilityClock()
    private var displayedMs = 0L
    private var lastDisplayTickMs = 0L
    private var presentationStarted = false
    private var lastVisibleSignalMs = 0L
    private var visibilityJob: Job? = null

    fun open(id: String) {
        if (playbackId == id) return
        close()
        playbackId = id
        viewModelScope.launch {
            val active = (profiles.getActiveProfile() as? AppResult.Success)?.value ?: return@launch
            if (playbackId != id) return@launch
            profile = active
            session = AudienceSession(active.id, id)
            try { signals.flush(active) } catch (error: CancellationException) { throw error } catch (_: Exception) { }
            lastSignalMs = -30_000L
            sample(state == "PLAYING", state == "BUFFERING", foreground)
        }
    }

    fun sample(isPlaying: Boolean, isBuffering: Boolean, isForeground: Boolean) {
        val now = SystemClock.elapsedRealtime()
        val next = when {
            !isForeground -> "BACKGROUND"
            isPlaying -> "PLAYING"
            isBuffering -> "BUFFERING"
            else -> "PAUSED"
        }
        if (next == state && isForeground == foreground && now - lastSignalMs < 30_000L) return
        state = next
        foreground = isForeground
        lastSignalMs = now
        val active = profile ?: return
        val audience = session ?: return
        viewModelScope.launch {
            try { serial.withLock {
                val current = (profiles.getActiveProfile() as? AppResult.Success)?.value
                if (current?.id != active.id || current.userId != active.userId) return@withLock
                val accepted = signals.audience(audience.next(next, isForeground, now))
                signals.flush(active)
                val id = playbackId ?: return@withLock
                if (accepted && next == "PLAYING" && _offer.value == null && now - lastOpportunityMs >= 30_000L) {
                    lastOpportunityMs = now
                    val offer = signals.opportunity(active, id)
                    if (playbackId == id && offer != null && offer.id !in consumed) _offer.value = offer
                }
            } } catch (error: CancellationException) { throw error } catch (_: Exception) { }
        }
    }

    fun stopped() {
        if (state == "STOPPED") return
        state = "STOPPED"
        foreground = false
        finishCurrent()
        val active = profile ?: return
        val audience = session ?: return
        viewModelScope.launch { try { serial.withLock {
            signals.audience(audience.next("STOPPED", false, SystemClock.elapsedRealtime()))
        } } catch (error: CancellationException) { throw error } catch (_: Exception) { } }
    }

    fun imageReady(id: String, eligible: Boolean) {
        if (!eligible || _offer.value?.id != id || authorized || deliveryJob?.isActive == true) return
        val active = profile ?: return
        deliveryJob = viewModelScope.launch {
            val requestAt = SystemClock.elapsedRealtime()
            val response = signals.authorize(active, id) ?: return@launch finish(id)
            if (_offer.value?.id != id || !eligible || state != "PLAYING" || !foreground) return@launch finish(id)
            val server = runCatching { Instant.parse(response.serverTime) }.getOrNull() ?: return@launch finish(id)
            val deadline = runCatching { Instant.parse(response.startBefore) }.getOrNull() ?: return@launch finish(id)
            if (!server.isBefore(deadline) || SystemClock.elapsedRealtime() - requestAt >= 15_000L) return@launch finish(id)
            // Lower-bound server clock for evidence; add full RTT for conservative expiry checks.
            authorizationAnchorMs = SystemClock.elapsedRealtime()
            authorizationRoundTripMs = authorizationAnchorMs - requestAt
            visibility.begin(id)
            serverTime = server
            startBefore = deadline
            authorized = true
            _authorizedId.value = id
        }
    }

    fun visible(id: String, eligible: Boolean, fraction: Float) {
        if (_offer.value?.id != id || !authorized) return
        val now = SystemClock.elapsedRealtime()
        val playing = eligible && foreground && state == "PLAYING"
        if ((presentationStarted && !playing) || startBefore?.let { deadline ->
                val limit = if (presentationStarted) deadline.plusSeconds((_offer.value?.displaySeconds ?: 3).toLong()) else deadline
                serverTime?.plusMillis((now - authorizationAnchorMs).coerceAtLeast(0L) + authorizationRoundTripMs)?.isBefore(limit) == false
            } == true) {
            finish(id)
            return
        }
        if (playing && fraction >= .5f) presentationStarted = true
        if (playing && fraction >= .5f && (lastVisibleSignalMs == 0L || now - lastVisibleSignalMs >= 5_000L) && visibilityJob?.isActive != true) {
            val active = profile
            if (active != null) {
                lastVisibleSignalMs = now
                visibilityJob = viewModelScope.launch {
                    try { signals.visible(active, id) }
                    catch (error: CancellationException) { throw error }
                    catch (_: Exception) { }
                }
            }
        }
        if (lastDisplayTickMs != 0L && playing && fraction >= .5f) displayedMs += (now - lastDisplayTickMs).coerceIn(0L, 250L)
        lastDisplayTickMs = now
        if (visibility.tick(now, playing, fraction)) {
            val active = profile ?: return
            val origin = serverTime ?: return
            val observed = origin.plusMillis((now - authorizationAnchorMs).coerceAtLeast(0L)).toString()
            try { signals.enqueueConfirm(active, id, observed); flushLater(active) }
            catch (_: Exception) { finish(id) }
        }
        if (displayedMs >= (_offer.value?.displaySeconds?.coerceIn(3, 30) ?: 30) * 1_000L) finish(id)
    }

    fun isAuthorized(id: String): Boolean = authorized && _offer.value?.id == id

    fun finish(id: String) {
        if (_offer.value?.id != id || id in consumed) return
        consumed += id
        _offer.value = null
        authorized = false
        _authorizedId.value = null
        displayedMs = 0L
        lastDisplayTickMs = 0L
        presentationStarted = false
        lastVisibleSignalMs = 0L
        visibilityJob?.cancel()
        visibilityJob = null
        val active = profile ?: return
        try { signals.enqueueFinish(active, id); flushLater(active) }
        catch (_: Exception) { }
    }

    private fun flushLater(active: Profile) {
        viewModelScope.launch {
            try {
                val current = (profiles.getActiveProfile() as? AppResult.Success)?.value
                if (current?.id == active.id && current.userId == active.userId) signals.flush(active)
            } catch (error: CancellationException) { throw error } catch (_: Exception) { }
        }
    }

    fun finishCurrent() { _offer.value?.id?.let(::finish) }

    fun close() {
        val id = _offer.value?.id
        if (id != null) finish(id)
        val current = session
        val active = profile
        if (current != null && active != null) {
            viewModelScope.launch { try { serial.withLock { signals.audience(current.next("STOPPED", false, SystemClock.elapsedRealtime())) } }
                catch (error: CancellationException) { throw error } catch (_: Exception) { } }
        }
        _offer.value = null
        playbackId = null
        profile = null
        session = null
        authorized = false
        _authorizedId.value = null
        state = "STOPPED"
        foreground = false
    }
}
