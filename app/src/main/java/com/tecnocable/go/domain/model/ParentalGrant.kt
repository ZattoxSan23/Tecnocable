package com.tecnocable.go.domain.model

import java.time.Instant

data class ParentalGrant(
    val token: String,
    val expiresAt: Instant,
    val profileId: String? = null,
)
