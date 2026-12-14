package com.caygnus.snipple.collection

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringSetPreferencesKey
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.api.ApiError
import com.caygnus.snipple.item.ItemCard
import com.caygnus.snipple.item.ItemsApi
import com.caygnus.snipple.item.toCard
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.server.ServerConfig
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

enum class Paywall { UPGRADE, COMING_SOON }

data class OutcomeSources(val cards: List<ItemCard>? = null, val failed: Boolean = false)

data class OutcomeState(
    val loading: Boolean = true,
    val outcome: FolderOutcome? = null,
    val empty: Boolean = false,
    val paywall: Paywall? = null,
    val failed: Boolean = false,
    val checked: Set<String> = emptySet(),
    val sources: OutcomeSources? = null,
)

class OutcomeViewModel(
    private val collectionId: String,
    private val kind: OutcomeKind,
    private val api: CollectionsApi,
    private val items: ItemsApi,
    private val config: StateFlow<ServerConfig?>,
    private val preferences: DataStore<Preferences>,
) : ViewModel() {
    private val checkedKey = stringSetPreferencesKey("outcome_checked_$collectionId")
    private val _state = MutableStateFlow(OutcomeState())
    val state: StateFlow<OutcomeState> = _state.asStateFlow()

    init {
        viewModelScope.launch { preferences.data.map { it[checkedKey].orEmpty() }.collect { saved -> _state.update { it.copy(checked = saved) } } }
        load()
    }

    fun load() {
        _state.update { it.copy(loading = true, failed = false) }
        viewModelScope.launch {
            try {
                val outcome = api.outcome(collectionId, kind)
                _state.update { it.copy(loading = false, outcome = outcome, empty = outcome.items.isEmpty(), paywall = null) }
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (error: ApiError) {
                if (error.status == PAYMENT_REQUIRED && error.code == PAID_FEATURE) {
                    val paywall = if (config.value?.upgradeEnabled == true) Paywall.UPGRADE else Paywall.COMING_SOON
                    _state.update { it.copy(loading = false, paywall = paywall) }
                } else {
                    failed(error)
                }
            } catch (error: Exception) {
                failed(error)
            }
        }
    }

    fun toggle(name: String) {
        viewModelScope.launch {
            preferences.edit { prefs ->
                val now = prefs[checkedKey].orEmpty()
                prefs[checkedKey] = if (name in now) now - name else now + name
            }
        }
    }

    fun showSources(itemIds: List<String>) {
        _state.update { it.copy(sources = OutcomeSources()) }
        viewModelScope.launch {
            try {
                val cards = coroutineScope { itemIds.map { async { items.get(it).toCard() } }.awaitAll() }
                _state.update { it.copy(sources = OutcomeSources(cards = cards)) }
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                Logger.w(error, tag = TAG) { "sources did not load" }
                _state.update { it.copy(sources = OutcomeSources(failed = true)) }
            }
        }
    }

    fun hideSources() = _state.update { it.copy(sources = null) }

    private fun failed(error: Exception) {
        Logger.w(error, tag = TAG) { "outcome did not build" }
        _state.update { it.copy(loading = false, failed = true) }
    }

    private companion object {
        const val TAG = "Outcome"
        const val PAYMENT_REQUIRED = 402
        const val PAID_FEATURE = "paid_feature"
    }
}
