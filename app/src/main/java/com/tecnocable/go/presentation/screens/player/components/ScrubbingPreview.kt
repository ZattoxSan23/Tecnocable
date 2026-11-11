package com.tecnocable.go.presentation.screens.player.components

import androidx.compose.foundation.background
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.translate
import androidx.compose.ui.graphics.painter.Painter
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.unit.dp
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import coil3.compose.AsyncImage
import coil3.request.ImageRequest
import coil3.request.crossfade
import coil3.size.Size as CoilSize
import com.tecnocable.go.domain.model.PreviewThumbnailCue

fun cueForPosition(cues: List<PreviewThumbnailCue>, positionMs: Long): PreviewThumbnailCue? {
    if (cues.isEmpty()) return null
    cues.firstOrNull { positionMs >= it.startMs && positionMs < it.endMs }?.let { return it }
    return cues.minBy { cue ->
        val mid = (cue.startMs + cue.endMs) / 2
        kotlin.math.abs(positionMs - mid)
    }
}

data class SpriteTransform(
    val scale: Float,
    val offsetX: Float,
    val offsetY: Float,
    val drawWidth: Float,
    val drawHeight: Float,
)

fun spriteTransform(
    cue: PreviewThumbnailCue,
    imageWidthPx: Float,
    imageHeightPx: Float,
    viewportWidthPx: Float,
): SpriteTransform {
    val scale = viewportWidthPx / cue.width.coerceAtLeast(1)
    return SpriteTransform(
        scale = scale,
        offsetX = -cue.x * scale,
        offsetY = -cue.y * scale,
        drawWidth = imageWidthPx * scale,
        drawHeight = imageHeightPx * scale,
    )
}

@Composable
fun ScrubbingPreview(
    cue: PreviewThumbnailCue?,
    positionMs: Long,
    durationMs: Long,
    modifier: Modifier = Modifier,
    fallbackUrl: String? = null,
) {
    Column(
        modifier = modifier
            .semantics { contentDescription = "Vista previa ${formatPreviewTime(positionMs)}" }
            .testTag("player-scrubbing-preview"),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        if (cue != null) {
            val context = LocalContext.current
            val request = remember(cue.imageUrl) {
                ImageRequest.Builder(context)
                    .data(cue.imageUrl)
                    .size(CoilSize.ORIGINAL)
                    .crossfade(false)
                    .build()
            }
            var loadFailed by remember(cue.imageUrl) { mutableStateOf(false) }
            var spritePainter by remember(cue.imageUrl) { mutableStateOf<Painter?>(null) }
            Box(
                Modifier.size(240.dp, 135.dp)
                    .clip(RoundedCornerShape(8.dp)).background(Color.Black),
                contentAlignment = Alignment.Center,
            ) {
                AsyncImage(
                    model = request,
                    contentDescription = null,
                    contentScale = ContentScale.Crop,
                    modifier = Modifier
                        .matchParentSize()
                        .alpha(if (spritePainter == null) 0.01f else 0f),
                    onSuccess = {
                        spritePainter = it.painter
                        loadFailed = false
                    },
                    onError = {
                        spritePainter = null
                        loadFailed = true
                    },
                )
                spritePainter?.let { painter ->
                    Canvas(Modifier.matchParentSize()) {
                        val intrinsic = painter.intrinsicSize
                        val imageWidth = intrinsic.width.takeIf { it.isFinite() && it > 0f }
                            ?: cue.sheetWidth.toFloat()
                        val imageHeight = intrinsic.height.takeIf { it.isFinite() && it > 0f }
                            ?: cue.sheetHeight.toFloat()
                        val transform = spriteTransform(cue, imageWidth, imageHeight, size.width)
                        translate(transform.offsetX, transform.offsetY) {
                            with(painter) {
                                draw(Size(transform.drawWidth, transform.drawHeight))
                            }
                        }
                    }
                }
                if (loadFailed) {
                    if (!fallbackUrl.isNullOrBlank()) {
                        AsyncImage(
                            model = fallbackUrl,
                            contentDescription = null,
                            contentScale = ContentScale.Crop,
                            modifier = Modifier.matchParentSize(),
                        )
                    } else {
                        Text(
                            "Vista previa no disponible",
                            color = Color.White.copy(alpha = .72f),
                            style = MaterialTheme.typography.labelMedium,
                        )
                    }
                }
            }
        } else {
            Box(
                Modifier.size(240.dp, 135.dp).clip(RoundedCornerShape(8.dp)).background(Color.Black.copy(alpha = .82f)),
                contentAlignment = Alignment.Center,
            ) {
                if (!fallbackUrl.isNullOrBlank()) {
                    AsyncImage(
                        model = fallbackUrl,
                        contentDescription = null,
                        contentScale = ContentScale.Crop,
                        modifier = Modifier.matchParentSize(),
                    )
                } else {
                    Text("Vista previa no disponible", color = Color.White.copy(alpha = .72f), style = MaterialTheme.typography.labelMedium)
                }
            }
        }
        Text(formatPreviewTime(positionMs), color = Color.White, style = MaterialTheme.typography.labelLarge)
        Text("OK confirma · Abajo oculta · Atrás cancela", color = Color.White.copy(alpha = .72f), style = MaterialTheme.typography.labelSmall)
        val progress = if (durationMs <= 0L) 0f else positionMs.toFloat().div(durationMs).coerceIn(0f, 1f)
        Box(
            Modifier
                .padding(top = 6.dp)
                .width(320.dp)
                .height(4.dp)
                .background(Color.White.copy(alpha = 0.32f)),
        ) {
            Box(
                Modifier
                    .fillMaxWidth(progress)
                    .height(4.dp)
                    .background(MaterialTheme.colorScheme.primary),
            )
        }
    }
}

private fun formatPreviewTime(milliseconds: Long): String {
    val seconds = milliseconds.coerceAtLeast(0) / 1_000
    return "%d:%02d".format(seconds / 60, seconds % 60)
}
