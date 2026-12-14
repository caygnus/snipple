package com.caygnus.snipple.share

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map

enum class FirstRunStep { Start, Pin, Done }

class FirstRun(private val preferences: DataStore<Preferences>) {
    val step: Flow<FirstRunStep> = preferences.data.map { saved ->
        when {
            saved[START_SHOWN] != true -> FirstRunStep.Start
            saved[SAVED] == true && saved[PIN_SHOWN] != true -> FirstRunStep.Pin
            else -> FirstRunStep.Done
        }
    }.distinctUntilChanged()

    val canAskForNotifications: Flow<Boolean> = preferences.data.map { it[SAVED] == true && it[PIN_SHOWN] == true }.distinctUntilChanged()

    suspend fun startShown() = preferences.edit { it[START_SHOWN] = true }

    suspend fun saved() = preferences.edit { it[SAVED] = true }

    suspend fun pinShown() = preferences.edit { it[PIN_SHOWN] = true }

    private companion object {
        val START_SHOWN = booleanPreferencesKey("first_run_start_shown")
        val SAVED = booleanPreferencesKey("first_run_saved")
        val PIN_SHOWN = booleanPreferencesKey("first_run_pin_shown")
    }
}
