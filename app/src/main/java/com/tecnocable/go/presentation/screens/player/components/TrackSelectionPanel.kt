@file:androidx.annotation.OptIn(androidx.media3.common.util.UnstableApi::class)

package com.tecnocable.go.presentation.screens.player.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import androidx.media3.common.C
import androidx.media3.common.Player
import androidx.media3.common.TrackSelectionOverride
import androidx.media3.common.Tracks
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing

private data class TrackChoice(val group: Tracks.Group, val trackIndex: Int, val label: String)

@Composable
fun TrackSelectionPanel(player: Player, isLive: Boolean, onDismiss: () -> Unit) {
    var selectionVersion by remember { mutableIntStateOf(0) }
    val firstFocus = remember { FocusRequester() }
    val tracks = player.currentTracks
    val audio = remember(tracks, selectionVersion) { trackChoices(tracks, C.TRACK_TYPE_AUDIO) }
    val subtitles = remember(tracks, selectionVersion) { trackChoices(tracks, C.TRACK_TYPE_TEXT) }
    val video = remember(tracks, selectionVersion) { trackChoices(tracks, C.TRACK_TYPE_VIDEO) }
    LaunchedEffect(Unit) { firstFocus.requestFocus() }

    Box(Modifier.fillMaxSize().background(Color.Black.copy(alpha = .45f)).testTag("player-track-panel")) {
        LazyColumn(
            modifier = Modifier
                .align(Alignment.CenterEnd)
                .width(460.dp)
                .fillMaxHeight()
                .background(TecnocableColors.Night900.copy(alpha = .98f))
                .padding(TecnocableSpacing.lg),
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
        ) {
            item {
                Text("Audio y reproducción", color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.headlineSmall)
            }
            item {
                PanelButton("Cerrar", Modifier.focusRequester(firstFocus), onDismiss)
            }
            if (audio.isNotEmpty()) {
                item { SectionTitle("Audio") }
                item { PanelButton("Automático") { clearOverride(player, C.TRACK_TYPE_AUDIO); selectionVersion++ } }
                items(audio, key = { "audio-${it.group.mediaTrackGroup.id}-${it.trackIndex}" }) { choice ->
                    PanelButton(choice.label) { selectTrack(player, C.TRACK_TYPE_AUDIO, choice); selectionVersion++ }
                }
            }
            if (subtitles.isNotEmpty()) {
                item { SectionTitle("Subtítulos") }
                item { PanelButton("Desactivados") { disableType(player, C.TRACK_TYPE_TEXT); selectionVersion++ } }
                items(subtitles, key = { "text-${it.group.mediaTrackGroup.id}-${it.trackIndex}" }) { choice ->
                    PanelButton(choice.label) { selectTrack(player, C.TRACK_TYPE_TEXT, choice); selectionVersion++ }
                }
            }
            if (video.size > 1) {
                item { SectionTitle("Calidad") }
                item { PanelButton("Automática") { clearOverride(player, C.TRACK_TYPE_VIDEO); selectionVersion++ } }
                items(video, key = { "video-${it.group.mediaTrackGroup.id}-${it.trackIndex}" }) { choice ->
                    PanelButton(choice.label) { selectTrack(player, C.TRACK_TYPE_VIDEO, choice); selectionVersion++ }
                }
            }
            if (!isLive) {
                item { SectionTitle("Velocidad") }
                items(listOf(.5f, .75f, 1f, 1.25f, 1.5f, 2f)) { speed ->
                    PanelButton(if (speed == 1f) "Normal" else "${speed}x") { player.setPlaybackSpeed(speed) }
                }
            }
        }
    }
}

private fun trackChoices(tracks: Tracks, type: Int): List<TrackChoice> = tracks.groups
    .filter { it.type == type }
    .flatMap { group ->
        (0 until group.length).filter(group::isTrackSupported).map { index ->
            val format = group.getTrackFormat(index)
            val label = when (type) {
                C.TRACK_TYPE_VIDEO -> format.height.takeIf { it > 0 }?.let { "${it}p" } ?: format.label ?: "Video ${index + 1}"
                else -> format.label ?: format.language?.uppercase() ?: "Pista ${index + 1}"
            }
            TrackChoice(group, index, label)
        }
    }

private fun selectTrack(player: Player, type: Int, choice: TrackChoice) {
    player.trackSelectionParameters = player.trackSelectionParameters.buildUpon()
        .setTrackTypeDisabled(type, false)
        .clearOverridesOfType(type)
        .addOverride(TrackSelectionOverride(choice.group.mediaTrackGroup, choice.trackIndex))
        .build()
}

private fun clearOverride(player: Player, type: Int) {
    player.trackSelectionParameters = player.trackSelectionParameters.buildUpon()
        .setTrackTypeDisabled(type, false)
        .clearOverridesOfType(type)
        .build()
}

private fun disableType(player: Player, type: Int) {
    player.trackSelectionParameters = player.trackSelectionParameters.buildUpon()
        .clearOverridesOfType(type)
        .setTrackTypeDisabled(type, true)
        .build()
}

@Composable private fun SectionTitle(text: String) {
    Text(text, color = TecnocableColors.Cyan300, style = MaterialTheme.typography.titleMedium, modifier = Modifier.padding(top = TecnocableSpacing.sm))
}

@Composable private fun PanelButton(label: String, modifier: Modifier = Modifier, onClick: () -> Unit) {
    Button(
        onClick = onClick,
        modifier = modifier.fillMaxWidth(),
        colors = ButtonDefaults.colors(
            containerColor = Color.Transparent,
            contentColor = TecnocableColors.TextSecondary,
            focusedContainerColor = TecnocableColors.TextPrimary,
            focusedContentColor = TecnocableColors.Night950,
        ),
    ) { Text(label, modifier = Modifier.fillMaxWidth()) }
}
