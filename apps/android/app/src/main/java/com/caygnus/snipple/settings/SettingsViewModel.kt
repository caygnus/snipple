package com.caygnus.snipple.settings

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.analytics.Analytics
import com.caygnus.snipple.analytics.AnalyticsEvent
import com.caygnus.snipple.api.ApiError
import com.caygnus.snipple.billing.BillingApi
import com.caygnus.snipple.billing.UrlResponse
import com.caygnus.snipple.link.WebLink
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

sealed interface PlanAction {
    data object Upgrade : PlanAction
    data object Manage : PlanAction
    data object ComingSoon : PlanAction
}

data class TelegramState(val linked: Boolean, val code: String? = null)

sealed interface SettingsEffect {
    data class OpenUrl(val url: String) : SettingsEffect
    data class OpenLink(val url: String) : SettingsEffect
}

data class SettingsState(
    val me: Me? = null,
    val usage: UsageView? = null,
    val pushRows: Boolean = false,
    val otherZone: String? = null,
    val plan: PlanAction? = null,
    val telegram: TelegramState? = null,
    val failed: Boolean = false,
    val pageRefused: Boolean = false,
)

class SettingsViewModel(
    private val me: MeApi,
    private val telegram: TelegramApi,
    private val billing: BillingApi,
    private val config: StateFlow<ServerConfig?>,
    private val deviceZone: () -> String = { ZoneId.systemDefault().id },
    private val optOut: (Boolean) -> Unit = Analytics::optOut,
) : ViewModel() {
    private val current = MutableStateFlow<Me?>(null)
    private val failed = MutableStateFlow(false)
    private val planOverride = MutableStateFlow<PlanAction?>(null)
    private val linkCode = MutableStateFlow<String?>(null)
    private val pageRefused = MutableStateFlow(false)
    private val _effects = Channel<SettingsEffect>(Channel.BUFFERED)

    val effects: Flow<SettingsEffect> = _effects.receiveAsFlow()

    val state: StateFlow<SettingsState> = combine(current, config, failed, planOverride, linkCode, pageRefused) { values ->
        val me = values[0] as Me?
        val config = values[1] as ServerConfig?
        val failed = values[2] as Boolean
        val override = values[3] as PlanAction?
        val code = values[4] as String?
        val refused = values[5] as Boolean
        SettingsState(
            me = me,
            usage = me?.takeIf { config?.billingEnabled == true }?.usage?.let(::usageView),
            pushRows = config?.pushEnabled == true,
            otherZone = me?.let { Timezones.iana(deviceZone())?.takeIf { zone -> zone != it.timezone } },
            plan = me?.let { planOf(it, config, override) },
            telegram = me?.let { user -> config?.telegramBotUsername?.let { TelegramState(user.telegramLinked, code) } },
            failed = failed,
            pageRefused = refused,
        )
    }.stateIn(viewModelScope, SharingStarted.Eagerly, SettingsState())

    fun load() {
        planOverride.value = null
        launch { me.get() }
    }

    fun upgrade() {
        if (state.value.plan != PlanAction.Upgrade) return
        Analytics.track(AnalyticsEvent.UPGRADE_TAPPED)
        openPage(
            request = billing::checkout,
            onConflict = { code -> if (code == "upgrade_unavailable") planOverride.value = PlanAction.ComingSoon else failed.value = true },
        )
    }

    fun managePlan() {
        openPage(
            request = billing::portal,
            onConflict = { code -> if (code == "no_customer") planOverride.value = noCustomerPlan() else failed.value = true },
        )
    }

    fun linkTelegram() {
        viewModelScope.launch {
            attempt {
                val link = telegram.createLinkCode()
                linkCode.value = link.code
                _effects.send(SettingsEffect.OpenLink(link.deepLink))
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

    fun pageRefusedShown() {
        pageRefused.value = false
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

    private fun openPage(request: suspend () -> UrlResponse, onConflict: (String?) -> Unit) {
        viewModelScope.launch {
            attempt(onConflict) {
                val url = request().url
                if (WebLink.isHttps(url)) _effects.send(SettingsEffect.OpenUrl(url)) else pageRefused.value = true
            }
        }
    }

    private suspend fun attempt(onConflict: (String?) -> Unit = { failed.value = true }, action: suspend () -> Unit) {
        failed.value = false
        try {
            action()
        } catch (cancelled: CancellationException) {
            throw cancelled
        } catch (error: ApiError) {
            Logger.w(error, tag = TAG) { "settings request failed" }
            if (error.status == CONFLICT) onConflict(error.code) else failed.value = true
        } catch (error: Exception) {
            Logger.w(error, tag = TAG) { "settings request failed" }
            failed.value = true
        }
    }

    private fun planOf(me: Me, config: ServerConfig?, override: PlanAction?): PlanAction? = when {
        config?.billingEnabled != true -> null
        override != null -> override
        me.plan == Plan.PAID -> PlanAction.Manage
        config.upgradeEnabled -> PlanAction.Upgrade
        else -> PlanAction.ComingSoon
    }

    private fun noCustomerPlan() = if (config.value?.upgradeEnabled == true) PlanAction.Upgrade else PlanAction.ComingSoon

    private fun usageView(usage: Usage) = UsageView(
        saves = amount(usage.saves, usage.limits.saves),
        audioMinutes = amount(ceilDiv(usage.audioSeconds, SECONDS_PER_MINUTE), usage.limits.audioSeconds.takeIf { it >= 0 }?.div(SECONDS_PER_MINUTE) ?: UNLIMITED),
        asks = amount(usage.asks, usage.limits.asks),
    )

    private fun amount(used: Int, limit: Int) = if (limit == UNLIMITED) "Unlimited" else "$used of $limit"

    private fun ceilDiv(value: Int, by: Int) = (value + by - 1) / by

    private companion object {
        const val TAG = "Settings"
        const val CONFLICT = 409
        const val UNLIMITED = -1
        const val SECONDS_PER_MINUTE = 60
    }
}
