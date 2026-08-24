package com.tecnocable.go.presentation.theme

import androidx.compose.ui.graphics.Color
import androidx.tv.material3.darkColorScheme

object TecnocableColors {
    val Night950 = Color(0xFF040B14)
    val Night900 = Color(0xFF071421)
    val Night800 = Color(0xFF0B2034)
    val Sky400 = Color(0xFF38BDF8)
    val Sky300 = Color(0xFF7DD3FC)
    val Blue600 = Color(0xFF0284C7)
    val TextPrimary = Color(0xFFF4FAFF)
    val TextSecondary = Color(0xFFA9C0D2)
    val Error = Color(0xFFFF6B6B)
}

internal val TecnocableColorScheme = darkColorScheme(
    primary = TecnocableColors.Sky400,
    onPrimary = TecnocableColors.Night950,
    primaryContainer = TecnocableColors.Blue600,
    onPrimaryContainer = TecnocableColors.TextPrimary,
    secondary = TecnocableColors.Sky300,
    onSecondary = TecnocableColors.Night950,
    background = TecnocableColors.Night950,
    onBackground = TecnocableColors.TextPrimary,
    surface = TecnocableColors.Night900,
    onSurface = TecnocableColors.TextPrimary,
    surfaceVariant = TecnocableColors.Night800,
    onSurfaceVariant = TecnocableColors.TextSecondary,
    error = TecnocableColors.Error,
    onError = TecnocableColors.Night950,
    border = TecnocableColors.Sky300,
    borderVariant = TecnocableColors.Night800,
)
