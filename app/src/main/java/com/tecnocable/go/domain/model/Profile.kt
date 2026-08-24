package com.tecnocable.go.domain.model

data class Profile(
    val id: String,
    val userId: String,
    val name: String,
    val type: ProfileType,
    val avatarKey: String,
)

enum class ProfileType {
    ADULT,
    KIDS,
}
