package com.tecnocable.go.presentation.screens.trailer

import com.tecnocable.go.presentation.theme.LocalClientLayout
import androidx.compose.ui.text.style.TextOverflow

import android.annotation.SuppressLint
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.view.ViewGroup
import android.webkit.JavascriptInterface
import android.webkit.WebChromeClient
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.LifecycleStartEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.media3.common.MediaItem
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.ui.PlayerView
import androidx.tv.material3.Button
import androidx.tv.material3.Text
import com.tecnocable.go.domain.model.Trailer
import com.tecnocable.go.domain.model.TrailerProvider
import com.tecnocable.go.presentation.theme.TecnocableColors
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

@Composable
fun TrailerRoute(onBack: () -> Unit, viewModel: TrailerViewModel = hiltViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    LifecycleStartEffect(viewModel) {
        viewModel.start()
        onStopOrDispose { viewModel.close() }
    }
    TrailerScreen(state, onBack, viewModel::reload, viewModel::authorizeExternal)
}

@Composable
fun TrailerScreen(state: TrailerUiState, onBack: () -> Unit, onRetry: () -> Unit, authorizeExternal: suspend () -> Boolean = { false }) {
    BackHandler(onBack = onBack)
    val exitFocus = remember { FocusRequester() }
    LaunchedEffect(state) { runCatching { exitFocus.requestFocus() } }
    Column(Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack).padding(horizontal = LocalClientLayout.current.horizontalPadding, vertical = LocalClientLayout.current.verticalPadding), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
            Text(when (state) { is TrailerUiState.Ready -> "Tráiler · ${state.title}"; TrailerUiState.Loading -> "Cargando tráiler"; TrailerUiState.Unavailable -> "Tráiler no disponible" }, color = TecnocableColors.TextPrimary, modifier = Modifier.weight(1f).padding(end = 16.dp), maxLines = 2, overflow = TextOverflow.Ellipsis)
            Button(onClick = onBack, modifier = Modifier.focusRequester(exitFocus)) { Text("Volver") }
        }
        when (state) {
            TrailerUiState.Loading -> Text("Comprobando acceso al contenido…", color = TecnocableColors.TextPrimary)
            TrailerUiState.Unavailable -> {
                Text("El tráiler está deshabilitado o ya no está disponible para este perfil.", color = TecnocableColors.TextPrimary)
                Button(onClick = onRetry) { Text("Reintentar") }
            }
            is TrailerUiState.Ready -> key(state.lifecycle) {
                when (state.trailer.provider) {
                    TrailerProvider.YOUTUBE -> YouTubeTrailer(state.trailer, state.lifecycle, onRetry, authorizeExternal)
                    TrailerProvider.DIRECT -> DirectTrailer(state.trailer, state.lifecycle)
                }
            }
        }
    }
}

private class YouTubeEvents(private val onError: (Int) -> Unit, private val onState: (Int) -> Unit) {
    @JavascriptInterface fun error(code: Int) { onError(code) }
    @JavascriptInterface fun state(code: Int) { onState(code) }
}

@SuppressLint("SetJavaScriptEnabled")
@Composable
private fun YouTubeTrailer(trailer: Trailer, lifecycle: TrailerLifecycle, onRetry: () -> Unit, authorizeExternal: suspend () -> Boolean) {
    if (isUnsupportedYouTubeEmulator(Build.FINGERPRINT)) {
        Text("YouTube no admite este emulador. Comprueba el tráiler en un televisor compatible.", color = TecnocableColors.TextPrimary)
        return
    }
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var error by remember { mutableStateOf<String?>(null) }
    var started by remember { mutableStateOf(false) }
    var openingExternal by remember { mutableStateOf(false) }
    var webView by remember { mutableStateOf<WebView?>(null) }
    val videoId = trailer.videoId ?: return
    val youtubeIntent = remember(videoId) { Intent(Intent.ACTION_VIEW, Uri.parse("https://www.youtube.com/watch?v=$videoId")) }
    val youtubePackage = remember(context) {
        listOf("com.google.android.youtube.tv", "com.google.android.youtube").firstOrNull { name ->
            runCatching { Intent(youtubeIntent).setPackage(name).resolveActivity(context.packageManager) != null }.getOrDefault(false)
        }
    }
    fun fail(code: String, message: String) { lifecycle.error(code); error = message }
    LaunchedEffect(started, error) {
        if (!started && error == null) {
            delay(20000)
            if (!started && error == null) fail("LOAD_TIMEOUT", "YouTube tardó demasiado en iniciar el video. Vuelve a intentarlo.")
        }
    }
    DisposableEffect(error) {
        onDispose {
            webView?.let(::releaseTrailerWebView)
            webView = null
        }
    }
    LifecycleStartEffect(lifecycle) {
        onStopOrDispose {
            lifecycle.close()
            webView?.let(::releaseTrailerWebView)
            webView = null
        }
    }
    YouTubeExternalAction(available = youtubePackage != null, enabled = !openingExternal, onClick = {
        scope.launch {
            openingExternal = true
            try {
                val opened = openExternalTrailer(authorizeExternal, {
                    context.startActivity(Intent(youtubeIntent).setPackage(youtubePackage))
                }, lifecycle)
                if (opened) {
                    webView?.let(::releaseTrailerWebView)
                    webView = null
                } else error = "El tráiler ya no está disponible para este perfil."
            } catch (cancelled: kotlinx.coroutines.CancellationException) {
                throw cancelled
            } catch (_: Exception) {
                error = "No pudimos abrir YouTube."
            } finally { openingExternal = false }
        }
    })
    if (error != null) {
        Text(error.orEmpty(), color = TecnocableColors.TextPrimary)
        Button(onClick = onRetry) { Text("Reintentar") }
        return
    }
    AndroidView(factory = { ctx ->
        try {
            WebView(ctx).apply {
                settings.javaScriptEnabled = true
                settings.domStorageEnabled = true
                settings.mediaPlaybackRequiresUserGesture = false
                webChromeClient = WebChromeClient()
                webViewClient = object : WebViewClient() {
                    override fun onReceivedError(view: WebView?, request: android.webkit.WebResourceRequest?, errorEvent: android.webkit.WebResourceError?) {
                        if (request?.isForMainFrame == true) fail("NETWORK", "No pudimos cargar YouTube. Puedes volver a intentarlo.")
                    }
                }
                addJavascriptInterface(YouTubeEvents({ code -> post {
                    val safeCode = if (code in setOf(2, 5, 100, 101, 150, 153)) "YOUTUBE_$code" else "PLAYER"
                    fail(safeCode, when (code) {
                        100 -> "Este video es privado o ya no existe."
                        101, 150 -> "El propietario no permite insertar este video."
                        153 -> "YouTube no pudo identificar esta aplicación."
                        else -> "YouTube no pudo reproducir el tráiler."
                    })
                } }, { code -> post { if (code == 1) started = true; lifecycle.youtubeState(code) } }), "TecnocableBridge")
                isFocusable = true
                isFocusableInTouchMode = true
                val html = """<!doctype html><html><head><meta name="viewport" content="width=device-width,initial-scale=1"></head><body style="margin:0;background:#000;height:100vh"><div id="player" style="height:100%"></div><script src="https://www.youtube.com/iframe_api"></script><script>function onYouTubeIframeAPIReady(){new YT.Player('player',{width:'100%',height:'100%',videoId:'$videoId',playerVars:{autoplay:1,controls:1,playsinline:1,origin:'https://go.tecnocable.pe'},events:{onStateChange:function(e){TecnocableBridge.state(e.data)},onError:function(e){TecnocableBridge.error(e.data)}}})}</script></body></html>"""
                loadDataWithBaseURL("https://go.tecnocable.pe/", html, "text/html", "UTF-8", null)
                webView = this
                requestFocus()
            }
        } catch (_: Exception) {
            fail("WEBVIEW_UNAVAILABLE", "Este televisor no tiene WebView disponible para YouTube.")
            android.widget.FrameLayout(ctx)
        }
    }, onRelease = { view ->
        if (view is WebView && webView === view) {
            releaseTrailerWebView(view)
            webView = null
        }
    }, modifier = Modifier.fillMaxWidth().height(480.dp))
}

/** Detach first: WebView.destroy must never run while AndroidView still owns its parent. */
internal fun releaseTrailerWebView(view: WebView) {
    (view.parent as? ViewGroup)?.removeView(view)
    view.stopLoading()
    view.loadUrl("about:blank")
    view.removeJavascriptInterface("TecnocableBridge")
    view.removeJavascriptInterface("PreviewBridge")
    view.destroy()
}

@Composable
internal fun YouTubeExternalAction(available: Boolean, enabled: Boolean = true, onClick: () -> Unit) {
    if (!available) return
    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(16.dp), verticalAlignment = Alignment.CenterVertically) {
        Text("Si no ves imagen o no escuchas sonido, puedes salir de Tecnocable y abrir la app YouTube.",
            color = TecnocableColors.TextPrimary, modifier = Modifier.weight(1f))
        Button(onClick = onClick, enabled = enabled) { Text("Abrir en YouTube") }
    }
}

@Composable
private fun DirectTrailer(trailer: Trailer, lifecycle: TrailerLifecycle) {
    val context = LocalContext.current
    var error by remember { mutableStateOf(false) }
    var started by remember { mutableStateOf(false) }
    val player = remember { ExoPlayer.Builder(context).build() }
    LaunchedEffect(started, error) {
        if (!started && !error) { delay(20000); if (!started && !error) { lifecycle.error("LOAD_TIMEOUT"); error = true; player.stop() } }
    }
    LifecycleStartEffect(player) { onStopOrDispose { player.pause(); lifecycle.close() } }
    DisposableEffect(player) {
        val listener = object : Player.Listener {
            override fun onIsPlayingChanged(isPlaying: Boolean) { if (isPlaying) { started = true; lifecycle.start() } }
            override fun onPlaybackStateChanged(playbackState: Int) { if (playbackState == Player.STATE_ENDED) lifecycle.end() }
            override fun onPlayerError(playbackError: PlaybackException) { lifecycle.error("PLAYER"); error = true }
        }
        player.addListener(listener)
        player.setMediaItem(MediaItem.fromUri(trailer.url))
        player.prepare()
        player.playWhenReady = true
        onDispose { lifecycle.close(); player.removeListener(listener); player.stop(); player.release() }
    }
    if (error) Text("No pudimos reproducir el tráiler. Vuelve a intentarlo más tarde.", color = TecnocableColors.TextPrimary)
    else AndroidView(factory = { PlayerView(it).apply { this.player = player; useController = true; requestFocus() } }, modifier = Modifier.fillMaxWidth().height(480.dp))
}
