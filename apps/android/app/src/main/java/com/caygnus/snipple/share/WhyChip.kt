package com.caygnus.snipple.share

import java.time.Clock
import java.time.DayOfWeek
import java.time.Instant
import java.time.LocalTime
import java.time.temporal.TemporalAdjusters

enum class WhyChip(val words: String, val remind: Boolean = false) {
    RecipeToTry("Recipe to try"),
    PlaceToVisit("Place to visit"),
    BuyLater("Buy later"),
    WatchLater("Watch later"),
    RemindThisWeekend("Remind me this weekend", remind = true),
}

fun comingSaturday(clock: Clock): Instant =
    clock.instant().atZone(clock.zone).toLocalDate()
        .with(TemporalAdjusters.next(DayOfWeek.SATURDAY))
        .atTime(LocalTime.of(10, 0))
        .atZone(clock.zone)
        .toInstant()
