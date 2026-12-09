package com.tecnocable.go

import android.graphics.Bitmap
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.requiredSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.asAndroidBitmap
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.StateRestorationTester
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.dp
import androidx.test.platform.app.InstrumentationRegistry
import com.tecnocable.go.domain.model.*
import com.tecnocable.go.presentation.screens.home.ContentDetailScreen
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.HomeContentSection
import com.tecnocable.go.presentation.screens.home.HomeScreen
import com.tecnocable.go.presentation.screens.home.HomeUiState
import com.tecnocable.go.presentation.screens.search.*
import com.tecnocable.go.presentation.screens.series.SeriesScreen
import com.tecnocable.go.presentation.screens.series.SeriesUiState
import com.tecnocable.go.presentation.theme.TecnocableTheme
import java.io.File
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

class ClientLayoutScreenTest {
    @get:Rule val rule = createComposeRule()

    private fun movie(id: String) = Movie(
        id, "Una película con un título largo", "Una historia para disfrutar en familia. ".repeat(12),
        null, null, 2025, 5400, "13+", listOf("Aventura"), listOf("Elenco de ejemplo"), "Dirección de ejemplo", false,
    )

    @Composable
    private fun Window(width: Int, height: Int, content: @Composable () -> Unit) {
        val density = LocalDensity.current.density
        Box(Modifier.requiredSize(width.dp, height.dp).testTag("layout-preview")) {
            CompositionLocalProvider(LocalDensity provides Density(density, 1.3f)) {
                TecnocableTheme(content)
            }
        }
    }

    private fun screenshot(name: String) {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        val output = File(context.filesDir, "client-layout/$name.png")
        output.parentFile!!.mkdirs()
        output.outputStream().use {
            rule.onNodeWithTag("layout-preview").captureToImage().asAndroidBitmap().compress(Bitmap.CompressFormat.PNG, 100, it)
        }
    }

    @Test fun homePrimaryAndDetailsActionsFitCompactWindowWithLargeText() {
        var opened = ""
        val content = HomeContentItem.VodMovie(movie("home"))
        rule.setContent {
            Window(360, 440) {
                HomeScreen(
                    uiState = HomeUiState.Success(profileName = "Principal", heroContent = content,
                        sections = listOf(HomeContentSection("continue-watching", "Continuar viendo", listOf(content))),
                        focusedContentId = content.id, progress = mapOf(content.id to .4f)),
                    onContentFocused = {}, onPlay = {}, onOpenDetails = { opened = it.id }, onRetry = {},
                )
            }
        }
        rule.onNodeWithTag("home-catalog-list").performScrollToIndex(0)
        rule.onNodeWithTag("home-hero-details").assertIsDisplayed()
            .performSemanticsAction(SemanticsActions.RequestFocus).assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        rule.runOnIdle { assertEquals("home", opened) }
        screenshot("home-compact")
    }

    @Test fun searchGridCanReachAndOpenLastResultInShortWindow() {
        var selected = ""
        rule.setContent {
            Window(600, 400) {
                SearchScreen(
                    state = SearchUiState(query = "película", movies = SearchSlice(items = (1..12).map { movie("movie-$it") })),
                    onQueryChanged = {}, onTypeSelected = {}, onMovieSelected = { selected = it },
                    onSeriesSelected = {}, onLoadMore = {}, onRetry = {}, onBack = {},
                )
            }
        }
        rule.onNodeWithTag("search-results").performScrollToNode(hasTestTag("search-result-movie-12"))
        rule.onNodeWithTag("search-result-movie-12").assertIsDisplayed().performSemanticsAction(SemanticsActions.RequestFocus).assertIsFocused().performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        val result = rule.onNodeWithTag("search-result-movie-12").fetchSemanticsNode()
        assertTrue("The focused result must fit vertically, including its title",
            result.boundsInRoot.height >= result.layoutInfo.coordinates.size.height - 2f)
        rule.runOnIdle { assertEquals("movie-12", selected) }
        screenshot("search-short")
    }

    @Test fun longMovieDetailsKeepPrimaryAndListActionsReachableInCompactWindow() {
        var plays = 0
        var favorites = 0
        rule.setContent {
            Window(360, 440) {
                ContentDetailScreen(
                    content = HomeContentItem.VodMovie(movie("detail")), favorite = false,
                    onPlay = { plays++ }, onToggleFavorite = { favorites++ }, onBack = {},
                )
            }
        }
        rule.onNodeWithText("Agregar a Mi lista").performScrollTo().assertIsDisplayed().performSemanticsAction(SemanticsActions.RequestFocus).assertIsFocused().performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        rule.onNodeWithText("Reproducir").performScrollTo().assertIsDisplayed().performSemanticsAction(SemanticsActions.RequestFocus).assertIsFocused().performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        rule.runOnIdle { assertEquals(1, plays); assertEquals(1, favorites) }
        screenshot("detail-compact")
    }

    @Test fun seriesEpisodesRemainReachableBelowHeaderInShortWindow() {
        var selected = ""
        val episodes = (1..12).map { Episode("episode-$it", "season", it, "Un episodio con título largo", "Descripción del episodio.", 1500, null) }
        val series = Series("series", "Nuestra serie", null, null, null, 2025, "13+", emptyList(), emptyList(), false)
        val restoration = StateRestorationTester(rule)
        restoration.setContent {
            Window(600, 400) {
                SeriesScreen(
                    uiState = SeriesUiState.Success(SeriesDetail(series, listOf(SeasonEpisodes(Season("season", "series", 1, null), episodes))), "season", null, null),
                    onSeasonSelected = {}, onEpisodeFocused = {}, onPlay = {}, onPlayEpisode = { selected = it.id },
                    onRetry = {}, onBack = {},
                )
            }
        }
        rule.onNodeWithTag("series-episodes").performScrollToNode(hasTestTag("series-episode-episode-12"))
        rule.onNodeWithTag("series-episode-episode-12").assertIsDisplayed().performSemanticsAction(SemanticsActions.RequestFocus).assertIsFocused().performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        rule.runOnIdle { assertEquals("episode-12", selected) }
        restoration.emulateSavedInstanceStateRestore()
        rule.onNodeWithTag("series-episode-episode-12").assertIsDisplayed().assertIsFocused()
        screenshot("series-short")
    }
}
