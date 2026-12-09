package com.tecnocable.go.presentation.screens.home


import com.tecnocable.go.presentation.theme.LocalClientLayout

import androidx.compose.foundation.background
import androidx.compose.foundation.Canvas
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.unit.dp
import androidx.compose.ui.res.stringResource
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.compose.LifecycleStartEffect
import androidx.tv.material3.Button
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.presentation.screens.home.components.ChannelRail
import com.tecnocable.go.presentation.screens.home.components.HeroSection
import com.tecnocable.go.presentation.screens.home.components.TopTenRail
import com.tecnocable.go.presentation.screens.home.components.TvTopNavigation
import com.tecnocable.go.presentation.screens.home.components.TvNavPill
import com.tecnocable.go.presentation.advertising.AdvertisingViewModel
import com.tecnocable.go.presentation.advertising.BottomBannerAd
import com.tecnocable.go.presentation.advertising.NavigationAudience
import com.tecnocable.go.domain.model.AdContext
import com.tecnocable.go.domain.model.AdPlacement
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import kotlinx.coroutines.launch
import java.text.Normalizer

@Composable
fun HomeRoute(
    onPlay: (PlayableContent) -> Unit,
    onOpenDetails: (HomeContentItem) -> Unit,
    onOpenAccount: () -> Unit = {},
    onOpenSearch: (TopNavTab) -> Unit = {},
    viewModel: HomeViewModel = hiltViewModel(),
    advertisingViewModel: AdvertisingViewModel = hiltViewModel(),
    adultChannelViewModel: AdultChannelViewModel = hiltViewModel(),
    livePreviewViewModel: LivePreviewViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val banner by advertisingViewModel.banner.collectAsStateWithLifecycle()
    val adultPrompt by adultChannelViewModel.prompt.collectAsStateWithLifecycle()
    val livePreview by livePreviewViewModel.active.collectAsStateWithLifecycle()
    val livePreviewIssue by livePreviewViewModel.issue.collectAsStateWithLifecycle()
    val navigationScope = rememberCoroutineScope()
    var openingContent by remember { mutableStateOf(false) }
    val openAfterPreviewRelease: (() -> Unit) -> Unit = { action ->
        if (!openingContent) {
            openingContent = true
            navigationScope.launch {
                try {
                    if (livePreviewViewModel.stopBeforeNavigation()) action()
                } finally {
                    openingContent = false
                }
            }
        }
    }
    LaunchedEffect((uiState as? HomeUiState.Success)?.currentTab) {
        val tab = (uiState as? HomeUiState.Success)?.currentTab ?: return@LaunchedEffect
        advertisingViewModel.load(AdPlacement.CATALOG, AdContext(section = tab.name))
    }
    NavigationAudience(when ((uiState as? HomeUiState.Success)?.currentTab ?: TopNavTab.HOME) {
        TopNavTab.LIVE -> "CHANNELS"
        TopNavTab.MYLIST -> "MY_LIST"
        else -> ((uiState as? HomeUiState.Success)?.currentTab ?: TopNavTab.HOME).name
    })
    LifecycleStartEffect(viewModel) {
        viewModel.startCatalogSync()
        onStopOrDispose { viewModel.stopCatalogSync() }
    }
    LifecycleStartEffect(livePreviewViewModel) {
        onStopOrDispose { livePreviewViewModel.stopAsync() }
    }
    HomeScreen(
        uiState = uiState,
        onContentFocused = viewModel::onContentFocused,
        onPlay = { content ->
            openAfterPreviewRelease {
                val locked = (content as? PlayableContent.LiveChannel)?.let { live ->
                    (uiState as? HomeUiState.Success)?.let { state ->
                        (state.sections.flatMap { it.items } + state.heroContent)
                            .filterIsInstance<HomeContentItem.Live>()
                            .any { it.channel.id == live.channelId && adultChannelViewModel.needsPin(it.channel) }
                    }
                } == true
                if (locked) adultChannelViewModel.open((content as PlayableContent.LiveChannel).channelId)
                else onPlay(content)
            }
        },
        onOpenDetails = { item ->
            openAfterPreviewRelease {
                if (item is HomeContentItem.Live && adultChannelViewModel.needsPin(item.channel)) adultChannelViewModel.open(item.id)
                else onOpenDetails(item)
            }
        },
        onOpenAccount = { openAfterPreviewRelease(onOpenAccount) },
        onOpenSearch = { tab -> openAfterPreviewRelease { onOpenSearch(tab) } },
        onTabSelected = { tab -> livePreviewViewModel.stopAsync(); viewModel.onTabSelected(tab) },
        onGenreSelected = viewModel::onGenreSelected,
        onToggleFavorite = viewModel::toggleFavorite,
        onRetry = viewModel::retry,
        banner = banner,
        adultPrompt = adultPrompt,
        onAdultPinDigit = adultChannelViewModel::appendDigit,
        onAdultPinDelete = adultChannelViewModel::deleteDigit,
        onAdultPinSubmit = { adultChannelViewModel.submit { channelId ->
            openAfterPreviewRelease { onPlay(PlayableContent.LiveChannel(channelId)) }
        } },
        onAdultPinDismiss = adultChannelViewModel::dismiss,
        livePreview = livePreview,
        livePreviewIssue = livePreviewIssue,
        onLiveFocusChanged = livePreviewViewModel::onFocusChanged,
        onLivePreviewError = livePreviewViewModel::onPlayerError,
    )
}

@Composable
fun HomeScreen(
    uiState: HomeUiState,
    onContentFocused: (String) -> Unit,
    onPlay: (PlayableContent) -> Unit,
    onOpenDetails: (HomeContentItem) -> Unit = {},
    onOpenAccount: () -> Unit = {},
    onOpenSearch: (TopNavTab) -> Unit = {},
    onTabSelected: (TopNavTab) -> Unit = {},
    onGenreSelected: (String?) -> Unit = {},
    onToggleFavorite: (String) -> Unit = {},
    onRetry: () -> Unit,
    banner: com.tecnocable.go.domain.model.BannerAd? = null,
    adultPrompt: AdultChannelPrompt? = null,
    onAdultPinDigit: (Int) -> Unit = {},
    onAdultPinDelete: () -> Unit = {},
    onAdultPinSubmit: () -> Unit = {},
    onAdultPinDismiss: () -> Unit = {},
    livePreview: LivePreview? = null,
    livePreviewIssue: LivePreviewIssue? = null,
    onLiveFocusChanged: (HomeContentItem.Live, Boolean) -> Unit = { _, _ -> },
    onLivePreviewError: () -> Unit = {},
) {
    when (uiState) {
        HomeUiState.Loading -> HomeLoading()
        HomeUiState.Empty -> HomeStatus(stringResource(R.string.home_empty))
        HomeUiState.Error -> HomeError(onRetry)
		is HomeUiState.Success -> Box(Modifier.fillMaxSize()) {
            HomeCatalog(uiState, onContentFocused, onTabSelected, onGenreSelected, onToggleFavorite, onPlay, onOpenDetails, onOpenAccount, onOpenSearch,
                livePreview, livePreviewIssue, onLiveFocusChanged, onLivePreviewError)
            BottomBannerAd(banner, modifier = Modifier.align(Alignment.BottomCenter))
            adultPrompt?.let { prompt ->
                AdultPinDialog(prompt, onAdultPinDismiss, onAdultPinDigit, onAdultPinDelete, onAdultPinSubmit)
            }
        }
    }
}

@Composable
private fun HomeLoading() {
    val description = stringResource(R.string.home_loading)
    Canvas(Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack).padding(32.dp)
        .semantics { contentDescription = description }) {
        drawRoundRect(TecnocableColors.StreamingSurface, size = Size(size.width, size.height * .42f), cornerRadius = CornerRadius(6.dp.toPx()))
        val gap = 16.dp.toPx()
        val width = (size.width - gap * 3) / 4
        repeat(4) { index ->
            drawRoundRect(TecnocableColors.StreamingSurface,
                topLeft = Offset(index * (width + gap), size.height * .49f),
                size = Size(width, size.height * .43f), cornerRadius = CornerRadius(6.dp.toPx()))
        }
    }
}

@Composable
private fun HomeCatalog(
    state: HomeUiState.Success,
    onContentFocused: (String) -> Unit,
    onTabSelected: (TopNavTab) -> Unit,
    onGenreSelected: (String?) -> Unit,
    onToggleFavorite: (String) -> Unit,
    onPlay: (PlayableContent) -> Unit,
    onOpenDetails: (HomeContentItem) -> Unit,
    onOpenAccount: () -> Unit,
    onOpenSearch: (TopNavTab) -> Unit,
    livePreview: LivePreview?,
    livePreviewIssue: LivePreviewIssue?,
    onLiveFocusChanged: (HomeContentItem.Live, Boolean) -> Unit,
    onLivePreviewError: () -> Unit,
) {
    val rails = state.sections
    val hasContinueFirst = rails.firstOrNull()?.id == "continue-watching"
    var focusedSectionIndex by rememberSaveable(state.currentTab) { mutableIntStateOf(0) }
    var focusedChannelIndex by rememberSaveable(state.currentTab) { mutableIntStateOf(0) }
    val requesterMatrix = remember(state.currentTab) { mutableMapOf<Int, MutableList<FocusRequester>>() }
    val heroPlayRequester = remember { FocusRequester() }
    val firstGenreRequester = remember { FocusRequester() }
    val emptyActionRequester = remember { FocusRequester() }
    val density = LocalDensity.current
    var headerHeight by remember { mutableStateOf(72.dp) }

    LaunchedEffect(state.currentTab, rails.isEmpty()) {
        if (state.currentTab == TopNavTab.MYLIST && rails.isEmpty()) {
            withFrameNanos { }
            runCatching { emptyActionRequester.requestFocus() }
        }
    }

    LaunchedEffect(state.currentTab, state.focusedContentId, rails) {
        rails.forEachIndexed { sectionIndex, section ->
            val contentIndex = section.items.indexOfFirst { it.id == state.focusedContentId }
            if (contentIndex >= 0) {
                focusedSectionIndex = sectionIndex
                focusedChannelIndex = contentIndex
                return@LaunchedEffect
            }
        }
        focusedSectionIndex = 0
        focusedChannelIndex = 0
    }

    val listState = rememberLazyListState()
    var scrollTab by rememberSaveable { mutableStateOf(state.hero.tab.name) }
    LaunchedEffect(state.hero.tab) {
        if (scrollTab != state.hero.tab.name) listState.scrollToItem(0)
        scrollTab = state.hero.tab.name
    }
    val horizontalPadding = LocalClientLayout.current.horizontalPadding
    BoxWithConstraints(Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack).testTag("home-catalog")) {
        val catalogAvailableHeight = (maxHeight - headerHeight).coerceAtLeast(180.dp)
        Column(Modifier.fillMaxSize()) {
            TvTopNavigation(
                currentTab = state.currentTab,
                onTabSelected = onTabSelected,
                profileName = state.profileName,
                profileAvatarKey = state.profileAvatarKey,
                onProfileClick = onOpenAccount,
                onSearchClick = { onOpenSearch(state.currentTab) },
                modifier = Modifier.onSizeChanged { headerHeight = with(density) { it.height.toDp() } },
                downFocusRequester = when {
                    state.availableGenres.isNotEmpty() && state.currentTab in listOf(TopNavTab.MOVIES, TopNavTab.SERIES) -> firstGenreRequester
                    rails.isEmpty() -> emptyActionRequester
                    else -> heroPlayRequester
                },
            )
            if (state.currentTab == TopNavTab.MOVIES || state.currentTab == TopNavTab.SERIES) {
                LazyRow(
                    modifier = Modifier.fillMaxWidth().height(52.dp).testTag("home-genre-bar"),
                    contentPadding = PaddingValues(horizontal = horizontalPadding),
                    horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    item(key = "all") {
                        TvNavPill(
                            label = "Todos",
                            selected = state.selectedGenre == null,
                            onClick = { onGenreSelected(null) },
                            modifier = Modifier.focusRequester(firstGenreRequester).testTag("home-genre-all"),
                        )
                    }
                    items(state.availableGenres, key = { it }) { genre ->
                        val key = Normalizer.normalize(genre, Normalizer.Form.NFD)
                            .replace(Regex("\\p{M}+"), "")
                            .lowercase()
                            .replace(Regex("[^a-z0-9]+"), "-")
                        TvNavPill(
                            label = genre,
                            selected = state.selectedGenre == genre,
                            onClick = { onGenreSelected(genre) },
                            modifier = Modifier.testTag("home-genre-$key"),
                        )
                    }
                    item(key = "search") {
                        TvNavPill(
                            label = stringResource(R.string.search_in_section),
                            selected = false,
                            onClick = { onOpenSearch(state.currentTab) },
                            modifier = Modifier.testTag("home-genre-search"),
                        )
                    }
                }
            }
            LazyColumn(
                state = listState,
                modifier = Modifier.weight(1f).testTag("home-catalog-list"),
                contentPadding = PaddingValues(bottom = TecnocableSpacing.xxl),
                verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
            ) {
            if (state.currentTab == TopNavTab.MYLIST) item(key = "my-list-heading") {
                Column(Modifier.padding(horizontal = horizontalPadding, vertical = TecnocableSpacing.sm)) {
                    Text("Mi lista", color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.headlineMedium)
                    Text("${rails.sumOf { it.items.size }} disponibles · Guardados para ${state.profileName}",
                        color = TecnocableColors.TextSecondary, style = MaterialTheme.typography.bodyMedium)
                    if (rails.isNotEmpty()) Button(
                        onClick = { onToggleFavorite(state.focusedContentId) },
                        enabled = state.focusedContentId !in state.favoritePendingIds,
                        modifier = Modifier.testTag("home-mylist-remove"),
                    ) { Text(if (state.focusedContentId in state.favoritePendingIds) "Guardando…" else "Quitar título seleccionado") }
                }
            }
            if (state.favoritePendingIds.isNotEmpty() && state.currentTab != TopNavTab.MYLIST) item(key = "favorite-pending") {
                Text("Guardando en Mi lista…", color = TecnocableColors.TextSecondary,
                    modifier = Modifier.padding(horizontal = horizontalPadding).semantics { liveRegion = LiveRegionMode.Polite })
            }
            state.favoriteMessage?.let { message -> item(key = "favorite-message") {
                Text(message, color = TecnocableColors.Cyan400,
                    modifier = Modifier.padding(horizontal = horizontalPadding).semantics { liveRegion = LiveRegionMode.Polite })
            } }
            if (rails.isNotEmpty()) {
                item(key = "hero") {
                    HeroSection(
                        content = state.heroContent,
                        availableHeight = catalogAvailableHeight,
                        onPlay = {
                            if (state.heroContent is HomeContentItem.VodSeries) onOpenDetails(state.heroContent)
                            else state.heroContent.playableContent()?.let(onPlay)
                        },
                        onMoreInfo = { onOpenDetails(state.heroContent) },
                        previewEnabled = state.heroContent.hasPlayablePreview,
                        playFocusRequester = heroPlayRequester,
                        playLabel = when {
                            state.heroContent is HomeContentItem.VodSeries -> "Ver episodios"
                            (state.progress[state.heroContent.id] ?: 0f).let { it > 0f && it < 1f } -> "Continuar viendo"
                            else -> null
                        },
                    )
                }
            }
            if (state.currentTab == TopNavTab.HOME && state.topTen.isNotEmpty && !hasContinueFirst) {
                item(key = "top-ten") {
                    TopTenRail(
                        topTen = state.topTen,
                        onOpenDetails = onOpenDetails,
                        modifier = Modifier.padding(horizontal = horizontalPadding),
                    )
                }
            }
            if (rails.isEmpty()) {
                item(key = "empty-tab") {
                    Column(Modifier.padding(horizontal = horizontalPadding, vertical = TecnocableSpacing.lg),
                        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm)) {
                    Text(
                        text = stringResource(
                            when (state.currentTab) {
                                TopNavTab.MOVIES -> R.string.home_movies_empty
                                TopNavTab.SERIES -> R.string.home_series_empty
                                TopNavTab.MYLIST -> R.string.home_no_favorites
                                else -> R.string.home_empty
                            },
                        ),
                        color = TecnocableColors.TextSecondary,
                        style = MaterialTheme.typography.bodyLarge,
                    )
                    Button(
                        onClick = { onOpenSearch(if (state.currentTab == TopNavTab.MYLIST) TopNavTab.HOME else state.currentTab) },
                        modifier = Modifier.focusRequester(emptyActionRequester).testTag("home-mylist-explore"),
                    ) { Text(if (state.currentTab == TopNavTab.MYLIST) "Explorar películas y series" else "Buscar contenido") }
                    }
                }
            }
            itemsIndexed(rails, key = { _, section -> section.id }) { sectionIndex, section ->
                val requesters = requesterMatrix.getOrPut(sectionIndex) { mutableListOf() }
                val focusedIndex = if (sectionIndex == focusedSectionIndex) focusedChannelIndex else -1
                val focusChanged: (Int) -> Unit = { contentIndex ->
                    focusedSectionIndex = sectionIndex
                    focusedChannelIndex = contentIndex
                    onContentFocused(section.items[contentIndex].id)
                }
                val railModifier = Modifier.padding(horizontal = horizontalPadding)
                ChannelRail(
                    section = section,
                    focusedIndex = focusedIndex,
                    onItemFocused = focusChanged,
                    onPlay = { content ->
                        if (content is HomeContentItem.Live) {
                            content.playableContent().let(onPlay)
                        } else {
                            onOpenDetails(content)
                        }
                    },
                    onToggleFavorite = { content -> onToggleFavorite(content.id) },
                    favoriteIds = state.favoriteIds,
					progress = state.progress,
                    focusRequesters = requesters,
                    modifier = railModifier,
                    livePreview = livePreview,
                    livePreviewIssue = livePreviewIssue,
                    onLiveFocusChanged = onLiveFocusChanged,
                    onLivePreviewError = onLivePreviewError,
                )
                if (sectionIndex == 0 && hasContinueFirst && state.currentTab == TopNavTab.HOME && state.topTen.isNotEmpty) {
                    TopTenRail(
                        topTen = state.topTen,
                        onOpenDetails = onOpenDetails,
                        modifier = Modifier.padding(horizontal = horizontalPadding, vertical = TecnocableSpacing.md),
                    )
                }
            }
            }
        }
    }
}

@Composable
private fun HomeStatus(message: String) {
    Box(Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack), contentAlignment = Alignment.Center) {
        Text(message, color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.bodyLarge)
    }
}

@Composable
private fun HomeError(onRetry: () -> Unit) {
    val requester = remember { FocusRequester() }
    LaunchedEffect(Unit) { requester.requestFocus() }
    Column(
        Modifier.fillMaxSize().background(TecnocableColors.StreamingBlack),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md, Alignment.CenterVertically),
    ) {
        Text(stringResource(R.string.home_catalog_error_title), color = TecnocableColors.TextPrimary, style = MaterialTheme.typography.titleLarge)
        Text(stringResource(R.string.home_catalog_error_help), color = TecnocableColors.TextSecondary, style = MaterialTheme.typography.bodySmall)
        Button(onClick = onRetry, modifier = Modifier.focusRequester(requester)) { Text(stringResource(R.string.home_retry)) }
    }
}
