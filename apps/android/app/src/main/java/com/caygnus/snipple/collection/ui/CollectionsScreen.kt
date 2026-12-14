package com.caygnus.snipple.collection.ui

import android.content.res.Configuration
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.R
import com.caygnus.snipple.collection.Collection
import com.caygnus.snipple.collection.CollectionOrigin
import com.caygnus.snipple.collection.CollectionsState
import com.caygnus.snipple.collection.CollectionsViewModel
import com.caygnus.snipple.snackbar.SnackbarKind
import com.caygnus.snipple.snackbar.Snackbars
import com.caygnus.snipple.ui.LoadFailed
import com.caygnus.snipple.ui.LoadingDots
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import java.time.Instant

class CollectionsActions(
    val onBack: () -> Unit = {},
    val onOpen: (String) -> Unit = {},
    val onCreate: (String) -> Unit = {},
    val onRename: (String, String) -> Unit = { _, _ -> },
    val onDelete: (String) -> Unit = {},
    val onPublish: (String) -> Unit = {},
    val onUnpublish: (String) -> Unit = {},
    val onConfirmPublish: () -> Unit = {},
    val onCancelPublish: () -> Unit = {},
    val onNameEdited: () -> Unit = {},
    val onRetry: () -> Unit = {},
)

@Composable
fun CollectionsScreen(viewModel: CollectionsViewModel, onBack: () -> Unit, onOpen: (String) -> Unit) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    LaunchedEffect(viewModel) { viewModel.load() }
    FailureToast(state)
    val actions = remember(viewModel, onBack, onOpen) {
        CollectionsActions(
            onBack, onOpen, viewModel::create, viewModel::rename, viewModel::delete, viewModel::publish, viewModel::unpublish,
            viewModel::confirmPublish, viewModel::cancelPublish, viewModel::clearNameTaken, viewModel::load,
        )
    }
    CollectionsContent(state, actions)
}

@Composable
internal fun FailureToast(state: CollectionsState) {
    LaunchedEffect(state.failed) { if (state.failed && state.collections.isNotEmpty()) Snackbars.show(SnackbarKind.Error, R.string.folders_failed) }
}

@Composable
private fun CollectionsContent(state: CollectionsState, actions: CollectionsActions) {
    val colors = SnippleTheme.colors
    var creating by rememberSaveable { mutableStateOf(false) }
    var renaming by rememberSaveable { mutableStateOf<String?>(null) }
    var deleting by rememberSaveable { mutableStateOf<String?>(null) }
    Column(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        Row(Modifier.padding(start = 8.dp, end = 16.dp, top = 4.dp), verticalAlignment = Alignment.CenterVertically) {
            IconButton(onClick = actions.onBack) {
                Icon(painterResource(R.drawable.ic_back), contentDescription = stringResource(R.string.item_back), tint = colors.textPrimary)
            }
        }
        Row(Modifier.fillMaxWidth().padding(start = 24.dp, end = 16.dp, bottom = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            Text(stringResource(R.string.folders_title), style = SnippleTypography.title, color = colors.textPrimary, modifier = Modifier.weight(1f))
            TextButton(onClick = { actions.onNameEdited(); creating = true }) { Text(stringResource(R.string.folders_new), color = colors.textPrimary) }
        }
        Box(Modifier.weight(1f).fillMaxWidth()) {
            when {
                state.collections.isEmpty() && state.loading -> LoadingDots(Modifier.align(Alignment.Center))
                state.collections.isEmpty() && state.failed -> LoadFailed(stringResource(R.string.folders_load_failed), actions.onRetry, Modifier.align(Alignment.Center))
                state.collections.isEmpty() -> Column(Modifier.align(Alignment.Center).padding(32.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(stringResource(R.string.folders_empty_title), style = SnippleTypography.heading, color = colors.textPrimary)
                    Text(stringResource(R.string.folders_empty_body), style = SnippleTypography.body, color = colors.textSecondary, textAlign = TextAlign.Center)
                }
                else -> LazyColumn(Modifier.fillMaxSize()) {
                    items(state.collections, key = { it.id }) { folder ->
                        FolderRow(
                            folder,
                            onOpen = { actions.onOpen(folder.id) },
                            onRename = { actions.onNameEdited(); renaming = folder.id },
                            onTogglePublic = { if (folder.publicUrl == null) actions.onPublish(folder.id) else actions.onUnpublish(folder.id) },
                            onDelete = { deleting = folder.id },
                        )
                        HorizontalDivider(color = colors.line, modifier = Modifier.padding(horizontal = 24.dp))
                    }
                }
            }
        }
    }
    if (creating) {
        NameDialog(R.string.folders_new, R.string.folders_create, "", state, actions.onNameEdited, onDismiss = { creating = false }, onSubmit = actions.onCreate)
    }
    state.collections.firstOrNull { it.id == renaming }?.let { folder ->
        NameDialog(
            R.string.folders_rename, R.string.folders_rename_save, folder.name, state, actions.onNameEdited,
            onDismiss = { renaming = null }, onSubmit = { actions.onRename(folder.id, it) },
        )
    }
    state.collections.firstOrNull { it.id == deleting }?.let { folder ->
        AlertDialog(
            onDismissRequest = { deleting = null },
            containerColor = colors.surfaceRaised,
            title = { Text(stringResource(R.string.folders_delete_title, folder.name), style = SnippleTypography.heading, color = colors.textPrimary) },
            text = { Text(stringResource(R.string.folders_delete_body), style = SnippleTypography.body, color = colors.textSecondary) },
            confirmButton = { TextButton(onClick = { deleting = null; actions.onDelete(folder.id) }) { Text(stringResource(R.string.folders_delete), color = colors.danger) } },
            dismissButton = { TextButton(onClick = { deleting = null }) { Text(stringResource(R.string.cancel), color = colors.textPrimary) } },
        )
    }
    if (state.confirmPublish != null) PublishDialog(onPublish = actions.onConfirmPublish, onCancel = actions.onCancelPublish)
}

@Composable
private fun NameDialog(
    title: Int,
    confirm: Int,
    initial: String,
    state: CollectionsState,
    onEdited: () -> Unit,
    onDismiss: () -> Unit,
    onSubmit: (String) -> Unit,
) {
    val colors = SnippleTheme.colors
    var name by rememberSaveable { mutableStateOf(initial) }
    var submitted by rememberSaveable { mutableStateOf(false) }
    val taken = state.nameTaken
    LaunchedEffect(submitted, state.loading, taken, state.failed) {
        if (!submitted || state.loading) return@LaunchedEffect
        if (taken || state.failed) submitted = false else onDismiss()
    }
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = colors.surfaceRaised,
        title = { Text(stringResource(title), style = SnippleTypography.heading, color = colors.textPrimary) },
        text = {
            OutlinedTextField(
                value = name,
                onValueChange = { name = it; onEdited() },
                label = { Text(stringResource(R.string.folders_name_label)) },
                singleLine = true,
                isError = taken,
                supportingText = if (taken) ({ Text(stringResource(R.string.folders_name_taken)) }) else null,
                shape = RoundedCornerShape(12.dp),
            )
        },
        confirmButton = { TextButton(onClick = { submitted = true; onSubmit(name.trim()) }, enabled = name.isNotBlank() && !state.loading) { Text(stringResource(confirm), color = colors.textPrimary) } },
        dismissButton = { TextButton(onClick = onDismiss) { Text(stringResource(R.string.cancel), color = colors.textPrimary) } },
    )
}

@Composable
private fun FolderRow(folder: Collection, onOpen: () -> Unit, onRename: () -> Unit, onTogglePublic: () -> Unit, onDelete: () -> Unit) {
    val colors = SnippleTheme.colors
    var menu by remember { mutableStateOf(false) }
    Row(Modifier.fillMaxWidth().clickable(onClick = onOpen).padding(start = 24.dp, end = 8.dp, top = 8.dp, bottom = 8.dp), verticalAlignment = Alignment.CenterVertically) {
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(folder.name, style = SnippleTypography.body, color = colors.textPrimary)
            val labels = listOfNotNull(
                stringResource(R.string.folders_count, folder.itemCount),
                stringResource(R.string.folders_auto).takeIf { folder.origin == CollectionOrigin.AUTO },
                stringResource(R.string.folders_public).takeIf { folder.publicUrl != null },
            )
            Text(labels.joinToString(" · "), style = SnippleTypography.caption, color = colors.textSecondary)
        }
        Box {
            IconButton(onClick = { menu = true }) {
                Icon(painterResource(R.drawable.ic_more), contentDescription = stringResource(R.string.folders_more), tint = colors.textPrimary)
            }
            DropdownMenu(expanded = menu, onDismissRequest = { menu = false }, containerColor = colors.surfaceRaised) {
                DropdownMenuItem(text = { Text(stringResource(R.string.folders_rename), color = colors.textPrimary) }, onClick = { menu = false; onRename() })
                DropdownMenuItem(
                    text = { Text(stringResource(if (folder.publicUrl == null) R.string.folders_publish else R.string.folders_unpublish), color = colors.textPrimary) },
                    onClick = { menu = false; onTogglePublic() },
                )
                DropdownMenuItem(text = { Text(stringResource(R.string.folders_delete), color = colors.danger) }, onClick = { menu = false; onDelete() })
            }
        }
    }
}

private fun previewFolder(id: String, name: String, count: Int, origin: CollectionOrigin = CollectionOrigin.USER, url: String? = null) =
    Collection(id, name, count, origin, publicUrl = url, createdAt = Instant.parse("2026-12-01T10:00:00Z"))

private val PreviewFolders = listOf(
    previewFolder("fld_1", "Goa list", 12, url = "https://example.com/c/goa-list"),
    previewFolder("fld_2", "Dinner ideas", 4),
    previewFolder("fld_3", "Travel", 9, CollectionOrigin.AUTO),
)

@Preview(name = "Folders", showBackground = true, heightDp = 700)
@Composable
private fun CollectionsPreview() {
    SnippleTheme(dark = false) { CollectionsContent(CollectionsState(PreviewFolders), CollectionsActions()) }
}

@Preview(name = "Folders, dark", showBackground = true, heightDp = 700, uiMode = Configuration.UI_MODE_NIGHT_YES)
@Composable
private fun CollectionsDarkPreview() {
    SnippleTheme(dark = true) { CollectionsContent(CollectionsState(PreviewFolders, confirmPublish = "fld_2"), CollectionsActions()) }
}

@Preview(name = "Folders, empty", showBackground = true)
@Composable
private fun CollectionsEmptyPreview() {
    SnippleTheme(dark = false) { CollectionsContent(CollectionsState(), CollectionsActions()) }
}
