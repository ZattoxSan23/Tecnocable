package com.tecnocable.go.presentation.theme

import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp

/** Available window space, independent of the device's physical resolution. */
@Immutable
data class ClientLayout(val width: Dp, val height: Dp, val isTv: Boolean) {
    val compact: Boolean get() = width < 600.dp
    val short: Boolean get() = height < 500.dp
    val horizontalPadding: Dp get() = when {
        compact -> 16.dp
        width < 960.dp -> 32.dp
        else -> 48.dp
    }
    val verticalPadding: Dp get() = if (short) 16.dp else 24.dp
    val sectionSpacing: Dp get() = if (short || compact) 16.dp else 24.dp
    val heroHeight: Dp get() = (height * .42f).coerceIn(160.dp, 360.dp)
    val profileAvatarSize: Dp get() = when {
        short -> 88.dp
        compact -> 96.dp
        else -> 128.dp
    }
}

val LocalClientLayout = staticCompositionLocalOf { ClientLayout(960.dp, 540.dp, true) }
