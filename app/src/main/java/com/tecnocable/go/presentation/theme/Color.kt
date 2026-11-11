package com.tecnocable.go.presentation.theme


import androidx.compose.ui.graphics.Color
import androidx.tv.material3.darkColorScheme

object TecnocableColors {
    val StreamingBlack = TvDesignTokens.Background
    val StreamingSurface = TvDesignTokens.Surface
    val StreamingRaised = TvDesignTokens.Raised
    val Night950 = TvDesignTokens.Background
    val Night900 = Color(0xFF06101C)
    val Night800 = Color(0xFF0A1B2E)
    val Night700 = Color(0xFF0E2D45)
    val Night600 = Color(0xFF143D5E)

    val Blue950 = Color(0xFF081828)
    val Blue900 = Color(0xFF0C2A4A)
    val Blue800 = Color(0xFF103D6E)
    val Blue700 = Color(0xFF165390)
    val Blue600 = Color(0xFF0284C7)
    val Blue500 = Color(0xFF0369A1)
    val Blue400 = Color(0xFF0EA5E9)

    val Cyan500 = TvDesignTokens.Primary
    val Cyan400 = Color(0xFF22D3EE)
    val Cyan300 = TvDesignTokens.Focus
    val Cyan200 = Color(0xFFA5F3FC)

    val TextPrimary = TvDesignTokens.Text
    val TextSecondary = TvDesignTokens.SecondaryText
    val TextMuted = Color(0xFF94A3B8)
    val TextDisabled = Color(0xFF64748B)

    val Success = Color(0xFF22C55E)
    val Warning = Color(0xFFF59E0B)
    val Error = Color(0xFFEF4444)

    val OverlayDark = Color(0xCC000000)
    val OverlayMedium = Color(0x99000000)
    val OverlayLight = Color(0x66000000)
}

val TecnocableColorScheme = darkColorScheme(
    primary = TecnocableColors.Cyan500,
    onPrimary = TecnocableColors.Night950,
    primaryContainer = TecnocableColors.Blue700,
    onPrimaryContainer = TecnocableColors.TextPrimary,
    secondary = TecnocableColors.Blue500,
    onSecondary = TecnocableColors.TextPrimary,
    tertiary = TecnocableColors.Cyan400,
    onTertiary = TecnocableColors.Night950,
    background = TecnocableColors.Night950,
    onBackground = TecnocableColors.TextPrimary,
    surface = TecnocableColors.StreamingSurface,
    onSurface = TecnocableColors.TextPrimary,
    surfaceVariant = TecnocableColors.StreamingRaised,
    onSurfaceVariant = TecnocableColors.TextSecondary,
    error = TecnocableColors.Error,
    onError = TecnocableColors.Night950,
)
