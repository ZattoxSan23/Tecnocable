package com.tecnocable.go.presentation.screens.home.components

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier

@Composable
fun HeroPreviewPlayer(
    previewUrl: String?,
    modifier: Modifier = Modifier,
    dwellTimeMs: Long = 700L,
) {
    val url = previewUrl?.takeIf(String::isNotBlank) ?: return
    PosterPreviewPlayer(
        previewUrl = url,
        modifier = modifier,
        dwellTimeMs = dwellTimeMs,
    )
}
