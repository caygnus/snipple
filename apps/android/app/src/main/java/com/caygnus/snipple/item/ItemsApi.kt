@file:UseSerializers(InstantSerializer::class)

package com.caygnus.snipple.item

import com.caygnus.snipple.api.ApiClient
import com.caygnus.snipple.api.InstantSerializer
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.UseSerializers
import kotlinx.serialization.json.JsonObject
import java.time.Instant

@Serializable
data class Author(
    val id: String? = null,
    val name: String? = null,
    val handle: String? = null,
    val url: String? = null,
    @SerialName("avatar_url") val avatarUrl: String? = null,
)

@Serializable
enum class ItemStatus {
    @SerialName("queued") QUEUED,
    @SerialName("fetching") FETCHING,
    @SerialName("processing") PROCESSING,
    @SerialName("ready") READY,
    @SerialName("failed") FAILED,
    @SerialName("needs_retry") NEEDS_RETRY,
    @SerialName("over_quota") OVER_QUOTA,
    @SerialName("blocked") BLOCKED,
}

@Serializable
enum class Depth {
    @SerialName("text") TEXT,
    @SerialName("full") FULL,
}

@Serializable
data class ItemCard(
    val id: String,
    val url: String,
    val platform: String,
    val kind: String? = null,
    val title: String? = null,
    val summary: String? = null,
    val note: String? = null,
    val author: Author? = null,
    @SerialName("thumbnail_url") val thumbnailUrl: String? = null,
    @SerialName("saved_at") val savedAt: Instant,
    @SerialName("opened_at") val openedAt: Instant?,
    @SerialName("source_gone_at") val sourceGoneAt: Instant? = null,
    val tags: List<String> = emptyList(),
    val sensitive: Boolean,
    val status: ItemStatus,
    val depth: Depth,
)

@Serializable
data class LinkCard(
    val url: String,
    val title: String? = null,
    val description: String? = null,
    @SerialName("image_url") val imageUrl: String? = null,
)

@Serializable
data class PostRef(
    val url: String,
    val platform: String? = null,
    val kind: String? = null,
    val title: String? = null,
    val text: String? = null,
    val author: Author? = null,
)

interface Item {
    val card: LinkCard?
    val quote: PostRef?
    val inReplyTo: PostRef?
    val subtype: String?
    val community: String?
    val siteName: String?
}

@Serializable
data class FolderRef(val id: String, val name: String, val origin: String)

@Serializable
data class StructuredPlace(val name: String, val address: String? = null, val city: String? = null, val country: String? = null)

@Serializable
data class StructuredProduct(val name: String, val brand: String? = null, val price: String? = null, val url: String? = null)

@Serializable
data class StructuredTool(val name: String, val url: String? = null)

@Serializable
data class StructuredRecipe(val ingredients: List<String> = emptyList(), val steps: List<String> = emptyList())

@Serializable
data class Structured(
    val kind: String,
    val places: List<StructuredPlace> = emptyList(),
    val products: List<StructuredProduct> = emptyList(),
    val tools: List<StructuredTool> = emptyList(),
    val recipe: StructuredRecipe? = null,
)

@Serializable
data class ItemDetail(
    val id: String,
    val url: String,
    @SerialName("canonical_url") val canonicalUrl: String,
    val platform: String,
    val kind: String? = null,
    override val subtype: String? = null,
    val source: String,
    val title: String? = null,
    val summary: String? = null,
    @SerialName("summary_original") val summaryOriginal: String? = null,
    val note: String? = null,
    val author: Author? = null,
    @SerialName("thumbnail_url") val thumbnailUrl: String? = null,
    @SerialName("external_id") val externalId: String? = null,
    @SerialName("content_type") val contentType: String? = null,
    val language: String? = null,
    val caption: String? = null,
    val transcript: String? = null,
    @SerialName("ocr_text") val ocrText: String? = null,
    @SerialName("page_text") val pageText: String? = null,
    @SerialName("key_points") val keyPoints: List<String> = emptyList(),
    val structured: Structured? = null,
    val extra: JsonObject? = null,
    @SerialName("source_summary") val sourceSummary: String? = null,
    @SerialName("source_tags") val sourceTags: List<String> = emptyList(),
    override val community: String? = null,
    @SerialName("site_name") override val siteName: String? = null,
    @SerialName("text_partial") val textPartial: Boolean,
    override val card: LinkCard? = null,
    override val quote: PostRef? = null,
    @SerialName("in_reply_to") override val inReplyTo: PostRef? = null,
    val collections: List<FolderRef> = emptyList(),
    val related: List<ItemCard> = emptyList(),
    val error: String? = null,
    @SerialName("published_at") val publishedAt: Instant? = null,
    @SerialName("edited_at") val editedAt: Instant? = null,
    @SerialName("created_at") val createdAt: Instant,
    @SerialName("saved_at") val savedAt: Instant,
    @SerialName("opened_at") val openedAt: Instant?,
    @SerialName("source_gone_at") val sourceGoneAt: Instant? = null,
    val tags: List<String> = emptyList(),
    val sensitive: Boolean,
    val status: ItemStatus,
    val depth: Depth,
) : Item

fun ItemDetail.toCard() = ItemCard(
    id = id, url = url, platform = platform, kind = kind, title = title, summary = summary, note = note, author = author,
    thumbnailUrl = thumbnailUrl, savedAt = savedAt, openedAt = openedAt, sourceGoneAt = sourceGoneAt, tags = tags,
    sensitive = sensitive, status = status, depth = depth,
)

@Serializable
data class CreateItemRequest(
    val url: String,
    val text: String? = null,
    val source: String? = null,
    @SerialName("thumbnail_url") val thumbnailUrl: String? = null,
    val note: String? = null,
    @SerialName("collection_id") val collectionId: String? = null,
)

@Serializable
data class CreateItemResponse(val item: ItemCard, val duplicate: Boolean, val requeued: Boolean, val restored: Boolean)

@Serializable
data class ItemPage(val items: List<ItemCard> = emptyList(), @SerialName("next_cursor") val nextCursor: String? = null)

@Serializable
data class OpenItemResult(val item: ItemCard, val deepening: Boolean)

@Serializable
private data class UpdateNoteRequest(val note: String)

@Serializable
private data class TranscribeRequest(@SerialName("item_ids") val itemIds: List<String>)

@Serializable
data class TranscribeResult(val queued: Int, val skipped: Int)

@Serializable
data class BulkRequest(
    @SerialName("item_ids") val itemIds: List<String>,
    val action: String,
    val days: Int? = null,
    @SerialName("collection_id") val collectionId: String? = null,
)

@Serializable
data class BulkResult(val done: Int, @SerialName("reminder_ids") val reminderIds: List<String> = emptyList())

class ItemsApi(private val api: ApiClient) {
    suspend fun get(id: String): ItemDetail = api.get("/v1/items/$id")

    suspend fun create(request: CreateItemRequest): CreateItemResponse = api.post("/v1/items", request)

    suspend fun open(id: String): OpenItemResult = api.post("/v1/items/$id/open", JsonObject(emptyMap()))

    suspend fun delete(id: String) = api.delete("/v1/items/$id")

    suspend fun updateNote(id: String, note: String): ItemCard = api.patch("/v1/items/$id", UpdateNoteRequest(note))

    suspend fun list(filters: Filters, cursor: String?, limit: Int = PAGE_SIZE): ItemPage =
        api.get("/v1/items", filters.toQuery() + listOfNotNull(cursor?.let { "cursor" to it }) + ("limit" to limit.toString()))

    suspend fun transcribe(ids: List<String>): TranscribeResult = api.post("/v1/items/transcribe", TranscribeRequest(ids))

    suspend fun bulk(request: BulkRequest): BulkResult = api.post("/v1/items/bulk", request)

    companion object {
        const val PAGE_SIZE = 30
    }
}
