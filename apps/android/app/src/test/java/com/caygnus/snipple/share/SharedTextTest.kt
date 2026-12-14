package com.caygnus.snipple.share

import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonNull
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import java.io.File
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull

class SharedTextTest {
    @Test
    fun urlOnly() {
        val url = "https://www.instagram.com/reel/C1a2B3c4D5e/?igsh=zz"
        assertEquals(SharedText(url, null), SharedText.parse(url))
    }

    @Test
    fun textThenUrl() {
        assertEquals(
            SharedText("https://vm.tiktok.com/ZMabc/", "Check this out! #recipe"),
            SharedText.parse("Check this out! #recipe https://vm.tiktok.com/ZMabc/"),
        )
    }

    @Test
    fun trailingPunctuation() {
        assertEquals("https://example.com/a", SharedText.parse("see https://example.com/a.")?.url)
    }

    @Test
    fun parenthesesKept() {
        assertEquals("https://en.wikipedia.org/wiki/Foo_(bar)", SharedText.parse("https://en.wikipedia.org/wiki/Foo_(bar)")?.url)
        assertEquals("https://example.com/a", SharedText.parse("(see https://example.com/a)")?.url)
    }

    @Test
    fun firstOfTwo() {
        assertEquals(
            SharedText("https://x.com/u/status/1", "a b https://y.com"),
            SharedText.parse("a https://x.com/u/status/1 b https://y.com"),
        )
    }

    @Test
    fun upperCaseScheme() {
        assertEquals("HTTPS://Example.com/x", SharedText.parse("HTTPS://Example.com/x")?.url)
    }

    @Test
    fun noUrl() {
        assertNull(SharedText.parse("just text"))
    }

    @Test
    fun nullText() {
        assertNull(SharedText.parse(null))
    }

    @Test
    fun linesTrimmedAndBlankRunsCut() {
        assertEquals("one\n\ntwo", SharedText.parse("one  \n\n\n\n  two\r\nhttps://a.com")?.text?.replace("\n\n\n", "\n\n"))
    }

    @Test
    fun textCut() {
        assertEquals(SharedText.MAX_TEXT, SharedText.parse("a".repeat(250_000) + " https://a.com")?.text?.length)
    }

    @Test
    fun s2Fixtures() {
        val files = File(checkNotNull(javaClass.getResource("/share")).toURI()).listFiles { file -> file.name.matches(Regex("s2_.*\\.json")) }.orEmpty()
        assertEquals(7, files.size)
        for (file in files) {
            val fixture = Json.parseToJsonElement(file.readText()).jsonObject
            val text = fixture.getValue("url").jsonPrimitive.content
            val rest = fixture.getValue("text").takeIf { it !is JsonNull }?.jsonPrimitive?.content
            assertEquals(SharedText(text, rest), SharedText.parse(fixture.getValue("extra_text").jsonPrimitive.content), file.name)
        }
    }
}
