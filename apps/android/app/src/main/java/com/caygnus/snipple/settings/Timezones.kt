package com.caygnus.snipple.settings

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import com.caygnus.snipple.api.ApiError
import com.caygnus.snipple.log.Logger
import kotlinx.coroutines.flow.first
import java.io.IOException
import java.time.ZoneId

object Timezones {
    fun iana(id: String): String? = id.takeIf { it in ZoneId.getAvailableZoneIds() }
}

class TimezoneSync(
    private val me: MeApi,
    private val preferences: DataStore<Preferences>,
    private val deviceZone: () -> String = { ZoneId.systemDefault().id },
) {
    suspend fun run() {
        if (preferences.data.first()[SET] == true) return
        try {
            val device = Timezones.iana(deviceZone())
            if (me.get().timezone == UTC && device != null && device != UTC) {
                try {
                    me.update(MeUpdate(timezone = device))
                } catch (failed: ApiError) {
                    Logger.w(failed, tag = TAG) { "time zone not saved" }
                }
            }
            preferences.edit { it[SET] = true }
        } catch (failed: IOException) {
            Logger.w(failed, tag = TAG) { "time zone check skipped" }
        } catch (failed: ApiError) {
            Logger.w(failed, tag = TAG) { "time zone check skipped" }
        }
    }

    private companion object {
        const val TAG = "Timezone"
        const val UTC = "UTC"
        val SET = booleanPreferencesKey("timezone_set")
    }
}
