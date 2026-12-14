package com.caygnus.snipple.imports

import com.caygnus.snipple.R
import com.caygnus.snipple.cleanup.TestServer
import com.caygnus.snipple.cleanup.json
import com.caygnus.snipple.cleanup.preferences
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.RecordedRequest
import java.io.File
import java.util.Locale
import java.util.concurrent.atomic.AtomicInteger
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNull
import kotlin.test.assertTrue

@OptIn(ExperimentalCoroutinesApi::class)
class ImportViewModelTest {
    @BeforeTest
    fun setUp() = Dispatchers.setMain(UnconfinedTestDispatcher())

    @AfterTest
    fun tearDown() = Dispatchers.resetMain()

    private fun import(status: String, total: Int = 300, searchable: Int = 120, waiting: Int = 170, failed: Int = 10) =
        """{"id":"imp_1","platform":"instagram","format":"instagram-export","filename":"saved_posts.json","status":"$status",""" +
            """"total":$total,"searchable":$searchable,"waiting":$waiting,"failed":$failed,"created_at":"2026-12-14T00:00:00Z"}"""

    private fun failure(status: Int, code: String) = MockResponse().setResponseCode(status).setHeader("Content-Type", "application/json").setBody("""{"code":"$code","message":"x"}""")

    private fun fileBody() = "{}".toRequestBody("application/json".toMediaType())

    private fun viewModel(server: TestServer, waiting: ImportWaiting = ImportWaiting(preferences(), {}, {}), pauses: MutableList<Long> = mutableListOf()) =
        ImportViewModel(ImportsApi(server.api), waiting) { pauses += it }

    private fun ImportViewModel.await(check: (ImportState) -> Boolean): ImportState =
        runBlocking { withTimeout(TIMEOUT_MS) { state.first(check) } }

    private fun string(name: String): String {
        val xml = File("src/main/res/values/strings.xml").readText()
        return Regex("""<string name="$name">(.*)</string>""").find(xml)!!.groupValues[1].replace("\\'", "'")
    }

    private fun uploads(create: MockResponse, get: (RecordedRequest) -> MockResponse = { json(import("done")) }): (RecordedRequest) -> MockResponse = { request ->
        when {
            request.method == "POST" -> create
            request.path == "/v1/imports" -> json("[]")
            else -> get(request)
        }
    }

    @Test
    fun multipartParts() {
        TestServer(uploads(json(import("done")))).use { server ->
            val vm = viewModel(server)
            vm.upload("saved_posts.json", 2, fileBody())
            vm.await { it.current != null }
            val body = server.requests.first { it.method == "POST" }.body.readUtf8()
            assertTrue("""name="file"; filename="saved_posts.json"""" in body)
            assertFalse("""name="platform"""" in body)
        }
    }

    @Test
    fun tooLarge() {
        TestServer(uploads(json(import("done")))).use { server ->
            val vm = viewModel(server)
            vm.upload("big.zip", 104_857_601, fileBody())
            assertEquals(R.string.import_error_413, vm.state.value.error)
            assertTrue(server.requests.none { it.method == "POST" })
        }
    }

    @Test
    fun unrecognised() = assertRejected(failure(422, "unrecognised_export"), R.string.import_error_unrecognised)

    @Test
    fun tooManyImports() = assertRejected(failure(429, "too_many_imports"), R.string.import_error_too_many)

    @Test
    fun unsupported() = assertRejected(failure(415, "unsupported_file"), R.string.import_error_unsupported)

    private fun assertRejected(response: MockResponse, message: Int) {
        TestServer(uploads(response)).use { server ->
            val vm = viewModel(server)
            vm.upload("saved_posts.json", 2, fileBody())
            assertEquals(message, vm.await { it.error != null }.error)
        }
    }

    @Test
    fun progressLine() {
        TestServer(uploads(json(import("running")), { json(import("running")) })).use { server ->
            val current = viewModel(server).apply { upload("saved_posts.json", 2, fileBody()) }.await { it.current != null }.current!!
            assertEquals(R.string.import_progress, current.line)
            assertEquals("120 of 300 searchable · 170 waiting · 10 couldn't be fetched", String.format(Locale.US, string("import_progress"), *current.lineArgs))
        }
    }

    @Test
    fun nothingNew() {
        TestServer(uploads(json(import("done", total = 0, searchable = 0, waiting = 0, failed = 0)))).use { server ->
            val current = viewModel(server).apply { upload("saved_posts.json", 2, fileBody()) }.await { it.current != null }.current!!
            assertEquals(R.string.import_done_nothing_new, current.line)
        }
    }

    @Test
    fun pollsUntilDone() {
        val gets = AtomicInteger()
        val answers = listOf("running", "running", "done")
        TestServer(uploads(json(import("running")), { json(import(answers[gets.getAndIncrement()])) })).use { server ->
            val pauses = mutableListOf<Long>()
            val vm = viewModel(server, pauses = pauses)
            vm.upload("saved_posts.json", 2, fileBody())
            vm.await { it.current?.status == "done" }
            assertEquals(3, server.requests.count { it.method == "GET" && it.path == "/v1/imports/imp_1" })
            assertEquals(listOf(2_000L, 2_000L, 2_000L), pauses)
        }
    }

    @Test
    fun progress() {
        TestServer(uploads(json(import("running")), { json(import("running")) })).use { server ->
            val vm = viewModel(server).apply { upload("saved_posts.json", 2, fileBody()) }
            assertEquals(0.4f, vm.await { it.current != null }.current?.fraction)
        }
    }

    @Test
    fun reminderScheduledOnWaitingAndCancelledOnUpload() {
        val scheduled = AtomicInteger()
        val cancelled = AtomicInteger()
        TestServer(uploads(json(import("done")))).use { server ->
            val vm = viewModel(server, ImportWaiting(preferences(), { scheduled.incrementAndGet() }, { cancelled.incrementAndGet() }))
            vm.requested()
            assertTrue(vm.await { it.waiting }.waiting)
            assertEquals(1, scheduled.get())
            assertEquals(0, cancelled.get())
            vm.upload("saved_posts.json", 2, fileBody())
            assertFalse(vm.await { it.current != null && !it.waiting }.waiting)
            assertEquals(1, cancelled.get())
            assertNull(vm.state.value.error)
        }
    }

    private companion object {
        const val TIMEOUT_MS = 5_000L
    }
}
