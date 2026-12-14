package com.caygnus.snipple.settings

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.R
import com.caygnus.snipple.auth.AuthRepository
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.snackbar.SnackbarKind
import com.caygnus.snipple.snackbar.Snackbars
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.serialization.Serializable

@Serializable
data object DeleteAccountRoute

data class AccountState(val deleting: Boolean = false, val deleted: Boolean = false, val failed: Boolean = false)

class AccountViewModel(
    private val me: MeApi,
    private val auth: AuthRepository,
    private val forgetPush: suspend () -> Unit,
) : ViewModel() {
    private val _state = MutableStateFlow(AccountState())
    val state: StateFlow<AccountState> = _state.asStateFlow()

    fun delete() {
        if (_state.value.deleting) return
        _state.value = AccountState(deleting = true)
        viewModelScope.launch {
            try {
                me.delete()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                Logger.w(error, tag = TAG) { "account deletion failed" }
                _state.value = AccountState(failed = true)
                return@launch
            }
            _state.update { it.copy(deleting = false, deleted = true) }
            Snackbars.show(SnackbarKind.Success, R.string.delete_done)
            forgetPush()
            auth.forgetLocally()
        }
    }

    private companion object {
        const val TAG = "Account"
    }
}
