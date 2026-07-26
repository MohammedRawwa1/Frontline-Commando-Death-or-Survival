package com.frontline.commando

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.Surface
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.navigation.compose.rememberNavController
import com.frontline.commando.ui.navigation.AppNavHost
import com.frontline.commando.ui.navigation.Routes
import com.frontline.commando.ui.theme.FrontlineCommandoTheme

/**
 * Single-activity Compose host. Navigation between login, hub, campaign,
 * and survival screens is handled by Navigation Compose.
 */
class MainActivity : ComponentActivity() {

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()

        val api = (application as FrontlineApp).api

        setContent {
            FrontlineCommandoTheme {
                Surface(modifier = Modifier.fillMaxSize()) {
                    val navController = rememberNavController()

                    val startDestination = remember {
                        if (api.isLoggedIn()) Routes.HUB else Routes.LOGIN
                    }

                    AppNavHost(
                        navController = navController,
                        startDestination = startDestination,
                        onLogout = { api.logout() },
                    )
                }
            }
        }
    }
}
