package com.caygnus.snipple.server

import com.caygnus.snipple.api.ApiClient
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class ServerConfig(
    @SerialName("supabase_url") val supabaseUrl: String,
    @SerialName("supabase_anon_key") val supabaseAnonKey: String,
    @SerialName("web_app_url") val webAppUrl: String,
    @SerialName("billing_enabled") val billingEnabled: Boolean,
    @SerialName("upgrade_enabled") val upgradeEnabled: Boolean,
    @SerialName("push_enabled") val pushEnabled: Boolean,
    @SerialName("mcp_url") val mcpUrl: String,
    val version: String,
    @SerialName("play_url") val playUrl: String? = null,
    @SerialName("posthog_host") val posthogHost: String? = null,
    @SerialName("posthog_key") val posthogKey: String? = null,
    @SerialName("telegram_bot_username") val telegramBotUsername: String? = null,
)

class ConfigApi(private val client: ApiClient) {
    suspend fun getConfig(): ServerConfig = client.get("/v1/config")
}
