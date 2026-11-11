package com.tecnocable.go.presentation.screens.player

import com.tecnocable.go.domain.model.NextEpisode
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PlayerChromeCapabilitiesTest {
    @Test
    fun movieHidesSeriesOnlyActions() {
        val capabilities = movie().chromeCapabilities()

        assertEquals(PlayerContentKind.MOVIE, capabilities.kind)
        assertTrue(capabilities.showProgress)
        assertTrue(capabilities.showSpeed)
        assertFalse(capabilities.showEpisodes)
        assertFalse(capabilities.showNextEpisode)
        assertFalse(capabilities.showLiveStatus)
        assertTrue(capabilities.showExitDetails)
    }

    @Test
    fun seriesEpisodeShowsEpisodesAndOnlyValidNextEpisode() {
        val episode = movie().copy(
            seriesId = "serie-1",
            seriesTitle = "La serie",
            nextEpisode = NextEpisode(
                id = "episode-5",
                title = "El siguiente",
                seasonNumber = 2,
                episodeNumber = 5,
            ),
        )

        val capabilities = episode.chromeCapabilities()

        assertEquals(PlayerContentKind.SERIES_EPISODE, capabilities.kind)
        assertTrue(capabilities.showEpisodes)
        assertTrue(capabilities.showNextEpisode)
        assertTrue(capabilities.showExitDetails)
    }

    @Test
    fun liveChannelHidesVodControlsAndExitDetails() {
        val capabilities = movie().copy(
            isLive = true,
            seriesId = "unexpected-series-id",
            nextEpisode = NextEpisode("episode-5", "El siguiente", 2, 5),
        ).chromeCapabilities()

        assertEquals(PlayerContentKind.LIVE_CHANNEL, capabilities.kind)
        assertFalse(capabilities.showProgress)
        assertFalse(capabilities.showSpeed)
        assertFalse(capabilities.showEpisodes)
        assertFalse(capabilities.showNextEpisode)
        assertTrue(capabilities.showLiveStatus)
        assertFalse(capabilities.showExitDetails)
        assertTrue(capabilities.showMoreOptions)
    }

    @Test
    fun missingOptionalMetadataDoesNotReserveLayoutSpace() {
        val capabilities = movie().copy(
            durationSeconds = null,
            seriesId = "   ",
            nextEpisode = null,
        ).chromeCapabilities()

        assertEquals(PlayerContentKind.MOVIE, capabilities.kind)
        assertFalse(capabilities.showProgress)
        assertFalse(capabilities.showEpisodes)
        assertFalse(capabilities.showNextEpisode)
    }

    @Test
    fun secondaryActionsAreRebuiltForEachContentKind() {
        assertEquals(
            listOf(
                PlayerSecondaryAction.Speed,
                PlayerSecondaryAction.AudioAndSubtitles,
                PlayerSecondaryAction.MoreOptions,
            ),
            secondaryActionsFor(movie().chromeCapabilities()),
        )
        assertEquals(
            listOf(
                PlayerSecondaryAction.Speed,
                PlayerSecondaryAction.Episodes,
                PlayerSecondaryAction.AudioAndSubtitles,
                PlayerSecondaryAction.NextEpisode,
                PlayerSecondaryAction.MoreOptions,
            ),
            secondaryActionsFor(
                movie().copy(
                    seriesId = "series-1",
                    nextEpisode = NextEpisode("episode-2", "Episodio dos", 1, 2),
                ).chromeCapabilities(),
            ),
        )
        assertEquals(
            listOf(
                PlayerSecondaryAction.AudioAndSubtitles,
                PlayerSecondaryAction.MoreOptions,
            ),
            secondaryActionsFor(movie().copy(isLive = true).chromeCapabilities()),
        )
    }

    @Test
    fun moreOptionsAreAvailableForVodAndLivePlayback() {
        assertTrue(movie().chromeCapabilities().showMoreOptions)
        assertTrue(movie().copy(seriesId = "series-1").chromeCapabilities().showMoreOptions)
        assertTrue(movie().copy(isLive = true).chromeCapabilities().showMoreOptions)
    }

    @Test
    fun nextEpisodeCardOnlyAppearsForAnEpisodeWithValidNextContent() {
        val unexpectedNext = NextEpisode("episode-2", "Episodio dos", 1, 2)

        assertFalse(canShowNextEpisodeCard(movie().copy(nextEpisode = unexpectedNext).chromeCapabilities(), requested = true))
        assertFalse(canShowNextEpisodeCard(movie().copy(isLive = true, nextEpisode = unexpectedNext).chromeCapabilities(), requested = true))
        assertTrue(
            canShowNextEpisodeCard(
                movie().copy(seriesId = "series-1", nextEpisode = unexpectedNext).chromeCapabilities(),
                requested = true,
            ),
        )
    }

    private fun movie() = PlayerContent(
        id = "movie-1",
        title = "Película",
        description = null,
        ageRating = null,
        rating = null,
        artworkUrl = null,
        logoUrl = null,
        currentProgram = null,
        isLive = false,
        durationSeconds = 7_200,
    )
}
