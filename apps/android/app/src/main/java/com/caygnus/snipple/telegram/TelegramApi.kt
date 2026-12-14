@file:UseSerializers(InstantSerializer::class)

package com.caygnus.snipple.telegram

import com.caygnus.snipple.api.ApiClient
import com.caygnus.snipple.api.InstantSerializer
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.UseSerializers
import kotlinx.serialization.json.JsonObject
import java.time.Instant

@Serializable
data class TelegramLinkCode(
    val code: String,
    @SerialName("deep_link") val deepLink: String,
    @SerialName("expires_at") val expiresAt: Instant,
)

class TelegramApi(private val api: ApiClient) {
    suspend fun createLinkCode(): TelegramLinkCode = api.post("/v1/telegram/link-code", JsonObject(emptyMap()))

    suspend fun unlink() = api.delete("/v1/telegram/link")
}
