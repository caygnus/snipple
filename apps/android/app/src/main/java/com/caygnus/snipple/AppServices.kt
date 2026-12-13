package com.caygnus.snipple

import android.content.Context
import androidx.datastore.core.DataStore
import androidx.datastore.core.handlers.ReplaceFileCorruptionHandler
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.preferencesDataStore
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
}
