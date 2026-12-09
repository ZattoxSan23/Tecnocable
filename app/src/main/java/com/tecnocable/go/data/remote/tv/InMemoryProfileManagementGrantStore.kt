package com.tecnocable.go.data.remote.tv

import java.time.Instant
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class InMemoryProfileManagementGrantStore @Inject constructor() {
    private var value: ProfileUnlockDto? = null

    @Synchronized fun save(grant: ProfileUnlockDto) { value = grant }

    @Synchronized fun token(): String? = value?.takeIf {
        runCatching { it.token.isNotBlank() && Instant.parse(it.expiresAt).isAfter(Instant.now()) }.getOrDefault(false)
    }?.token

    @Synchronized fun clear() { value = null }
}
