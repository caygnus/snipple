package com.caygnus.snipple.resurface

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.log.Logger
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class RemindersState(
    val reminders: List<Reminder> = emptyList(),
    val loading: Boolean = false,
    val failed: Boolean = false,
    val deleted: Boolean = false,
)

class RemindersViewModel(private val api: ResurfaceApi) : ViewModel() {
    private val _state = MutableStateFlow(RemindersState())
    val state: StateFlow<RemindersState> = _state.asStateFlow()

    private var active = 0
    private val deletedIds = mutableSetOf<String>()

    fun load() = act(clearFailed = false) {
        val fetched = api.listReminders()
        _state.update { it.copy(reminders = fetched.filterNot { reminder -> reminder.id in deletedIds }, failed = false) }
    }

    fun delete(id: String) = act(clearFailed = true) {
        api.deleteReminder(id)
        deletedIds += id
        _state.update { it.copy(reminders = it.reminders.filterNot { reminder -> reminder.id == id }, deleted = true) }
    }

    fun deletedShown() = _state.update { it.copy(deleted = false) }

    private fun act(clearFailed: Boolean, block: suspend () -> Unit) {
        active++
        _state.update { it.copy(loading = true, failed = it.failed && !clearFailed) }
        viewModelScope.launch {
            try {
                block()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                Logger.w(error, tag = TAG) { "reminder action failed" }
                _state.update { it.copy(failed = true) }
            } finally {
                active--
                _state.update { it.copy(loading = active > 0) }
            }
        }
    }

    private companion object {
        const val TAG = "Reminders"
    }
}
