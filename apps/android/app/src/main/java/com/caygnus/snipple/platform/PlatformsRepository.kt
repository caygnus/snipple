package com.caygnus.snipple.platform

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import com.caygnus.snipple.api.ApiJson
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.server.ServerConfig
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

class PlatformsRepository(
    private val api: PlatformsApi,
    private val preferences: DataStore<Preferences>,
    config: StateFlow<ServerConfig?>,
    scope: CoroutineScope,
) {
    private val _platforms = MutableStateFlow<List<PlatformInfo>>(emptyList())
    val platforms: StateFlow<List<PlatformInfo>> = _platforms.asStateFlow()

    init {
        scope.launch {
            preferences.data.first()[PLATFORMS]?.let { saved ->
                runCatching { ApiJson.decodeFromString<List<PlatformInfo>>(saved) }.getOrNull()?.let { _platforms.value = it }
            }
            config.filterNotNull().collectLatest { refetch() }
        }
    }

    fun info(slug: String): PlatformInfo = _platforms.value.firstOrNull { it.slug == slug } ?: PlatformInfo(slug, slug, "")

    private suspend fun refetch() {
        try {
            val fresh = api.listPlatforms()
            _platforms.value = fresh
            preferences.edit { it[PLATFORMS] = ApiJson.encodeToString(fresh) }
        } catch (cancelled: CancellationException) {
            throw cancelled
        } catch (failed: Exception) {
            Logger.w(failed, tag = "Platforms") { "platform list did not load" }
        }
    }

    private companion object {
        val PLATFORMS = stringPreferencesKey("platforms")
    }
}
