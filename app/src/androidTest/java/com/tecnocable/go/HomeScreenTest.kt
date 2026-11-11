package com.tecnocable.go

import androidx.compose.ui.input.key.Key
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.requiredHeight
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.unit.dp
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.presentation.screens.home.components.CenteredChannelRail
import com.tecnocable.go.presentation.screens.home.components.ChannelPosterCard
import org.junit.Assert.assertTrue
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.onAllNodesWithTag
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.assertIsSelected
import androidx.compose.ui.test.assert
import androidx.compose.ui.test.hasAnyDescendant
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.onFirst
import androidx.compose.ui.test.performKeyInput
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.test.performScrollToIndex
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.SemanticsActions
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.HomeContentSection
import com.tecnocable.go.presentation.screens.home.HomeScreen
import com.tecnocable.go.presentation.screens.home.HomeUiState
import com.tecnocable.go.presentation.screens.home.HomeTopTenItem
import com.tecnocable.go.presentation.screens.home.HomeTopTenState
import com.tecnocable.go.presentation.screens.home.TopNavTab
import com.tecnocable.go.presentation.screens.home.components.TopTenRail
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

class HomeScreenTest {
    @get:Rule
    val composeRule = createComposeRule()

    @Test
    fun posterExpansionPushesItsFollowingCardAndCollapsesOnDpad() {
        val first = FocusRequester()
        val second = FocusRequester()
        val movie = Movie("poster", "Película", null, null, null, null, null, null, emptyList(), emptyList(), null, false)
        composeRule.setContent {
            val focusedIndex = remember { mutableIntStateOf(-1) }
            TecnocableTheme {
                Row(Modifier.padding(32.dp)) {
                    listOf(first, second).forEachIndexed { index, requester ->
                        ChannelPosterCard(
                            content = HomeContentItem.VodMovie(movie.copy(id = "poster-$index")),
                            onClick = {}, onToggleFavorite = {}, onFocused = { focusedIndex.intValue = index },
                            focusRequester = requester, favorite = false,
                            portrait = true, restingWidth = 120.dp, restingHeight = 180.dp,
                            expandedWidth = 320.dp,
                            expanded = focusedIndex.intValue == index,
                        )
                    }
                }
            }
        }
        val neighborLeftAtRest = composeRule.onNodeWithTag("home-content-poster-1")
            .fetchSemanticsNode().boundsInRoot.left
        composeRule.runOnIdle { first.requestFocus() }
        composeRule.waitUntil(5000) {
            composeRule.onAllNodesWithTag("home-preview-poster-0").fetchSemanticsNodes().isNotEmpty()
        }
        val expanded = composeRule.onNodeWithTag("home-preview-poster-0").fetchSemanticsNode().boundsInRoot
        assertTrue(expanded.width > expanded.height)
        val neighborLeftFocused = composeRule.onNodeWithTag("home-content-poster-1")
            .fetchSemanticsNode().boundsInRoot.left
        assertTrue(neighborLeftFocused > neighborLeftAtRest)
        assertTrue(expanded.right <= neighborLeftFocused)
        composeRule.onNodeWithTag("home-content-poster-0")
            .performKeyInput { keyDown(Key.DirectionRight); keyUp(Key.DirectionRight) }
        composeRule.onNodeWithTag("home-content-poster-1").assertIsFocused()
        composeRule.onNodeWithTag("home-preview-poster-0").assertDoesNotExist()
        val collapsed = composeRule.onNodeWithTag("home-content-poster-0").fetchSemanticsNode().boundsInRoot
        assertTrue(collapsed.width < collapsed.height)
        val neighborLeftCollapsed = composeRule.onNodeWithTag("home-content-poster-1")
            .fetchSemanticsNode().boundsInRoot.left
        assertEquals(neighborLeftAtRest, neighborLeftCollapsed, 1f)
    }

    @Test
    fun focusedPortraitCardSurfaceUsesTheExpandedSlotWidth() {
        val requester = FocusRequester()
        val movie = Movie("surface-poster", "Película", null, null, null, null, null, null, emptyList(), emptyList(), null, false)
        composeRule.setContent {
            val focused = remember { mutableStateOf(false) }
            TecnocableTheme {
                ChannelPosterCard(
                    content = HomeContentItem.VodMovie(movie),
                    onClick = {},
                    onToggleFavorite = {},
                    onFocused = { focused.value = true },
                    focusRequester = requester,
                    favorite = false,
                    portrait = true,
                    restingWidth = 120.dp,
                    restingHeight = 180.dp,
                    expandedWidth = 320.dp,
                    expanded = focused.value,
                )
            }
        }

        composeRule.runOnIdle { requester.requestFocus() }
        composeRule.waitUntil(5_000) {
            composeRule.onAllNodesWithTag("home-preview-surface-poster").fetchSemanticsNodes().isNotEmpty()
        }
        val card = composeRule.onNodeWithTag("home-content-surface-poster").fetchSemanticsNode().boundsInRoot
        val slot = composeRule.onNodeWithTag("home-preview-surface-poster").fetchSemanticsNode().boundsInRoot
        assertEquals(slot.width, card.width, 1f)
    }

    @Test
    fun focusedMovieExpandsImmediatelyWhileOtherCardsStayPortrait() {
        val first = FocusRequester()
        val second = FocusRequester()
        val movie = Movie("rail-poster", "Película", null, null, null, null, null, null, emptyList(), emptyList(), null, false)
        composeRule.setContent {
            val focusedIndex = remember { mutableIntStateOf(-1) }
            val focusRequesters = remember { mutableListOf(first, second) }
            TecnocableTheme {
                Box(Modifier.width(640.dp)) {
                    CenteredChannelRail(
                        section = HomeContentSection(
                            id = "movies",
                            title = "Películas",
                            items = listOf(
                                HomeContentItem.VodMovie(movie.copy(id = "rail-poster-0")),
                                HomeContentItem.VodMovie(movie.copy(id = "rail-poster-1")),
                            ),
                        ),
                        focusedIndex = focusedIndex.intValue,
                        onItemFocused = { focusedIndex.intValue = it },
                        onPlay = {},
                        focusRequesters = focusRequesters,
                    )
                }
            }
        }

        val neighborLeftAtRest = composeRule.onNodeWithTag("home-content-rail-poster-1")
            .fetchSemanticsNode().boundsInRoot.left
        val resting = composeRule.onNodeWithTag("home-content-rail-poster-0")
            .fetchSemanticsNode().boundsInRoot
        composeRule.mainClock.autoAdvance = false
        composeRule.runOnIdle { first.requestFocus() }
        composeRule.mainClock.advanceTimeBy(64)
        val growing = composeRule.onNodeWithTag("home-content-rail-poster-0")
            .fetchSemanticsNode().boundsInRoot
        val neighborDuringExpansion = composeRule.onNodeWithTag("home-content-rail-poster-1")
            .fetchSemanticsNode().boundsInRoot
        assertTrue("Expansion must start on focus", growing.width > resting.width)
        assertTrue("Width must animate instead of jumping", growing.width < growing.height * 16f / 9f - 1f)
        assertTrue(growing.right <= neighborDuringExpansion.left)
        assertTrue(neighborDuringExpansion.width < neighborDuringExpansion.height)
        composeRule.mainClock.autoAdvance = true
        composeRule.waitUntil(5_000) {
            composeRule.onAllNodesWithTag("home-preview-rail-poster-0").fetchSemanticsNodes().isNotEmpty()
        }
        val neighborLeftFocused = composeRule.onNodeWithTag("home-content-rail-poster-1")
            .fetchSemanticsNode().boundsInRoot.left
        assertTrue(neighborLeftFocused > neighborLeftAtRest)
        val expanded = composeRule.onNodeWithTag("home-preview-rail-poster-0")
            .fetchSemanticsNode().boundsInRoot
        assertTrue(expanded.width > expanded.height)
        assertTrue(expanded.right <= neighborLeftFocused)
    }

    @Test
    fun leavingRailCollapsesPreviouslyFocusedMovie() {
        val first = FocusRequester()
        composeRule.setContent {
            val focusedIndex = remember { mutableIntStateOf(-1) }
            val requesters = remember { mutableListOf(first, FocusRequester()) }
            TecnocableTheme {
                Column(Modifier.width(640.dp)) {
                    androidx.tv.material3.Button(onClick = {}, modifier = Modifier.testTag("outside-rail")) {
                        androidx.tv.material3.Text("Inicio")
                    }
                    CenteredChannelRail(
                        section = HomeContentSection("movies", "Películas", listOf(
                            HomeContentItem.VodMovie(movie("exit-rail", "Primera")),
                            HomeContentItem.VodMovie(movie("exit-neighbor", "Segunda")),
                        )),
                        focusedIndex = focusedIndex.intValue,
                        onItemFocused = { focusedIndex.intValue = it },
                        onPlay = {},
                        focusRequesters = requesters,
                    )
                }
            }
        }

        composeRule.runOnIdle { first.requestFocus() }
        composeRule.onNodeWithTag("home-preview-exit-rail").assertExists()
        composeRule.onNodeWithTag("home-content-exit-rail")
            .performKeyInput { keyDown(Key.DirectionUp); keyUp(Key.DirectionUp) }
        composeRule.onNodeWithTag("outside-rail").assertIsFocused()
        composeRule.onNodeWithTag("home-preview-exit-rail").assertDoesNotExist()
        val collapsed = composeRule.onNodeWithTag("home-content-exit-rail").fetchSemanticsNode().boundsInRoot
        assertTrue(collapsed.width < collapsed.height)
        composeRule.runOnIdle { first.requestFocus() }
        composeRule.onNodeWithTag("home-preview-exit-rail").assertExists()
    }

    @Test
    fun mixedSectionUsesPortraitGeometryOnlyForVodItems() {
        val first = FocusRequester()
        val second = FocusRequester()
        val movie = Movie("mixed-movie", "Película", null, null, null, null, null, null, emptyList(), emptyList(), null, false)
        composeRule.setContent {
            val focusedIndex = remember { mutableIntStateOf(-1) }
            TecnocableTheme {
                Box(Modifier.width(720.dp)) {
                    CenteredChannelRail(
                        section = HomeContentSection(
                            id = "featured",
                            title = "Destacados",
                            items = listOf(
                                HomeContentItem.VodMovie(movie),
                                HomeContentItem.Live(channel("mixed-live")),
                            ),
                        ),
                        focusedIndex = focusedIndex.intValue,
                        onItemFocused = { focusedIndex.intValue = it },
                        onPlay = {},
                        focusRequesters = mutableListOf(first, second),
                    )
                }
            }
        }

        val movieAtRest = composeRule.onNodeWithTag("home-content-mixed-movie").fetchSemanticsNode().boundsInRoot
        val channelAtRest = composeRule.onNodeWithTag("home-content-mixed-live").fetchSemanticsNode().boundsInRoot
        assertTrue(movieAtRest.width < movieAtRest.height)
        assertTrue(channelAtRest.width > channelAtRest.height)
        composeRule.runOnIdle { first.requestFocus() }
        composeRule.waitUntil(5_000) {
            composeRule.onAllNodesWithTag("home-preview-mixed-movie").fetchSemanticsNodes().isNotEmpty()
        }
        val movieBounds = composeRule.onNodeWithTag("home-preview-mixed-movie").fetchSemanticsNode().boundsInRoot
        val channelBounds = composeRule.onNodeWithTag("home-content-mixed-live").fetchSemanticsNode().boundsInRoot
        assertTrue(movieBounds.width > movieBounds.height)
        assertTrue(movieBounds.right <= channelBounds.left)
        composeRule.runOnIdle { second.requestFocus() }
        composeRule.onNodeWithTag("home-content-mixed-live").assertIsFocused()
        composeRule.onNodeWithTag("home-preview-mixed-live").assertDoesNotExist()
        composeRule.onNodeWithTag("home-preview-mixed-movie").assertDoesNotExist()
    }

    @Test
    fun finalPortraitPreviewIsFullyVisibleAfterDpadFocus() {
        val first = FocusRequester()
        val second = FocusRequester()
        val movie = Movie("last-poster", "Película", null, null, null, null, null, null, emptyList(), emptyList(), null, false)
        composeRule.setContent {
            val focusedIndex = remember { mutableIntStateOf(-1) }
            val focusRequesters = remember { mutableListOf(first, second) }
            TecnocableTheme {
                Box(Modifier.width(320.dp).testTag("portrait-rail-viewport")) {
                    CenteredChannelRail(
                        section = HomeContentSection(
                            id = "movies",
                            title = "Películas",
                            items = listOf(
                                HomeContentItem.VodMovie(movie.copy(id = "last-poster-0")),
                                HomeContentItem.VodMovie(movie.copy(id = "last-poster-1")),
                            ),
                        ),
                        focusedIndex = focusedIndex.intValue,
                        onItemFocused = { focusedIndex.intValue = it },
                        onPlay = {},
                        focusRequesters = focusRequesters,
                    )
                }
            }
        }

        composeRule.runOnIdle { first.requestFocus() }
        composeRule.waitUntil(5_000) {
            composeRule.onAllNodesWithTag("home-preview-last-poster-0").fetchSemanticsNodes().isNotEmpty()
        }
        composeRule.mainClock.autoAdvance = false
        composeRule.onNodeWithTag("home-content-last-poster-0")
            .performKeyInput { keyDown(Key.DirectionRight); keyUp(Key.DirectionRight) }
        composeRule.mainClock.advanceTimeBy(32)
        composeRule.onNodeWithTag("home-preview-last-poster-1").assertExists()
        composeRule.mainClock.autoAdvance = true
        composeRule.waitUntil(5_000) {
            composeRule.onAllNodesWithTag("home-preview-last-poster-1").fetchSemanticsNodes().isNotEmpty()
        }

        val preview = composeRule.onNodeWithTag("home-preview-last-poster-1")
            .fetchSemanticsNode().boundsInRoot
        val viewport = composeRule.onNodeWithTag("portrait-rail-viewport")
            .fetchSemanticsNode().boundsInRoot
        assertTrue(preview.right <= viewport.right)
    }

    @Test
    fun leavingFinalPortraitImmediatelyDoesNotRestoreItsPreviewOrFocus() {
        val requesters = List(4) { FocusRequester() }
        val movie = Movie("race-poster", "Película", null, null, null, null, null, null, emptyList(), emptyList(), null, false)
        composeRule.setContent {
            val focusedIndex = remember { mutableIntStateOf(-1) }
            val focusRequesters = remember { requesters.toMutableList() }
            TecnocableTheme {
                Box(Modifier.width(320.dp)) {
                    CenteredChannelRail(
                        section = HomeContentSection(
                            id = "movies",
                            title = "Películas",
                            items = List(4) { index ->
                                HomeContentItem.VodMovie(movie.copy(id = "race-poster-$index"))
                            },
                        ),
                        focusedIndex = focusedIndex.intValue,
                        onItemFocused = { focusedIndex.intValue = it },
                        onPlay = {},
                        focusRequesters = focusRequesters,
                    )
                }
            }
        }

        composeRule.runOnIdle { requesters.first().requestFocus() }
        composeRule.waitUntil(5_000) {
            composeRule.onAllNodesWithTag("home-preview-race-poster-0").fetchSemanticsNodes().isNotEmpty()
        }
        composeRule.onNodeWithTag("home-content-race-poster-0")
            .performKeyInput {
                repeat(3) {
                    keyDown(Key.DirectionRight)
                    keyUp(Key.DirectionRight)
                }
            }
        composeRule.onNodeWithTag("home-content-race-poster-3")
            .performKeyInput { keyDown(Key.DirectionLeft); keyUp(Key.DirectionLeft) }

        composeRule.waitForIdle()
        composeRule.onNodeWithTag("home-content-race-poster-2").assertIsFocused()
        composeRule.onNodeWithTag("home-preview-race-poster-3").assertDoesNotExist()
    }

    @Test
    fun firstCardReceivesFocusAndDpadNavigatesRows() {
        composeRule.setContent {
            TecnocableTheme {
                HomeScreen(uiState = catalog(), onContentFocused = {}, onPlay = {}, onRetry = {})
            }
        }

        composeRule.onNodeWithTag("home-content-one").assertIsFocused().assertIsSelected()
        composeRule.onNodeWithTag("home-content-one")
            .performKeyInput { keyDown(Key.DirectionRight); keyUp(Key.DirectionRight) }
        composeRule.onNodeWithTag("home-content-two").assertIsFocused().assertIsSelected()
        composeRule.onNodeWithTag("home-content-two")
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
        composeRule.onNodeWithTag("home-content-three").assertIsFocused()
    }

    @Test
    fun dpadOkPlaysFocusedChannelId() {
        var playedChannelId: String? = null
        composeRule.setContent {
            TecnocableTheme {
                HomeScreen(
                    uiState = catalog(),
                    onContentFocused = {},
                    onPlay = { playedChannelId = (it as PlayableContent.LiveChannel).channelId },
                    onRetry = {},
                )
            }
        }

        composeRule.onNodeWithTag("home-content-one")
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }

        composeRule.runOnIdle { assertEquals("one", playedChannelId) }
    }

    @Test
    fun topTenRailMovesWithDpadAndOpensTheSelectedMovieDetails() {
        var openedMovieId: String? = null
        val topTen = HomeTopTenState(
            items = listOf(
                HomeTopTenItem(1, HomeContentItem.VodMovie(movie("top-one", "Primera"))),
                HomeTopTenItem(2, HomeContentItem.VodMovie(movie("top-two", "Segunda"))),
            ),
        )
        composeRule.setContent {
            TecnocableTheme {
                TopTenRail(topTen = topTen, onOpenDetails = { openedMovieId = it.id })
            }
        }

        composeRule.onNodeWithContentDescription("Puesto 1. Primera").assertIsDisplayed()
        composeRule.onNodeWithTag("home-top-ten-top-one")
            .performSemanticsAction(SemanticsActions.RequestFocus)
            .assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionRight); keyUp(Key.DirectionRight) }
        composeRule.onNodeWithTag("home-top-ten-top-two").assertIsFocused()
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }

        composeRule.runOnIdle { assertEquals("top-two", openedMovieId) }
    }

    @Test
    fun topTenIsShownOnlyOnHomeAfterTheHero() {
        val topTen = HomeTopTenState(
            items = listOf(HomeTopTenItem(1, HomeContentItem.VodMovie(movie("top-home", "Top Inicio")))),
        )
        val state = mutableStateOf(catalog().copy(topTen = topTen))
        composeRule.setContent {
            TecnocableTheme {
                HomeScreen(
                    uiState = state.value,
                    onContentFocused = {},
                    onPlay = {},
                    onTabSelected = { tab -> state.value = state.value.copy(currentTab = tab) },
                    onRetry = {},
                )
            }
        }

        val hero = composeRule.onNodeWithTag("home-hero").fetchSemanticsNode().boundsInRoot
        val heading = composeRule.onNodeWithText("Top 10 en películas")
        heading.assertIsDisplayed()
        assertTrue(heading.fetchSemanticsNode().boundsInRoot.top >= hero.bottom)

        composeRule.runOnIdle { state.value = state.value.copy(currentTab = TopNavTab.MOVIES) }
        composeRule.waitForIdle()
        composeRule.onNodeWithText("Top 10 en películas").assertDoesNotExist()
    }

    @Test
    fun focusedChannelShowsLegalClassificationAndRating() {
        composeRule.setContent {
            TecnocableTheme {
                HomeScreen(uiState = catalog(), onContentFocused = {}, onPlay = {}, onRetry = {})
            }
        }

        composeRule.onAllNodesWithText("ATP").onFirst().assertIsDisplayed()
        composeRule.onAllNodesWithText("★ 8.0", substring = true).assertCountEquals(1)
    }

    @Test
    fun topNavigationShowsSelectedTabAndDispatchesFavorites() {
        var selected: TopNavTab? = null
        composeRule.setContent {
            TecnocableTheme {
                HomeScreen(catalog(), {}, {}, onTabSelected = { selected = it }, onRetry = {})
            }
        }

        composeRule.onNodeWithTag("home-tab-home").assertIsDisplayed().assertIsSelected()
        composeRule.onNodeWithTag("home-tab-mylist")
            .performSemanticsAction(SemanticsActions.RequestFocus)
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle { assertEquals(TopNavTab.MYLIST, selected) }
    }

    @Test
    fun topNavigationShowsChannelsAndDispatchesLiveTab() {
        var selected: TopNavTab? = null
        composeRule.setContent {
            TecnocableTheme {
                HomeScreen(catalog(), {}, {}, onTabSelected = { selected = it }, onRetry = {})
            }
        }

        composeRule.onNodeWithText("Canales").assertIsDisplayed()
        composeRule.onNodeWithTag("home-tab-live")
            .performSemanticsAction(SemanticsActions.RequestFocus)
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle { assertEquals(TopNavTab.LIVE, selected) }
    }

    @Test
    fun movieGenreChipRequiresConfirmAndKeepsVisibleFocus() {
        var selected: String? = null
        composeRule.setContent {
            TecnocableTheme {
                HomeScreen(
                    uiState = catalogForTab(TopNavTab.MOVIES).copy(availableGenres = listOf("Acción")),
                    onContentFocused = {},
                    onPlay = {},
                    onGenreSelected = { selected = it },
                    onRetry = {},
                )
            }
        }
        composeRule.onNodeWithTag("home-genre-accion").assertIsDisplayed()
            .performSemanticsAction(SemanticsActions.RequestFocus)
        composeRule.runOnIdle { assertEquals(null, selected) }
        composeRule.onNodeWithTag("home-genre-accion")
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.runOnIdle { assertEquals("Acción", selected) }
    }

    @Test
    fun selectingCatalogTabsResetsToTheMatchingHero() {
        composeRule.setContent {
            val state = remember { mutableStateOf(catalogForTab(TopNavTab.HOME)) }
            TecnocableTheme {
                HomeScreen(
                    uiState = state.value,
                    onContentFocused = {},
                    onPlay = {},
                    onTabSelected = { tab -> state.value = catalogForTab(tab) },
                    onRetry = {},
                )
            }
        }

        composeRule.onNodeWithTag("home-catalog-list").performScrollToIndex(2)
        composeRule.onNodeWithTag("home-tab-movies")
            .performSemanticsAction(SemanticsActions.RequestFocus)
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.waitForIdle()
        composeRule.onNodeWithTag("home-tab-movies").assertIsSelected().assertIsFocused()
        composeRule.onNodeWithTag("home-hero").assert(hasAnyDescendant(hasText("Película destacada")))
        composeRule.onNodeWithTag("home-tab-movies")
            .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
        composeRule.onNodeWithTag("home-hero-play").assertIsFocused()

        composeRule.onNodeWithTag("home-catalog-list").performScrollToIndex(1)
        composeRule.onNodeWithTag("home-tab-series")
            .performSemanticsAction(SemanticsActions.RequestFocus)
            .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
        composeRule.waitForIdle()
        composeRule.onNodeWithTag("home-tab-series").assertIsSelected().assertIsFocused()
        composeRule.onNodeWithTag("home-hero").assert(hasAnyDescendant(hasText("Serie destacada")))
    }

    @Test
    fun heroHeightUsesTheConstrainedCatalogHeight() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.width(960.dp).requiredHeight(1_200.dp)) {
                    HomeScreen(uiState = catalog(), onContentFocused = {}, onPlay = {}, onRetry = {})
                }
            }
        }

        val heroHeight = composeRule.onNodeWithTag("home-hero").fetchSemanticsNode().layoutInfo.coordinates.size.height.toFloat()
        assertTrue("Hero must leave room for catalog content", heroHeight <= 360.dp.value * composeRule.density.density + 1f)
    }

    @Test
    fun heroHeightLeavesSpaceForRailsInAShortCatalog() {
        composeRule.setContent {
            TecnocableTheme {
                Box(Modifier.width(960.dp).requiredHeight(400.dp)) {
                    HomeScreen(uiState = catalog(), onContentFocused = {}, onPlay = {}, onRetry = {})
                }
            }
        }

        val heroHeight = composeRule.onNodeWithTag("home-hero").fetchSemanticsNode().layoutInfo.coordinates.size.height.toFloat()
        assertTrue("Hero must use less than half of a short window", heroHeight < 200.dp.value * composeRule.density.density)
        composeRule.onNodeWithTag("home-hero-play").assertIsDisplayed()
    }

    private fun catalog() = HomeUiState.Success(
        profileName = "Principal",
        heroContent = HomeContentItem.Live(channel("one")),
        focusedContentId = "one",
        sections = listOf(
            HomeContentSection("news", "Noticias", listOf(channel("one"), channel("two")).map(HomeContentItem::Live)),
            HomeContentSection("sports", "Deportes", listOf(channel("three")).map(HomeContentItem::Live)),
        ),
    )

    private fun catalogForTab(tab: TopNavTab): HomeUiState.Success {
        val live = HomeContentItem.Live(channel("live"))
        val movie = HomeContentItem.VodMovie(
            Movie(
                id = "movie",
                title = "Película destacada",
                description = null,
                posterUrl = null,
                backdropUrl = null,
                year = 2026,
                durationSeconds = 60,
                ageRating = "ATP",
                genres = emptyList(),
                cast = emptyList(),
                director = null,
                isAdult = false,
                featured = true,
            ),
        )
        val series = HomeContentItem.VodSeries(
            Series(
                id = "series",
                title = "Serie destacada",
                description = null,
                posterUrl = null,
                backdropUrl = null,
                year = 2026,
                ageRating = "ATP",
                genres = emptyList(),
                cast = emptyList(),
                isAdult = false,
                featured = true,
                firstEpisodeId = "episode",
            ),
        )
        val content = when (tab) {
            TopNavTab.MOVIES -> movie
            TopNavTab.SERIES -> series
            else -> live
        }
        return HomeUiState.Success(
            profileName = "Principal",
            heroContent = content,
            focusedContentId = content.id,
            currentTab = tab,
            sections = listOf(
                HomeContentSection("first", "Primero", listOf(content)),
                HomeContentSection("second", "Segundo", listOf(live)),
            ),
        )
    }

    private fun channel(id: String) = Channel(
        id = id,
        name = "Canal $id",
        logoKey = "missing_logo",
        categoryId = "news",
        isFavorite = false,
        isAdult = false,
        ageRating = "ATP",
        rating = 8.0,
        currentProgram = null,
    )

    private fun movie(id: String, title: String) = Movie(
        id = id,
        title = title,
        description = null,
        posterUrl = null,
        backdropUrl = null,
        year = 2026,
        durationSeconds = 60,
        ageRating = "ATP",
        genres = emptyList(),
        cast = emptyList(),
        director = null,
        isAdult = false,
    )
}
