package com.caygnus.snipple.imports

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

class ImportWaiting(
    private val preferences: DataStore<Preferences>,
    private val schedule: () -> Unit,
    private val cancel: () -> Unit,
) {
    val waiting: Flow<Boolean> = preferences.data.map { it[WAITING] == true }

    suspend fun start() {
        schedule()
        preferences.edit { it[WAITING] = true }
    }

    suspend fun clear() {
        cancel()
        preferences.edit { it.remove(WAITING) }
    }

    private companion object {
        val WAITING = booleanPreferencesKey("import_waiting")
    }
}
