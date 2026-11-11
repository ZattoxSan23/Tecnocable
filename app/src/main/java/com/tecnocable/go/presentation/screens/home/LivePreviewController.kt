package com.tecnocable.go.presentation.screens.home

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.repository.PlaybackRepository
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull

data class LivePreview(val profileId: String, val channelId: String, val playback: PlaybackInfo)
data class LivePreviewIssue(val channelId: String, val reason: Reason) {
    enum class Reason { CAPACITY, RELEASE_FAILED, UNAVAILABLE }
}

/** A live preview owns a normal backend playback lease and therefore consumes a plan screen. */
class LivePreviewController(
    private val repository: PlaybackRepository,
    private val scope: CoroutineScope,
    private val dwellMs: Long = 1_000L,
) {
    private companion object { const val NETWORK_TIMEOUT_MS = 8_000L }
    private data class Target(val profileId: String, val channelId: String)

    private val mutex = Mutex()
    private val _active = kotlinx.coroutines.flow.MutableStateFlow<LivePreview?>(null)
    val active = _active.asStateFlow()
    private val _issue = kotlinx.coroutines.flow.MutableStateFlow<LivePreviewIssue?>(null)
    val issue = _issue.asStateFlow()
    private var target: Target? = null
    private var focusJob: Job? = null
    private var heartbeatJob: Job? = null
    private var leaseId: String? = null

    fun focus(profileId: String, channelId: String) {
        val next = Target(profileId, channelId)
        if (target == next) return
        target = next
        _issue.value = null
        focusJob?.cancel()
        focusJob = scope.launch {
            mutex.withLock { if (!releaseLease()) return@launch }
            delay(dwellMs)
            mutex.withLock {
                if (target != next || leaseId != null) return@withLock
                // Do not lose a lease when focus changes while the POST is in flight.
                withContext(NonCancellable) {
                    val result = withTimeoutOrNull(NETWORK_TIMEOUT_MS) {
                        repository.requestPlayback(PlayableContent.LiveChannel(channelId), profileId)
                    }
                    if (result is AppResult.Success) {
                        val info = result.value
                        val id = info.playbackId
                        if (id != null) {
                            if (target == next && scope.isActive) {
                                leaseId = id
                                _active.value = LivePreview(profileId, channelId, info)
                                startHeartbeat(id, info.heartbeatIntervalSeconds)
                            } else {
                                if (withTimeoutOrNull(NETWORK_TIMEOUT_MS) { repository.release(id) } !is AppResult.Success) {
                                    leaseId = id
                                    _issue.value = LivePreviewIssue(target?.channelId ?: channelId, LivePreviewIssue.Reason.RELEASE_FAILED)
                                }
                            }
                        }
                    } else if (target == next) {
                        _issue.value = LivePreviewIssue(channelId, if (result is AppResult.Failure && result.error == AppError.ConcurrentStreamLimit)
                            LivePreviewIssue.Reason.CAPACITY else LivePreviewIssue.Reason.UNAVAILABLE)
                    }
                }
            }
        }
    }

    fun clearFocus(channelId: String) {
        if (target?.channelId == channelId) {
            target = null
            focusJob?.cancel()
            scope.launch { mutex.withLock { releaseLease() } }
        }
    }

    fun playbackFailed() {
        val channelId = _active.value?.channelId ?: return
        scope.launch {
            if (stop()) _issue.value = LivePreviewIssue(channelId, LivePreviewIssue.Reason.UNAVAILABLE)
        }
    }

    /** Must complete successfully before a full-screen player requests another lease. */
    suspend fun stop(): Boolean {
        target = null
        focusJob?.cancel()
        if (_issue.value?.reason != LivePreviewIssue.Reason.RELEASE_FAILED) _issue.value = null
        return mutex.withLock { releaseLease() }
    }

    private suspend fun releaseLease(): Boolean {
        val channelId = _active.value?.channelId ?: target?.channelId ?: _issue.value?.channelId
        _active.value = null
        heartbeatJob?.cancel()
        heartbeatJob = null
        val id = leaseId ?: return true
        val released = withContext(NonCancellable) {
            withTimeoutOrNull(NETWORK_TIMEOUT_MS) { repository.release(id) } is AppResult.Success
        }
        if (released) {
            leaseId = null
            if (_issue.value?.reason == LivePreviewIssue.Reason.RELEASE_FAILED) _issue.value = null
        }
        else if (channelId != null) _issue.value = LivePreviewIssue(channelId, LivePreviewIssue.Reason.RELEASE_FAILED)
        return released
    }

    private fun startHeartbeat(id: String, intervalSeconds: Long?) {
        heartbeatJob?.cancel()
        heartbeatJob = scope.launch {
            val intervalMs = (intervalSeconds ?: 30L).coerceAtLeast(1L) * 1_000L
            while (isActive) {
                delay(intervalMs)
                if (repository.heartbeat(id) !is AppResult.Success) {
                    scope.launch { stop() }
                    break
                }
            }
        }
    }
}
