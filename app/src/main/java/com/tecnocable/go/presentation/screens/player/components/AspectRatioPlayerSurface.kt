package com.tecnocable.go.presentation.screens.player.components

import android.graphics.Color
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.viewinterop.AndroidView
import androidx.media3.common.Player
import androidx.media3.ui.AspectRatioFrameLayout
import androidx.media3.ui.PlayerView

@Composable
internal fun AspectRatioPlayerSurface(
    player: Player,
    modifier: Modifier = Modifier,
) {
    AndroidView(
        factory = { context ->
            PlayerView(context).apply {
                useController = false
                resizeMode = primaryPlayerResizeMode()
                setShutterBackgroundColor(primaryPlayerShutterColor())
                this.player = player
            }
        },
        modifier = modifier,
        update = { playerView ->
            playerView.resizeMode = primaryPlayerResizeMode()
            playerView.player = player
        },
        onRelease = { playerView ->
            playerView.player = null
        },
    )
}

internal fun primaryPlayerResizeMode(): Int = AspectRatioFrameLayout.RESIZE_MODE_FIT

internal fun primaryPlayerShutterColor(): Int = Color.BLACK
