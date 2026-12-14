package com.caygnus.snipple.settings

import java.time.DayOfWeek

object DigestDay {
    fun toApi(day: DayOfWeek): Int = day.value % DAYS_IN_WEEK

    fun fromApi(day: Int): DayOfWeek = DayOfWeek.of(if (day == 0) DAYS_IN_WEEK else day)

    private const val DAYS_IN_WEEK = 7
}
