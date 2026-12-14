package com.caygnus.snipple.share

import kotlinx.serialization.Serializable

@Serializable
data class SharedText(val url: String, val text: String?) {
    companion object {
        const val MAX_URL = 2_048
        const val MAX_TEXT = 200_000

        private val link = Regex("""(?i)https?://[^\s<>"]+""")
        private const val TRAILING = ".,;:!?'\"]}"
        private val spaces = Regex("[ \\t]+")
        private val blankRuns = Regex("\n{3,}")

        fun parse(text: String?): SharedText? {
            val match = link.find(text ?: return null) ?: return null
            var url = match.value
            while (url.isNotEmpty() && (url.last() in TRAILING || (url.last() == ')' && '(' !in url))) url = url.dropLast(1)
            val rest = text.removeRange(match.range.first, match.range.first + url.length)
            val clean = spaces.replace(rest.replace("\r\n", "\n"), " ").lines().joinToString("\n") { it.trim() }
            return SharedText(url, blankRuns.replace(clean, "\n\n").trim().take(MAX_TEXT).ifEmpty { null })
        }
    }
}
