@file:UseSerializers(InstantSerializer::class)

package com.caygnus.snipple.resurface

import com.caygnus.snipple.api.ApiClient
import com.caygnus.snipple.api.ApiError
import com.caygnus.snipple.api.InstantSerializer
import com.caygnus.snipple.item.ItemCard
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.UseSerializers
import kotlinx.serialization.json.JsonObject
import java.time.Instant

@Serializable
data class Reminder(
    val id: String,
    val item: ItemCard,
    @SerialName("due_at") val dueAt: Instant,
    @SerialName("sent_at") val sentAt: Instant? = null,
)

@Serializable
data class Digest(
    val id: String,
    @SerialName("sent_at") val sentAt: Instant,
    val items: List<ItemCard> = emptyList(),
)

@Serializable
data class CreateReminderRequest(
    @SerialName("item_id") val itemId: String,
    val days: Int? = null,
    @SerialName("due_at") val dueAt: Instant? = null,
) {
    init {
        require((days == null) != (dueAt == null)) { "exactly one of days or due_at" }
    }
}

class ResurfaceApi(private val api: ApiClient) {
    suspend fun createReminder(itemId: String, days: Int? = null, dueAt: Instant? = null): Reminder =
        api.post("/v1/reminders", CreateReminderRequest(itemId, days, dueAt))

    suspend fun listReminders(): List<Reminder> = api.get("/v1/reminders")

    suspend fun deleteReminder(id: String) = api.delete("/v1/reminders/$id")

    suspend fun getLatestDigest(): Digest? =
        try {
            api.get("/v1/digests/latest")
        } catch (none: ApiError) {
            if (none.status == NOT_FOUND) null else throw none
        }

    suspend fun markDigestOpened(id: String) = api.post<JsonObject, Unit>("/v1/digests/$id/opened", JsonObject(emptyMap()))

    private companion object {
        const val NOT_FOUND = 404
    }
}
