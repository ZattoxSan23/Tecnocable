package com.tecnocable.go.presentation.screens.home.components

import com.tecnocable.go.presentation.theme.LocalClientLayout

import android.provider.Settings
import androidx.compose.animation.Crossfade
import androidx.compose.animation.core.snap
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.focusGroup
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material.icons.outlined.Info
import androidx.tv.material3.Icon
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.sizeIn
import androidx.compose.foundation.layout.widthIn
import androidx.compose.runtime.Composable
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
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
import androidx.compose.ui.unit.sp
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.text.font.FontWeight
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.previewTrailer
import com.tecnocable.go.presentation.screens.home.previewFallbackTrailer
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import com.tecnocable.go.presentation.theme.TvDimensions
import com.tecnocable.go.presentation.theme.TvDesignTokens

@Composable
fun HeroSection(
    content: HomeContentItem,
    onPlay: () -> Unit,
    availableHeight: Dp? = null,
    modifier: Modifier = Modifier,
    previewEnabled: Boolean = true,
    previewUrl: String? = null,
    onMoreInfo: (() -> Unit)? = null,
    playFocusRequester: FocusRequester? = null,
    playLabel: String? = null,
    playEnabled: Boolean = true,
) {
    val animationsEnabled = animationsEnabled()
    val layoutHeight = availableHeight ?: LocalClientLayout.current.height
    val minimumHeight = if (LocalClientLayout.current.compact) 280.dp else 180.dp
    val heroHeight = (layoutHeight * .42f).coerceIn(minimumHeight, 360.dp)
    val hasHeroFocus = remember { mutableStateOf(false) }

    val renderPreview = previewEnabled && shouldRenderPreview(
        surface = PreviewSurface.HERO,
        isFocused = hasHeroFocus.value,
    )

    BoxWithConstraints(modifier.fillMaxWidth().height(heroHeight).testTag("home-hero")
        .onFocusChanged { hasHeroFocus.value = it.hasFocus }
        .focusGroup()) {
        ContentArtwork(content, Modifier.fillMaxSize())
        if (renderPreview) {
            val previewModifier = Modifier.fillMaxSize().testTag("home-hero-preview")
            if (previewUrl != null) HeroPreviewPlayer(previewUrl = previewUrl, modifier = previewModifier)
            else content.previewTrailer?.let { TrailerThumbnailPreview(it, previewModifier, dwellTimeMs = 700L, fallback = content.previewFallbackTrailer) }
        }
        Box(Modifier.fillMaxSize().background(Brush.horizontalGradient(listOf(TecnocableColors.StreamingBlack.copy(alpha = .96f), TecnocableColors.StreamingBlack.copy(alpha = .48f), Color.Transparent))))
        Box(Modifier.fillMaxSize().background(Brush.verticalGradient(listOf(Color.Transparent, TecnocableColors.StreamingBlack.copy(alpha = .72f)))))
        Crossfade(
            targetState = content,
            animationSpec = if (animationsEnabled) tween(TvDesignTokens.MotionFocusMs) else snap(),
            label = "hero-metadata",
            modifier = Modifier.align(Alignment.BottomStart),
        ) { focused ->
            HeroMetadata(focused, onPlay, onMoreInfo, playFocusRequester, playLabel, playEnabled,
                compact = maxWidth < 760.dp, short = heroHeight < 280.dp || LocalClientLayout.current.compact)
        }
    }
}

@Composable
private fun HeroMetadata(
    content: HomeContentItem,
    onPlay: () -> Unit,
    onMoreInfo: (() -> Unit)?,
    playFocusRequester: FocusRequester?,
    playLabel: String?,
    playEnabled: Boolean,
    compact: Boolean,
    short: Boolean,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth(if (compact) 1f else .72f)
            .widthIn(max = 560.dp)
            .padding(
                start = LocalClientLayout.current.horizontalPadding,
                end = LocalClientLayout.current.horizontalPadding,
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
            style = (if (short) MaterialTheme.typography.headlineLarge else MaterialTheme.typography.displayLarge).copy(
                fontWeight = FontWeight.Black,
                letterSpacing = (-1.2).sp,
                lineHeight = if (short) 40.sp else 58.sp,
            ),
            maxLines = if (short) 1 else 2,
            overflow = TextOverflow.Ellipsis,
        )
        content.description?.takeIf { !short && it.isNotBlank() }?.let {
            Text(it, color = TecnocableColors.TextSecondary, style = MaterialTheme.typography.bodySmall,
                maxLines = if (short) 1 else 2, overflow = TextOverflow.Ellipsis)
        }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        if (playEnabled) Button(
            onClick = onPlay,
            modifier = Modifier
                .then(playFocusRequester?.let(Modifier::focusRequester) ?: Modifier)
                .sizeIn(minWidth = 116.dp, minHeight = 48.dp)
                .testTag("home-hero-play"),
            colors = ButtonDefaults.colors(
                containerColor = TecnocableColors.TextPrimary,
                contentColor = TecnocableColors.Night950,
                focusedContainerColor = TecnocableColors.Cyan400,
                focusedContentColor = TecnocableColors.Night950,
            ),
        ) {
            Icon(Icons.Default.PlayArrow, contentDescription = null, modifier = Modifier.size(20.dp))
            Text(playLabel ?: stringResource(R.string.home_play_now), style = MaterialTheme.typography.labelLarge)
        }
        onMoreInfo?.let { action ->
            Button(onClick = action, modifier = Modifier.sizeIn(minHeight = 48.dp).testTag("home-hero-details"), colors = ButtonDefaults.colors(
                containerColor = TecnocableColors.StreamingRaised,
                contentColor = TecnocableColors.TextPrimary,
                focusedContainerColor = TecnocableColors.Cyan300,
                focusedContentColor = TecnocableColors.Night950,
            )) {
                Icon(Icons.Outlined.Info, contentDescription = null, modifier = Modifier.size(20.dp))
                Text(stringResource(R.string.home_details_action), style = MaterialTheme.typography.labelLarge)
            }
        }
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
