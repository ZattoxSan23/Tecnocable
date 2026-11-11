package com.tecnocable.go.presentation.screens.player

import androidx.media3.common.C
import androidx.media3.common.TrackGroup
import androidx.media3.common.TrackSelectionParameters

fun isAutomaticVideoQualitySelection(parameters: TrackSelectionParameters): Boolean =
    parameters.overrides.values.none { it.mediaTrackGroup.type == C.TRACK_TYPE_VIDEO }

fun isManuallySelectedVideoQuality(
    parameters: TrackSelectionParameters,
    group: TrackGroup,
    trackIndex: Int,
): Boolean = parameters.overrides[group]?.trackIndices?.contains(trackIndex) == true

fun playerTrackLabel(
    type: Int,
    label: String?,
    language: String?,
    height: Int,
    index: Int,
): String {
    label?.trim()?.takeIf(String::isNotBlank)?.let { return it }
    if (type == C.TRACK_TYPE_VIDEO && height > 0) return "${height}p"
    language?.lowercase()?.let { code ->
        return when (code.substringBefore('-')) {
            "es" -> "Español"
            "en" -> "Inglés"
            "pt" -> "Portugués"
            "fr" -> "Francés"
            else -> code.uppercase()
        }
    }
    return if (type == C.TRACK_TYPE_VIDEO) "Vídeo ${index + 1}" else "Pista ${index + 1}"
}
