package com.caygnus.snipple.link

import com.caygnus.snipple.BuildConfig
import java.net.URI

sealed interface LinkTarget {
    data object Home : LinkTarget

    data class Item(val id: String) : LinkTarget

    data class Digest(val id: String?) : LinkTarget

    data object Auth : LinkTarget

    data object Plan : LinkTarget

    fun toLink(): String? = when (this) {
        is Item -> "$APP_SCHEME://item/$id"
        is Digest -> if (id == null) "$APP_SCHEME://digest" else "$APP_SCHEME://digest/$id"
        Plan -> "$APP_SCHEME://plan"
        Home, Auth -> null
    }

    companion object {
        private const val APP_SCHEME = "snipple"
        private const val APP_LINK_PREFIX = "app"
        private val itemId = Regex("itm_[0-9A-Za-z-]{26,36}")
        private val digestId = Regex("dig_[0-9A-Za-z-]{26,36}")

        fun parse(link: String?, appLinkHost: String = BuildConfig.APP_LINK_HOST): LinkTarget {
            val uri = link?.let { runCatching { URI(it) }.getOrNull() } ?: return Home
            val segments = uri.rawPath.orEmpty().split('/').filter { it.isNotEmpty() }
            return when {
                uri.scheme == APP_SCHEME -> parseApp(uri.host, segments)
                uri.scheme == "https" && uri.host == appLinkHost -> parseAppLink(segments)
                else -> Home
            }
        }

        private fun parseApp(host: String?, segments: List<String>): LinkTarget = when (host) {
            "item" -> segments.singleOrNull()?.takeIf(itemId::matches)?.let(::Item) ?: Home
            "digest" -> when (segments.size) {
                0 -> Digest(null)
                1 -> segments.single().takeIf(digestId::matches)?.let(::Digest) ?: Home
                else -> Home
            }
            "auth" -> Auth
            "plan" -> if (segments.isEmpty()) Plan else Home
            else -> Home
        }

        private fun parseAppLink(segments: List<String>): LinkTarget =
            if (segments.size == 3 && segments[0] == APP_LINK_PREFIX && segments[1] == "items") segments[2].takeIf(itemId::matches)?.let(::Item) ?: Home else Home
    }
}
