package com.tecnocable.go

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.semantics.SemanticsActions
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.presentation.screens.search.SearchScreen
import com.tecnocable.go.presentation.screens.search.SearchSlice
import com.tecnocable.go.presentation.screens.search.SearchType
import com.tecnocable.go.presentation.screens.search.SearchUiState
import com.tecnocable.go.presentation.theme.TecnocableTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

class SearchScreenTest {
    @get:Rule val rule = createComposeRule()

    @Test fun searchAcceptsSystemTextAndOpensResultOnlyOnConfirm() {
        var selected = ""
        rule.setContent {
            var state by remember {
                mutableStateOf(SearchUiState(movies = SearchSlice(items = listOf(
                    Movie("spider", "Spider-Man", null, null, null, null, null, "13+", emptyList(), emptyList(), null, false),
                ))))
            }
            TecnocableTheme {
                SearchScreen(
                    state = state,
                    onQueryChanged = { state = state.copy(query = it) },
                    onTypeSelected = { state = state.copy(type = it) },
                    onMovieSelected = { selected = it },
                    onSeriesSelected = {},
                    onLoadMore = {}, onRetry = {}, onBack = {},
                )
            }
        }
        rule.onNodeWithTag("search-input").performTextInput("spi")
        rule.onNodeWithTag("search-result-spider").assertIsDisplayed()
        assertEquals("", selected)
        rule.onNodeWithTag("search-result-spider").performSemanticsAction(SemanticsActions.OnClick)
        assertEquals("spider", selected)
    }
}
