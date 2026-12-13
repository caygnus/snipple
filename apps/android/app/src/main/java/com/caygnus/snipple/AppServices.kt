package com.caygnus.snipple

import android.content.Context
import androidx.datastore.core.DataStore
import androidx.datastore.core.handlers.ReplaceFileCorruptionHandler
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.preferencesDataStore
import com.caygnus.snipple.auth.AuthRepository
import com.caygnus.snipple.link.PendingLinks
import com.caygnus.snipple.server.ServerConnection
import com.caygnus.snipple.server.ServerSettings
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import okhttp3.OkHttpClient
import java.util.concurrent.TimeUnit

private val Context.preferencesStore: DataStore<Preferences> by preferencesDataStore(
    name = "preferences",
    corruptionHandler = ReplaceFileCorruptionHandler { emptyPreferences() },
)

class AppServices(private val context: Context) {
    val network: OkHttpClient by lazy { OkHttpClient() }

    val http: OkHttpClient by lazy {
        network.newBuilder()
            .connectTimeout(15, TimeUnit.SECONDS)
            .readTimeout(30, TimeUnit.SECONDS)
            .logRequests()
            .build()
    }

    val preferences: DataStore<Preferences> get() = context.preferencesStore

    val scope: CoroutineScope by lazy { CoroutineScope(SupervisorJob() + Dispatchers.Default) }

    val serverSettings: ServerSettings by lazy { ServerSettings(preferences) }

    val connection: ServerConnection by lazy { ServerConnection(serverSettings, lazy { http }, scope) }

    val auth: AuthRepository by lazy { AuthRepository(connection, scope) }

    val pendingLinks: PendingLinks by lazy { PendingLinks(preferences, scope) }
}
