package com.caygnus.snipple.server

import java.net.URI

object ServerUrl {
    fun normalize(input: String, allowHttp: Boolean): String? {
        val trimmed = input.trim()
        if (trimmed.isEmpty()) return null
        val withScheme = if ("://" in trimmed) trimmed else "https://$trimmed"
        val uri = runCatching { URI(withScheme) }.getOrNull() ?: return null
        val schemeAllowed = uri.scheme == "https" || (allowHttp && uri.scheme == "http")
        if (!schemeAllowed || uri.host.isNullOrEmpty()) return null
        return withScheme.trimEnd('/').removeSuffix("/v1").trimEnd('/')
    }
}
