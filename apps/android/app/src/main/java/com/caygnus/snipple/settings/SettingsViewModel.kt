package com.caygnus.snipple.settings

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.analytics.Analytics
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.server.ServerConfig
import com.caygnus.snipple.telegram.TelegramApi
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import java.time.DayOfWeek
import java.time.ZoneId

data class UsageView(val saves: String, val audioMinutes: String, val asks: String)

data class TelegramState(val linked: Boolean, val code: String? = null)

data class SettingsState(
    val me: Me? = null,
    val usage: UsageView? = null,
    val pushRows: Boolean = false,
    val otherZone: String? = null,
    val telegram: TelegramState? = null,
    val failed: Boolean = false,
)

class SettingsViewModel(
    private val me: MeApi,
    private val telegram: TelegramApi,
    private val config: StateFlow<ServerConfig?>,
    private val deviceZone: () -> String = { ZoneId.systemDefault().id },
    private val optOut: (Boolean) -> Unit = Analytics::optOut,
) : ViewModel() {
    private val current = MutableStateFlow<Me?>(null)
    private val failed = MutableStateFlow(false)
    private val linkCode = MutableStateFlow<String?>(null)
    private val _links = Channel<String>(Channel.BUFFERED)

    val links: Flow<String> = _links.receiveAsFlow()

    val state: StateFlow<SettingsState> = combine(current, config, failed, linkCode) { me, config, failed, code ->
        SettingsState(
            me = me,
            usage = me?.usage?.takeIf { it.limits.any }?.let(::usageView),
            pushRows = config?.pushEnabled == true,
            otherZone = me?.let { Timezones.iana(deviceZone())?.takeIf { zone -> zone != it.timezone } },
            telegram = me?.let { user -> config?.telegramBotUsername?.let { TelegramState(user.telegramLinked, code) } },
            failed = failed,
        )
    }.stateIn(viewModelScope, SharingStarted.Eagerly, SettingsState())

    fun load() = launch { me.get() }

    fun linkTelegram() {
        viewModelScope.launch {
            attempt {
                val link = telegram.createLinkCode()
                linkCode.value = link.code
                _links.send(link.deepLink)
            }
        }
    }

    fun unlinkTelegram() {
        viewModelScope.launch {
            attempt {
                telegram.unlink()
                linkCode.value = null
                current.value = me.get()
            }
        }
    }

    fun setDigest(enabled: Boolean? = null, day: DayOfWeek? = null, hour: Int? = null) =
        launch { me.update(MeUpdate(digest = DigestUpdate(enabled, day?.let(DigestDay::toApi), hour))) }

    fun useDeviceZone() {
        val zone = state.value.otherZone ?: return
        launch { me.update(MeUpdate(timezone = zone)) }
    }

    fun setAutoFile(on: Boolean) = launch { me.update(MeUpdate(autoFile = on)) }

    fun setShareUsage(on: Boolean) {
        if (!on) optOut(true)
        launch { me.update(MeUpdate(shareUsageData = on)).also { optOut(!it.shareUsageData) } }
    }

    private fun launch(request: suspend () -> Me) {
        viewModelScope.launch { attempt { current.value = request() } }
    }

    private suspend fun attempt(action: suspend () -> Unit) {
        failed.value = false
        try {
            action()
        } catch (cancelled: CancellationException) {
            throw cancelled
        } catch (error: Exception) {
            Logger.w(error, tag = TAG) { "settings request failed" }
            failed.value = true
        }
    }

    private fun usageView(usage: Usage) = UsageView(
        saves = amount(usage.saves, usage.limits.saves),
        audioMinutes = amount(ceilDiv(usage.audioSeconds, SECONDS_PER_MINUTE), usage.limits.audioSeconds.takeIf { it >= 0 }?.div(SECONDS_PER_MINUTE) ?: UNLIMITED),
        asks = amount(usage.asks, usage.limits.asks),
    )

    private fun amount(used: Int, limit: Int) = if (limit == UNLIMITED) "Unlimited" else "$used of $limit"

    private fun ceilDiv(value: Int, by: Int) = (value + by - 1) / by

    private companion object {
        const val TAG = "Settings"
        const val UNLIMITED = -1
        const val SECONDS_PER_MINUTE = 60
    }
}
