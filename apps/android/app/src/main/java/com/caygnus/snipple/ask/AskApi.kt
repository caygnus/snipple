@file:UseSerializers(InstantSerializer::class)

package com.caygnus.snipple.ask

import com.caygnus.snipple.api.ApiClient
import com.caygnus.snipple.api.InstantSerializer
import com.caygnus.snipple.item.Filters
import com.caygnus.snipple.item.ItemCard
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.UseSerializers
import java.time.Instant

@Serializable
data class AskFilters(
    val platforms: List<String>? = null,
    val author: String? = null,
    @SerialName("collection_id") val collectionId: String? = null,
    val from: Instant? = null,
    val to: Instant? = null,
) {
    companion object {
        fun of(f: Filters): AskFilters? = AskFilters(
            platforms = f.platforms.toList().takeIf { it.isNotEmpty() },
            author = f.author,
            collectionId = f.collectionId,
            from = f.from,
            to = f.to,
        ).takeIf { it != AskFilters() }
    }
}

@Serializable
data class AskRequest(val question: String, val filters: AskFilters? = null)

@Serializable
data class Citation(val n: Int, val item: ItemCard)

@Serializable
data class AskResponse(
    val answer: String,
    val citations: List<Citation>,
    @SerialName("fallback_results") val fallbackResults: List<ItemCard>,
    @SerialName("fell_back") val fellBack: Boolean,
    @SerialName("over_quota") val overQuota: Boolean,
)

class AskApi(private val api: ApiClient) {
    suspend fun ask(request: AskRequest): AskResponse = api.post("/v1/ask", request)
}
