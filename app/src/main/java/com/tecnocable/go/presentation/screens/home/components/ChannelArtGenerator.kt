package com.tecnocable.go.presentation.screens.home.components

import android.content.Context
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import coil3.compose.AsyncImage
import coil3.request.ImageRequest
import coil3.request.crossfade
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing

@Composable
fun ChannelArtPlaceholder(
    categoryId: String,
    modifier: Modifier = Modifier,
    seed: Int = 0,
    label: String = "TECNOCABLE GO",
) {
    val colors = remember(categoryId, seed) {
        val index = (categoryId.hashCode() * 31 + seed).ushr(1)
        val accents = listOf(Color(0xFF0E5663), Color(0xFF123B54), Color(0xFF164E63), Color(0xFF203A43))
        listOf(TecnocableColors.StreamingSurface, accents[index % accents.size], TecnocableColors.StreamingBlack)
    }
    Box(
        modifier = modifier.background(Brush.linearGradient(colors)),
        contentAlignment = Alignment.Center,
    ) {
        Canvas(Modifier.fillMaxSize()) {
            val center = Offset(size.width * .72f, size.height * .48f)
            val unit = size.minDimension
            val stroke = (unit * .018f).coerceAtLeast(2f)
            drawCircle(
                brush = Brush.radialGradient(
                    colors = listOf(TecnocableColors.Cyan500.copy(alpha = .2f), Color.Transparent),
                    center = center,
                    radius = unit * .8f,
                ),
                radius = unit * .8f,
                center = center,
            )
            drawCircle(TecnocableColors.Cyan400.copy(alpha = .9f), radius = unit * .045f, center = center)
            repeat(3) { ring ->
                val radius = unit * (.14f + ring * .13f)
                drawArc(
                    color = TecnocableColors.Cyan400.copy(alpha = .62f - ring * .14f),
                    startAngle = -52f,
                    sweepAngle = 104f,
                    useCenter = false,
                    topLeft = Offset(center.x - radius, center.y - radius),
                    size = Size(radius * 2, radius * 2),
                    style = Stroke(stroke),
                )
            }
        }
        if (label.isNotBlank()) {
            Text(
                text = label,
                modifier = Modifier.align(Alignment.BottomStart).padding(TecnocableSpacing.sm),
                color = TecnocableColors.TextPrimary,
                style = MaterialTheme.typography.labelMedium,
                maxLines = 1,
            )
        }
    }
}

@Composable
fun ChannelArtwork(channel: Channel, modifier: Modifier = Modifier) {
    val context = LocalContext.current
    val source = channel.artKey?.takeUnless { it == channel.logoKey }
    val localDrawable = remember(source) { source?.let(context::drawableId) ?: 0 }
    val model: Any? = localDrawable.takeIf { it != 0 }
        ?: source?.takeIf { it.startsWith("https://") || it.startsWith("http://") }
    var failed by remember(channel.id, model) { mutableStateOf(false) }
    Box(modifier) {
        if (model == null || failed) {
            ChannelArtPlaceholder(
                categoryId = channel.categoryId,
                modifier = Modifier.fillMaxSize(),
                seed = channel.id.hashCode(),
                label = "",
            )
            channel.logoKey.takeIf { it.startsWith("https://") || it.startsWith("http://") }?.let { logo ->
                AsyncImage(
                    model = ImageRequest.Builder(context).data(logo).crossfade(false).build(),
                    contentDescription = null,
                    modifier = Modifier.align(Alignment.Center).fillMaxSize(.3f),
                    contentScale = ContentScale.Fit,
                )
            }
        } else {
            AsyncImage(
                model = ImageRequest.Builder(context).data(model).crossfade(false).build(),
                contentDescription = null,
                modifier = Modifier.fillMaxSize(),
                contentScale = ContentScale.Crop,
                onError = { failed = true },
            )
        }
    }
}

@Composable
fun ContentArtwork(content: HomeContentItem, modifier: Modifier = Modifier, portrait: Boolean = false) {
    if (content is HomeContentItem.Live) {
        ChannelArtwork(content.channel, modifier)
        return
    }
    val context = LocalContext.current
    val source = if (portrait) content.posterUrl else content.artworkUrl
    val localDrawable = remember(source) { source?.let(context::drawableId) ?: 0 }
    val model: Any? = localDrawable.takeIf { it != 0 }
        ?: source?.takeIf { it.startsWith("https://") || it.startsWith("http://") }
    var failed by remember(content.id, model) { mutableStateOf(false) }
    Box(modifier) {
        if (model == null || failed) {
            ChannelArtPlaceholder(
                categoryId = content.badge,
                modifier = Modifier.fillMaxSize(),
                seed = content.id.hashCode(),
                label = "",
            )
        } else {
            AsyncImage(
                model = ImageRequest.Builder(context).data(model).crossfade(false).build(),
                contentDescription = null,
                modifier = Modifier.fillMaxSize(),
                contentScale = ContentScale.Crop,
                onError = { failed = true },
            )
        }
    }
}

fun channelArtLabel(channel: Channel): String = channel.name.uppercase()

private fun Context.drawableId(key: String): Int = resources.getIdentifier(key, "drawable", packageName)
