package com.tecnocable.go.presentation.screens.home.components

import android.annotation.SuppressLint
import android.os.Build
import android.view.View
import android.webkit.JavascriptInterface
import android.webkit.WebChromeClient
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.FrameLayout
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.viewinterop.AndroidView
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.currentStateAsState
import com.tecnocable.go.domain.model.Trailer
import com.tecnocable.go.domain.model.TrailerProvider
import com.tecnocable.go.presentation.screens.player.PreviewSlotManager
import com.tecnocable.go.presentation.screens.trailer.releaseTrailerWebView
import com.tecnocable.go.presentation.screens.trailer.isUnsupportedYouTubeEmulator
import kotlinx.coroutines.delay

@Composable
internal fun TrailerThumbnailPreview(trailer: Trailer, modifier: Modifier = Modifier, dwellTimeMs: Long = 650L, fallback: Trailer? = null) {
    val useFallback = remember(trailer.url, fallback?.url) { mutableStateOf(false) }
    val selected = if (useFallback.value) fallback ?: return else trailer
    when (selected.provider) {
        TrailerProvider.DIRECT -> PosterPreviewPlayer(selected.url, modifier, dwellTimeMs, onPlaybackError = { useFallback.value = true })
        TrailerProvider.YOUTUBE -> YouTubeThumbnailPreview(selected, modifier, dwellTimeMs)
    }
}

private class ThumbnailEvents(private val onState: (Int) -> Unit, private val onError: () -> Unit) {
    @JavascriptInterface fun state(value: Int) = onState(value)
    @JavascriptInterface fun error(@Suppress("UNUSED_PARAMETER") value: Int) = onError()
}

@SuppressLint("SetJavaScriptEnabled")
@Composable
private fun YouTubeThumbnailPreview(trailer: Trailer, modifier: Modifier, dwellTimeMs: Long) {
    if (isUnsupportedYouTubeEmulator(Build.FINGERPRINT)) return
    val videoId = trailer.videoId ?: return
    val lifecycle by LocalLifecycleOwner.current.lifecycle.currentStateAsState()
    if (!lifecycle.isAtLeast(Lifecycle.State.RESUMED)) return
    val hasSlot = remember(videoId) { mutableStateOf(false) }
    val playing = remember(videoId) { mutableStateOf(false) }
    val failed = remember(videoId) { mutableStateOf(false) }

    DisposableEffect(videoId) {
        onDispose {
            if (hasSlot.value) {
                hasSlot.value = false
                PreviewSlotManager.release()
            }
        }
    }
    LaunchedEffect(videoId, dwellTimeMs) {
        delay(dwellTimeMs)
        while (!PreviewSlotManager.tryAcquire()) delay(100)
        hasSlot.value = true
    }
    LaunchedEffect(failed.value) {
        if (failed.value && hasSlot.value) {
            hasSlot.value = false
            PreviewSlotManager.release()
        }
    }
    LaunchedEffect(videoId, hasSlot.value, playing.value, failed.value) {
        if (hasSlot.value && !playing.value && !failed.value) {
            delay(20_000)
            if (!playing.value) failed.value = true
        }
    }
    if (!hasSlot.value || failed.value) return

    AndroidView<View>(factory = { ctx ->
        try { WebView(ctx).apply {
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = true
            settings.mediaPlaybackRequiresUserGesture = false
            webChromeClient = WebChromeClient()
            webViewClient = object : WebViewClient() {
                override fun onReceivedError(view: WebView?, request: android.webkit.WebResourceRequest?, error: android.webkit.WebResourceError?) {
                    if (request?.isForMainFrame == true) failed.value = true
                }
            }
            isFocusable = false
            isFocusableInTouchMode = false
            setBackgroundColor(android.graphics.Color.TRANSPARENT)
            addJavascriptInterface(ThumbnailEvents({ state -> post { playing.value = state == 1 } }, { post { failed.value = true } }), "PreviewBridge")
            val html = """<!doctype html><html><head><meta name="viewport" content="width=device-width,initial-scale=1"></head><body style="margin:0;background:#000;overflow:hidden"><div id="player" style="width:100vw;height:100vh"></div><script src="https://www.youtube.com/iframe_api"></script><script>function onYouTubeIframeAPIReady(){new YT.Player('player',{width:'100%',height:'100%',videoId:'$videoId',playerVars:{autoplay:1,mute:1,controls:0,playsinline:1,disablekb:1,origin:'https://go.tecnocable.pe'},events:{onReady:function(e){e.target.mute();e.target.playVideo()},onStateChange:function(e){PreviewBridge.state(e.data)},onError:function(e){PreviewBridge.error(e.data)},onAutoplayBlocked:function(){PreviewBridge.error(0)}}})}</script></body></html>"""
            loadDataWithBaseURL("https://go.tecnocable.pe/", html, "text/html", "UTF-8", null)
        } } catch (_: Exception) {
            failed.value = true
            FrameLayout(ctx)
        }
    }, onRelease = { (it as? WebView)?.let(::releaseTrailerWebView) }, modifier = modifier.fillMaxSize().alpha(if (playing.value) 1f else 0f))
}
