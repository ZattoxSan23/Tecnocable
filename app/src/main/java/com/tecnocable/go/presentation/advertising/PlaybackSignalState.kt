package com.tecnocable.go.presentation.advertising

import com.tecnocable.go.domain.repository.AudienceEvent

internal class AudienceSession(private val profileId: String, private val sessionId: String, private val section: String? = null) {
    private var sequence = 0L
    fun next(state: String, foreground: Boolean, elapsedRealtimeMs: Long, section: String? = this.section): AudienceEvent =
        AudienceEvent(profileId, sessionId, ++sequence, elapsedRealtimeMs, state, foreground, section)
}

internal class AdVisibilityClock {
    private var visibleSinceMs: Long? = null
    private var confirmed = false
    private var opportunityId: String? = null
    fun begin(id: String) {
        if (opportunityId == id) return
        opportunityId = id
        visibleSinceMs = null
        confirmed = false
    }

    fun tick(nowMs: Long, playing: Boolean, visibleFraction: Float): Boolean {
        if (!playing || visibleFraction < .5f) {
            visibleSinceMs = null
            return false
        }
        if (confirmed) return false
        val start = visibleSinceMs
        if (start == null) {
            visibleSinceMs = nowMs
            return false
        }
        if (nowMs - start < 2_000L) return false
        confirmed = true
        return true
    }
}
