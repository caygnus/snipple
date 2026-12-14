package com.caygnus.snipple.settings

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.server.ServerConfig
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import java.time.DayOfWeek
import java.time.ZoneId

data class UsageView(val saves: String, val audioMinutes: String, val asks: String)

data class SettingsState(
    val me: Me? = null,
    val usage: UsageView? = null,
    val pushRows: Boolean = false,
    val otherZone: String? = null,
    val failed: Boolean = false,
)

class SettingsViewModel(
    private val me: MeApi,
    config: StateFlow<ServerConfig?>,
    private val deviceZone: () -> String = { ZoneId.systemDefault().id },
) : ViewModel() {
    private val current = MutableStateFlow<Me?>(null)
    private val failed = MutableStateFlow(false)

    val state: StateFlow<SettingsState> = combine(current, config, failed) { me, config, failed ->
        SettingsState(
            me = me,
            usage = me?.takeIf { config?.billingEnabled == true }?.usage?.let(::usageView),
            pushRows = config?.pushEnabled == true,
            otherZone = me?.let { Timezones.iana(deviceZone())?.takeIf { zone -> zone != it.timezone } },
            failed = failed,
        )
    }.stateIn(viewModelScope, SharingStarted.Eagerly, SettingsState())

    fun load() = launch { me.get() }

    fun setDigest(enabled: Boolean? = null, day: DayOfWeek? = null, hour: Int? = null) =
        launch { me.update(MeUpdate(digest = DigestUpdate(enabled, day?.let(DigestDay::toApi), hour))) }

    fun useDeviceZone() {
        val zone = state.value.otherZone ?: return
        launch { me.update(MeUpdate(timezone = zone)) }
    }

    fun setAutoFile(on: Boolean) = launch { me.update(MeUpdate(autoFile = on)) }

    private fun launch(request: suspend () -> Me) {
        viewModelScope.launch {
            failed.value = false
            try {
                current.value = request()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                Logger.w(error, tag = TAG) { "settings request failed" }
                failed.value = true
            }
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
