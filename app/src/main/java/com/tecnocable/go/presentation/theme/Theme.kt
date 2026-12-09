package com.tecnocable.go.presentation.theme

import androidx.compose.foundation.shape.RoundedCornerShape
import android.content.res.Configuration
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.runtime.Composable
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Shapes
import androidx.tv.material3.Typography

val TecnocableShapes = Shapes(
    extraSmall = RoundedCornerShape(6.dp),
    small = RoundedCornerShape(TvDesignTokens.RadiusCard),
    medium = RoundedCornerShape(TvDesignTokens.RadiusCard),
    large = RoundedCornerShape(TvDesignTokens.RadiusButton),
)

val TecnocableTypography = Typography(
    displayLarge = TextStyle(fontFamily = FontFamily.SansSerif, fontSize = TvDesignTokens.TypeHero, lineHeight = 60.sp, fontWeight = FontWeight.Bold),
    headlineLarge = TextStyle(fontFamily = FontFamily.SansSerif, fontSize = TvDesignTokens.TypeDetail, lineHeight = 48.sp, fontWeight = FontWeight.SemiBold),
    headlineMedium = TextStyle(fontFamily = FontFamily.SansSerif, fontSize = 34.sp, lineHeight = 42.sp, fontWeight = FontWeight.SemiBold),
    titleLarge = TextStyle(fontFamily = FontFamily.SansSerif, fontSize = TvDesignTokens.TypeSection, lineHeight = 36.sp, fontWeight = FontWeight.SemiBold),
    titleMedium = TextStyle(fontFamily = FontFamily.SansSerif, fontSize = 22.sp, lineHeight = 30.sp, fontWeight = FontWeight.SemiBold),
    bodyLarge = TextStyle(fontFamily = FontFamily.SansSerif, fontSize = TvDesignTokens.TypeBody, lineHeight = 28.sp, fontWeight = FontWeight.Normal),
    bodyMedium = TextStyle(fontFamily = FontFamily.SansSerif, fontSize = 18.sp, lineHeight = 26.sp, fontWeight = FontWeight.Normal),
    bodySmall = TextStyle(fontFamily = FontFamily.SansSerif, fontSize = 18.sp, lineHeight = 26.sp, fontWeight = FontWeight.Normal),
    labelLarge = TextStyle(fontFamily = FontFamily.SansSerif, fontSize = TvDesignTokens.TypeLabel, lineHeight = 24.sp, fontWeight = FontWeight.SemiBold),
    labelMedium = TextStyle(fontFamily = FontFamily.SansSerif, fontSize = 16.sp, lineHeight = 22.sp, fontWeight = FontWeight.SemiBold),
)

@Composable
fun TecnocableTheme(content: @Composable () -> Unit) {
    val isTv = LocalConfiguration.current.uiMode and Configuration.UI_MODE_TYPE_MASK == Configuration.UI_MODE_TYPE_TELEVISION
    BoxWithConstraints(Modifier.fillMaxSize()) {
        val layout = ClientLayout(maxWidth, maxHeight, isTv)
        val typography = if (layout.compact || layout.short) TecnocableTypography.copy(
            displayLarge = TecnocableTypography.displayLarge.copy(fontSize = 36.sp, lineHeight = 44.sp),
            headlineLarge = TecnocableTypography.headlineLarge.copy(fontSize = 32.sp, lineHeight = 40.sp),
            headlineMedium = TecnocableTypography.headlineMedium.copy(fontSize = 28.sp, lineHeight = 36.sp),
            titleLarge = TecnocableTypography.titleLarge.copy(fontSize = 24.sp, lineHeight = 32.sp),
        ) else TecnocableTypography
        CompositionLocalProvider(LocalClientLayout provides layout) {
            MaterialTheme(
                colorScheme = TecnocableColorScheme,
                typography = typography,
                shapes = TecnocableShapes,
                content = content,
            )
        }
    }
}
