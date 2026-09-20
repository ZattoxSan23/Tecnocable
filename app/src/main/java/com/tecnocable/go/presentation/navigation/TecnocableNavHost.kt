package com.tecnocable.go.presentation.navigation

import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.navigation.NavType
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.presentation.screens.splash.SplashDestination
import com.tecnocable.go.presentation.screens.splash.SplashRoute
import com.tecnocable.go.presentation.screens.home.HomeRoute
import com.tecnocable.go.presentation.screens.home.ContentDetailScreen
import com.tecnocable.go.presentation.screens.home.HomeContentItem
import com.tecnocable.go.presentation.screens.home.HomeUiState
import com.tecnocable.go.presentation.screens.home.HomeViewModel
import com.tecnocable.go.presentation.screens.series.SeriesRoute
import com.tecnocable.go.presentation.screens.login.LoginRoute
import com.tecnocable.go.presentation.screens.player.PlayerRoute
import com.tecnocable.go.presentation.screens.profiles.ProfilesRoute
import com.tecnocable.go.presentation.screens.profiles.ProfileManagementRoute
import com.tecnocable.go.presentation.screens.account.AccountDestination
import com.tecnocable.go.presentation.screens.account.AccountRoute

private const val RESTORE_PROFILE_MANAGEMENT_FOCUS = "restore-profile-management-focus"

@Composable
fun TecnocableNavHost() {
    val navController = rememberNavController()
    NavHost(
        navController = navController,
        startDestination = AppRoute.Splash.route,
        modifier = Modifier.testTag("tecnocable-go-root"),
    ) {
        composable(AppRoute.Splash.route) {
            SplashRoute(onDestination = { destination ->
                val route = when (destination) {
                    SplashDestination.Login -> AppRoute.Login.route
                    SplashDestination.Home -> AppRoute.Home.route
                }
                navController.navigate(route) {
                    popUpTo(AppRoute.Splash.route) { inclusive = true }
                    launchSingleTop = true
                }
            })
        }
        composable(AppRoute.Login.route) {
            LoginRoute(
                onLoginSuccess = {
                    navController.navigate(AppRoute.Profiles.route) {
                        popUpTo(AppRoute.Login.route) { inclusive = true }
                        launchSingleTop = true
                    }
                },
            )
        }
        composable(AppRoute.Profiles.route) { entry ->
            val restoreManagementFocus by entry.savedStateHandle
                .getStateFlow(RESTORE_PROFILE_MANAGEMENT_FOCUS, false)
                .collectAsStateWithLifecycle()
            ProfilesRoute(
                onProfileSelected = {
                    navController.navigate(AppRoute.Home.route) {
                        popUpTo(AppRoute.Profiles.route) { inclusive = true }
                        launchSingleTop = true
                    }
                },
                onManageProfiles = {
                    navController.navigate(AppRoute.ProfileManagement.route) { launchSingleTop = true }
                },
                requestManagementFocus = restoreManagementFocus,
                onManagementFocusHandled = {
                    entry.savedStateHandle[RESTORE_PROFILE_MANAGEMENT_FOCUS] = false
                },
            )
        }
        composable(AppRoute.Home.route) {
            val homeViewModel: HomeViewModel = hiltViewModel()
            HomeRoute(
                onPlay = { content ->
                    navController.navigate(AppRoute.Player.create(content)) {
                        launchSingleTop = true
                    }
                },
                onOpenDetails = { content ->
                    val route = if (content is HomeContentItem.VodSeries) AppRoute.Series.create(content.id) else AppRoute.Detail.create(content.id)
                    navController.navigate(route) { launchSingleTop = true }
                },
                onOpenAccount = {
                    navController.navigate(AppRoute.Account.route) { launchSingleTop = true }
                },
                viewModel = homeViewModel,
            )
        }
        composable(
            route = AppRoute.Series.route,
            arguments = listOf(navArgument(AppRoute.Series.SERIES_ID) { type = NavType.StringType }),
        ) {
            SeriesRoute(
                onPlay = { content -> navController.navigate(AppRoute.Player.create(content)) { launchSingleTop = true } },
                onBack = { navController.popBackStack() },
            )
        }
        composable(
            route = AppRoute.Detail.route,
            arguments = listOf(navArgument(AppRoute.Detail.CONTENT_ID) { type = NavType.StringType }),
        ) { entry ->
            val homeEntry = remember(entry) { navController.getBackStackEntry(AppRoute.Home.route) }
            val homeViewModel: HomeViewModel = hiltViewModel(homeEntry)
            val homeState by homeViewModel.uiState.collectAsStateWithLifecycle()
            val contentId = entry.arguments?.getString(AppRoute.Detail.CONTENT_ID).orEmpty()
            val success = homeState as? HomeUiState.Success
            val content = success?.sections?.asSequence()?.flatMap { it.items.asSequence() }
                ?.firstOrNull { it.id == contentId }
                ?: success?.heroContent?.takeIf { it.id == contentId }
            ContentDetailScreen(
                content = content,
                favorite = contentId in success?.favoriteIds.orEmpty(),
                onPlay = { content?.playableContent()?.let { navController.navigate(AppRoute.Player.create(it)) } },
                onToggleFavorite = { homeViewModel.toggleFavorite(contentId) },
                onBack = { navController.popBackStack() },
            )
        }
        composable(AppRoute.Account.route) {
            AccountRoute(onDestination = { destination ->
                when (destination) {
                    AccountDestination.Profiles -> navController.navigate(AppRoute.Profiles.route) {
                        popUpTo(AppRoute.Account.route) { inclusive = true }
                        launchSingleTop = true
                    }
                    AccountDestination.ProfileManagement -> navController.navigate(AppRoute.ProfileManagement.route) {
                        launchSingleTop = true
                    }
                    AccountDestination.Login -> navController.navigate(AppRoute.Login.route) {
                        popUpTo(AppRoute.Home.route) { inclusive = true }
                        launchSingleTop = true
                    }
                }
            })
        }
        composable(AppRoute.ProfileManagement.route) {
            ProfileManagementRoute(onBack = {
                navController.previousBackStackEntry?.savedStateHandle?.set(RESTORE_PROFILE_MANAGEMENT_FOCUS, true)
                navController.popBackStack()
            })
        }
        composable(
            route = AppRoute.Player.route,
            arguments = listOf(
                navArgument(AppRoute.Player.CONTENT_TYPE) { type = NavType.StringType },
                navArgument(AppRoute.Player.CONTENT_ID) { type = NavType.StringType },
            ),
        ) {
            PlayerRoute(onBack = { navController.popBackStack() }, onPlayNextEpisode = { episodeId ->
                val currentDestinationId = navController.currentDestination?.id
                navController.navigate(AppRoute.Player.create(PlayableContent.Episode(episodeId))) {
                    currentDestinationId?.let { destinationId -> popUpTo(destinationId) { inclusive = true } }
                }
            }, onOpenSeries = { seriesId ->
                navController.navigate(AppRoute.Series.create(seriesId))
            }, onOpenProfileManagement = {
                navController.navigate(AppRoute.ProfileManagement.route) { launchSingleTop = true }
            })
        }
    }
}
