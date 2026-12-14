package com.caygnus.snipple.share

import com.caygnus.snipple.item.ItemStatus
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale

sealed interface ShareState {
    data object Saving : ShareState

    data object NoLink : ShareState

    data object TooLong : ShareState

    data object SignedOut : ShareState

    data object RateLimited : ShareState

    data class Saved(
        val duplicate: Boolean,
        val requeued: Boolean,
        val restored: Boolean,
        val status: ItemStatus,
        val itemId: String,
        val savedAt: Instant,
    ) : ShareState

    data class Queued(val entryId: String) : ShareState

    data class Failed(val retrying: Boolean) : ShareState
}

private val savedOn = DateTimeFormatter.ofPattern("d MMMM", Locale.ENGLISH)

fun Instant.savedOn(zone: ZoneId = ZoneId.systemDefault()): String = savedOn.format(atZone(zone))
