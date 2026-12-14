package com.caygnus.snipple.item

import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId

data class Filters(
    val platforms: Set<String> = emptySet(),
    val author: String? = null,
    val collectionId: String? = null,
    val from: Instant? = null,
    val to: Instant? = null,
    val statuses: Set<ItemStatus> = emptySet(),
    val opened: Boolean? = null,
    val oldestFirst: Boolean = false,
) {
    fun toQuery(): List<Pair<String, String>> = buildList {
        platforms.forEach { add("platform" to it) }
        author?.let { add("author" to it) }
        collectionId?.let { add("collection_id" to it) }
        from?.let { add("from" to it.toString()) }
        to?.let { add("to" to it.toString()) }
        statuses.forEach { add("status" to it.wireName()) }
        opened?.let { add("opened" to it.toString()) }
        if (oldestFirst) add("sort" to "oldest")
    }

    fun withDates(first: LocalDate?, last: LocalDate?, zone: ZoneId): Filters = copy(
        from = first?.atStartOfDay(zone)?.toInstant(),
        to = last?.plusDays(1)?.atStartOfDay(zone)?.toInstant()?.minusMillis(1),
    )

    val isEmpty: Boolean get() = this == Filters()
}

private fun ItemStatus.wireName(): String = name.lowercase()
