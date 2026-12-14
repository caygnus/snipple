package com.caygnus.snipple.settings

import android.content.Intent
import android.os.Build
import android.provider.Settings
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalContext
import androidx.core.app.NotificationManagerCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.caygnus.snipple.AppServices
import com.caygnus.snipple.BuildConfig
import com.caygnus.snipple.R
import com.caygnus.snipple.push.ui.NotificationPermission
import com.caygnus.snipple.settings.ui.SettingsActions
import com.caygnus.snipple.settings.ui.SettingsScreen
import com.caygnus.snipple.snackbar.SnackbarKind
import com.caygnus.snipple.snackbar.Snackbars
import com.caygnus.snipple.ui.Clipboard
import com.caygnus.snipple.ui.Links
import kotlinx.coroutines.launch
import java.io.IOException

@Composable
fun SettingsRoute(services: AppServices, onDigest: () -> Unit, onReminders: () -> Unit, onImport: () -> Unit, onServer: () -> Unit, onAppearance: () -> Unit, onDeleteAccount: () -> Unit) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val viewModel = viewModel { SettingsViewModel(services.me, services.telegram, services.billing, services.connection.config) }
    val state by viewModel.state.collectAsStateWithLifecycle()
    val serverUrl by produceState("") { value = services.connection.savedUrl().orEmpty() }
    var notificationsOn by remember { mutableStateOf(NotificationManagerCompat.from(context).areNotificationsEnabled()) }
    var asking by remember { mutableStateOf(false) }
    LaunchedEffect(viewModel) {
        viewModel.effects.collect { effect ->
            when (effect) {
                is SettingsEffect.OpenUrl -> if (!Links.browse(context, effect.url)) Snackbars.show(SnackbarKind.Error, R.string.page_refused)
                is SettingsEffect.OpenLink -> Links.open(context, effect.url)
            }
        }
    }
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        viewModel.load()
        notificationsOn = NotificationManagerCompat.from(context).areNotificationsEnabled()
    }
    val openNotificationSettings = {
        context.startActivity(
            Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS).putExtra(Settings.EXTRA_APP_PACKAGE, context.packageName).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
        )
    }
    SettingsScreen(
        state, notificationsOn, serverUrl, services.me,
        SettingsActions(
            retry = viewModel::load,
            setDigestEnabled = { viewModel.setDigest(enabled = it) },
            setDigestDay = { viewModel.setDigest(day = it) },
            setDigestHour = { viewModel.setDigest(hour = it) },
            useDeviceZone = viewModel::useDeviceZone,
            openDigest = onDigest,
            openReminders = onReminders,
            openNotificationSettings = openNotificationSettings,
            turnOnNotifications = { if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) asking = true else openNotificationSettings() },
            copyPushToken = {
                if (BuildConfig.DEBUG) {
                    scope.launch {
                        try {
                            if (Clipboard.copy(context, "FCM token", services.push.token())) Snackbars.show(SnackbarKind.Success, R.string.copied)
                        } catch (none: IOException) {
                            Snackbars.show(SnackbarKind.Error, R.string.library_failed)
                        }
                    }
                }
            },
            openImport = onImport,
            setAutoFile = viewModel::setAutoFile,
            setShareUsage = viewModel::setShareUsage,
            openAppearance = onAppearance,
            changeServer = onServer,
            signOut = { scope.launch { services.auth.signOut() } },
            pageRefusedShown = viewModel::pageRefusedShown,
            upgrade = viewModel::upgrade,
            managePlan = viewModel::managePlan,
            linkTelegram = viewModel::linkTelegram,
            unlinkTelegram = viewModel::unlinkTelegram,
            deleteAccount = onDeleteAccount,
        ),
    )
    if (asking) {
        NotificationPermission(
            onAnswered = { granted ->
                asking = false
                notificationsOn = NotificationManagerCompat.from(context).areNotificationsEnabled()
                scope.launch { services.push.permissionAnswered(granted) }
            },
            onDismiss = { asking = false },
        )
    }
}
