@file:UseSerializers(InstantSerializer::class)

package com.caygnus.snipple.resurface

import com.caygnus.snipple.api.ApiClient
import com.caygnus.snipple.api.InstantSerializer
import com.caygnus.snipple.item.ItemCard
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.UseSerializers
import java.time.Instant

@Serializable
data class Reminder(
    val id: String,
    val item: ItemCard,
    @SerialName("due_at") val dueAt: Instant,
    @SerialName("sent_at") val sentAt: Instant? = null,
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
}
