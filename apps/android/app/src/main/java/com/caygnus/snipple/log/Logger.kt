package com.caygnus.snipple.log

import android.util.Log
import com.caygnus.snipple.BuildConfig
import com.caygnus.snipple.analytics.Analytics
import timber.log.Timber

object Logger {
    private const val DEFAULT_TAG = "Snipple"
    const val NETWORK_TAG = "SnippleHttp"

    fun plant() {
        Timber.plant(if (BuildConfig.DEBUG) Timber.DebugTree() else WarningTree)
    }

    inline fun d(tag: String? = null, message: () -> String) {
        if (BuildConfig.DEBUG) tagged(tag).d(message())
    }

    inline fun i(tag: String? = null, message: () -> String) {
        if (BuildConfig.DEBUG) tagged(tag).i(message())
    }

    inline fun w(error: Throwable? = null, tag: String? = null, message: () -> String) {
        tagged(tag).w(error, message())
    }

    inline fun e(error: Throwable? = null, tag: String? = null, message: () -> String) {
        tagged(tag).e(error, message())
    }

    @PublishedApi
    internal fun tagged(tag: String?): Timber.Tree = if (tag == null) Timber.Forest else Timber.tag(tag)

    private object WarningTree : Timber.Tree() {
        override fun isLoggable(tag: String?, priority: Int) = priority >= Log.WARN

        override fun log(priority: Int, tag: String?, message: String, t: Throwable?) {
            Log.println(priority, tag ?: DEFAULT_TAG, message)
            if (priority >= Log.ERROR && t != null) Analytics.captureError(t, "source" to (tag ?: DEFAULT_TAG))
        }
    }
}
