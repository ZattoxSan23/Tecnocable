package com.tecnocable.go.presentation.navigation

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.navigation.NavType
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import com.tecnocable.go.presentation.screens.splash.SplashDestination
import com.tecnocable.go.presentation.screens.splash.SplashRoute
import com.tecnocable.go.presentation.screens.home.HomeRoute
import com.tecnocable.go.presentation.screens.login.LoginRoute
import com.tecnocable.go.presentation.screens.player.PlayerRoute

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
                    navController.navigate(AppRoute.Home.route) {
                        popUpTo(AppRoute.Login.route) { inclusive = true }
                        launchSingleTop = true
                    }
                },
            )
        }
        composable(AppRoute.Home.route) {
            HomeRoute(onPlay = { channelId ->
                navController.navigate(AppRoute.Player.create(channelId)) {
                    launchSingleTop = true
                }
            })
        }
        composable(
            route = AppRoute.Player.route,
            arguments = listOf(navArgument(AppRoute.Player.CHANNEL_ID) { type = NavType.StringType }),
        ) { PlayerRoute() }
    }
}
