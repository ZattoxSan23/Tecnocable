package com.tecnocable.go.domain.model

data class Profile(
    val id: String,
    val userId: String,
    val name: String,
    val type: ProfileType,
    val avatarKey: String,
    val maturityLevel: MaturityLevel = MaturityLevel.defaultFor(type),
    val isPrincipal: Boolean = false,
    val hasProfilePin: Boolean = false,
    val adultPinConfigured: Boolean = false,
)

enum class ProfileType {
    ADULT,
    TEEN,
    KIDS,
}
