package com.tecnocable.go.domain.model

import java.net.URI

enum class TrailerProvider { YOUTUBE, DIRECT }

data class Trailer(val provider: TrailerProvider, val videoId: String?, val url: String, val status: String) {
    companion object {
        fun fromApi(provider: String, videoId: String?, url: String?, status: String): Trailer? {
            if (status == "DISABLED") return null
            val parsed = runCatching { URI(url ?: "") }.getOrNull() ?: return null
            if (parsed.scheme != "https" || parsed.userInfo != null || parsed.fragment != null || parsed.port != -1) return null
            return when (provider) {
                "YOUTUBE" -> {
                    if (videoId?.matches(Regex("[A-Za-z0-9_-]{11}")) != true || parsed.host !in setOf("youtube.com", "www.youtube.com")) null
                    else Trailer(TrailerProvider.YOUTUBE, videoId, "https://www.youtube.com/watch?v=$videoId", status)
                }
                "DIRECT" -> {
                    if (parsed.host.isNullOrBlank() || !parsed.path.endsWith(".mp4", true) && !parsed.path.endsWith(".m3u8", true)) null
                    else Trailer(TrailerProvider.DIRECT, null, url!!, status)
                }
                else -> null
            }
        }
    }
}
