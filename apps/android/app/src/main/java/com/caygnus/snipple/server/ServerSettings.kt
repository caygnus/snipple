package com.caygnus.snipple.server

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import com.caygnus.snipple.api.ApiJson
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

class ServerSettings(private val preferences: DataStore<Preferences>) {
    val serverUrl: Flow<String?> = preferences.data.map { it[SERVER_URL] }

    val config: Flow<ServerConfig?> = preferences.data.map { saved ->
        saved[SERVER_CONFIG]?.let { runCatching { ApiJson.decodeFromString<ServerConfig>(it) }.getOrNull() }
    }

    suspend fun save(url: String, config: ServerConfig) {
        preferences.edit {
            it[SERVER_URL] = url
            it[SERVER_CONFIG] = ApiJson.encodeToString(config)
        }
    }

    suspend fun clearConfig() {
        preferences.edit { it.remove(SERVER_CONFIG) }
    }

    private companion object {
        val SERVER_URL = stringPreferencesKey("server_url")
        val SERVER_CONFIG = stringPreferencesKey("server_config")
    }
}
