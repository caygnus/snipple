package com.caygnus.snipple.link

object WebLink {
    fun isWeb(url: String): Boolean = url.startsWith("http://") || url.startsWith("https://")
}
