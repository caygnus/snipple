package com.caygnus.snipple.cleanup

import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import com.caygnus.snipple.collection.CollectionsApi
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
import okhttp3.mockwebserver.RecordedRequest
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNull

@OptIn(ExperimentalCoroutinesApi::class)
class CleanupViewModelTest {
    private val pageCursor = stringPreferencesKey("cleanup_page_cursor")
    private val lastId = stringPreferencesKey("cleanup_last_id")

    @BeforeTest
    fun setUp() = Dispatchers.setMain(UnconfinedTestDispatcher())

    @AfterTest
    fun tearDown() = Dispatchers.resetMain()

    private fun reply(cards: String): (RecordedRequest) -> MockResponse = { request ->
        val path = request.path.orEmpty()
        when {
            path.startsWith("/v1/items?") -> json(cards)
            path == "/v1/items/bulk" && "remind" in request.body.peek().readUtf8() -> json("""{"done":1,"reminder_ids":["r1"]}""")
            path == "/v1/items/bulk" -> json("""{"done":1,"reminder_ids":[]}""")
            else -> MockResponse().setResponseCode(204)
        }
    }

    private fun viewModel(server: TestServer, prefs: androidx.datastore.core.DataStore<androidx.datastore.preferences.core.Preferences> = preferences()) =
        CleanupViewModel(ItemsApi(server.api), CollectionsApi(server.api), ResurfaceApi(server.api), prefs)

    private fun CleanupViewModel.await(check: (CleanupState) -> Boolean = { true }): CleanupState =
        runBlocking { withTimeout(TIMEOUT_MS) { state.first { !it.loading && check(it) } } }

    private fun TestServer.writes() = requests.filter { it.method != "GET" }

    @Test
    fun queueAsksServer() {
        TestServer(reply(page(card("a")))).use { server ->
            assertEquals("a", viewModel(server).await { it.current != null }.current?.id)
            assertEquals("/v1/items?opened=false&sort=oldest&limit=30", server.requests.first().path)
        }
    }

    @Test
    fun archiveThenUndo() {
        TestServer(reply(page(card("a"), card("b")))).use { server ->
            val vm = viewModel(server)
            vm.await { it.current != null }
            vm.archive()
            assertEquals("b", vm.await().current?.id)
            vm.undo()
            val state = vm.await()
            assertEquals(listOf("""{"item_ids":["a"],"action":"archive"}""", """{"item_ids":["a"],"action":"restore"}"""), server.writes().map { it.body.readUtf8() })
            assertEquals(Triple("a", 0, 0), Triple(state.current?.id, state.archived, state.reviewed))
        }
    }

    @Test
    fun remindUndoDeletesReminders() {
        TestServer(reply(page(card("a"), card("b")))).use { server ->
            val vm = viewModel(server)
            vm.await { it.current != null }
            vm.remind()
            vm.await()
            vm.undo()
            vm.await()
            assertEquals("""{"item_ids":["a"],"action":"remind","days":7}""", server.writes().first().body.readUtf8())
            assertEquals("DELETE /v1/reminders/r1", server.writes().last().let { "${it.method} ${it.path}" })
        }
    }

    @Test
    fun moveUndoRemoves() {
        TestServer(reply(page(card("a"), card("b")))).use { server ->
            val vm = viewModel(server)
            vm.await { it.current != null }
            vm.move("c1")
            vm.await()
            vm.undo()
            vm.await()
            assertEquals("""{"item_ids":["a"],"action":"move","collection_id":"c1"}""", server.writes().first().body.readUtf8())
            assertEquals("DELETE /v1/collections/c1/items/a", server.writes().last().let { "${it.method} ${it.path}" })
        }
    }

    @Test
    fun keepSendsNothing() {
        TestServer(reply(page(card("a"), card("b")))).use { server ->
            val vm = viewModel(server)
            vm.await { it.current != null }
            vm.keep()
            val state = vm.await()
            assertEquals(1, server.requests.size)
            assertEquals(Pair("b", 1), Pair(state.current?.id, state.reviewed))
        }
    }

    @Test
    fun undoLimit20() {
        TestServer(reply(page(*Array(25) { card("i$it") }))).use { server ->
            val vm = viewModel(server)
            vm.await { it.current != null }
            repeat(21) { vm.keep(); vm.await() }
            repeat(21) { vm.undo(); vm.await() }
            val state = vm.await()
            assertEquals("i1", state.current?.id)
            assertEquals(1, state.reviewed)
            assertFalse(state.canUndo)
        }
    }

    @Test
    fun skipsOpened() {
        TestServer(reply(page(card("a", opened = true), card("b")))).use { server ->
            assertEquals("b", viewModel(server).await { it.current != null }.current?.id)
        }
    }

    @Test
    fun resumesAfterLastId() {
        val prefs = preferences()
        runBlocking { prefs.edit { it[pageCursor] = "c2"; it[lastId] = "b" } }
        TestServer(reply(page(card("a"), card("b"), card("c")))).use { server ->
            assertEquals("c", viewModel(server, prefs).await { it.current != null }.current?.id)
            assertEquals(true, "cursor=c2" in server.requests.first().path.orEmpty())
        }
    }

    @Test
    fun staleCursorRestarts() {
        val prefs = preferences()
        runBlocking { prefs.edit { it[pageCursor] = "old"; it[lastId] = "z" } }
        val server = TestServer { request ->
            if ("cursor=" in request.path.orEmpty()) json("""{"code":"validation","message":"bad cursor"}""").setResponseCode(422) else json(page(card("a")))
        }
        server.use {
            assertEquals("a", viewModel(it, prefs).await { s -> s.current != null }.current?.id)
            assertNull(it.requests.last().path.orEmpty().substringAfter("?").split("&").firstOrNull { p -> p.startsWith("cursor=") })
            assertEquals(Pair(null, null), runBlocking { prefs.data.first().let { p -> Pair(p[pageCursor], p[lastId]) } })
        }
    }

    private companion object {
        const val TIMEOUT_MS = 10_000L
    }
}
