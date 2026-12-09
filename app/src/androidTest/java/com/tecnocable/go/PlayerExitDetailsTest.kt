package com.tecnocable.go

import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.onAllNodesWithTag
import androidx.compose.ui.test.performKeyInput
import androidx.compose.ui.input.key.Key
import com.tecnocable.go.domain.model.Episode
import com.tecnocable.go.domain.model.PlaybackProgress
import com.tecnocable.go.domain.model.Season
import com.tecnocable.go.domain.model.SeasonEpisodes
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.model.SeriesDetail
import com.tecnocable.go.domain.model.ContentType
import com.tecnocable.go.presentation.screens.player.PlayerContent
import com.tecnocable.go.presentation.screens.player.buildPlayerExitDetails
import com.tecnocable.go.presentation.screens.player.components.PlayerExitDetails
import com.tecnocable.go.presentation.theme.TecnocableTheme
import java.time.Instant
import org.junit.Rule
import org.junit.Test

class PlayerExitDetailsTest {
    @get:Rule
    val composeRule = createComposeRule()

    @Test
    fun episodeExitShowsCurrentEpisodeCardAndCurrentSeasonRail() {
        composeRule.setContent {
            TecnocableTheme {
                PlayerExitDetails(
                    state = buildPlayerExitDetails(
                        content = episodeContent(),
                        detail = seriesDetail(),
                        progress = PlaybackProgress(
                            profileId = "profile-1",
                            contentType = ContentType.EPISODE,
                            contentId = "episode-4",
                            positionSeconds = 420,
                            durationSeconds = 1_200,
                            updatedAt = Instant.EPOCH,
                            completed = false,
                        ),
                        similar = emptyList(),
                    ),
                    content = episodeContent(),
                    onResume = {},
                )
            }
        }

        composeRule.onNodeWithTag("player-exit-current-episode").assertIsDisplayed()
        composeRule.onAllNodesWithTag("player-exit-episode-rail").assertCountEquals(1)
    }

    @Test
    fun downFromContinueMovesToTheCurrentSeasonSelector() {
        composeRule.setContent {
            TecnocableTheme {
                PlayerExitDetails(
                    state = buildPlayerExitDetails(
                        content = episodeContent(),
                        detail = seriesDetail(),
                        progress = null,
                        similar = emptyList(),
                    ),
                    content = episodeContent(),
                    onResume = {},
                )
            }
        }

        composeRule.onNodeWithText("Reproducir episodio").assertIsFocused()
        composeRule.onNodeWithText("Reproducir episodio")
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
        composeRule.onNodeWithTag("player-exit-season-season-2").assertIsFocused()
    }

    private fun episodeContent() = PlayerContent(
        id = "episode-4",
        title = "El episodio actual",
        description = "Descripción del episodio actual.",
        ageRating = "+16",
        rating = null,
        artworkUrl = "current.jpg",
        logoUrl = null,
        currentProgram = null,
        isLive = false,
        seriesId = "series-1",
        seriesTitle = "La serie",
        seasonNumber = 2,
        episodeNumber = 4,
        durationSeconds = 1_200,
    )

    private fun seriesDetail() = SeriesDetail(
        series = Series(
            id = "series-1",
            title = "La serie",
            description = "Una serie para probar la salida del reproductor.",
            posterUrl = "poster.jpg",
            backdropUrl = "backdrop.jpg",
            year = 2026,
            ageRating = "+16",
            genres = listOf("Comedia"),
            cast = emptyList(),
            isAdult = false,
        ),
        seasons = listOf(
            SeasonEpisodes(
                season = Season("season-2", "series-1", 2, "Temporada 2"),
                episodes = listOf(
                    Episode("episode-3", "season-2", 3, "El episodio anterior", null, 1_200, "episode-3.jpg"),
                    Episode("episode-4", "season-2", 4, "El episodio actual", null, 1_200, "episode-4.jpg"),
                    Episode("episode-5", "season-2", 5, "El siguiente episodio", null, 1_200, "episode-5.jpg"),
                ),
            ),
        ),
    )
}
