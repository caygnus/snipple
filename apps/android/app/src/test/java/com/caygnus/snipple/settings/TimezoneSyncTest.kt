package com.caygnus.snipple.settings

import androidx.datastore.preferences.core.booleanPreferencesKey
import com.caygnus.snipple.cleanup.TestServer
import com.caygnus.snipple.cleanup.preferences
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertTrue

class TimezoneSyncTest {
    private val flag = booleanPreferencesKey("timezone_set")

    private fun run(me: String, device: String, flagSet: Boolean = false, check: (patches: List<String>, requests: Int, flagSet: Boolean) -> Unit) {
        val prefs = preferences()
        runBlocking { if (flagSet) prefs.updateData { it.toMutablePreferences().apply { set(flag, true) } } }
        TestServer { meReply(me) }.use { server ->
            runBlocking { TimezoneSync(MeApi(server.api), prefs) { device }.run() }
            val patches = server.requests.filter { it.method == "PATCH" }.map { it.body.clone().readUtf8() }
            check(patches, server.requests.size, runBlocking { prefs.data.first()[flag] == true })
        }
    }

    @Test
    fun firstRunSetsTimezone() = run("UTC", "Asia/Kolkata") { patches, _, set ->
        assertEquals(listOf("""{"timezone":"Asia/Kolkata"}"""), patches)
        assertTrue(set)
    }

    @Test
    fun nonUtcLeftAlone() = run("Europe/Berlin", "Asia/Kolkata") { patches, _, set ->
        assertEquals(emptyList(), patches)
        assertTrue(set)
    }

    @Test
    fun flagSetSkips() = run("UTC", "Asia/Kolkata", flagSet = true) { _, requests, _ -> assertEquals(0, requests) }

    @Test
    fun offsetDeviceSkipped() = run("UTC", "GMT+05:30") { patches, _, _ -> assertEquals(emptyList(), patches) }
}
