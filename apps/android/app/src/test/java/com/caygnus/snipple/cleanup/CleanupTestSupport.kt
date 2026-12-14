package com.caygnus.snipple.cleanup

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import androidx.datastore.preferences.core.Preferences
import com.caygnus.snipple.api.ApiClient
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import okhttp3.OkHttpClient
import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import java.io.File
import java.nio.file.Files
import java.util.concurrent.CopyOnWriteArrayList

internal fun card(id: String, opened: Boolean = false) =
    """{"id":"$id","url":"https://example.com/$id","platform":"web","saved_at":"2026-01-01T00:00:00Z",""" +
        """"opened_at":${if (opened) "\"2026-02-01T00:00:00Z\"" else "null"},"sensitive":false,"status":"ready","depth":"text"}"""

internal fun page(vararg cards: String, next: String? = null) =
    """{"items":[${cards.joinToString(",")}],"next_cursor":${next?.let { "\"$it\"" } ?: "null"}}"""

internal fun json(body: String) = MockResponse().setHeader("Content-Type", "application/json").setBody(body)

internal fun preferences(): DataStore<Preferences> {
    val dir = Files.createTempDirectory("cleanup").toFile()
    return PreferenceDataStoreFactory.create(scope = CoroutineScope(Dispatchers.IO + SupervisorJob())) { File(dir, "p.preferences_pb") }
}

internal class TestServer(private val reply: (RecordedRequest) -> MockResponse) : AutoCloseable {
    val requests = CopyOnWriteArrayList<RecordedRequest>()

    private val server = MockWebServer().apply {
        dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                requests += request
                return reply(request)
            }
        }
        start()
    }

    val api = ApiClient(lazy { OkHttpClient() }, { server.url("/") }, { null }, { null })

    override fun close() = server.shutdown()
}
