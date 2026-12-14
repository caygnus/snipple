package com.caygnus.snipple.push

import com.caygnus.snipple.link.LinkTarget

enum class PushKind(val value: String) {
    DIGEST("digest"),
    REMINDER("reminder"),
}

data class PushMessage(
    val title: String,
    val body: String,
    val link: String,
    val notificationId: String?,
    val kind: PushKind?,
    val channelId: String?,
) {
    companion object {
        const val KIND = "kind"
        private const val HOME = "snipple://"

        fun from(data: Map<String, String>, title: String?, body: String?, channelId: String?): PushMessage? {
            if (title.isNullOrBlank() && body.isNullOrBlank()) return null
            return PushMessage(
                title = title.orEmpty(),
                body = body.orEmpty(),
                link = LinkTarget.parse(data["link"]).toLink() ?: HOME,
                notificationId = data["notification_id"]?.takeIf { it.isNotBlank() },
                kind = PushKind.entries.firstOrNull { it.value == data[KIND] },
                channelId = channelId,
            )
        }
    }
}
