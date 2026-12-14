package com.caygnus.snipple.api

import com.caygnus.snipple.settings.Me
import java.io.File
import kotlin.test.Test
import kotlin.test.assertEquals

class ContractJsonTest {
    private fun fixture(name: String) = File("src/test/resources/contract/$name.json").readText()

    @Test
    fun roundTrips_me() {
        val text = fixture("me")
        val me = ApiJson.decodeFromString<Me>(text)
        assertEquals(ApiJson.parseToJsonElement(text), ApiJson.parseToJsonElement(ApiJson.encodeToString(me)))
    }
}
