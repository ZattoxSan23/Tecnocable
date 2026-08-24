package com.tecnocable.go.domain.model

data class Category(
    val id: String,
    val name: String,
    val isAdult: Boolean,
    val requiresParentalUnlock: Boolean,
)
