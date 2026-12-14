package com.caygnus.snipple.push

import com.caygnus.snipple.link.LinkTarget

object Channels {
    const val DIGEST = "digest"
    const val REMINDERS = "reminders"

    private val all = setOf(DIGEST, REMINDERS)

    fun of(channelId: String?, kind: PushKind?, target: LinkTarget): String =
        channelId?.takeIf(all::contains)
            ?: when (kind) {
                PushKind.DIGEST -> DIGEST
                PushKind.REMINDER -> REMINDERS
                null -> if (target is LinkTarget.Digest) DIGEST else REMINDERS
            }
}
