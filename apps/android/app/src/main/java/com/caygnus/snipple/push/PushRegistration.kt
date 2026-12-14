package com.caygnus.snipple.push

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.os.Build
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import com.caygnus.snipple.analytics.Analytics
import com.caygnus.snipple.analytics.AnalyticsEvent
import com.caygnus.snipple.api.ApiError
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.server.ServerConfig
import com.google.firebase.FirebaseApp
import com.google.firebase.messaging.FirebaseMessaging
import java.io.IOException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException

class PushRegistration(
    private val context: Context,
    private val api: () -> PushApi,
    private val preferences: DataStore<Preferences>,
    private val config: StateFlow<ServerConfig?>,
    private val scope: CoroutineScope,
) {
    private val inOrder = Mutex()

    val shouldAsk: Flow<Boolean> = combine(preferences.data.map { it[DECLINED] == true }, config) { declined, config ->
        !declined && config?.pushEnabled == true && firebaseReady() && needsPermission() && !notificationsAllowed()
    }

    suspend fun signedIn() {
        if (!canRegister()) return
        inOrder.withLock { attempt("register") { register(token()) } }
    }

    fun tokenChanged(fcmToken: String) {
        scope.launch {
            if (canRegister()) inOrder.withLock { attempt("register") { register(fcmToken) } }
        }
    }

    suspend fun permissionAnswered(granted: Boolean) {
        preferences.edit { it[DECLINED] = !granted }
        Analytics.track(AnalyticsEvent.PUSH_PERMISSION_ANSWERED)
        if (granted) signedIn()
    }

    suspend fun unregister() {
        inOrder.withLock {
            val saved = preferences.data.first()[TOKEN] ?: return
            attempt("unregister") { api().unregisterDevice(saved) }
            preferences.edit { it.remove(TOKEN) }
        }
    }

    suspend fun forget() {
        inOrder.withLock { preferences.edit { it.remove(TOKEN) } }
    }

    @Suppress("DEPRECATION")
    suspend fun token(): String = suspendCancellableCoroutine { found ->
        FirebaseMessaging.getInstance().token.addOnCompleteListener { task ->
            if (task.isSuccessful) found.resume(task.result) else found.resumeWithException(IOException("no push token", task.exception))
        }
    }

    private suspend fun register(fcmToken: String) {
        if (preferences.data.first()[TOKEN] == fcmToken) return
        api().registerDevice(fcmToken)
        preferences.edit { it[TOKEN] = fcmToken }
    }

    private fun canRegister() = config.value?.pushEnabled == true && firebaseReady() && notificationsAllowed()

    private fun firebaseReady() = FirebaseApp.getApps(context).isNotEmpty()

    private fun notificationsAllowed() = NotificationManagerCompat.from(context).areNotificationsEnabled()

    private fun needsPermission() =
        Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU &&
            ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED

    private inline fun attempt(what: String, action: () -> Unit) {
        try {
            action()
        } catch (failed: IOException) {
            Logger.w(failed, tag = TAG) { "push $what failed" }
        } catch (failed: ApiError) {
            Logger.w(failed, tag = TAG) { "push $what failed" }
        }
    }

    private companion object {
        const val TAG = "Push"
        val TOKEN = stringPreferencesKey("fcm_token")
        val DECLINED = booleanPreferencesKey("notifications_declined")
    }
}
