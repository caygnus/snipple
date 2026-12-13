package com.caygnus.snipple.auth

import java.security.MessageDigest
import java.util.UUID

object Nonce {
    fun random(): String = UUID.randomUUID().toString()

    fun sha256Hex(raw: String): String =
        MessageDigest.getInstance("SHA-256").digest(raw.toByteArray()).joinToString("") { "%02x".format(it) }
}
