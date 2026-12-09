package com.tecnocable.go.presentation.screens.home.components

import androidx.annotation.OptIn
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.platform.LocalContext
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.currentStateAsState
import androidx.media3.common.MediaItem
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import androidx.media3.ui.compose.PlayerSurface
import androidx.media3.ui.compose.SURFACE_TYPE_TEXTURE_VIEW
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.presentation.screens.player.PlayerAudioRole
import com.tecnocable.go.presentation.screens.player.PreviewSlotManager
import com.tecnocable.go.presentation.screens.player.TvPlayerConfig
import kotlinx.coroutines.delay

@OptIn(UnstableApi::class)
@Composable
fun PosterPreviewPlayer(
    previewUrl: String,
    modifier: Modifier = Modifier,
    dwellTimeMs: Long = 650L,
    streamType: StreamType = StreamType.UNKNOWN,
    onPlaybackError: () -> Unit = {},
) {
    if (!PreviewPlaybackPolicy.catalogPreviewsEnabled || previewUrl.isBlank()) return

    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val lifecycleState by lifecycleOwner.lifecycle.currentStateAsState()
    if (!lifecycleState.isAtLeast(Lifecycle.State.RESUMED)) return

    val currentOnPlaybackError by rememberUpdatedState(onPlaybackError)
    val player = remember(previewUrl, streamType) {
        TvPlayerConfig.createPlayer(
            context = context.applicationContext,
            streamType = streamType,
            audioRole = PlayerAudioRole.SILENT_PREVIEW,
        ).apply {
            repeatMode = Player.REPEAT_MODE_ONE
        }
    }
    val hasSlot = remember(player) { mutableStateOf(false) }
    val firstFrameReady = remember(player) { mutableStateOf(false) }

    DisposableEffect(player) {
        val listener = object : Player.Listener {
            override fun onRenderedFirstFrame() {
                firstFrameReady.value = true
            }

            override fun onPlayerError(error: PlaybackException) {
                firstFrameReady.value = false
                player.stop()
                player.clearMediaItems()
                currentOnPlaybackError()
                if (hasSlot.value) {
                    hasSlot.value = false
                    PreviewSlotManager.release()
                }
            }
        }
        player.addListener(listener)
        onDispose {
            player.removeListener(listener)
            player.pause()
            player.clearMediaItems()
            player.release()
            if (hasSlot.value) {
                hasSlot.value = false
                PreviewSlotManager.release()
            }
        }
    }

    LaunchedEffect(player, previewUrl, dwellTimeMs) {
        delay(dwellTimeMs)
        // Wait for the previous focused preview to finish disposing its lease.
        if (!hasSlot.value) {
            while (!PreviewSlotManager.tryAcquire()) delay(100)
            hasSlot.value = true
        }
        player.setMediaItem(MediaItem.fromUri(previewUrl))
        player.prepare()
        player.play()
    }

    PlayerSurface(
        player = player,
        modifier = modifier.fillMaxSize().alpha(if (firstFrameReady.value) 1f else 0f),
        // TextureView follows card clipping, size animation and artwork fallback.
        surfaceType = SURFACE_TYPE_TEXTURE_VIEW,
    )
}
