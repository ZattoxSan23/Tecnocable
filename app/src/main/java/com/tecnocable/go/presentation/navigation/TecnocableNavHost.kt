package com.tecnocable.go.presentation.navigation

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.navigation.NavType
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.screens.splash.SplashDestination
import com.tecnocable.go.presentation.screens.splash.SplashRoute
import com.tecnocable.go.presentation.screens.home.HomeRoute
import com.tecnocable.go.presentation.screens.login.LoginRoute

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
        ) { PendingDestination(stringResource(R.string.pending_player)) }
    }
}

@Composable
private fun PendingDestination(label: String) {
    Box(
        modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background),
        contentAlignment = Alignment.Center,
    ) {
        Text(text = label, color = MaterialTheme.colorScheme.onBackground)
    }
}
