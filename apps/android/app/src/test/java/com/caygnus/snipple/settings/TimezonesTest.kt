package com.caygnus.snipple.settings

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull

class TimezonesTest {
    @Test
    fun regionIdsPass() {
        assertEquals("Asia/Kolkata", Timezones.iana("Asia/Kolkata"))
        assertEquals("UTC", Timezones.iana("UTC"))
    }

    @Test
    fun offsetsAndUnknownIdsAreRejected() {
        assertNull(Timezones.iana("GMT+05:30"))
        assertNull(Timezones.iana("Z"))
        assertNull(Timezones.iana("Mars/Base"))
    }
}
