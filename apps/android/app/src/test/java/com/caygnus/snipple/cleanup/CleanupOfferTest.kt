package com.caygnus.snipple.cleanup

import com.caygnus.snipple.item.ItemsApi
import kotlinx.coroutines.runBlocking
import java.net.URLDecoder
import java.time.Instant
import java.time.temporal.ChronoUnit
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue

class CleanupOfferTest {
    private val start = Instant.parse("2026-12-13T00:00:00Z")

    private fun saves(count: Int) = json(page(*Array(count) { card("i$it") }))

    @Test
    fun offerNeeds51() = runBlocking {
        TestServer { saves(51) }.use { server ->
            assertTrue(CleanupOffer(ItemsApi(server.api), preferences(), { start }).check())
            assertEquals("/v1/items?to=2026-09-14T00:00:00Z&opened=false&limit=51", URLDecoder.decode(server.requests.single().path, "UTF-8"))
        }
        TestServer { saves(50) }.use { server -> assertFalse(CleanupOffer(ItemsApi(server.api), preferences(), { start }).check()) }
    }

    @Test
    fun dismissHides30Days() = runBlocking {
        TestServer { saves(51) }.use { server ->
            var now = start
            val offer = CleanupOffer(ItemsApi(server.api), preferences(), { now })
            offer.dismiss()
            now = start.plus(29, ChronoUnit.DAYS)
            assertFalse(offer.check())
            assertEquals(0, server.requests.size)
            now = start.plus(31, ChronoUnit.DAYS)
            assertTrue(offer.check())
            assertEquals(1, server.requests.size)
        }
    }
}
