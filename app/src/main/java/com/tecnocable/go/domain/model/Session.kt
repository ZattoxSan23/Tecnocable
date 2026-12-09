package com.tecnocable.go.domain.model

data class Session(
    val user: User,
    val activeProfileId: String,
)
