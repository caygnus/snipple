package com.caygnus.snipple.search

import com.caygnus.snipple.api.ApiClient
import com.caygnus.snipple.item.Filters
import com.caygnus.snipple.item.ItemCard
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
enum class SearchMode {
    @SerialName("keyword") KEYWORD,
    @SerialName("embedding") EMBEDDING,
    @SerialName("hybrid") HYBRID,
    @SerialName("rerank") RERANK,
}

@Serializable
data class SearchResult(val item: ItemCard, val score: Double)

@Serializable
data class SearchResponse(
    val results: List<SearchResult>,
    @SerialName("mode_used") val modeUsed: SearchMode,
    @SerialName("fell_back_to_keyword") val fellBackToKeyword: Boolean,
)

class SearchApi(private val api: ApiClient) {
    suspend fun search(q: String, mode: SearchMode?, filters: Filters, limit: Int = PAGE_SIZE): SearchResponse =
        api.get(
            "/v1/search",
            listOf("q" to q) +
                listOfNotNull(mode?.let { "mode" to it.name.lowercase() }) +
                filters.copy(statuses = emptySet()).toQuery() +
                ("limit" to limit.toString()),
        )

    companion object {
        const val PAGE_SIZE = 50
    }
}
