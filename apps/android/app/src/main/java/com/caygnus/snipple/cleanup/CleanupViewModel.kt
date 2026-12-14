package com.caygnus.snipple.cleanup

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.api.ApiError
import com.caygnus.snipple.collection.CollectionsApi
import com.caygnus.snipple.item.BulkRequest
import com.caygnus.snipple.item.Filters
import com.caygnus.snipple.item.ItemCard
import com.caygnus.snipple.item.ItemsApi
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.resurface.ResurfaceApi
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

sealed interface CleanupAction {
    val item: ItemCard

    data class Archived(override val item: ItemCard) : CleanupAction
    data class Kept(override val item: ItemCard) : CleanupAction
    data class Reminded(override val item: ItemCard, val reminderIds: List<String>) : CleanupAction
    data class Moved(override val item: ItemCard, val collectionId: String) : CleanupAction
}

data class CleanupState(
    val current: ItemCard? = null,
    val reviewed: Int = 0,
    val archived: Int = 0,
    val canUndo: Boolean = false,
    val lastAction: CleanupAction? = null,
    val done: Boolean = false,
    val loading: Boolean = false,
    val failed: Boolean = false,
)

class CleanupViewModel(
    private val items: ItemsApi,
    private val collections: CollectionsApi,
    private val resurface: ResurfaceApi,
    private val preferences: DataStore<Preferences>,
) : ViewModel() {
    private val _state = MutableStateFlow(CleanupState(loading = true))
    val state: StateFlow<CleanupState> = _state.asStateFlow()

    private class Queued(val card: ItemCard, val cursor: String?)

    private class Undoable(val action: CleanupAction, val cursor: String?)

    private val queue = ArrayDeque<Queued>()
    private val history = ArrayDeque<Undoable>()
    private var nextCursor: String? = null
    private var started = false

    init {
        start()
    }

    fun archive() = act { card ->
        items.bulk(BulkRequest(listOf(card.id), ARCHIVE))
        CleanupAction.Archived(card)
    }

    fun keep() = act { card -> CleanupAction.Kept(card) }

    fun remind() = act { card ->
        val result = items.bulk(BulkRequest(listOf(card.id), REMIND, days = REMIND_DAYS))
        CleanupAction.Reminded(card, result.reminderIds)
    }

    fun move(collectionId: String) = act { card ->
        items.bulk(BulkRequest(listOf(card.id), MOVE, collectionId = collectionId))
        CleanupAction.Moved(card, collectionId)
    }

    fun undo() {
        val last = history.lastOrNull() ?: return
        if (_state.value.loading) return
        work {
            val action = last.action
            when (action) {
                is CleanupAction.Archived -> items.bulk(BulkRequest(listOf(action.item.id), RESTORE))
                is CleanupAction.Moved -> collections.removeItem(action.collectionId, action.item.id)
                is CleanupAction.Reminded -> action.reminderIds.forEach { resurface.deleteReminder(it) }
                is CleanupAction.Kept -> Unit
            }
            history.removeLast()
            queue.addFirst(Queued(action.item, last.cursor))
            savePosition(last.cursor)
            _state.update {
                it.copy(
                    current = action.item,
                    reviewed = it.reviewed - 1,
                    archived = it.archived - if (action is CleanupAction.Archived) 1 else 0,
                    canUndo = history.isNotEmpty(),
                    lastAction = null,
                    done = false,
                )
            }
        }
    }

    fun retry() {
        if (started) work { advance() } else start()
    }

    private fun start() = work {
        val saved = preferences.data.first()
        val cursor = saved[PAGE_CURSOR]
        try {
            fill(cursor, saved[LAST_ID])
        } catch (stale: ApiError) {
            if (cursor == null || stale.status !in CLIENT_ERRORS) throw stale
            clearPosition()
            fill(null, null)
        }
        started = true
        advance()
    }

    private fun act(run: suspend (ItemCard) -> CleanupAction) {
        val card = _state.value.current ?: return
        if (_state.value.loading) return
        work {
            val action = run(card)
            val head = queue.removeFirst()
            history.addLast(Undoable(action, head.cursor))
            if (history.size > UNDO_LIMIT) history.removeFirst()
            _state.update {
                it.copy(
                    current = queue.firstOrNull()?.card,
                    reviewed = it.reviewed + 1,
                    archived = it.archived + if (action is CleanupAction.Archived) 1 else 0,
                    canUndo = true,
                    lastAction = action,
                )
            }
            advance()
        }
    }

    private suspend fun advance() {
        if (queue.isEmpty()) nextCursor?.let { fill(it, null) }
        val head = queue.firstOrNull()
        if (head == null) clearPosition() else savePosition(head.cursor)
        _state.update { it.copy(current = head?.card, done = head == null, canUndo = history.isNotEmpty()) }
    }

    private suspend fun fill(first: String?, after: String?) {
        var cursor = first
        var lastId = after
        do {
            val page = items.list(Filters(opened = false, oldestFirst = true), cursor, PAGE_SIZE)
            var cards = page.items.filter { it.openedAt == null }
            lastId?.let { id -> cards = cards.drop(cards.indexOfFirst { it.id == id } + 1) }
            lastId = null
            queue.addAll(cards.map { Queued(it, cursor) })
            nextCursor = page.nextCursor
            cursor = page.nextCursor
        } while (queue.isEmpty() && cursor != null)
    }

    private suspend fun savePosition(cursor: String?) {
        val lastId = history.lastOrNull()?.action?.item?.id
        preferences.edit {
            if (cursor == null) it.remove(PAGE_CURSOR) else it[PAGE_CURSOR] = cursor
            if (lastId == null) it.remove(LAST_ID) else it[LAST_ID] = lastId
        }
    }

    private suspend fun clearPosition() {
        preferences.edit {
            it.remove(PAGE_CURSOR)
            it.remove(LAST_ID)
        }
    }

    private fun work(block: suspend () -> Unit) {
        _state.update { it.copy(loading = true, failed = false) }
        viewModelScope.launch {
            try {
                block()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "clean-up step failed" }
                _state.update { it.copy(failed = true) }
            } finally {
                _state.update { it.copy(loading = false) }
            }
        }
    }

    private companion object {
        const val TAG = "Cleanup"
        const val ARCHIVE = "archive"
        const val RESTORE = "restore"
        const val REMIND = "remind"
        const val MOVE = "move"
        const val REMIND_DAYS = 7
        const val UNDO_LIMIT = 20
        const val PAGE_SIZE = 30
        val CLIENT_ERRORS = 400..499
        val PAGE_CURSOR = stringPreferencesKey("cleanup_page_cursor")
        val LAST_ID = stringPreferencesKey("cleanup_last_id")
    }
}
