package com.caygnus.snipple.push

import android.annotation.SuppressLint
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.net.toUri
import com.caygnus.snipple.MainActivity
import com.caygnus.snipple.R
import com.caygnus.snipple.link.LinkIntent
import com.caygnus.snipple.link.LinkTarget

class PushTray(private val context: Context) {
    private val manager = NotificationManagerCompat.from(context)

    fun channels() {
        manager.createNotificationChannel(channel(Channels.DIGEST, R.string.channel_digest, NotificationManager.IMPORTANCE_DEFAULT))
        manager.createNotificationChannel(channel(Channels.REMINDERS, R.string.channel_reminders, NotificationManager.IMPORTANCE_HIGH))
    }

    @SuppressLint("MissingPermission")
    fun show(message: PushMessage) {
        if (!manager.areNotificationsEnabled()) return
        val channelId = Channels.of(message.channelId, message.kind, LinkTarget.parse(message.link))
        val tap = Intent(Intent.ACTION_VIEW, message.link.toUri(), context, MainActivity::class.java)
            .putExtra(LinkIntent.EXTRA_FROM_PUSH, true.toString())
            .putExtra(LinkIntent.EXTRA_NOTIFICATION_ID, message.notificationId)
        val key = message.notificationId ?: message.link
        val notification = NotificationCompat.Builder(context, channelId)
            .setSmallIcon(R.drawable.ic_notification)
            .setContentTitle(message.title)
            .setContentText(message.body)
            .setStyle(NotificationCompat.BigTextStyle().bigText(message.body))
            .setContentIntent(PendingIntent.getActivity(context, key.hashCode(), tap, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT))
            .setAutoCancel(true)
            .build()
        manager.notify(key, 0, notification)
    }

    private fun channel(id: String, name: Int, importance: Int) = NotificationChannel(id, context.getString(name), importance)
}
