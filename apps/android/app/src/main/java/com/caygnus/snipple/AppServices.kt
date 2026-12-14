package com.caygnus.snipple

import android.content.Context
import androidx.datastore.core.DataStore
import androidx.datastore.core.handlers.ReplaceFileCorruptionHandler
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.preferencesDataStore
import com.caygnus.snipple.api.ApiClient
import com.caygnus.snipple.ask.AskApi
import com.caygnus.snipple.billing.BillingApi
import com.caygnus.snipple.auth.AuthRepository
import com.caygnus.snipple.cleanup.CleanupOffer
import com.caygnus.snipple.collection.CollectionsApi
import com.caygnus.snipple.find.RecentFinds
import com.caygnus.snipple.imports.ImportReminderWorker
import com.caygnus.snipple.imports.ImportWaiting
import com.caygnus.snipple.imports.ImportsApi
import com.caygnus.snipple.item.ItemsApi
import com.caygnus.snipple.link.PendingLinks
import com.caygnus.snipple.platform.PlatformsApi
import com.caygnus.snipple.platform.PlatformsRepository
import com.caygnus.snipple.push.PushApi
import com.caygnus.snipple.push.PushRegistration
import com.caygnus.snipple.push.PushTray
import com.caygnus.snipple.resurface.ResurfaceApi
import com.caygnus.snipple.search.SearchApi
import com.caygnus.snipple.settings.MeApi
import com.caygnus.snipple.settings.TimezoneSync
import com.caygnus.snipple.server.ServerConnection
import com.caygnus.snipple.server.ServerSettings
import com.caygnus.snipple.telegram.TelegramApi
import com.caygnus.snipple.share.FirstRun
import com.caygnus.snipple.share.PendingShare
import com.caygnus.snipple.share.ShareQueue
import com.caygnus.snipple.share.ShareSaver
import com.caygnus.snipple.share.ShareSyncWorker
import com.caygnus.snipple.ui.theme.ThemeStore
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.OkHttpClient
import java.util.concurrent.TimeUnit

private val Context.preferencesStore: DataStore<Preferences> by preferencesDataStore(
    name = "preferences",
    corruptionHandler = ReplaceFileCorruptionHandler { emptyPreferences() },
)

class AppServices(private val context: Context) {
    val network: OkHttpClient by lazy { OkHttpClient() }

    val http: OkHttpClient by lazy {
        network.newBuilder()
            .connectTimeout(15, TimeUnit.SECONDS)
            .readTimeout(30, TimeUnit.SECONDS)
            .logRequests()
            .build()
    }

    val preferences: DataStore<Preferences> get() = context.preferencesStore

    val scope: CoroutineScope by lazy { CoroutineScope(SupervisorJob() + Dispatchers.Default) }

    val themeStore: ThemeStore by lazy { ThemeStore(preferences) }

    val serverSettings: ServerSettings by lazy { ServerSettings(preferences) }

    val connection: ServerConnection by lazy { ServerConnection(serverSettings, lazy { http }, scope) }

    val auth: AuthRepository by lazy { AuthRepository(connection, scope, beforeSignOut = { push.unregister() }) }

    val pendingLinks: PendingLinks by lazy { PendingLinks(preferences, scope) }

    val api: ApiClient by lazy {
        ApiClient(
            http = lazy { http },
            baseUrl = {
                connection.restored()
                checkNotNull(connection.savedUrl()) { "no server connected" }.toHttpUrl()
            },
            token = auth::accessToken,
            refresh = auth::refresh,
        )
    }

    val items: ItemsApi by lazy { ItemsApi(api) }

    val pendingShare: PendingShare by lazy { PendingShare(preferences) }

    val firstRun: FirstRun by lazy { FirstRun(preferences) }

    val shareQueue: ShareQueue by lazy { ShareQueue(preferences, items, resurface, schedule = { ShareSyncWorker.schedule(context) }) }

    val shareSaver: ShareSaver by lazy { ShareSaver(items, resurface, auth::accessToken, pendingShare, shareQueue, firstRun::saved) }

    val cleanupOffer: CleanupOffer by lazy { CleanupOffer(items, preferences) }

    val collections: CollectionsApi by lazy { CollectionsApi(api) }

    val resurface: ResurfaceApi by lazy { ResurfaceApi(api) }

    val search: SearchApi by lazy { SearchApi(api) }

    val me: MeApi by lazy { MeApi(api) }

    val timezoneSync: TimezoneSync by lazy { TimezoneSync(me, preferences) }

    val telegram: TelegramApi by lazy { TelegramApi(api) }

    val billing: BillingApi by lazy { BillingApi(api) }

    val ask: AskApi by lazy { AskApi(api) }

    val pushTray: PushTray by lazy { PushTray(context) }

    val push: PushRegistration by lazy { PushRegistration(context, { PushApi(api) }, preferences, connection.config, scope) }

    val imports: ImportsApi by lazy { ImportsApi(api) }

    val importWaiting: ImportWaiting by lazy {
        ImportWaiting(preferences, schedule = { ImportReminderWorker.schedule(context) }, cancel = { ImportReminderWorker.cancel(context) })
    }

    val recentFinds: RecentFinds by lazy { RecentFinds(preferences) }

    val platforms: PlatformsRepository by lazy { PlatformsRepository(PlatformsApi(api), preferences, connection.config, scope) }
}
