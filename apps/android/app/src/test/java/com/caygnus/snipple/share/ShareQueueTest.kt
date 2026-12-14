package com.caygnus.snipple.share

import com.caygnus.snipple.cleanup.TestServer
import com.caygnus.snipple.cleanup.json
import com.caygnus.snipple.cleanup.preferences
import com.caygnus.snipple.item.ItemsApi
import com.caygnus.snipple.resurface.ResurfaceApi
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertIs
import kotlin.test.assertTrue

class ShareQueueTest {
    private val created =
        """{"item":{"id":"itm_1","url":"https://vm.tiktok.com/ZMabc/","platform":"tiktok","saved_at":"2026-03-03T10:00:00Z","opened_at":null,""" +
            """"sensitive":false,"status":"ready","depth":"text"},"duplicate":false,"requeued":false,"restored":false}"""

    private val shared = SharedText("https://vm.tiktok.com/ZMabc/", "Check this out! #recipe")

    private fun saver(server: TestServer, queue: ShareQueue) =
        ShareSaver(ItemsApi(server.api), ResurfaceApi(server.api), { "t" }, PendingShare(preferences()), queue)

    @Test
    fun offlineShareQueued() = runBlocking {
        TestServer { json(created).setResponseCode(201) }.use { server ->
            server.close()
            val queue = ShareQueue(preferences(), ItemsApi(server.api), ResurfaceApi(server.api))
            val state = assertIs<ShareState.Queued>(saver(server, queue).save(shared))
            assertEquals(listOf(QueuedShare(state.entryId, shared.url, shared.text)), queue.pending())
            assertEquals(0, server.requests.size)
        }
    }

    @Test
    fun flushSendsOnce() = runBlocking {
        TestServer { json(created).setResponseCode(201) }.use { server ->
            val queue = ShareQueue(preferences(), ItemsApi(server.api), ResurfaceApi(server.api))
            queue.add(shared)
            assertTrue(queue.flush())
            assertEquals(emptyList(), queue.pending())
            val request = server.requests.single()
            assertEquals("/v1/items", request.path)
            assertEquals("""{"url":"https://vm.tiktok.com/ZMabc/","text":"Check this out! #recipe","source":"app"}""", request.body.readUtf8())
            assertTrue(queue.flush())
            assertEquals(1, server.requests.size)
        }
    }

    @Test
    fun serverErrorKeeps() = runBlocking {
        TestServer { MockResponse().setResponseCode(503) }.use { server ->
            val queue = ShareQueue(preferences(), ItemsApi(server.api), ResurfaceApi(server.api))
            queue.add(shared)
            assertFalse(queue.flush())
            assertEquals(1, queue.pending().size)
        }
    }

    @Test
    fun rejectedShareIsDropped() = runBlocking {
        TestServer { MockResponse().setResponseCode(422) }.use { server ->
            val queue = ShareQueue(preferences(), ItemsApi(server.api), ResurfaceApi(server.api))
            queue.add(shared)
            assertTrue(queue.flush())
            assertEquals(emptyList(), queue.pending())
        }
    }
}
