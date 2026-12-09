package com.tecnocable.go.data.mock

import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.repository.AudienceEvent
import com.tecnocable.go.domain.repository.AuthorizationResponse
import com.tecnocable.go.domain.repository.Opportunity
import com.tecnocable.go.domain.repository.PlaybackSignalsRepository
import javax.inject.Inject

class MockPlaybackSignalsRepository @Inject constructor() : PlaybackSignalsRepository {
    override suspend fun audience(event: AudienceEvent) = true
    override suspend fun opportunity(profile: Profile, playbackId: String): Opportunity? = null
    override suspend fun authorize(profile: Profile, id: String): AuthorizationResponse? = null
    override suspend fun visible(profile: Profile, id: String): Boolean = false
    override fun enqueueConfirm(profile: Profile, id: String, observedAt: String) = Unit
    override fun enqueueFinish(profile: Profile, id: String) = Unit
    override suspend fun flush(profile: Profile) = Unit
}
