package com.caygnus.snipple.share

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class ShareViewModel(private val saver: ShareSaver) : ViewModel() {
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
}
