package com.caygnus.snipple.ask

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.analytics.Analytics
import com.caygnus.snipple.analytics.AnalyticsEvent
import com.caygnus.snipple.api.ApiError
import com.caygnus.snipple.item.Filters
import com.caygnus.snipple.item.ItemCard
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.server.ServerConfig
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class OverQuota(val upgrade: Boolean)

data class AskState(
    val loading: Boolean = false,
    val answer: String? = null,
    val citations: List<Citation> = emptyList(),
    val fallback: List<ItemCard> = emptyList(),
    val overQuota: OverQuota? = null,
    val unavailable: Boolean = false,
    val failed: Boolean = false,
) {
    val showing: Boolean get() = this != AskState()
}

class AskViewModel(
    private val ask: AskApi,
    private val config: StateFlow<ServerConfig?>,
) : ViewModel() {
    private val _state = MutableStateFlow(AskState())
    val state: StateFlow<AskState> = _state.asStateFlow()

    private var pending: Job? = null

    fun ask(question: String, filters: Filters) {
        val q = question.trim()
        if (q.isEmpty()) return
        Analytics.track(AnalyticsEvent.ASK_SENT)
        pending?.cancel()
        _state.value = AskState(loading = true)
        pending = viewModelScope.launch {
            try {
                val response = ask.ask(AskRequest(q, AskFilters.of(filters)))
                _state.value = when {
                    response.overQuota -> AskState(overQuota = OverQuota(upgrade = config.value?.billingEnabled == true))
                    response.fellBack -> AskState(fallback = response.fallbackResults)
                    else -> AskState(answer = response.answer, citations = response.citations)
                }
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "ask did not answer" }
                _state.value = if ((failed as? ApiError)?.status == NOT_IMPLEMENTED) AskState(unavailable = true) else AskState(failed = true)
            }
        }
    }

    fun clear() {
        pending?.cancel()
        _state.value = AskState()
    }

    private companion object {
        const val TAG = "Ask"
        const val NOT_IMPLEMENTED = 501
    }
}
