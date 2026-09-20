package com.tecnocable.go.domain.model

data class Profile(
    val id: String,
    val userId: String,
    val name: String,
    val type: ProfileType,
    val avatarKey: String,
    val maturityLevel: MaturityLevel = MaturityLevel.defaultFor(type),
)

enum class ProfileType {
    ADULT,
    KIDS,
}
