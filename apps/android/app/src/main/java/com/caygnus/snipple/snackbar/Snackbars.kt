package com.caygnus.snipple.snackbar

import androidx.annotation.StringRes
import androidx.compose.runtime.Immutable
import kotlinx.coroutines.channels.BufferOverflow
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.receiveAsFlow

enum class SnackbarKind { Info, Success, Warning, Error }

@Immutable
data class SnackbarAction(@StringRes val label: Int, val run: suspend () -> Unit)

@Immutable
data class SnackbarMessage(
    val kind: SnackbarKind,
    @StringRes val message: Int,
    val args: List<String> = emptyList(),
    val action: SnackbarAction? = null,
)

object Snackbars {
    private const val PENDING_MAX = 8

    private val pending = Channel<SnackbarMessage>(PENDING_MAX, BufferOverflow.DROP_OLDEST)

    val shown: Flow<SnackbarMessage> = pending.receiveAsFlow()

    fun show(kind: SnackbarKind, @StringRes message: Int, vararg args: String) {
        pending.trySend(SnackbarMessage(kind, message, args.toList()))
    }

    fun show(kind: SnackbarKind, @StringRes message: Int, action: SnackbarAction) {
        pending.trySend(SnackbarMessage(kind, message, action = action))
    }

    fun clear() {
        while (pending.tryReceive().isSuccess) {}
    }
}
