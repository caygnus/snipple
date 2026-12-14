@file:UseSerializers(InstantSerializer::class)

package com.caygnus.snipple.collection

import com.caygnus.snipple.api.ApiClient
import com.caygnus.snipple.api.InstantSerializer
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.UseSerializers
import kotlinx.serialization.json.JsonObject
import java.time.Instant

@Serializable
enum class CollectionOrigin {
    @SerialName("user") USER,
    @SerialName("auto") AUTO,
    @SerialName("import") IMPORT,
}

@Serializable
data class Collection(
    val id: String,
    val name: String,
    @SerialName("item_count") val itemCount: Int,
    val origin: CollectionOrigin,
    @SerialName("public_slug") val publicSlug: String? = null,
    @SerialName("public_url") val publicUrl: String? = null,
    @SerialName("created_at") val createdAt: Instant,
)

@Serializable
enum class OutcomeKind {
    @SerialName("shopping_list") SHOPPING_LIST,
    @SerialName("map") MAP,
}

@Serializable
data class OutcomeItem(
    val name: String,
    val quantities: List<String> = emptyList(),
    @SerialName("item_ids") val itemIds: List<String> = emptyList(),
    val address: String? = null,
    @SerialName("item_id") val itemId: String? = null,
)

@Serializable
data class FolderOutcome(
    val kind: OutcomeKind,
    val items: List<OutcomeItem> = emptyList(),
    @SerialName("maps_urls") val mapsUrls: List<String> = emptyList(),
)

@Serializable
private data class CollectionName(val name: String)

@Serializable
private data class AddItemsRequest(@SerialName("item_ids") val itemIds: List<String>)

class CollectionsApi(private val api: ApiClient) {
    suspend fun list(): List<Collection> = api.get("/v1/collections")

    suspend fun create(name: String): Collection = api.post("/v1/collections", CollectionName(name))

    suspend fun rename(id: String, name: String): Collection = api.patch("/v1/collections/$id", CollectionName(name))

    suspend fun delete(id: String) = api.delete("/v1/collections/$id")

    suspend fun addItems(id: String, itemIds: List<String>) = api.post<AddItemsRequest, Unit>("/v1/collections/$id/items", AddItemsRequest(itemIds))

    suspend fun removeItem(collectionId: String, itemId: String) = api.delete("/v1/collections/$collectionId/items/$itemId")

    suspend fun publish(id: String): Collection = api.post("/v1/collections/$id/publish", JsonObject(emptyMap()))

    suspend fun unpublish(id: String): Collection = api.deleteReturning("/v1/collections/$id/publish")

    suspend fun outcome(id: String, kind: OutcomeKind): FolderOutcome =
        api.get("/v1/collections/$id/outcome", listOf("kind" to kind.name.lowercase()))
}
