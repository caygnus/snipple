package com.caygnus.snipple.find

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import com.caygnus.snipple.api.ApiJson
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

class RecentFinds(private val preferences: DataStore<Preferences>) {
    val queries: Flow<List<String>> = preferences.data.map { it.recent() }

    suspend fun add(q: String) {
        preferences.edit { it[RECENT] = ApiJson.encodeToString((listOf(q) + it.recent().filterNot { old -> old == q }).take(LIMIT)) }
    }

    private fun Preferences.recent(): List<String> = this[RECENT]?.let { ApiJson.decodeFromString<List<String>>(it) } ?: emptyList()

    private companion object {
        const val LIMIT = 5
        val RECENT = stringPreferencesKey("recent_finds")
    }
}
