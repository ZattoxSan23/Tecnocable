package com.tecnocable.go.domain.model

data class ProfileTemplate(
    val id: String,
    val slug: String,
    val name: String,
    val type: ProfileType,
    val maturityLevel: MaturityLevel,
    val avatarKey: String,
    val displayOrder: Int,
)
