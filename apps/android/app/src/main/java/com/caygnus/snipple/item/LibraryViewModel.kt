package com.caygnus.snipple.item

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.log.Logger
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

sealed interface LibraryMessage {
    data class Transcribed(val queued: Int, val skipped: Int) : LibraryMessage
    data class Deleted(val count: Int) : LibraryMessage
    data object Failed : LibraryMessage
}

data class LibraryState(
    val items: List<ItemCard> = emptyList(),
    val nextCursor: String? = null,
    val loading: Boolean = false,
    val loadFailed: Boolean = false,
    val working: Boolean = false,
    val filters: Filters = Filters(),
    val selected: Set<String> = emptySet(),
    val revealed: Set<String> = emptySet(),
    val message: LibraryMessage? = null,
) {
    val canTranscribe get() = !working && selected.size in 1..MAX_TRANSCRIBE
    val canDelete get() = !working && selected.size in 1..MAX_DELETE

    companion object {
        const val MAX_TRANSCRIBE = 100
        const val MAX_DELETE = 200
    }
}

class LibraryViewModel(private val items: ItemsApi, filters: Filters = Filters()) : ViewModel() {
    private val _state = MutableStateFlow(LibraryState(filters = filters))
    val state: StateFlow<LibraryState> = _state.asStateFlow()

    private var page: Job? = null

    init {
        fetch(cursor = null)
    }

    fun setFilters(filters: Filters) {
        _state.update { it.copy(filters = filters, items = emptyList(), nextCursor = null, selected = emptySet()) }
        fetch(cursor = null)
    }

    fun refresh() = fetch(cursor = null)

    fun loadMore() {
        val current = _state.value
        if (current.loading) return
        current.nextCursor?.let { fetch(it) }
    }

    fun toggleSelected(id: String) = _state.update { it.copy(selected = it.selected.toggled(id)) }

    fun toggleRevealed(id: String) = _state.update { it.copy(revealed = it.revealed.toggled(id)) }

    fun clearSelection() = _state.update { it.copy(selected = emptySet()) }

    fun messageShown() = _state.update { it.copy(message = null) }

    fun transcribeSelected() {
        val current = _state.value
        if (!current.canTranscribe) return
        act {
            val result = items.transcribe(current.selected.toList())
            _state.update { it.copy(selected = emptySet(), message = LibraryMessage.Transcribed(result.queued, result.skipped)) }
        }
    }

    fun deleteSelected() {
        val current = _state.value
        if (!current.canDelete) return
        act {
            val ids = current.selected
            val result = items.bulk(BulkRequest(ids.toList(), ARCHIVE))
            _state.update {
                it.copy(items = it.items.filterNot { card -> card.id in ids }, selected = emptySet(), message = LibraryMessage.Deleted(result.done))
            }
        }
    }

    private fun act(block: suspend () -> Unit) {
        _state.update { it.copy(working = true) }
        viewModelScope.launch {
            try {
                block()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "library action failed" }
                _state.update { it.copy(message = LibraryMessage.Failed) }
            } finally {
                _state.update { it.copy(working = false) }
            }
        }
    }

    private fun fetch(cursor: String?) {
        page?.cancel()
        page = viewModelScope.launch {
            _state.update { it.copy(loading = true, loadFailed = false) }
            try {
                val result = items.list(_state.value.filters, cursor)
                _state.update {
                    it.copy(
                        items = if (cursor == null) result.items else it.items + result.items,
                        nextCursor = result.nextCursor,
                        loading = false,
                    )
                }
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "library page did not load" }
                _state.update { it.copy(loading = false, loadFailed = true, message = LibraryMessage.Failed) }
            }
        }
    }

    private fun Set<String>.toggled(id: String) = if (id in this) this - id else this + id

    private companion object {
        const val TAG = "Library"
        const val ARCHIVE = "archive"
    }
}
