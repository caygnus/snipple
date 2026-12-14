package com.caygnus.snipple.link

import android.content.Intent

data class LinkIntent(val target: LinkTarget, val fromPush: Boolean, val notificationId: String?) {
    companion object {
        private const val ACTION_VIEW = "android.intent.action.VIEW"
        const val EXTRA_LINK = "link"
        const val EXTRA_FROM_PUSH = "from_push"
        const val EXTRA_NOTIFICATION_ID = "notification_id"

        fun from(action: String?, data: String?, extra: (String) -> String?): LinkIntent? {
            val viewed = data?.takeIf { action == ACTION_VIEW }
            val link = viewed ?: extra(EXTRA_LINK) ?: return null
            return LinkIntent(LinkTarget.parse(link), fromPush = viewed == null || extra(EXTRA_FROM_PUSH) != null, notificationId = extra(EXTRA_NOTIFICATION_ID))
        }

        fun from(intent: Intent): LinkIntent? = from(intent.action, intent.dataString, intent::getStringExtra)
    }
}
