package com.caygnus.snipple.cleanup

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.longPreferencesKey
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.item.Filters
import com.caygnus.snipple.item.ItemsApi
import com.caygnus.snipple.log.Logger
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import java.time.Instant
import java.time.temporal.ChronoUnit

class CleanupOffer(
    private val items: ItemsApi,
    private val preferences: DataStore<Preferences>,
    private val now: () -> Instant = Instant::now,
) {
    suspend fun check(): Boolean {
        val at = now()
        val dismissed = preferences.data.first()[DISMISSED_AT]
        if (dismissed != null && Instant.ofEpochMilli(dismissed).plus(HIDE_DAYS, ChronoUnit.DAYS) > at) return false
        return items.list(Filters(to = at.minus(OLD_DAYS, ChronoUnit.DAYS), opened = false), null, limit = THRESHOLD + 1).items.size == THRESHOLD + 1
    }

    suspend fun dismiss() {
        preferences.edit { it[DISMISSED_AT] = now().toEpochMilli() }
    }

    private companion object {
        const val THRESHOLD = 50
        const val OLD_DAYS = 90L
        const val HIDE_DAYS = 30L
        val DISMISSED_AT = longPreferencesKey("cleanup_offer_dismissed_at")
    }
}

class CleanupOfferViewModel(private val offer: CleanupOffer) : ViewModel() {
    private val _show = MutableStateFlow(false)
    val show: StateFlow<Boolean> = _show.asStateFlow()

    init {
        viewModelScope.launch {
            try {
                _show.value = offer.check()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = "CleanupOffer") { "could not check for old saves" }
            }
        }
    }

    fun dismiss() {
        _show.value = false
        viewModelScope.launch { offer.dismiss() }
    }
}
