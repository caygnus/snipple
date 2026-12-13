package com.caygnus.snipple.server

import com.caygnus.snipple.BuildConfig
import com.caygnus.snipple.api.ApiClient
import com.caygnus.snipple.api.ApiError
import io.github.jan.supabase.SupabaseClient
import io.github.jan.supabase.auth.Auth
import io.github.jan.supabase.auth.FlowType
import io.github.jan.supabase.createSupabaseClient
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.OkHttpClient

class ServerConnection(
    private val settings: ServerSettings,
    private val http: Lazy<OkHttpClient>,
    private val scope: CoroutineScope,
) {
    private val _config = MutableStateFlow<ServerConfig?>(null)
    val config: StateFlow<ServerConfig?> = _config

    private val restored: Job = scope.launch { _config.value = settings.config.first() }

    private var client: Pair<ServerConfig, SupabaseClient>? = null

    suspend fun restored() = restored.join()

    suspend fun savedUrl(): String? = settings.serverUrl.first()

    suspend fun connect(url: String): ServerConfig {
        val base = requireNotNull(ServerUrl.normalize(url, allowHttp = BuildConfig.DEBUG)) { "not a server address" }
        val found = fetch(base)
        settings.save(base, found)
        _config.value = found
        return found
    }

    suspend fun forget() {
        settings.clearConfig()
        _config.value = null
    }

    @Synchronized
    fun supabase(): SupabaseClient {
        val current = checkNotNull(_config.value) { "no server connected" }
        client?.takeIf { it.first == current }?.let { return it.second }
        client?.second?.let { stale -> scope.launch { stale.close() } }
        return build(current).also { client = current to it }
    }

    private suspend fun fetch(base: String): ServerConfig {
        val api = ConfigApi(ApiClient(http, { base.toHttpUrl() }, { null }, { null }))
        return try {
            api.getConfig()
        } catch (unimplemented: ApiError) {
            if (unimplemented.status == NOT_IMPLEMENTED && BuildConfig.DEBUG && BuildConfig.DEBUG_SUPABASE_URL.isNotBlank()) debugConfig() else throw unimplemented
        }
    }

    private fun debugConfig() = ServerConfig(
        supabaseUrl = BuildConfig.DEBUG_SUPABASE_URL,
        supabaseAnonKey = BuildConfig.DEBUG_SUPABASE_ANON_KEY,
        webAppUrl = "",
        billingEnabled = false,
        upgradeEnabled = false,
        pushEnabled = false,
        mcpUrl = "",
        version = "debug",
    )

    private fun build(config: ServerConfig) = createSupabaseClient(config.supabaseUrl, config.supabaseAnonKey) {
        install(Auth) {
            scheme = AUTH_SCHEME
            host = AUTH_HOST
            flowType = FlowType.PKCE
        }
    }

    companion object {
        const val AUTH_SCHEME = "snipple"
        const val AUTH_HOST = "auth"
        private const val NOT_IMPLEMENTED = 501
    }
}
