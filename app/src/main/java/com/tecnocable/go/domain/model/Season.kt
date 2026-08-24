package com.tecnocable.go.domain.model

data class Season(
    val id: String,
    val seriesId: String,
    val number: Int,
    val title: String?,
) {
    init {
        require(number >= 0) { "number cannot be negative" }
    }
}
