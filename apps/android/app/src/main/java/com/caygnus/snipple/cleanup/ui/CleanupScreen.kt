package com.caygnus.snipple.cleanup.ui

import android.os.Build
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.SnackbarDuration
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.SnackbarResult
import androidx.compose.material3.SwipeToDismissBox
import androidx.compose.material3.SwipeToDismissBoxValue
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberSwipeToDismissBoxState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.CustomAccessibilityAction
import androidx.compose.ui.semantics.customActions
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.R
import com.caygnus.snipple.cleanup.CleanupAction
import com.caygnus.snipple.cleanup.CleanupState
import com.caygnus.snipple.cleanup.CleanupViewModel
import com.caygnus.snipple.collection.CollectionsViewModel
import com.caygnus.snipple.collection.ui.AddToCollectionSheet
import com.caygnus.snipple.collection.ui.FailureToast
import com.caygnus.snipple.item.ItemCard
import com.caygnus.snipple.item.Thumb
import com.caygnus.snipple.item.ui.Thumbnail
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.ui.LoadFailed
import com.caygnus.snipple.ui.LoadingDots
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import kotlinx.coroutines.withTimeoutOrNull
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale

private const val UNDO_WINDOW_MS = 5_000L

private val SavedDate: DateTimeFormatter = DateTimeFormatter.ofPattern("d MMMM yyyy", Locale.ENGLISH)

@Composable
fun CleanupScreen(viewModel: CleanupViewModel, folders: CollectionsViewModel, platforms: List<PlatformInfo>, onBack: () -> Unit) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val folderState by folders.state.collectAsStateWithLifecycle()
    val snackbars = remember { SnackbarHostState() }
    var picking by remember { mutableStateOf(false) }
    FailureToast(folderState)
    val undo = stringResource(R.string.cleanup_undo)
    val message = state.lastAction?.let { action ->
        when (action) {
            is CleanupAction.Archived -> stringResource(R.string.cleanup_archived)
            is CleanupAction.Kept -> stringResource(R.string.cleanup_kept)
            is CleanupAction.Reminded -> stringResource(R.string.cleanup_reminded)
            is CleanupAction.Moved -> stringResource(R.string.cleanup_moved, folderState.collections.firstOrNull { it.id == action.collectionId }?.name.orEmpty())
        }
    }
    LaunchedEffect(state.lastAction) {
        if (message == null) return@LaunchedEffect
        val result = withTimeoutOrNull(UNDO_WINDOW_MS) { snackbars.showSnackbar(message, undo, duration = SnackbarDuration.Indefinite) }
        if (result == SnackbarResult.ActionPerformed) viewModel.undo()
    }
    val failed = stringResource(R.string.cleanup_failed)
    LaunchedEffect(state.failed, state.current) { if (state.failed && state.current != null) snackbars.showSnackbar(failed) }
    Box(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        CleanupContent(
            state, platforms,
            onBack = onBack,
            onArchive = viewModel::archive,
            onKeep = viewModel::keep,
            onRemind = viewModel::remind,
            onMove = { folders.load(); picking = true },
            onUndo = viewModel::undo,
            onRetry = viewModel::retry,
        )
        SnackbarHost(snackbars, Modifier.align(Alignment.BottomCenter))
    }
    if (picking) {
        val file = { folderId: String -> picking = false; viewModel.move(folderId) }
        AddToCollectionSheet(
            state = folderState,
            onPick = file,
            onCreate = { name -> folders.create(name) { made -> file(made.id) } },
            onDismiss = { picking = false },
        )
    }
}

@Composable
private fun CleanupContent(
    state: CleanupState,
    platforms: List<PlatformInfo>,
    onBack: () -> Unit,
    onArchive: () -> Unit,
    onKeep: () -> Unit,
    onRemind: () -> Unit,
    onMove: () -> Unit,
    onUndo: () -> Unit,
    onRetry: () -> Unit,
) {
    val colors = SnippleTheme.colors
    Column(Modifier.fillMaxSize()) {
        Row(Modifier.padding(horizontal = 8.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            IconButton(onClick = onBack) {
                Icon(painterResource(R.drawable.ic_back), contentDescription = stringResource(R.string.item_back), tint = colors.textPrimary)
            }
            Column {
                Text(stringResource(R.string.cleanup_title), style = SnippleTypography.heading, color = colors.textPrimary)
                Text(stringResource(R.string.cleanup_progress, state.reviewed, state.archived), style = SnippleTypography.caption, color = colors.textSecondary)
            }
        }
        Column(Modifier.weight(1f).fillMaxWidth().verticalScroll(rememberScrollState()).padding(horizontal = 24.dp), verticalArrangement = Arrangement.Center) {
            val card = state.current
            when {
                card != null -> {
                    key(card.id) { SwipeCard(card, platforms, onArchive, onKeep) }
                    Row(Modifier.padding(top = 16.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        SecondaryButton(stringResource(R.string.cleanup_remind), onRemind, Modifier.weight(1f), enabled = !state.loading)
                        SecondaryButton(stringResource(R.string.cleanup_move), onMove, Modifier.weight(1f), enabled = !state.loading)
                    }
                }
                state.done -> Text(
                    stringResource(R.string.cleanup_done),
                    style = SnippleTypography.heading,
                    color = colors.textPrimary,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.fillMaxWidth(),
                )
                state.failed -> LoadFailed(stringResource(R.string.cleanup_load_failed), onRetry, Modifier.fillMaxWidth(), retrying = state.loading)
                else -> Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) { LoadingDots() }
            }
            if (state.canUndo) {
                TextButton(onClick = onUndo, enabled = !state.loading, modifier = Modifier.align(Alignment.CenterHorizontally)) {
                    Text(stringResource(R.string.cleanup_undo), color = colors.textPrimary)
                }
            }
        }
    }
}

@Composable
private fun SwipeCard(card: ItemCard, platforms: List<PlatformInfo>, onArchive: () -> Unit, onKeep: () -> Unit) {
    val colors = SnippleTheme.colors
    val shape = RoundedCornerShape(16.dp)
    val archive = stringResource(R.string.cleanup_archive)
    val keep = stringResource(R.string.cleanup_keep)
    val dismiss = rememberSwipeToDismissBoxState(
        confirmValueChange = { value ->
            when (value) {
                SwipeToDismissBoxValue.EndToStart -> onArchive()
                SwipeToDismissBoxValue.StartToEnd -> onKeep()
                SwipeToDismissBoxValue.Settled -> Unit
            }
            value != SwipeToDismissBoxValue.Settled
        },
    )
    SwipeToDismissBox(
        state = dismiss,
        backgroundContent = {
            val toArchive = dismiss.dismissDirection == SwipeToDismissBoxValue.EndToStart
            Box(Modifier.fillMaxSize().background(colors.line, shape).padding(24.dp), contentAlignment = if (toArchive) Alignment.CenterEnd else Alignment.CenterStart) {
                Text(if (toArchive) archive else keep, style = SnippleTypography.label, color = colors.textPrimary)
            }
        },
        modifier = Modifier.semantics { customActions = listOf(CustomAccessibilityAction(archive) { onArchive(); true }, CustomAccessibilityAction(keep) { onKeep(); true }) },
    ) {
        val platform = platforms.firstOrNull { it.slug == card.platform }?.name ?: card.platform
        val saved = SavedDate.format(card.savedAt.atZone(ZoneId.systemDefault()))
        Column(
            Modifier.fillMaxWidth().background(colors.surfaceRaised, shape).border(1.dp, colors.line, shape).padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Thumbnail(Thumb.of(card, revealed = false, sdkInt = Build.VERSION.SDK_INT), Modifier.fillMaxWidth().height(160.dp))
            Text(card.title ?: card.url, style = SnippleTypography.heading, color = colors.textPrimary, maxLines = 3)
            card.summary?.let { Text(it, style = SnippleTypography.body, color = colors.textPrimary, maxLines = 6) }
            Text(
                listOf(platform, stringResource(R.string.cleanup_saved, saved)).joinToString(" · "),
                style = SnippleTypography.caption,
                color = colors.textSecondary,
            )
        }
    }
}
