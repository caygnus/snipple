package com.caygnus.snipple.share

import com.caygnus.snipple.cleanup.TestServer
import com.caygnus.snipple.cleanup.json
import com.caygnus.snipple.cleanup.preferences
import com.caygnus.snipple.item.ItemStatus
import com.caygnus.snipple.item.ItemsApi
import com.caygnus.snipple.resurface.ResurfaceApi
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import okhttp3.mockwebserver.MockResponse
import java.time.Instant
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertIs
import kotlin.test.assertTrue

@OptIn(ExperimentalCoroutinesApi::class)
class ShareViewModelTest {
    @BeforeTest
    fun setUp() = Dispatchers.setMain(UnconfinedTestDispatcher())

    @AfterTest
    fun tearDown() = Dispatchers.resetMain()

    private fun item(status: String = "ready", savedAt: String = "2026-03-03T10:00:00Z") =
        """{"id":"itm_1","url":"https://vm.tiktok.com/ZMabc/","platform":"tiktok","saved_at":"$savedAt","opened_at":null,"sensitive":false,"status":"$status","depth":"text"}"""

    private fun created(duplicate: Boolean = false, restored: Boolean = false, status: String = "ready") =
        """{"item":${item(status)},"duplicate":$duplicate,"requeued":false,"restored":$restored}"""

    private val shared = "Check this out! #recipe https://vm.tiktok.com/ZMabc/"

    private fun run(server: TestServer, pending: PendingShare = PendingShare(preferences()), token: String? = "t", text: String = shared): ShareState {
        val viewModel = ShareViewModel(ShareSaver(ItemsApi(server.api), ResurfaceApi(server.api), { token }, pending, ShareQueue(preferences(), ItemsApi(server.api), ResurfaceApi(server.api))))
        viewModel.share(text)
        return runBlocking { withTimeout(5_000) { viewModel.state.first { it != ShareState.Saving } } }
    }

    @Test
    fun savesWithSourceApp() {
        TestServer { json(created()).setResponseCode(201) }.use { server ->
            assertEquals(ShareState.Saved(false, false, false, ItemStatus.READY, "itm_1", Instant.parse("2026-03-03T10:00:00Z")), run(server))
            val request = server.requests.single()
            assertEquals("/v1/items", request.path)
            assertEquals("""{"url":"https://vm.tiktok.com/ZMabc/","text":"Check this out! #recipe","source":"app"}""", request.body.readUtf8())
        }
    }

    @Test
    fun duplicate() {
        TestServer { json(created(duplicate = true)) }.use { server ->
            val saved = assertIs<ShareState.Saved>(run(server))
            assertTrue(saved.duplicate)
            assertEquals(Instant.parse("2026-03-03T10:00:00Z"), saved.savedAt)
        }
    }

    @Test
    fun restored() {
        TestServer { json(created(restored = true)) }.use { server -> assertTrue(assertIs<ShareState.Saved>(run(server)).restored) }
    }

    @Test
    fun overQuota() {
        TestServer { json(created(status = "over_quota")) }.use { server ->
            assertEquals(ItemStatus.OVER_QUOTA, assertIs<ShareState.Saved>(run(server)).status)
        }
    }

    @Test
    fun rateLimited() {
        TestServer { MockResponse().setResponseCode(429) }.use { server -> assertEquals(ShareState.RateLimited, run(server)) }
    }

    @Test
    fun badLinkIsNotRetried() {
        TestServer { MockResponse().setResponseCode(422) }.use { server -> assertEquals(ShareState.Failed(retrying = false), run(server)) }
    }

    @Test
    fun serverErrorQueuesShare() {
        TestServer { MockResponse().setResponseCode(500) }.use { server -> assertIs<ShareState.Queued>(run(server)) }
    }

    @Test
    fun noLink() {
        TestServer { json(created()) }.use { server ->
            assertEquals(ShareState.NoLink, run(server, text = "just text"))
            assertEquals(0, server.requests.size)
        }
    }

    @Test
    fun tooLongSkipsRequest() {
        TestServer { json(created()) }.use { server ->
            assertEquals(ShareState.TooLong, run(server, text = "https://a.com/" + "x".repeat(2_049 - "https://a.com/".length)))
            assertEquals(0, server.requests.size)
        }
    }

    @Test
    fun signedOutKeepsShare() {
        val pending = PendingShare(preferences())
        TestServer { json(created()) }.use { server ->
            assertEquals(ShareState.SignedOut, run(server, pending, token = null))
            assertEquals(0, server.requests.size)
        }
        assertEquals(SharedText("https://vm.tiktok.com/ZMabc/", "Check this out! #recipe"), runBlocking { pending.peek() })
    }

    @Test
    fun heldShareSavesAfterSignIn() {
        val pending = PendingShare(preferences())
        TestServer { json(created()) }.use { server ->
            run(server, pending, token = null)
            val saver = ShareSaver(ItemsApi(server.api), ResurfaceApi(server.api), { "t" }, pending, ShareQueue(preferences(), ItemsApi(server.api), ResurfaceApi(server.api)))
            assertIs<ShareState.Saved>(runBlocking { saver.savePending() })
            assertEquals(1, server.requests.size)
        }
        assertEquals(null, runBlocking { pending.peek() })
    }
}
