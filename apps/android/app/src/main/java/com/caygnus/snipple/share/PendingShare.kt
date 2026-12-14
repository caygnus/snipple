package com.caygnus.snipple.share

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import com.caygnus.snipple.api.ApiJson
import kotlinx.coroutines.flow.first

class PendingShare(private val preferences: DataStore<Preferences>) {
    suspend fun hold(share: SharedText) {
        preferences.edit { it[HELD] = ApiJson.encodeToString(SharedText.serializer(), share) }
    }

    suspend fun peek(): SharedText? = preferences.data.first()[HELD]?.let(::read)

    suspend fun take(): SharedText? {
        var held: String? = null
        preferences.edit {
            held = it[HELD]
            it.remove(HELD)
        }
        return held?.let(::read)
    }

    private fun read(json: String) = runCatching { ApiJson.decodeFromString(SharedText.serializer(), json) }.getOrNull()

    private companion object {
        val HELD = stringPreferencesKey("pending_share")
    }
}
