package com.tecnocable.go.presentation.screens.home.components

import android.provider.Settings
import androidx.compose.animation.Crossfade
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.sizeIn
import androidx.compose.foundation.layout.widthIn
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import kotlinx.coroutines.delay
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.player.PreviewSlotManager
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import com.tecnocable.go.presentation.theme.TvDimensions

@Composable
fun HeroSection(
    content: HomeContentItem,
    onPlay: () -> Unit,
    modifier: Modifier = Modifier,
    previewEnabled: Boolean = true,
    previewUrl: String? = null,
) {
    val animationsEnabled = animationsEnabled()
    val screenHeight = LocalConfiguration.current.screenHeightDp
    val heroHeight = when {
        screenHeight <= 600 -> TvDimensions.homeHeroCompactHeight
        screenHeight <= 800 -> TvDimensions.homeHeroMediumHeight
        else -> TvDimensions.homeHeroLargeHeight
    }

    val renderPreview = previewEnabled && shouldRenderPreview(
        surface = PreviewSurface.HERO,
        isFocused = true,
    )

    Box(modifier.fillMaxWidth().height(heroHeight).testTag("home-hero")) {
        ContentArtwork(content, Modifier.fillMaxSize())
        if (renderPreview) {
            // Keep the slot polling inside the optional preview branch. With the
            // policy disabled, Home remains artwork-only and never touches video.
            val availableSlots = remember { mutableStateOf(PreviewSlotManager.getAvailableSlots()) }
            LaunchedEffect(Unit) {
                while (true) {
                    delay(500)
                    availableSlots.value = PreviewSlotManager.getAvailableSlots()
                }
            }
            if (availableSlots.value > 0) {
                HeroPreviewPlayer(
                    previewUrl = previewUrl ?: content.previewUrl,
                    modifier = Modifier.fillMaxSize(),
                )
            }
        }
        Box(Modifier.fillMaxSize().background(Brush.horizontalGradient(listOf(TecnocableColors.StreamingBlack.copy(alpha = .96f), TecnocableColors.StreamingBlack.copy(alpha = .48f), Color.Transparent))))
        Box(Modifier.fillMaxSize().background(Brush.verticalGradient(listOf(Color.Transparent, TecnocableColors.StreamingBlack.copy(alpha = .72f)))))
        Crossfade(
            targetState = content,
            animationSpec = tween(if (animationsEnabled) 150 else 0),
            label = "hero-metadata",
            modifier = Modifier.align(Alignment.BottomStart),
        ) { focused ->
            HeroMetadata(focused, onPlay)
        }
    }
}

@Composable
private fun HeroMetadata(content: HomeContentItem, onPlay: () -> Unit) {
    val compact = LocalConfiguration.current.screenWidthDp < 760
    Column(
        modifier = Modifier
            .fillMaxWidth(if (compact) .8f else .58f)
            .widthIn(max = 500.dp)
            .padding(
                start = if (compact) TecnocableSpacing.md else TecnocableSpacing.lg,
                bottom = if (compact) TecnocableSpacing.compact else TecnocableSpacing.md,
            )
            .semantics { liveRegion = LiveRegionMode.Polite },
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs),
    ) {
        Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs), verticalAlignment = Alignment.CenterVertically) {
            Text(content.badge, color = TecnocableColors.Cyan400, style = MaterialTheme.typography.labelLarge)
            Text("• ${content.ageRating}", color = TecnocableColors.TextSecondary, style = MaterialTheme.typography.labelMedium)
            content.rating?.let { Text("• ★ %.1f".format(it), color = TecnocableColors.TextSecondary, style = MaterialTheme.typography.labelMedium) }
        }
        Text(
            content.title,
            color = TecnocableColors.TextPrimary,
            style = if (compact) MaterialTheme.typography.titleLarge else MaterialTheme.typography.headlineMedium,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
        content.description?.takeIf(String::isNotBlank)?.let {
            Text(it, color = TecnocableColors.TextSecondary, style = MaterialTheme.typography.bodySmall, maxLines = 2, overflow = TextOverflow.Ellipsis)
        }
        Button(
            onClick = onPlay,
            modifier = Modifier.sizeIn(minWidth = 116.dp, minHeight = 40.dp).testTag("home-hero-play"),
            colors = ButtonDefaults.colors(
                containerColor = TecnocableColors.Blue600,
                contentColor = TecnocableColors.TextPrimary,
                focusedContainerColor = TecnocableColors.Cyan400,
                focusedContentColor = TecnocableColors.Night950,
            ),
        ) {
            Text(stringResource(R.string.home_play_now), style = MaterialTheme.typography.labelLarge)
        }
    }
}

@Composable
private fun animationsEnabled(): Boolean {
    val context = LocalContext.current
    return remember(context) {
        Settings.Global.getFloat(context.contentResolver, Settings.Global.ANIMATOR_DURATION_SCALE, 1f) > 0f
    }
}
