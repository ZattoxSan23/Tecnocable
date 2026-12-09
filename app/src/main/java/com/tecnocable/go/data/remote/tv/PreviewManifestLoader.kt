package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.BuildConfig
import com.tecnocable.go.domain.model.PreviewThumbnailCue
import javax.inject.Inject
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.OkHttpClient
import okhttp3.Request

fun interface PreviewManifestLoader {
    suspend fun load(vttUrl: String): List<PreviewThumbnailCue>
}

class HttpPreviewManifestLoader @Inject constructor(private val client: OkHttpClient) : PreviewManifestLoader {
    override suspend fun load(vttUrl: String): List<PreviewThumbnailCue> = withContext(Dispatchers.IO) {
        val absolute = BuildConfig.API_BASE_URL.toHttpUrl().resolve(vttUrl) ?: return@withContext emptyList()
        runCatching {
            client.newCall(Request.Builder().url(absolute).build()).execute().use { response ->
                if (!response.isSuccessful) return@use emptyList()
                parsePreviewManifest(response.body.string(), absolute.toString())
            }
        }.getOrDefault(emptyList())
    }
}

internal fun parsePreviewManifest(text: String, manifestUrl: String): List<PreviewThumbnailCue> {
    val base = runCatching { manifestUrl.toHttpUrl() }.getOrNull() ?: return emptyList()
    val lines = text.lineSequence().map(String::trim).filter(String::isNotEmpty).toList()
    val cues = mutableListOf<PreviewThumbnailCue>()
    for (index in lines.indices) {
        val timing = lines[index].takeIf { " --> " in it } ?: continue
        val image = lines.getOrNull(index + 1) ?: continue
        val times = timing.split(" --> ", limit = 2)
        val imageParts = image.split("#xywh=", limit = 2)
        val coordinates = imageParts.getOrNull(1)?.split(',')?.mapNotNull(String::toIntOrNull) ?: continue
        if (coordinates.size != 4) continue
        val resolved = base.resolve(imageParts[0]) ?: continue
        cues += PreviewThumbnailCue(
            startMs = parseVttTime(times[0]) ?: continue,
            endMs = parseVttTime(times[1]) ?: continue,
            imageUrl = resolved.toString(),
            x = coordinates[0], y = coordinates[1], width = coordinates[2], height = coordinates[3],
        )
    }
    if (cues.isEmpty()) return emptyList()
    val sheetWidth = cues.maxOf { it.x + it.width }
    val sheetHeight = cues.maxOf { it.y + it.height }
    return cues.map { it.copy(sheetWidth = sheetWidth, sheetHeight = sheetHeight) }
}

private fun parseVttTime(value: String): Long? {
    val parts = value.split(':')
    if (parts.size != 3) return null
    val seconds = parts[2].toDoubleOrNull() ?: return null
    return ((parts[0].toLongOrNull() ?: return null) * 3_600_000L) +
        ((parts[1].toLongOrNull() ?: return null) * 60_000L) + (seconds * 1_000).toLong()
}
