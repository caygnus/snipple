package com.caygnus.snipple.push

import android.content.Intent
import com.caygnus.snipple.SnippleApplication
import com.caygnus.snipple.auth.AuthPhase
import com.caygnus.snipple.link.LinkIntent
import com.google.firebase.messaging.FirebaseMessagingService
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

class PushService : FirebaseMessagingService() {
    private val services get() = (application as SnippleApplication).services

    override fun onNewToken(token: String) {
        services.scope.launch {
            if (services.auth.phase.first { it != AuthPhase.Loading } == AuthPhase.SignedIn) services.push.tokenChanged(token)
        }
    }

    @Suppress("OVERRIDE_DEPRECATION")
    override fun handleIntent(intent: Intent) {
        if (intent.action != RECEIVE) return super.handleIntent(intent)
        val extras = intent.extras ?: return
        val data = listOf(LinkIntent.EXTRA_LINK, LinkIntent.EXTRA_NOTIFICATION_ID, PushMessage.KIND)
            .mapNotNull { key -> extras.getString(key)?.let { key to it } }
            .toMap()
        PushMessage.from(data, extras.getString(TITLE), extras.getString(BODY), extras.getString(CHANNEL))?.let(services.pushTray::show)
    }

    private companion object {
        const val RECEIVE = "com.google.android.c2dm.intent.RECEIVE"
        const val TITLE = "gcm.notification.title"
        const val BODY = "gcm.notification.body"
        const val CHANNEL = "gcm.notification.android_channel_id"
    }
}
