package com.caygnus.snipple.collection

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.analytics.Analytics
import com.caygnus.snipple.analytics.AnalyticsEvent
import com.caygnus.snipple.api.ApiError
import com.caygnus.snipple.log.Logger
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class CollectionsState(
    val collections: List<Collection> = emptyList(),
    val loading: Boolean = false,
    val nameTaken: Boolean = false,
    val confirmPublish: String? = null,
    val failed: Boolean = false,
)

class CollectionsViewModel(private val api: CollectionsApi) : ViewModel() {
    private val _state = MutableStateFlow(CollectionsState())
    val state: StateFlow<CollectionsState> = _state.asStateFlow()

    fun load() = act { _state.update { it.copy(collections = api.list()) } }

    fun create(name: String, onCreated: (Collection) -> Unit = {}) = act {
        val made = api.create(name)
        _state.update { it.copy(collections = it.collections + made) }
        onCreated(made)
    }

    fun rename(id: String, name: String) = act {
        val renamed = api.rename(id, name)
        replace(renamed)
    }

    fun delete(id: String) = act {
        api.delete(id)
        _state.update { it.copy(collections = it.collections.filterNot { folder -> folder.id == id }) }
    }

    fun addItems(id: String, itemIds: List<String>, onDone: () -> Unit = {}) = act {
        api.addItems(id, itemIds)
        onDone()
    }

    fun removeItem(id: String, itemId: String, onDone: () -> Unit = {}) = act {
        api.removeItem(id, itemId)
        onDone()
    }

    fun publish(id: String) = _state.update { it.copy(confirmPublish = id) }

    fun cancelPublish() = _state.update { it.copy(confirmPublish = null) }

    fun confirmPublish() {
        val id = _state.value.confirmPublish ?: return
        cancelPublish()
        act {
            replace(api.publish(id))
            Analytics.track(AnalyticsEvent.COLLECTION_PUBLISHED)
        }
    }

    fun unpublish(id: String) = act { replace(api.unpublish(id)) }

    fun clearNameTaken() = _state.update { it.copy(nameTaken = false) }

    private fun replace(folder: Collection) =
        _state.update { it.copy(collections = it.collections.map { current -> if (current.id == folder.id) folder else current }) }

    private fun act(block: suspend () -> Unit) {
        _state.update { it.copy(loading = true, failed = false, nameTaken = false) }
        viewModelScope.launch {
            try {
                block()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (conflict: ApiError) {
                if (conflict.status == NAME_TAKEN) {
                    _state.update { it.copy(nameTaken = true) }
                } else {
                    failed(conflict)
                }
            } catch (error: Exception) {
                failed(error)
            } finally {
                _state.update { it.copy(loading = false) }
            }
        }
    }

    private fun failed(error: Exception) {
        Logger.w(error, tag = TAG) { "folder action failed" }
        _state.update { it.copy(failed = true) }
    }

    private companion object {
        const val TAG = "Folders"
        const val NAME_TAKEN = 409
    }
}
