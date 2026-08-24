package com.tecnocable.go.domain.model

data class Channel(
    val id: String,
    val name: String,
    val logoKey: String,
    val categoryId: String,
    val isFavorite: Boolean,
    val isAdult: Boolean,
    val currentProgram: Program?,
)
