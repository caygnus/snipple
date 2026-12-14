package com.caygnus.snipple.imports

import androidx.annotation.StringRes
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.analytics.Analytics
import com.caygnus.snipple.analytics.AnalyticsEvent
import com.caygnus.snipple.R
import com.caygnus.snipple.api.ApiError
import com.caygnus.snipple.log.Logger
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import okhttp3.RequestBody

data class ImportState(
    val current: Import? = null,
    val past: List<Import> = emptyList(),
    val waiting: Boolean = false,
    val uploading: Boolean = false,
    @StringRes val error: Int? = null,
)

class ImportViewModel(
    private val imports: ImportsApi,
    private val waiting: ImportWaiting,
    private val pause: suspend (Long) -> Unit = { delay(it) },
) : ViewModel() {
    private val _state = MutableStateFlow(ImportState())
    val state: StateFlow<ImportState> = _state.asStateFlow()

    private var polling: Job? = null

    init {
        viewModelScope.launch { waiting.waiting.collect { on -> _state.update { it.copy(waiting = on) } } }
        viewModelScope.launch {
            try {
                val all = imports.list()
                var resumed: Import? = null
                _state.update { s ->
                    val shown = s.current ?: all.firstOrNull { !it.finished }
                    resumed = shown.takeIf { s.current == null }
                    s.copy(current = shown, past = all.filter { it.id != shown?.id })
                }
                resumed?.let(::poll)
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "past imports did not load" }
            }
        }
    }

    fun requested() {
        viewModelScope.launch { waiting.start() }
    }

    fun upload(name: String, size: Long?, body: RequestBody) {
        if (_state.value.uploading) return
        if (size != null && size > MAX_BYTES) {
            _state.update { it.copy(error = R.string.import_error_413) }
            return
        }
        _state.update { it.copy(uploading = true, error = null) }
        viewModelScope.launch {
            try {
                waiting.clear()
                val created = imports.create(name, body)
                Analytics.track(AnalyticsEvent.IMPORT_STARTED)
                _state.update { it.copy(uploading = false, current = created, past = listOfNotNull(it.current) + it.past) }
                poll(created)
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "upload failed" }
                _state.update { it.copy(uploading = false, error = errorOf(failed)) }
            }
        }
    }

    private fun poll(first: Import) {
        polling?.cancel()
        polling = viewModelScope.launch {
            var latest = first
            while (!latest.finished) {
                pause(POLL_MS)
                try {
                    latest = imports.get(latest.id)
                    _state.update { it.copy(current = latest) }
                } catch (cancelled: CancellationException) {
                    throw cancelled
                } catch (failed: Exception) {
                    Logger.w(failed, tag = TAG) { "import progress did not load" }
                }
            }
        }
    }

    @StringRes
    private fun errorOf(failed: Exception): Int = when {
        failed !is ApiError -> R.string.import_error_upload
        failed.status == 413 -> R.string.import_error_413
        failed.status == 415 -> R.string.import_error_unsupported
        failed.code == "unrecognised_export" -> R.string.import_error_unrecognised
        failed.code == "too_many_imports" -> R.string.import_error_too_many
        else -> R.string.import_error_upload
    }

    private companion object {
        const val TAG = "Import"
        const val POLL_MS = 2_000L
        const val MAX_BYTES = 104_857_600L
    }
}
