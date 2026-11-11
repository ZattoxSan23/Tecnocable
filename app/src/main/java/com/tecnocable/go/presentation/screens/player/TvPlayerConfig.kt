package com.tecnocable.go.presentation.screens.player

import android.content.Context
import androidx.annotation.OptIn
import androidx.media3.common.AudioAttributes
import androidx.media3.common.C
import androidx.media3.common.PlaybackException
import androidx.media3.common.util.UnstableApi
import androidx.media3.datasource.DefaultDataSource
import androidx.media3.datasource.DefaultHttpDataSource
import androidx.media3.datasource.HttpDataSource.InvalidResponseCodeException
import androidx.media3.exoplayer.DefaultLoadControl
import androidx.media3.exoplayer.DefaultRenderersFactory
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.source.DefaultMediaSourceFactory
import androidx.media3.exoplayer.hls.HlsMediaSource
import androidx.media3.exoplayer.trackselection.DefaultTrackSelector
import androidx.media3.exoplayer.upstream.DefaultBandwidthMeter
import androidx.media3.exoplayer.upstream.DefaultLoadErrorHandlingPolicy
import androidx.media3.exoplayer.upstream.LoadErrorHandlingPolicy.LoadErrorInfo
import com.tecnocable.go.domain.model.StreamType

internal data class PlayerBufferProfile(
    val minBufferMs: Int,
    val maxBufferMs: Int,
    val bufferForPlaybackMs: Int,
    val bufferForPlaybackAfterRebufferMs: Int,
)

internal enum class PlayerAudioRole { PRIMARY, SILENT_PREVIEW }

internal data class PlayerAudioPolicy(
    val handleAudioFocus: Boolean,
    val audioTrackEnabled: Boolean,
    val volume: Float,
)

internal fun playerAudioPolicy(role: PlayerAudioRole): PlayerAudioPolicy = when (role) {
    PlayerAudioRole.PRIMARY -> PlayerAudioPolicy(
        handleAudioFocus = true,
        audioTrackEnabled = true,
        volume = 1f,
    )
    PlayerAudioRole.SILENT_PREVIEW -> PlayerAudioPolicy(
        handleAudioFocus = false,
        audioTrackEnabled = false,
        volume = 0f,
    )
}

// ===== PREVIEW SLOT MANAGER (Control de previews concurrentes) =====
private const val DEFAULT_MAX_CONCURRENT_PREVIEWS = 1

internal object PreviewSlotManager {
    private var activeCount = 0
    private var maxConcurrent = DEFAULT_MAX_CONCURRENT_PREVIEWS
    private val lock = Any()

    fun setMaxConcurrent(max: Int) {
        synchronized(lock) {
            maxConcurrent = max.coerceAtLeast(1)
        }
    }

    fun getMaxConcurrent(): Int {
        synchronized(lock) { return maxConcurrent }
    }

    fun tryAcquire(): Boolean {
        synchronized(lock) {
            if (activeCount < maxConcurrent) {
                activeCount++
                return true
            }
            return false
        }
    }

    fun release() {
        synchronized(lock) {
            activeCount = maxOf(0, activeCount - 1)
        }
    }

    fun getActiveCount(): Int {
        synchronized(lock) { return activeCount }
    }

    fun getAvailableSlots(): Int {
        synchronized(lock) { return maxConcurrent - activeCount }
    }
}

internal fun shouldAcquirePreviewSlot(hasSlot: Boolean): Boolean = !hasSlot
// ===== FIN PREVIEW SLOT MANAGER =====

internal enum class PlayerRecoveryAction { NONE, REJOIN_LIVE_EDGE, REPREPARE_CURRENT_POSITION }

internal fun playerRecoveryAction(errorCode: Int, isLive: Boolean, attempt: Int): PlayerRecoveryAction {
    if (isLive && attempt < 2 && errorCode in setOf(
            PlaybackException.ERROR_CODE_BEHIND_LIVE_WINDOW,
            PlaybackException.ERROR_CODE_TIMEOUT,
            PlaybackException.ERROR_CODE_IO_UNSPECIFIED,
            PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_FAILED,
            PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_TIMEOUT,
        )
    ) return PlayerRecoveryAction.REJOIN_LIVE_EDGE
    if (attempt < 1 && errorCode in setOf(
            PlaybackException.ERROR_CODE_AUDIO_TRACK_INIT_FAILED,
            PlaybackException.ERROR_CODE_AUDIO_TRACK_WRITE_FAILED,
            PlaybackException.ERROR_CODE_DECODING_RESOURCES_RECLAIMED,
        )
    ) return if (isLive) PlayerRecoveryAction.REJOIN_LIVE_EDGE else PlayerRecoveryAction.REPREPARE_CURRENT_POSITION
    return PlayerRecoveryAction.NONE
}

@OptIn(UnstableApi::class)
internal object TvPlayerConfig {
    private const val USER_AGENT = "TecnocableGO-AndroidTV/1.0"
    private const val LIVE_INITIAL_BITRATE_ESTIMATE_BPS = 5_000_000L

    fun initialBitrateEstimate(streamType: StreamType): Long? = when (streamType) {
        StreamType.HLS -> LIVE_INITIAL_BITRATE_ESTIMATE_BPS
        StreamType.DASH,
        StreamType.PROGRESSIVE,
        StreamType.UNKNOWN,
        -> null
    }

    fun bufferProfile(streamType: StreamType): PlayerBufferProfile = when (streamType) {
        StreamType.HLS -> PlayerBufferProfile(
            minBufferMs = 8_000,
            maxBufferMs = 20_000,
            bufferForPlaybackMs = 2_500,
            bufferForPlaybackAfterRebufferMs = 5_000,
        )
        StreamType.DASH,
        StreamType.PROGRESSIVE,
        StreamType.UNKNOWN,
        -> PlayerBufferProfile(
            minBufferMs = 12_000,
            maxBufferMs = 28_000,
            bufferForPlaybackMs = 3_000,
            bufferForPlaybackAfterRebufferMs = 6_000,
        )
    }

    fun createPlayer(
        context: Context,
        streamType: StreamType,
        audioRole: PlayerAudioRole = PlayerAudioRole.PRIMARY,
    ): ExoPlayer {
        val applicationContext = context.applicationContext
        val bandwidthMeter = initialBitrateEstimate(streamType)?.let { estimate ->
            DefaultBandwidthMeter.Builder(applicationContext)
                .setInitialBitrateEstimate(estimate)
                .build()
        } ?: DefaultBandwidthMeter.getSingletonInstance(applicationContext)
        val httpDataSourceFactory = DefaultHttpDataSource.Factory()
            .setUserAgent(USER_AGENT)
            .setConnectTimeoutMs(10_000)
            .setReadTimeoutMs(30_000)
            .setAllowCrossProtocolRedirects(false)
            .setTransferListener(bandwidthMeter)
        val dataSourceFactory = DefaultDataSource.Factory(applicationContext, httpDataSourceFactory)
        val errorPolicy = TvLoadErrorPolicy()
        val audioPolicy = playerAudioPolicy(audioRole)
        val mediaSourceFactory = if (streamType == StreamType.HLS) {
            HlsMediaSource.Factory(dataSourceFactory)
                .setAllowChunklessPreparation(true)
                .setLoadErrorHandlingPolicy(errorPolicy)
        } else {
            DefaultMediaSourceFactory(dataSourceFactory).setLoadErrorHandlingPolicy(errorPolicy)
        }
        val trackSelector = DefaultTrackSelector(applicationContext).apply {
            setParameters(
                buildUponParameters()
                    .setPreferredAudioLanguages("es", "spa", "und")
                    .setTrackTypeDisabled(C.TRACK_TYPE_AUDIO, !audioPolicy.audioTrackEnabled)
                    .setConstrainAudioChannelCountToDeviceCapabilities(true)
                    .setAllowVideoMixedMimeTypeAdaptiveness(true)
                    .setAllowVideoNonSeamlessAdaptiveness(true),
            )
        }
        val profile = bufferProfile(streamType)
        val loadControl = DefaultLoadControl.Builder()
            .setBufferDurationsMs(
                profile.minBufferMs,
                profile.maxBufferMs,
                profile.bufferForPlaybackMs,
                profile.bufferForPlaybackAfterRebufferMs,
            )
            .build()
        val audioAttributes = AudioAttributes.Builder()
            .setUsage(C.USAGE_MEDIA)
            .setContentType(C.AUDIO_CONTENT_TYPE_MOVIE)
            .build()
        return ExoPlayer.Builder(applicationContext)
            .setRenderersFactory(DefaultRenderersFactory(applicationContext).setEnableDecoderFallback(true))
            .setTrackSelector(trackSelector)
            .setLoadControl(loadControl)
            .setBandwidthMeter(bandwidthMeter)
            .setMediaSourceFactory(mediaSourceFactory)
            .setAudioAttributes(audioAttributes, audioPolicy.handleAudioFocus)
            .setSeekBackIncrementMs(10_000)
            .setSeekForwardIncrementMs(10_000)
            .build()
            .apply { volume = audioPolicy.volume }
    }
}

@OptIn(UnstableApi::class)
internal class TvLoadErrorPolicy : DefaultLoadErrorHandlingPolicy() {
    override fun getRetryDelayMsFor(loadErrorInfo: LoadErrorInfo): Long {
        val httpStatus = (loadErrorInfo.exception as? InvalidResponseCodeException)?.responseCode
        return retryDelayMs(loadErrorInfo.errorCount, httpStatus)
    }

    companion object {
        fun retryDelayMs(errorCount: Int, httpStatus: Int?): Long {
            if (httpStatus in setOf(401, 403, 404, 410)) return C.TIME_UNSET
            return ((errorCount - 1).coerceAtLeast(0) * 1_000L).coerceAtMost(5_000L)
        }
    }
}

/** Protocol is authoritative for opaque private URLs; UNKNOWN preserves Media3 inference. */
internal fun playbackMimeType(streamType: StreamType): String? = when (streamType) {
    StreamType.HLS -> androidx.media3.common.MimeTypes.APPLICATION_M3U8
    StreamType.DASH -> androidx.media3.common.MimeTypes.APPLICATION_MPD
    StreamType.PROGRESSIVE -> androidx.media3.common.MimeTypes.VIDEO_MP4
    StreamType.UNKNOWN -> null
}
