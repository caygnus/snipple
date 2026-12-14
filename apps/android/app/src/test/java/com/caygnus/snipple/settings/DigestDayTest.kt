package com.caygnus.snipple.settings

import java.time.DayOfWeek
import kotlin.test.Test
import kotlin.test.assertEquals

class DigestDayTest {
    @Test
    fun sundayIsZero() {
        assertEquals(0, DigestDay.toApi(DayOfWeek.SUNDAY))
        assertEquals(1, DigestDay.toApi(DayOfWeek.MONDAY))
        assertEquals(6, DigestDay.toApi(DayOfWeek.SATURDAY))
        assertEquals(DayOfWeek.SUNDAY, DigestDay.fromApi(0))
    }

    @Test
    fun everyDayRoundTrips() {
        DayOfWeek.entries.forEach { assertEquals(it, DigestDay.fromApi(DigestDay.toApi(it))) }
    }
}
