package com.tecnocable.go.domain.model

data class HomeSection(
    val id: String,
    val title: String,
    val items: List<HomeItem>,
)
