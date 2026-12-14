package com.caygnus.snipple.analytics

object ScreenNames {
    private val camelHump = Regex("([a-z])([A-Z])")

    fun of(route: String?): String {
        val name = route?.substringBefore('?')?.substringBefore('/')?.substringAfterLast('.')?.removeSuffix("Route").orEmpty()
        return if (name.isEmpty()) "unknown" else name.replace(camelHump, "$1_$2").lowercase()
    }
}
