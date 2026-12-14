package com.caygnus.snipple

import android.app.Application
import coil3.ImageLoader
import coil3.PlatformContext
import coil3.SingletonImageLoader
import coil3.disk.DiskCache
import coil3.disk.directory
import coil3.network.okhttp.OkHttpNetworkFetcherFactory
import coil3.request.crossfade
import com.caygnus.snipple.analytics.Analytics
import com.caygnus.snipple.log.Logger
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

class SnippleApplication : Application(), SingletonImageLoader.Factory {
    val services: AppServices by lazy { AppServices(this) }

    override fun onCreate() {
        super.onCreate()
        Logger.plant()
        services.scope.launch {
            val config = services.connection.config.filterNotNull().first()
            val key = config.posthogKey
            val host = config.posthogHost
            if (!key.isNullOrBlank() && !host.isNullOrBlank()) Analytics.setup(this@SnippleApplication, key, host)
        }
        services.platforms
        services.pushTray.channels()
    }

    override fun newImageLoader(context: PlatformContext): ImageLoader =
        ImageLoader.Builder(context)
            .components { add(OkHttpNetworkFetcherFactory(callFactory = { services.network })) }
            .diskCache { DiskCache.Builder().directory(filesDir.resolve(IMAGES)).build() }
            .crossfade(true)
            .build()
}

private const val IMAGES = "images"
