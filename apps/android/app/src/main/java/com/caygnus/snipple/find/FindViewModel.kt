package com.caygnus.snipple.find

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.analytics.Analytics
import com.caygnus.snipple.analytics.AnalyticsEvent
import com.caygnus.snipple.item.Filters
import com.caygnus.snipple.item.ItemsApi
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.search.SearchApi
import com.caygnus.snipple.search.SearchMode
import com.caygnus.snipple.search.SearchResult
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class FindState(
    val query: String = "",
    val mode: SearchMode? = null,
    val filters: Filters = Filters(),
    val results: List<SearchResult> = emptyList(),
    val fellBack: Boolean = false,
    val loading: Boolean = false,
    val noResults: Boolean = false,
    val noSaves: Boolean = false,
    val recent: List<String> = emptyList(),
    val failed: Boolean = false,
)

class FindViewModel(
    private val search: SearchApi,
    items: ItemsApi,
    private val recent: RecentFinds,
) : ViewModel() {
    private val _state = MutableStateFlow(FindState())
    val state: StateFlow<FindState> = _state.asStateFlow()

    private var pending: Job? = null

    init {
        viewModelScope.launch { recent.queries.collect { queries -> _state.update { it.copy(recent = queries) } } }
        viewModelScope.launch {
            try {
                val first = items.list(Filters(), null, limit = 1)
                _state.update { it.copy(noSaves = first.items.isEmpty()) }
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "could not check for saves" }
            }
        }
    }

    fun setQuery(q: String) {
        _state.update { it.copy(query = q) }
        run(DEBOUNCE_MS)
    }

    fun setMode(mode: SearchMode?) {
        Analytics.track(AnalyticsEvent.SEARCH_MODE_CHANGED)
        _state.update { it.copy(mode = mode) }
        run(0)
    }

    fun setFilters(f: Filters) {
        _state.update { it.copy(filters = f) }
        run(0)
    }

    fun retry() = run(0)

    private fun run(debounceMs: Long) {
        pending?.cancel()
        val current = _state.value
        val q = current.query.trim()
        if (q.isEmpty()) {
            _state.update { it.copy(results = emptyList(), fellBack = false, loading = false, noResults = false, failed = false) }
            return
        }
        _state.update { it.copy(loading = true, failed = false) }
        pending = viewModelScope.launch {
            delay(debounceMs)
            try {
                val response = search.search(q, current.mode, current.filters)
                _state.update {
                    it.copy(results = response.results, fellBack = response.fellBackToKeyword, noResults = response.results.isEmpty(), loading = false)
                }
                if (response.results.isNotEmpty()) recent.add(q)
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "search did not load" }
                _state.update { it.copy(loading = false, failed = true) }
            }
        }
    }

    private companion object {
        const val TAG = "Find"
        const val DEBOUNCE_MS = 300L
    }
}
