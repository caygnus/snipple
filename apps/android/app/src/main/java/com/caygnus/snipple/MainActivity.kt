package com.caygnus.snipple

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.core.splashscreen.SplashScreen.Companion.installSplashScreen
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import com.caygnus.snipple.ui.theme.SnippleTheme
import kotlinx.serialization.Serializable

@Serializable
data object HomeRoute

@Serializable
data object SignInRoute

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        installSplashScreen()
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent {
            SnippleTheme {
                Surface(color = SnippleTheme.colors.surfacePage) { SnippleNavHost() }
            }
        }
    }
}

@Composable
private fun SnippleNavHost() {
    val navController = rememberNavController()
    NavHost(navController, startDestination = SignInRoute) {
        composable<HomeRoute> { Box(Modifier.fillMaxSize()) }
        composable<SignInRoute> { Box(Modifier.fillMaxSize()) }
    }
}
