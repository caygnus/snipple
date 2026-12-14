package com.caygnus.snipple.analytics

import android.app.Application
import com.posthog.PersonProfiles
import com.posthog.PostHog
import com.posthog.android.PostHogAndroid
import com.posthog.android.PostHogAndroidConfig

object Analytics {
    @Volatile private var started = false
    @Volatile private var sharing = true

    @Synchronized
    fun setup(application: Application, key: String, host: String) {
        if (started) return
        PostHogAndroid.setup(application, PostHogAndroidConfig(key, host).apply {
            sessionReplay = false
            captureScreenViews = false
            captureDeepLinks = false
            captureApplicationLifecycleEvents = false
            preloadFeatureFlags = false
            personProfiles = PersonProfiles.IDENTIFIED_ONLY
            errorTrackingConfig.autoCapture = true
        })
        started = true
        if (!sharing) PostHog.optOut()
    }

    fun screen(name: String) {
        if (started && sharing) PostHog.screen(name)
    }

    fun track(event: AnalyticsEvent) {
        if (started && sharing) PostHog.capture(event.named)
    }

    fun identify(userId: String) {
        if (started && sharing) PostHog.identify(userId)
    }

    fun captureError(error: Throwable, vararg tags: Pair<String, String>) {
        if (!started || !sharing) return
        val bare = RuntimeException(error.javaClass.name).also { it.stackTrace = error.stackTrace }
        PostHog.captureException(bare, tags.toMap())
    }

    fun optOut(out: Boolean) {
        sharing = !out
        if (started) if (out) PostHog.optOut() else PostHog.optIn()
    }

    fun reset() {
        if (started) PostHog.reset()
    }
}
