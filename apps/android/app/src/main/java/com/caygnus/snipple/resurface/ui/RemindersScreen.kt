package com.caygnus.snipple.resurface.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.R
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.resurface.RemindersViewModel
import com.caygnus.snipple.snackbar.SnackbarKind
import com.caygnus.snipple.snackbar.Snackbars
import com.caygnus.snipple.ui.LoadFailed
import com.caygnus.snipple.ui.LoadingDots
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
fun RemindersScreen(viewModel: RemindersViewModel, platforms: List<PlatformInfo>, onBack: () -> Unit, onOpen: (String) -> Unit) {
    val colors = SnippleTheme.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    var deleting by rememberSaveable { mutableStateOf<String?>(null) }
    LaunchedEffect(viewModel) { viewModel.load() }
    LaunchedEffect(state.failed) { if (state.failed && state.reminders.isNotEmpty()) Snackbars.show(SnackbarKind.Error, R.string.library_failed) }
    LaunchedEffect(state.deleted) {
        if (state.deleted) {
            Snackbars.show(SnackbarKind.Success, R.string.reminders_deleted)
            viewModel.deletedShown()
        }
    }
    Column(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        IconButton(onClick = onBack, modifier = Modifier.padding(start = 8.dp, top = 4.dp)) {
            Icon(painterResource(R.drawable.ic_back), contentDescription = stringResource(R.string.item_back), tint = colors.textPrimary)
        }
        Text(
            stringResource(R.string.reminders_title),
            style = SnippleTypography.title,
            color = colors.textPrimary,
            modifier = Modifier.padding(horizontal = 24.dp).padding(bottom = 8.dp),
        )
        Box(Modifier.weight(1f).fillMaxWidth()) {
            when {
                state.reminders.isEmpty() && state.failed -> LoadFailed(stringResource(R.string.reminders_load_failed), viewModel::load, Modifier.align(Alignment.Center), retrying = state.loading)
                state.reminders.isEmpty() && state.loading -> LoadingDots(Modifier.align(Alignment.Center))
                state.reminders.isEmpty() -> Column(
                    Modifier.align(Alignment.Center).padding(32.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.spacedBy(4.dp),
                ) {
                    Text(stringResource(R.string.reminders_empty_title), style = SnippleTypography.heading, color = colors.textPrimary, textAlign = TextAlign.Center)
                    Text(stringResource(R.string.reminders_empty_body), style = SnippleTypography.body, color = colors.textSecondary, textAlign = TextAlign.Center)
                }
                else -> LazyColumn(Modifier.fillMaxSize(), contentPadding = PaddingValues(horizontal = 14.dp)) {
                    items(state.reminders, key = { it.id }) { reminder ->
                        ResurfaceCard(
                            card = reminder.item,
                            platforms = platforms,
                            caption = stringResource(R.string.reminders_due, dayMonth(reminder.dueAt)),
                            action = stringResource(R.string.reminders_delete),
                            actionEnabled = !state.loading,
                            onAction = { deleting = reminder.id },
                            onOpen = onOpen,
                        )
                    }
                }
            }
        }
    }
    deleting?.let { id ->
        AlertDialog(
            onDismissRequest = { deleting = null },
            containerColor = colors.surfaceRaised,
            title = { Text(stringResource(R.string.reminders_delete_title), style = SnippleTypography.heading, color = colors.textPrimary) },
            confirmButton = {
                TextButton(onClick = { deleting = null; viewModel.delete(id) }) { Text(stringResource(R.string.reminders_delete), color = colors.textPrimary) }
            },
            dismissButton = { TextButton(onClick = { deleting = null }) { Text(stringResource(R.string.cancel), color = colors.textPrimary) } },
        )
    }
}
