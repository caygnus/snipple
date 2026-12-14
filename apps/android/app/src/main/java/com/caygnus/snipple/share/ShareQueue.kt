@file:UseSerializers(InstantSerializer::class)

package com.caygnus.snipple.share

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.MutablePreferences
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import com.caygnus.snipple.api.ApiError
import com.caygnus.snipple.api.ApiJson
import com.caygnus.snipple.api.InstantSerializer
import com.caygnus.snipple.item.CreateItemRequest
import com.caygnus.snipple.item.ItemsApi
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.resurface.ResurfaceApi
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.first
import kotlinx.serialization.Serializable
import kotlinx.serialization.UseSerializers
import kotlinx.serialization.builtins.ListSerializer
import java.io.IOException
import java.time.Instant
import java.util.UUID

@Serializable
data class QueuedShare(val id: String, val url: String, val text: String?, val note: String? = null, val remindAt: Instant? = null)

class ShareQueue(
    private val preferences: DataStore<Preferences>,
    private val items: ItemsApi,
    private val resurface: ResurfaceApi,
    private val schedule: () -> Unit = {},
) {
    suspend fun add(share: SharedText): String {
        val entry = QueuedShare(UUID.randomUUID().toString(), share.url, share.text)
        preferences.edit { write(it, read(it[QUEUE]) + entry) }
        schedule()
        return entry.id
    }

    suspend fun annotate(id: String, note: String, remindAt: Instant?) {
        preferences.edit { prefs ->
            write(prefs, read(prefs[QUEUE]).map { if (it.id == id) it.copy(note = note, remindAt = remindAt) else it })
        }
    }

    suspend fun pending(): List<QueuedShare> = read(preferences.data.first()[QUEUE])

    suspend fun flush(): Boolean {
        for (entry in pending()) {
            if (!send(entry)) return false
            preferences.edit { write(it, read(it[QUEUE]).filterNot { queued -> queued.id == entry.id }) }
        }
        return true
    }

    private suspend fun send(entry: QueuedShare): Boolean = try {
        val id = items.create(CreateItemRequest(entry.url, entry.text, SOURCE_APP)).item.id
        entry.note?.let { items.updateNote(id, it) }
        entry.remindAt?.let { resurface.createReminder(id, dueAt = it) }
        true
    } catch (failed: ApiError) {
        when (failed.status) {
            401, 429 -> false
            in 400..499 -> true
            else -> false
        }
    } catch (failed: IOException) {
        Logger.w(failed, tag = TAG) { "queued share not sent" }
        false
    } catch (cancelled: CancellationException) {
        throw cancelled
    } catch (failed: Exception) {
        Logger.w(failed, tag = TAG) { "queued share not sent" }
        false
    }

    private fun read(json: String?): List<QueuedShare> =
        json?.let { runCatching { ApiJson.decodeFromString(LIST, it) }.getOrNull() }.orEmpty()

    private fun write(prefs: MutablePreferences, list: List<QueuedShare>) {
        if (list.isEmpty()) prefs.remove(QUEUE) else prefs[QUEUE] = ApiJson.encodeToString(LIST, list)
    }

    private companion object {
        const val TAG = "ShareQueue"
        const val SOURCE_APP = "app"
        val QUEUE = stringPreferencesKey("share_queue")
        val LIST = ListSerializer(QueuedShare.serializer())
    }
}
