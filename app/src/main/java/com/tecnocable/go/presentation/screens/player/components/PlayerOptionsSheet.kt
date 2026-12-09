@file:androidx.annotation.OptIn(androidx.media3.common.util.UnstableApi::class)

package com.tecnocable.go.presentation.screens.player.components

import com.tecnocable.go.presentation.theme.LocalClientLayout
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.media3.common.C
import androidx.media3.common.Player
import androidx.media3.common.TrackSelectionOverride
import androidx.media3.common.TrackSelectionParameters
import androidx.media3.common.Tracks
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.player.PlayerContent
import com.tecnocable.go.presentation.screens.player.PlayerOptionsSection
import com.tecnocable.go.presentation.screens.player.canOfferPlaybackSpeed
import com.tecnocable.go.presentation.screens.player.chromeCapabilities
import com.tecnocable.go.presentation.screens.player.isSelectedSpeed
import com.tecnocable.go.presentation.screens.player.isAutomaticVideoQualitySelection
import com.tecnocable.go.presentation.screens.player.isManuallySelectedVideoQuality
import com.tecnocable.go.presentation.screens.player.playerTrackLabel
import com.tecnocable.go.presentation.screens.player.tvSpeedOptions
import com.tecnocable.go.presentation.theme.TecnocableColors

private data class OptionTrackChoice(
    val group: Tracks.Group,
    val trackIndex: Int,
    val label: String,
    val selected: Boolean,
)

internal data class PlayerTrackSnapshot(
    val tracks: Tracks,
    val speed: Float,
    val parameters: TrackSelectionParameters,
)

@Composable
fun PlayerOptionsSheet(
    player: Player,
    content: PlayerContent,
    initialSection: PlayerOptionsSection,
    onDismiss: () -> Unit,
) {
    val snapshot = rememberPlayerTrackSnapshot(player)
    val speedAvailable = canOfferPlaybackSpeed(
        content.isLive,
        player.isCommandAvailable(Player.COMMAND_SET_SPEED_AND_PITCH),
    )
    val availableSections = buildList {
        if (speedAvailable) add(PlayerOptionsSection.SPEED)
        add(PlayerOptionsSection.AUDIO_AND_SUBTITLES)
        if (content.chromeCapabilities().showMoreOptions) add(PlayerOptionsSection.MORE_OPTIONS)
    }
    var selectedSection by remember(initialSection, content.isLive, speedAvailable) {
        mutableStateOf(initialSection.takeIf(availableSections::contains) ?: PlayerOptionsSection.AUDIO_AND_SUBTITLES)
    }
    val sectionFocusRequesters = remember {
        PlayerOptionsSection.entries.associateWith { FocusRequester() }
    }
    val sectionContentFocusRequesters = remember {
        PlayerOptionsSection.entries.associateWith { FocusRequester() }
    }
    val audio = remember(snapshot.tracks) { trackChoices(snapshot.tracks, C.TRACK_TYPE_AUDIO) }
    val subtitles = remember(snapshot.tracks) { trackChoices(snapshot.tracks, C.TRACK_TYPE_TEXT) }
    val video = remember(snapshot.tracks) { trackChoices(snapshot.tracks, C.TRACK_TYPE_VIDEO) }

    LaunchedEffect(initialSection, content.isLive, speedAvailable) {
        runCatching { sectionFocusRequesters.getValue(selectedSection).requestFocus() }
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Color.Black.copy(alpha = .28f))
            .testTag("player-options-scrim"),
    ) {
        Column(
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .fillMaxWidth(if (LocalClientLayout.current.compact) .96f else .86f)
                .widthIn(max = 1_120.dp)
                .heightIn(max = (LocalClientLayout.current.height - 32.dp).coerceIn(180.dp, 420.dp))
                .padding(bottom = 16.dp)
                .clip(MaterialTheme.shapes.medium)
                .background(TecnocableColors.StreamingBlack.copy(alpha = .96f))
                .padding(horizontal = LocalClientLayout.current.horizontalPadding, vertical = 16.dp)
                .testTag("player-options-sheet"),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = stringResource(R.string.player_options_title),
                    color = TecnocableColors.TextPrimary,
                    style = MaterialTheme.typography.titleLarge,
                )
                PlayerOptionButton(
                    label = stringResource(R.string.player_options_close),
                    onClick = onDismiss,
                )
            }
            Row(Modifier.horizontalScroll(rememberScrollState()).padding(vertical = 4.dp), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                availableSections.forEach { section ->
                    PlayerOptionButton(
                        label = section.label(),
                        selected = selectedSection == section,
                        tag = "player-options-section-${section.name}",
                        modifier = Modifier
                            .focusRequester(sectionFocusRequesters.getValue(section))
                            .focusProperties { down = sectionContentFocusRequesters.getValue(section) },
                        onClick = { selectedSection = section },
                    )
                }
            }
            when (selectedSection) {
                PlayerOptionsSection.SPEED -> SpeedOptions(
                    player = player,
                    currentSpeed = snapshot.speed,
                    firstOptionFocusRequester = sectionContentFocusRequesters.getValue(PlayerOptionsSection.SPEED),
                )
                PlayerOptionsSection.AUDIO_AND_SUBTITLES -> AudioAndSubtitleOptions(
                    player = player,
                    audio = audio,
                    subtitles = subtitles,
                    firstOptionFocusRequester = sectionContentFocusRequesters.getValue(PlayerOptionsSection.AUDIO_AND_SUBTITLES),
                )
                PlayerOptionsSection.MORE_OPTIONS -> VideoQualityOptions(
                    player = player,
                    video = video,
                    parameters = snapshot.parameters,
                    firstOptionFocusRequester = sectionContentFocusRequesters.getValue(PlayerOptionsSection.MORE_OPTIONS),
                )
            }
        }
    }
}

@Composable
private fun SpeedOptions(
    player: Player,
    currentSpeed: Float,
    firstOptionFocusRequester: FocusRequester,
) {
    Column(
        modifier = Modifier.testTag("player-options-speed"),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Text(
            text = stringResource(R.string.player_options_speed),
            color = TecnocableColors.TextSecondary,
            style = MaterialTheme.typography.labelLarge,
        )
        Row(Modifier.horizontalScroll(rememberScrollState()).padding(vertical = 4.dp), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            tvSpeedOptions().forEachIndexed { index, option ->
                PlayerOptionButton(
                    label = option.speedLabel(),
                    selected = isSelectedSpeed(currentSpeed, option.speed),
                    tag = "player-speed-${option.speed}",
                    modifier = if (index == 0) Modifier.focusRequester(firstOptionFocusRequester) else Modifier,
                    onClick = {
                        player.playbackParameters = player.playbackParameters.withSpeed(option.speed)
                    },
                )
            }
        }
    }
}

@Composable
private fun AudioAndSubtitleOptions(
    player: Player,
    audio: List<OptionTrackChoice>,
    subtitles: List<OptionTrackChoice>,
    firstOptionFocusRequester: FocusRequester,
) {
    LazyColumn(
        modifier = Modifier.testTag("player-options-audio-subtitles"),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        item { OptionSectionTitle(stringResource(R.string.player_options_audio)) }
        if (audio.isEmpty()) {
            item { EmptyOptionLabel(stringResource(R.string.player_options_audio_unavailable)) }
        } else {
            item {
                PlayerOptionButton(
                    label = stringResource(R.string.player_options_automatic),
                    selected = audio.none { it.selected },
                    modifier = Modifier.focusRequester(firstOptionFocusRequester),
                    onClick = { clearOverride(player, C.TRACK_TYPE_AUDIO) },
                )
            }
            items(audio, key = { "audio-${it.group.mediaTrackGroup.id}-${it.trackIndex}" }) { choice ->
                PlayerOptionButton(
                    label = choice.label,
                    selected = choice.selected,
                    onClick = { selectTrack(player, C.TRACK_TYPE_AUDIO, choice) },
                )
            }
        }
        if (subtitles.isNotEmpty()) {
            item { OptionSectionTitle(stringResource(R.string.player_options_subtitles)) }
            item {
                PlayerOptionButton(
                    label = stringResource(R.string.player_options_disabled),
                    selected = subtitles.none { it.selected },
                    modifier = if (audio.isEmpty()) Modifier.focusRequester(firstOptionFocusRequester) else Modifier,
                    onClick = { disableType(player, C.TRACK_TYPE_TEXT) },
                )
            }
            items(subtitles, key = { "text-${it.group.mediaTrackGroup.id}-${it.trackIndex}" }) { choice ->
                PlayerOptionButton(
                    label = choice.label,
                    selected = choice.selected,
                    onClick = { selectTrack(player, C.TRACK_TYPE_TEXT, choice) },
                )
            }
        }
    }
}

@Composable
private fun VideoQualityOptions(
    player: Player,
    video: List<OptionTrackChoice>,
    parameters: TrackSelectionParameters,
    firstOptionFocusRequester: FocusRequester,
) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        OptionSectionTitle(stringResource(R.string.player_options_quality))
        if (video.isEmpty()) {
            EmptyOptionLabel(stringResource(R.string.player_options_quality_unavailable))
        } else if (video.size == 1) {
            EmptyOptionLabel(stringResource(R.string.player_options_quality_fixed, video.first().label))
        } else {
            LazyColumn(
                modifier = Modifier.heightIn(max = 220.dp),
                verticalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                item {
                    PlayerOptionButton(
                        label = stringResource(R.string.player_options_automatic),
                        selected = isAutomaticVideoQualitySelection(parameters),
                        tag = "player-quality-auto",
                        modifier = Modifier.focusRequester(firstOptionFocusRequester),
                        onClick = { clearOverride(player, C.TRACK_TYPE_VIDEO) },
                    )
                }
                items(video) { choice ->
                    PlayerOptionButton(
                        label = choice.label,
                        selected = isManuallySelectedVideoQuality(parameters, choice.group.mediaTrackGroup, choice.trackIndex),
                        onClick = { selectTrack(player, C.TRACK_TYPE_VIDEO, choice) },
                    )
                }
            }
        }
    }
}

@Composable
private fun OptionSectionTitle(text: String) {
    Text(
        text = text,
        color = TecnocableColors.TextSecondary,
        style = MaterialTheme.typography.labelLarge.copy(fontWeight = FontWeight.Medium),
    )
}

@Composable
private fun EmptyOptionLabel(text: String) {
    Text(
        text = text,
        color = TecnocableColors.TextMuted,
        style = MaterialTheme.typography.bodySmall,
    )
}

@Composable
private fun PlayerOptionButton(
    label: String,
    modifier: Modifier = Modifier,
    selected: Boolean = false,
    tag: String? = null,
    onClick: () -> Unit,
) {
    var focused by remember { mutableStateOf(false) }
    val selectionModifier = when {
        focused -> Modifier
            .background(TecnocableColors.Cyan400.copy(alpha = .18f), MaterialTheme.shapes.small)
            .border(2.dp, TecnocableColors.Cyan400, MaterialTheme.shapes.small)
        selected -> Modifier.background(TecnocableColors.Cyan400.copy(alpha = .16f), MaterialTheme.shapes.small)
        else -> Modifier
    }
    Button(
        onClick = onClick,
        modifier = modifier
            .heightIn(min = 48.dp)
            .onFocusChanged { focused = it.isFocused }
            .then(selectionModifier)
            .then(if (tag == null) Modifier else Modifier.testTag(tag)),
        colors = ButtonDefaults.colors(
            containerColor = Color.Transparent,
            contentColor = TecnocableColors.TextPrimary,
            focusedContainerColor = Color.Transparent,
            focusedContentColor = TecnocableColors.TextPrimary,
        ),
    ) {
        Text(label, maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
}

@Composable
private fun PlayerOptionsSection.label(): String = stringResource(
    when (this) {
        PlayerOptionsSection.SPEED -> R.string.player_options_speed
        PlayerOptionsSection.AUDIO_AND_SUBTITLES -> R.string.player_control_audio_subtitles
        PlayerOptionsSection.MORE_OPTIONS -> R.string.player_control_more_options
    },
)

@Composable
private fun com.tecnocable.go.presentation.screens.player.PlayerSpeedOption.speedLabel(): String = stringResource(
    when (speed) {
        .5f -> R.string.player_speed_half
        .75f -> R.string.player_speed_three_quarters
        1f -> R.string.player_speed_normal
        1.25f -> R.string.player_speed_one_and_quarter
        1.5f -> R.string.player_speed_one_and_half
        else -> R.string.player_speed_double
    },
)

@Composable
internal fun rememberPlayerTrackSnapshot(player: Player): PlayerTrackSnapshot {
    var snapshot by remember(player) {
        mutableStateOf(PlayerTrackSnapshot(player.currentTracks, player.playbackParameters.speed, player.trackSelectionParameters))
    }
    DisposableEffect(player) {
        val listener = object : Player.Listener {
            override fun onEvents(player: Player, events: Player.Events) {
                snapshot = PlayerTrackSnapshot(player.currentTracks, player.playbackParameters.speed, player.trackSelectionParameters)
            }
        }
        player.addListener(listener)
        onDispose { player.removeListener(listener) }
    }
    return snapshot
}

private fun trackChoices(tracks: Tracks, type: Int): List<OptionTrackChoice> = tracks.groups
    .filter { it.type == type }
    .flatMap { group ->
        (0 until group.length).filter(group::isTrackSupported).map { index ->
            val format = group.getTrackFormat(index)
            OptionTrackChoice(
                group = group,
                trackIndex = index,
                label = playerTrackLabel(type, format.label, format.language, format.height, index),
                selected = group.isTrackSelected(index),
            )
        }
    }

private fun selectTrack(player: Player, type: Int, choice: OptionTrackChoice) {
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
