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

data class DigestState(
    val digest: Digest? = null,
    val empty: Boolean = false,
    val loading: Boolean = false,
    val failed: Boolean = false,
    val reminded: Set<String> = emptySet(),
    val remindFailed: Boolean = false,
) {
    val items get() = digest?.items.orEmpty().take(DIGEST_SIZE)
}

private const val DIGEST_SIZE = 5
private const val REMIND_DAYS = 7

class DigestViewModel(private val linkId: String?, private val api: ResurfaceApi) : ViewModel() {
    private val _state = MutableStateFlow(DigestState())
    val state: StateFlow<DigestState> = _state.asStateFlow()
    private var opened = false
    private val pending = mutableSetOf<String>()

    fun load() {
        _state.update { it.copy(loading = true) }
        viewModelScope.launch {
            try {
                val digest = api.getLatestDigest()
                _state.update { it.copy(digest = digest, empty = digest == null, failed = false) }
                if (digest != null) markOpened(digest.id)
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                Logger.w(error, tag = TAG) { "digest load failed" }
                _state.update { it.copy(failed = true, empty = false) }
            } finally {
                _state.update { it.copy(loading = false) }
            }
        }
    }

    fun remind(itemId: String) {
        if (itemId in pending) return
        pending += itemId
        _state.update { it.copy(remindFailed = false) }
        viewModelScope.launch {
            try {
                api.createReminder(itemId, days = REMIND_DAYS)
                _state.update { it.copy(reminded = it.reminded + itemId) }
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                Logger.w(error, tag = TAG) { "digest remind failed" }
                _state.update { it.copy(remindFailed = true) }
            } finally {
                pending -= itemId
            }
        }
    }

    fun remindFailureShown() = _state.update { it.copy(remindFailed = false) }

    private suspend fun markOpened(latestId: String) {
        if (opened) return
        opened = true
        try {
            api.markDigestOpened(linkId ?: latestId)
        } catch (cancelled: CancellationException) {
            throw cancelled
        } catch (error: Exception) {
            Logger.w(error, tag = TAG) { "digest opened not recorded" }
        }
    }

    private companion object {
        const val TAG = "Digest"
    }
}
