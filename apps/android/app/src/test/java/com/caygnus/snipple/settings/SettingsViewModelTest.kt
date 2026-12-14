package com.caygnus.snipple.settings

import com.caygnus.snipple.billing.BillingApi
import com.caygnus.snipple.cleanup.TestServer
import com.caygnus.snipple.cleanup.json
import com.caygnus.snipple.server.ServerConfig
import com.caygnus.snipple.telegram.TelegramApi
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import java.time.DayOfWeek
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNull

@OptIn(ExperimentalCoroutinesApi::class)
class SettingsViewModelTest {
    @BeforeTest
    fun setUp() = Dispatchers.setMain(UnconfinedTestDispatcher())

    @AfterTest
    fun tearDown() = Dispatchers.resetMain()

    private fun config(billing: Boolean = true, push: Boolean = true) = ServerConfig(
        supabaseUrl = "https://s.example", supabaseAnonKey = "k", webAppUrl = "https://w.example", billingEnabled = billing,
        upgradeEnabled = billing, pushEnabled = push, mcpUrl = "https://m.example", version = "1",
    )

    private fun newViewModel(server: TestServer, config: ServerConfig = config(), device: String = "UTC") =
        SettingsViewModel(MeApi(server.api), TelegramApi(server.api), BillingApi(server.api), MutableStateFlow(config), { device })

    private fun SettingsViewModel.loaded(): SettingsState = runBlocking { withTimeout(TIMEOUT_MS) { state.first { it.me != null } } }

    private fun patches(server: TestServer) = server.requests.filter { it.method == "PATCH" }.map { it.body.clone().readUtf8() }

    @Test
    fun digestUpdate() = TestServer { meReply() }.use { server ->
        newViewModel(server).apply { setDigest(day = DayOfWeek.WEDNESDAY, hour = 20) }.loaded()
        assertEquals(listOf("""{"digest":{"day":3,"hour":20}}"""), patches(server))
    }

    @Test
    fun digestOff() = TestServer { meReply() }.use { server ->
        newViewModel(server).apply { setDigest(enabled = false) }.loaded()
        assertEquals(listOf("""{"digest":{"enabled":false}}"""), patches(server))
    }

    @Test
    fun autoFileToggle() = TestServer { meReply() }.use { server ->
        newViewModel(server).apply { setAutoFile(false) }.loaded()
        assertEquals(listOf("""{"auto_file":false}"""), patches(server))
    }

    @Test
    fun usageLines() = TestServer { json(meJson()) }.use { server ->
        val vm = newViewModel(server).apply { load() }
        assertEquals(UsageView("12 of 100", "2 of 60", "Unlimited"), vm.loaded().usage)
    }

    @Test
    fun usageHiddenWhenBillingOff() = TestServer { meReply() }.use { server ->
        val vm = newViewModel(server, config(billing = false)).apply { load() }
        assertNull(vm.loaded().usage)
    }

    @Test
    fun pushRowsHiddenWhenOff() = TestServer { meReply() }.use { server ->
        val vm = newViewModel(server, config(push = false)).apply { load() }
        assertFalse(vm.loaded().pushRows)
    }

    @Test
    fun useDeviceZone() = TestServer { meReply("Asia/Kolkata") }.use { server ->
        val vm = newViewModel(server, device = "Europe/London").apply { load() }
        assertEquals("Europe/London", vm.loaded().otherZone)
        vm.useDeviceZone()
        runBlocking { withTimeout(TIMEOUT_MS) { while (patches(server).isEmpty()) kotlinx.coroutines.delay(10) } }
        assertEquals(listOf("""{"timezone":"Europe/London"}"""), patches(server))
    }

    private companion object {
        const val TIMEOUT_MS = 5_000L
    }
}
