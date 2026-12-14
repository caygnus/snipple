package com.caygnus.snipple.share

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.log.Logger
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import java.time.Clock

class ShareViewModel(private val saver: ShareSaver, private val clock: Clock = Clock.systemDefaultZone()) : ViewModel() {
    private val _state = MutableStateFlow<ShareState>(ShareState.Saving)
    val state: StateFlow<ShareState> = _state.asStateFlow()

    private var share: SharedText? = null

    fun share(text: String?) {
        share = SharedText.parse(text)
        retry()
    }

    fun retry() {
        val shared = share ?: run {
            _state.value = ShareState.NoLink
            return
        }
        _state.value = ShareState.Saving
        viewModelScope.launch { _state.value = saver.save(shared) }
    }

    suspend fun chip(chip: WhyChip) {
        try {
            saver.addWhy(_state.value, chip, if (chip.remind) comingSaturday(clock) else null)
        } catch (cancelled: CancellationException) {
            throw cancelled
        } catch (failed: Exception) {
            Logger.w(failed, tag = "ShareChip") { "note not saved" }
        }
    }
}
