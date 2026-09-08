package com.tecnocable.go.presentation.screens.player

import com.tecnocable.go.domain.model.PlaybackProgress
import com.tecnocable.go.domain.model.SeasonEpisodes
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.model.SeriesDetail

data class PlayerExitDetailsState(
    val kind: PlayerContentKind,
    val detail: SeriesDetail?,
    val selectedSeason: SeasonEpisodes?,
    val selectedSeasonTitle: String?,
    val progress: PlaybackProgress?,
    val primaryActionLabel: String,
    val similar: List<Series>,
)

fun buildPlayerExitDetails(
    content: PlayerContent,
    detail: SeriesDetail?,
    progress: PlaybackProgress?,
    similar: List<Series>,
): PlayerExitDetailsState {
    val isEpisode = content.chromeCapabilities().kind == PlayerContentKind.SERIES_EPISODE
    val selectedSeason = detail?.seasons?.firstOrNull { seasonEpisodes ->
        seasonEpisodes.season.number == content.seasonNumber
    } ?: detail?.seasons?.firstOrNull()
    val canResume = progress != null &&
        !progress.completed &&
        progress.positionSeconds >= EXIT_DETAILS_RESUME_THRESHOLD_SECONDS &&
        progress.durationSeconds > 0 &&
        progress.positionSeconds * 10 < progress.durationSeconds * 9
    return PlayerExitDetailsState(
        kind = content.chromeCapabilities().kind,
        detail = detail,
        selectedSeason = selectedSeason,
        selectedSeasonTitle = selectedSeason?.season?.title ?: selectedSeason?.season?.number?.let { "Temporada $it" },
        progress = progress,
        primaryActionLabel = when {
            isEpisode && canResume -> "Continuar episodio"
            isEpisode -> "Reproducir episodio"
            canResume -> "Continuar película"
            else -> "Reproducir película"
        },
        similar = similar,
    )
}

private const val EXIT_DETAILS_RESUME_THRESHOLD_SECONDS = 30L
