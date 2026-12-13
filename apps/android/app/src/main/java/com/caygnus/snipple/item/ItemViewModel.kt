package com.caygnus.snipple.item

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.resurface.ResurfaceApi
import com.caygnus.snipple.server.ServerConfig
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

sealed interface ItemMessage {
    data object Reminded : ItemMessage
    data object NoteSaved : ItemMessage
    data object Failed : ItemMessage
}

data class ItemState(
    val item: ItemDetail? = null,
    val banner: ItemBanner? = null,
    val deepening: Boolean = false,
    val noteTooLong: Boolean = false,
    val failed: Boolean = false,
    val loading: Boolean = true,
    val working: Boolean = false,
    val deleted: Boolean = false,
    val message: ItemMessage? = null,
) {
    val showRelated get() = item != null && item.status == ItemStatus.READY && item.related.isNotEmpty()
}

class ItemViewModel(
    private val id: String,
    private val items: ItemsApi,
    private val resurface: ResurfaceApi,
    private val config: StateFlow<ServerConfig?>,
) : ViewModel() {
    private val _state = MutableStateFlow(ItemState())
    val state: StateFlow<ItemState> = _state.asStateFlow()

    private var watch: Job? = null
    private var opened = false

    init {
        refresh()
    }

    fun refresh() {
        watch?.cancel()
        watch = viewModelScope.launch {
            _state.update { it.copy(loading = true, failed = false) }
            try {
                if (!opened) {
                    _state.update { it.copy(deepening = items.open(id).deepening) }
                    opened = true
                }
                var polls = 0
                while (true) {
                    show(items.get(id))
                    if (!inFlight(_state.value) || ++polls > MAX_POLLS) break
                    delay(POLL_MS)
                }
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "item did not load" }
                _state.update { it.copy(failed = true) }
            } finally {
                _state.update { it.copy(loading = false) }
            }
        }
    }

    fun saveNote(note: String) {
        if (note.codePointCount(0, note.length) > MAX_NOTE) {
            _state.update { it.copy(noteTooLong = true) }
            return
        }
        _state.update { it.copy(noteTooLong = false) }
        act {
            val saved = items.updateNote(id, note)
            _state.update { it.copy(item = it.item?.copy(note = saved.note), message = ItemMessage.NoteSaved) }
        }
    }

    fun remind(days: Int) = act {
        resurface.createReminder(id, days)
        _state.update { it.copy(message = ItemMessage.Reminded) }
    }

    fun delete() = act {
        items.delete(id)
        _state.update { it.copy(deleted = true) }
    }

    fun messageShown() = _state.update { it.copy(message = null) }

    private fun show(item: ItemDetail) {
        _state.update {
            it.copy(
                item = item,
                banner = ItemBanner.of(item, config.value?.billingEnabled == true),
                deepening = it.deepening && item.depth != Depth.FULL,
            )
        }
    }

    private fun inFlight(state: ItemState): Boolean =
        state.deepening || state.item?.status in IN_FLIGHT

    private fun act(block: suspend () -> Unit) {
        if (_state.value.working) return
        _state.update { it.copy(working = true) }
        viewModelScope.launch {
            try {
                block()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "item action failed" }
                _state.update { it.copy(message = ItemMessage.Failed) }
            } finally {
                _state.update { it.copy(working = false) }
            }
        }
    }

    private companion object {
        const val TAG = "Item"
        const val MAX_NOTE = 5000
        const val MAX_POLLS = 40
        const val POLL_MS = 3000L
        val IN_FLIGHT = setOf(ItemStatus.QUEUED, ItemStatus.FETCHING, ItemStatus.PROCESSING)
    }
}
