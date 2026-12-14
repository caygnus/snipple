package com.caygnus.snipple.settings

import com.caygnus.snipple.api.ApiClient
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import java.io.OutputStream

@Serializable
enum class Plan {
    @SerialName("free") FREE,
    @SerialName("paid") PAID,
}

@Serializable
data class DigestSettings(val enabled: Boolean, val day: Int, val hour: Int)

@Serializable
data class UsageLimits(val saves: Int, @SerialName("audio_seconds") val audioSeconds: Int, val asks: Int)

@Serializable
data class Usage(
    val month: String,
    val saves: Int,
    @SerialName("audio_seconds") val audioSeconds: Int,
    val asks: Int,
    @SerialName("ai_tokens") val aiTokens: Long,
    val limits: UsageLimits,
)

@Serializable
data class Me(
    val id: String,
    val email: String? = null,
    val timezone: String,
    val digest: DigestSettings,
    val plan: Plan,
    val usage: Usage,
    @SerialName("telegram_linked") val telegramLinked: Boolean,
    @SerialName("share_usage_data") val shareUsageData: Boolean,
    @SerialName("auto_file") val autoFile: Boolean,
)

@Serializable
data class DigestUpdate(val enabled: Boolean? = null, val day: Int? = null, val hour: Int? = null)

@Serializable
data class MeUpdate(
    val timezone: String? = null,
    val digest: DigestUpdate? = null,
    @SerialName("auto_file") val autoFile: Boolean? = null,
    @SerialName("share_usage_data") val shareUsageData: Boolean? = null,
)

enum class ExportFormat(val query: String) { JSON("json"), CSV("csv") }

@Serializable
private data class DeleteRequest(val confirm: String)

class MeApi(private val api: ApiClient) {
    suspend fun get(): Me = api.get("/v1/me")

    suspend fun update(body: MeUpdate): Me = api.patch("/v1/me", body)

    suspend fun delete() = api.post<DeleteRequest, Unit>("/v1/me/delete", DeleteRequest("DELETE"))

    suspend fun export(format: ExportFormat, sink: OutputStream) {
        api.send("/v1/export", { url(it.newBuilder().addQueryParameter("format", format.query).build()).get() }) { response ->
            checkNotNull(response.body) { "export has no body" }.byteStream().use { it.copyTo(sink) }
        }
    }
}
