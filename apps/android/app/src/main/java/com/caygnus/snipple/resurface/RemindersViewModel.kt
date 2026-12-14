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
)

class RemindersViewModel(private val api: ResurfaceApi) : ViewModel() {
    private val _state = MutableStateFlow(RemindersState())
    val state: StateFlow<RemindersState> = _state.asStateFlow()

    fun load() = act { _state.update { it.copy(reminders = api.listReminders()) } }

    fun delete(id: String) = act {
        api.deleteReminder(id)
        _state.update { it.copy(reminders = it.reminders.filterNot { reminder -> reminder.id == id }) }
    }

    private fun act(block: suspend () -> Unit) {
        _state.update { it.copy(loading = true, failed = false) }
        viewModelScope.launch {
            try {
                block()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                Logger.w(error, tag = TAG) { "reminder action failed" }
                _state.update { it.copy(failed = true) }
            } finally {
                _state.update { it.copy(loading = false) }
            }
        }
    }

    private companion object {
        const val TAG = "Reminders"
    }
}
