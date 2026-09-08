package com.tecnocable.go.presentation.screens.home.components

import androidx.annotation.OptIn
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.media3.common.MediaItem
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import androidx.media3.ui.compose.PlayerSurface
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.presentation.screens.player.PlayerAudioRole
import com.tecnocable.go.presentation.screens.player.PreviewSlotManager
import com.tecnocable.go.presentation.screens.player.TvPlayerConfig
import com.tecnocable.go.presentation.screens.player.shouldAcquirePreviewSlot
import kotlinx.coroutines.delay

@OptIn(UnstableApi::class)
@Composable
fun PosterPreviewPlayer(
    previewUrl: String,
    modifier: Modifier = Modifier,
    dwellTimeMs: Long = 650L,
) {
    if (!PreviewPlaybackPolicy.catalogPreviewsEnabled) return

    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val player = remember(previewUrl) {
        TvPlayerConfig.createPlayer(
            context = context.applicationContext,
            streamType = StreamType.UNKNOWN,
            audioRole = PlayerAudioRole.SILENT_PREVIEW,
        ).apply {
            repeatMode = Player.REPEAT_MODE_ONE
        }
    }
    val hasSlot = remember { mutableStateOf(false) }

    DisposableEffect(player, lifecycleOwner) {
        val lifecycleObserver = LifecycleEventObserver { _, event ->
            when (event) {
                Lifecycle.Event.ON_START -> if (player.mediaItemCount > 0) player.play()
                Lifecycle.Event.ON_PAUSE,
                Lifecycle.Event.ON_STOP,
                -> player.pause()
                else -> Unit
            }
        }
        lifecycleOwner.lifecycle.addObserver(lifecycleObserver)
        onDispose {
            lifecycleOwner.lifecycle.removeObserver(lifecycleObserver)
            player.release()
        }
    }

    LaunchedEffect(player, previewUrl, dwellTimeMs) {
        if (shouldAcquirePreviewSlot(hasSlot.value)) {
            hasSlot.value = PreviewSlotManager.tryAcquire()
        }
        if (!hasSlot.value) {
            return@LaunchedEffect
        }
        delay(dwellTimeMs)
        player.setMediaItem(MediaItem.fromUri(previewUrl))
        player.prepare()
        player.play()
    }

    DisposableEffect(hasSlot.value) {
        onDispose {
            if (hasSlot.value) {
                PreviewSlotManager.release()
            }
        }
    }

    PlayerSurface(
        player = player,
        modifier = modifier.fillMaxSize(),
    )
}
