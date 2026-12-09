package com.tecnocable.go.presentation.screens.player.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import androidx.tv.material3.Button
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.domain.model.NextEpisode
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import kotlinx.coroutines.delay

@Composable
fun NextEpisodeCard(nextEpisode: NextEpisode, onPlay: () -> Unit, onCancel: () -> Unit, modifier: Modifier = Modifier, countdownSeconds: Int = 5) {
    var remaining by remember(nextEpisode.id) { mutableIntStateOf(countdownSeconds) }
    LaunchedEffect(nextEpisode.id) {
        while (remaining > 0) {
            delay(1_000)
            remaining--
        }
        onPlay()
    }
    Column(
        modifier = modifier
            .width(390.dp)
            .background(TecnocableColors.Night900.copy(alpha = .96f), MaterialTheme.shapes.medium)
            .padding(TecnocableSpacing.md)
            .testTag("player-next-episode"),
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
    ) {
        Text("Siguiente episodio en $remaining", color = TecnocableColors.Cyan300, style = MaterialTheme.typography.labelLarge)
        Text("T${nextEpisode.seasonNumber}:E${nextEpisode.episodeNumber} · ${nextEpisode.title}", color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.titleMedium)
        Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm)) {
            Button(onClick = onPlay) { Text("Reproducir ahora") }
            Button(onClick = onCancel) { Text("Cancelar") }
        }
    }
}
