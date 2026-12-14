package com.caygnus.snipple.imports

import android.content.Context
import androidx.work.ExistingWorkPolicy
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.WorkManager
import androidx.work.Worker
import androidx.work.WorkerParameters
import com.caygnus.snipple.R
import com.caygnus.snipple.SnippleApplication
import com.caygnus.snipple.push.Channels
import com.caygnus.snipple.push.PushKind
import com.caygnus.snipple.push.PushMessage
import java.util.concurrent.TimeUnit

class ImportReminderWorker(context: Context, params: WorkerParameters) : Worker(context, params) {
    override fun doWork(): Result {
        val message = PushMessage(
            title = applicationContext.getString(R.string.import_reminder_title),
            body = applicationContext.getString(R.string.import_reminder_body),
            link = HOME,
            notificationId = NAME,
            kind = PushKind.REMINDER,
            channelId = Channels.REMINDERS,
        )
        (applicationContext as SnippleApplication).services.pushTray.show(message)
        return Result.success()
    }

    companion object {
        private const val NAME = "import-reminder"
        private const val HOME = "snipple://"
        private const val DELAY_HOURS = 24L

        fun schedule(context: Context) {
            val request = OneTimeWorkRequestBuilder<ImportReminderWorker>().setInitialDelay(DELAY_HOURS, TimeUnit.HOURS).build()
            WorkManager.getInstance(context).enqueueUniqueWork(NAME, ExistingWorkPolicy.REPLACE, request)
        }

        fun cancel(context: Context) {
            WorkManager.getInstance(context).cancelUniqueWork(NAME)
        }
    }
}
