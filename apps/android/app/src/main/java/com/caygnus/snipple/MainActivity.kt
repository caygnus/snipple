package com.caygnus.snipple

import android.content.Intent
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Modifier
import androidx.core.splashscreen.SplashScreen.Companion.installSplashScreen
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.NavHostController
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import androidx.navigation.toRoute
import com.caygnus.snipple.analytics.Analytics
import com.caygnus.snipple.analytics.ScreenNames
import com.caygnus.snipple.ask.AskViewModel
import com.caygnus.snipple.auth.AuthPhase
import com.caygnus.snipple.auth.AuthViewModel
import com.caygnus.snipple.auth.ServerRoute
import com.caygnus.snipple.auth.SignInRoute
import com.caygnus.snipple.auth.WelcomeRoute
import com.caygnus.snipple.auth.ui.ServerScreen
import com.caygnus.snipple.auth.ui.SignInScreen
import com.caygnus.snipple.auth.ui.WelcomeScreen
import com.caygnus.snipple.cleanup.CleanupOfferViewModel
import com.caygnus.snipple.cleanup.CleanupRoute
import com.caygnus.snipple.cleanup.CleanupViewModel
import com.caygnus.snipple.cleanup.ui.CleanupScreen
import com.caygnus.snipple.collection.CollectionRoute
import com.caygnus.snipple.collection.CollectionsRoute
import com.caygnus.snipple.collection.CollectionsViewModel
import com.caygnus.snipple.collection.OutcomeRoute
import com.caygnus.snipple.collection.OutcomeViewModel
import com.caygnus.snipple.collection.ui.CollectionScreen
import com.caygnus.snipple.collection.ui.CollectionsScreen
import com.caygnus.snipple.collection.ui.OutcomeScreen
import com.caygnus.snipple.find.FindViewModel
import com.caygnus.snipple.home.HomeRoute
import com.caygnus.snipple.home.HomeTab
import com.caygnus.snipple.home.ui.HomeScreen
import com.caygnus.snipple.imports.ImportRoute
import com.caygnus.snipple.imports.ImportViewModel
import com.caygnus.snipple.imports.ui.ImportScreen
import com.caygnus.snipple.item.ItemRoute
import com.caygnus.snipple.item.Filters
import com.caygnus.snipple.item.ItemViewModel
import com.caygnus.snipple.item.LibraryViewModel
import com.caygnus.snipple.item.ui.ItemScreen
import com.caygnus.snipple.link.LinkIntent
import com.caygnus.snipple.link.LinkTarget
import com.caygnus.snipple.push.ui.NotificationPermission
import com.caygnus.snipple.resurface.DigestRoute
import com.caygnus.snipple.resurface.DigestViewModel
import com.caygnus.snipple.resurface.RemindersRoute
import com.caygnus.snipple.resurface.RemindersViewModel
import com.caygnus.snipple.resurface.ui.DigestScreen
import com.caygnus.snipple.resurface.ui.RemindersScreen
import com.caygnus.snipple.settings.AccountViewModel
import com.caygnus.snipple.settings.AppearanceRoute
import com.caygnus.snipple.settings.DeleteAccountRoute
import com.caygnus.snipple.settings.SettingsRoute
import com.caygnus.snipple.settings.ui.AppearanceScreen
import com.caygnus.snipple.settings.ui.DeleteAccountScreen
import com.caygnus.snipple.share.DemoRoute
import com.caygnus.snipple.share.FirstRunStep
import com.caygnus.snipple.share.PinRoute
import com.caygnus.snipple.share.ShareState
import com.caygnus.snipple.share.StartRoute
import com.caygnus.snipple.share.ui.DemoScreen
import com.caygnus.snipple.share.ui.PinScreen
import com.caygnus.snipple.share.ui.StartScreen
import com.caygnus.snipple.snackbar.SnackbarKind
import com.caygnus.snipple.snackbar.Snackbars
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.ThemeChoice
import com.caygnus.snipple.log.Logger
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {
    private val services get() = (application as SnippleApplication).services

    private val auth: AuthViewModel by viewModels {
        viewModelFactory { initializer { AuthViewModel(services.auth, services.connection) } }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        installSplashScreen().setKeepOnScreenCondition { auth.phase.value == AuthPhase.Loading }
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        services.pendingLinks.restore()
        if (savedInstanceState == null) handle(intent)
        lifecycleScope.launch {
            repeatOnLifecycle(Lifecycle.State.STARTED) {
                services.auth.signedIn.collect {
                    if (it) {
                        services.push.signedIn()
                        syncAnalytics()
                        reportPendingShare(services.shareSaver.savePending())
                    }
                }
            }
        }
        setContent {
            val theme by services.themeStore.choice.collectAsStateWithLifecycle(ThemeChoice.MARKER)
            SnippleTheme(theme) {
                Surface(color = SnippleTheme.colors.surfacePage) {
                    if (auth.phase.collectAsStateWithLifecycle().value == AuthPhase.Loading) Box(Modifier.fillMaxSize()) else SnippleNavHost(auth, services)
                }
            }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        handle(intent)
    }

    private suspend fun syncAnalytics() {
        Analytics.optOut(true)
        try {
            val me = services.me.get()
            Analytics.optOut(!me.shareUsageData)
            Analytics.identify(me.id)
        } catch (cancelled: CancellationException) {
            throw cancelled
        } catch (failed: Exception) {
            Logger.w(failed, tag = "Analytics") { "usage sharing not read" }
        }
    }

    private fun reportPendingShare(state: ShareState?) {
        when (state) {
            null, ShareState.Saving, ShareState.SignedOut -> Unit
            is ShareState.Saved -> Snackbars.show(SnackbarKind.Success, R.string.share_saved)
            is ShareState.Queued -> Snackbars.show(SnackbarKind.Success, R.string.share_queued)
            ShareState.NoLink, ShareState.TooLong, is ShareState.Failed ->
                Snackbars.show(SnackbarKind.Error, if (state is ShareState.Failed && state.retrying) R.string.share_failed else R.string.share_bad_link)
            ShareState.RateLimited -> Snackbars.show(SnackbarKind.Error, R.string.share_failed)
        }
    }

    private fun handle(intent: Intent) {
        val link = LinkIntent.from(intent) ?: return
        if (link.target == LinkTarget.Auth) auth.linkReturned(intent) else services.pendingLinks.open(link)
    }
}

@Composable
private fun SnippleNavHost(auth: AuthViewModel, services: AppServices) {
    val navController = rememberNavController()
    val phase by auth.phase.collectAsStateWithLifecycle()
    val start = remember { if (phase == AuthPhase.SignedIn) HomeRoute() else if (auth.config.value != null) SignInRoute else WelcomeRoute }
    LaunchedEffect(navController) {
        navController.currentBackStackEntryFlow.collect { Analytics.screen(ScreenNames.of(it.destination.route)) }
    }
    LaunchedEffect(phase) { navController.reachSession(phase == AuthPhase.SignedIn) }
    LaunchedEffect(phase) {
        if (phase == AuthPhase.SignedIn) {
            services.pendingLinks.next.collect { link ->
                when (val target = link.target) {
                    is LinkTarget.Item -> navController.navigate(ItemRoute(target.id))
                    is LinkTarget.Digest -> navController.navigate(DigestRoute(target.id))
                    LinkTarget.Plan -> navController.navigate(HomeRoute(tab = HomeTab.YOU))
                    LinkTarget.Home, LinkTarget.Auth -> Unit
                }
                services.pendingLinks.taken(link)
            }
        }
    }
    val scope = rememberCoroutineScope()
    LaunchedEffect(phase) {
        if (phase == AuthPhase.SignedIn) {
            services.firstRun.step.collect { step ->
                when (step) {
                    FirstRunStep.Start -> if (navController.currentDestination?.hasRoute<StartRoute>() != true) navController.navigate(StartRoute)
                    FirstRunStep.Pin -> if (navController.currentDestination?.hasRoute<PinRoute>() != true) navController.navigate(PinRoute)
                    FirstRunStep.Done -> Unit
                }
            }
        }
    }
    NavHost(navController, startDestination = start) {
        composable<HomeRoute> { entry ->
            val find = viewModel { FindViewModel(services.search, services.items, services.recentFinds) }
            val ask = viewModel { AskViewModel(services.ask, services.connection.config) }
            val library = viewModel { LibraryViewModel(services.items) }
            val folders = viewModel { CollectionsViewModel(services.collections) }
            val cleanupOffer = viewModel { CleanupOfferViewModel(services.cleanupOffer) }
            LaunchedEffect(Unit) { services.timezoneSync.run() }
            val askForNotifications by remember {
                services.firstRun.canAskForNotifications.combine(services.push.shouldAsk) { first, ask -> first && ask }
            }.collectAsStateWithLifecycle(false)
            if (askForNotifications) {
                NotificationPermission(
                    onAnswered = { granted -> scope.launch { services.push.permissionAnswered(granted) } },
                    onDismiss = { scope.launch { services.push.permissionAnswered(false) } },
                )
            }
            HomeScreen(
                entry.toRoute<HomeRoute>().tab, find, ask, library, folders, cleanupOffer, services.platforms.platforms, services.importWaiting.waiting,
                onOpen = { navController.navigate(ItemRoute(it)) },
                onFolders = { navController.navigate(CollectionsRoute) },
                onCleanup = { navController.navigate(CleanupRoute) },
                onImport = { navController.navigate(ImportRoute) },
                onUpgrade = { navController.navigate(HomeRoute(tab = HomeTab.YOU)) },
                you = {
                    SettingsRoute(
                        services,
                        onDigest = { navController.navigate(DigestRoute()) },
                        onReminders = { navController.navigate(RemindersRoute) },
                        onImport = { navController.navigate(ImportRoute) },
                        onServer = { navController.navigate(ServerRoute) },
                        onDeleteAccount = { navController.navigate(DeleteAccountRoute) },
                        onAppearance = { navController.navigate(AppearanceRoute) },
                    )
                },
            )
        }
        composable<ItemRoute> { entry ->
            val item = viewModel { ItemViewModel(entry.toRoute<ItemRoute>().id, services.items, services.resurface, services.connection.config) }
            val platforms by services.platforms.platforms.collectAsStateWithLifecycle()
            val folders = viewModel { CollectionsViewModel(services.collections) }
            ItemScreen(item, folders, platforms, onBack = navController::popBackStack, onOpen = { navController.navigate(ItemRoute(it)) })
        }
        composable<CleanupRoute> {
            val cleanup = viewModel { CleanupViewModel(services.items, services.collections, services.resurface, services.preferences) }
            val folders = viewModel { CollectionsViewModel(services.collections) }
            val platforms by services.platforms.platforms.collectAsStateWithLifecycle()
            CleanupScreen(cleanup, folders, platforms, onBack = navController::popBackStack)
        }
        composable<ImportRoute> {
            val import = viewModel { ImportViewModel(services.imports, services.importWaiting) }
            val platforms by services.platforms.platforms.collectAsStateWithLifecycle()
            ImportScreen(import, platforms, onBack = navController::popBackStack)
        }
        composable<AppearanceRoute> {
            val theme by services.themeStore.choice.collectAsStateWithLifecycle(ThemeChoice.MARKER)
            val scope = rememberCoroutineScope()
            AppearanceScreen(theme, onChoose = { scope.launch { services.themeStore.set(it) } }, onBack = navController::popBackStack)
        }
        composable<CollectionsRoute> {
            val folders = viewModel { CollectionsViewModel(services.collections) }
            CollectionsScreen(folders, onBack = navController::popBackStack, onOpen = { navController.navigate(CollectionRoute(it)) })
        }
        composable<CollectionRoute> { entry ->
            val id = entry.toRoute<CollectionRoute>().id
            val folders = viewModel { CollectionsViewModel(services.collections) }
            val items = viewModel { LibraryViewModel(services.items, Filters(collectionId = id)) }
            val platforms by services.platforms.platforms.collectAsStateWithLifecycle()
            CollectionScreen(
                id, folders, items, platforms,
                onBack = navController::popBackStack,
                onOpen = { navController.navigate(ItemRoute(it)) },
                onOutcome = { navController.navigate(OutcomeRoute(id, it)) },
            )
        }
        composable<OutcomeRoute> { entry ->
            val route = entry.toRoute<OutcomeRoute>()
            val outcome = viewModel {
                OutcomeViewModel(route.collectionId, route.kind, services.collections, services.items, services.connection.config, services.preferences)
            }
            val platforms by services.platforms.platforms.collectAsStateWithLifecycle()
            OutcomeScreen(
                outcome, route.kind, platforms,
                onBack = navController::popBackStack,
                onOpen = { navController.navigate(ItemRoute(it)) },
                onUpgrade = { navController.navigate(HomeRoute(tab = HomeTab.YOU)) },
            )
        }
        composable<DeleteAccountRoute> {
            val account = viewModel { AccountViewModel(services.me, services.auth, services.push::forget) }
            DeleteAccountScreen(account, services.me, onBack = navController::popBackStack)
        }
        composable<RemindersRoute> {
            val reminders = viewModel { RemindersViewModel(services.resurface) }
            val platforms by services.platforms.platforms.collectAsStateWithLifecycle()
            RemindersScreen(reminders, platforms, onBack = navController::popBackStack, onOpen = { navController.navigate(ItemRoute(it)) })
        }
        composable<DigestRoute> { entry ->
            val digest = viewModel { DigestViewModel(entry.toRoute<DigestRoute>().id, services.resurface) }
            val platforms by services.platforms.platforms.collectAsStateWithLifecycle()
            DigestScreen(digest, platforms, onBack = navController::popBackStack, onOpen = { navController.navigate(ItemRoute(it)) })
        }
        composable<StartRoute> {
            val leave: () -> Unit = {
                scope.launch { services.firstRun.startShown() }
                navController.popBackStack()
            }
            StartScreen(
                onImport = {
                    scope.launch { services.firstRun.startShown() }
                    navController.navigate(ImportRoute) { popUpTo<StartRoute> { inclusive = true } }
                },
                onDemo = {
                    scope.launch { services.firstRun.startShown() }
                    navController.navigate(DemoRoute) { popUpTo<StartRoute> { inclusive = true } }
                },
                onSkip = leave,
            )
        }
        composable<DemoRoute> { DemoScreen(onDone = navController::popBackStack) }
        composable<PinRoute> {
            PinScreen(
                onDone = {
                    scope.launch { services.firstRun.pinShown() }
                    navController.popBackStack()
                },
            )
        }
        composable<WelcomeRoute> { WelcomeScreen(onContinue = { navController.navigate(SignInRoute) }) }
        composable<SignInRoute> { SignInScreen(auth, onOwnServer = { navController.navigate(ServerRoute) }) }
        composable<ServerRoute> {
            ServerScreen(auth, onBack = navController::popBackStack, onConnected = {
                if (runCatching { navController.getBackStackEntry<SignInRoute>() }.isSuccess) navController.popBackStack(SignInRoute, inclusive = false) else navController.popBackStack()
            })
        }
    }
}

private fun NavHostController.reachSession(signedIn: Boolean) {
    val onHome = currentDestination?.run {
        hasRoute<HomeRoute>() || hasRoute<ItemRoute>() || hasRoute<CleanupRoute>() || hasRoute<ImportRoute>() || hasRoute<AppearanceRoute>() || hasRoute<CollectionsRoute>() || hasRoute<CollectionRoute>() ||
            hasRoute<OutcomeRoute>() || hasRoute<RemindersRoute>() || hasRoute<DigestRoute>() || hasRoute<StartRoute>() || hasRoute<DemoRoute>() || hasRoute<PinRoute>() || hasRoute<ServerRoute>() || hasRoute<DeleteAccountRoute>()
    } == true
    when {
        signedIn && !onHome -> navigate(HomeRoute()) { popUpTo(graph.id) { inclusive = true } }
        !signedIn && onHome -> navigate(SignInRoute) { popUpTo(graph.id) { inclusive = true } }
    }
}
