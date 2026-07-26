package com.frontline.commando.ui.navigation

import androidx.compose.runtime.Composable
import androidx.navigation.NavHostController
import androidx.navigation.NavType
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.navArgument
import com.frontline.commando.ui.campaign.CampaignScreen
import com.frontline.commando.ui.hub.HubScreen
import com.frontline.commando.ui.login.LoginScreen
import com.frontline.commando.ui.survival.SurvivalScreen

/**
 * Route definitions — type-safe route constants.
 */
object Routes {
    const val LOGIN = "login"
    const val HUB = "hub"
    const val CAMPAIGN = "campaign"
    const val SURVIVAL = "survival"
}

@Composable
fun AppNavHost(
    navController: NavHostController,
    startDestination: String,
    onLogout: () -> Unit,
) {
    NavHost(
        navController = navController,
        startDestination = startDestination,
    ) {
        composable(Routes.LOGIN) {
            LoginScreen(
                onLoginSuccess = {
                    navController.navigate(Routes.HUB) {
                        popUpTo(Routes.LOGIN) { inclusive = true }
                    }
                }
            )
        }

        composable(Routes.HUB) {
            HubScreen(
                onNavigateToCampaign = { navController.navigate(Routes.CAMPAIGN) },
                onNavigateToSurvival = { navController.navigate(Routes.SURVIVAL) },
                onLogout = {
                    onLogout()
                    navController.navigate(Routes.LOGIN) {
                        popUpTo(0) { inclusive = true }
                    }
                },
            )
        }

        composable(Routes.CAMPAIGN) {
            CampaignScreen(
                onBack = { navController.popBackStack() },
            )
        }

        composable(Routes.SURVIVAL) {
            SurvivalScreen(
                onBack = { navController.popBackStack() },
            )
        }
    }
}
