package com.caygnus.snipple.ui.theme

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map

class ThemeStore(private val preferences: DataStore<Preferences>) {
    val choice: Flow<ThemeChoice> = preferences.data
        .map { saved -> ThemeChoice.entries.firstOrNull { it.name == saved[THEME] } ?: ThemeChoice.MARKER }
        .distinctUntilChanged()

    suspend fun set(choice: ThemeChoice) {
        preferences.edit { it[THEME] = choice.name }
    }

    private companion object {
        val THEME = stringPreferencesKey("theme")
    }
}
