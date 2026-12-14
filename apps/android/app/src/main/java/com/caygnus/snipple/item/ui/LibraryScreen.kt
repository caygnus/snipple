package com.caygnus.snipple.item.ui

import android.content.res.Configuration
import android.os.Build
import androidx.activity.compose.BackHandler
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
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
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
import com.caygnus.snipple.collection.CollectionsViewModel
import com.caygnus.snipple.collection.ui.AddToCollectionSheet
import com.caygnus.snipple.collection.ui.FailureToast
import com.caygnus.snipple.item.Author
import com.caygnus.snipple.item.Depth
import com.caygnus.snipple.item.Filters
import com.caygnus.snipple.item.ItemCard
import com.caygnus.snipple.item.ItemStatus
import com.caygnus.snipple.item.LibraryMessage
import com.caygnus.snipple.item.LibraryState
import com.caygnus.snipple.item.LibraryViewModel
import com.caygnus.snipple.item.Thumb
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.snackbar.SnackbarKind
import com.caygnus.snipple.snackbar.Snackbars
import com.caygnus.snipple.ui.LoadFailed
import com.caygnus.snipple.ui.LoadingDots
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import java.time.Instant

class LibraryActions(
    val onOpen: (String) -> Unit = {},
    val onToggleSelected: (String) -> Unit = {},
    val onToggleRevealed: (String) -> Unit = {},
    val onClearSelection: () -> Unit = {},
    val onTranscribe: () -> Unit = {},
    val onDelete: () -> Unit = {},
    val onMove: ((List<String>) -> Unit)? = null,
    val onFolders: () -> Unit = {},
    val onCleanup: () -> Unit = {},
    val onFilters: (Filters) -> Unit = {},
    val onLoadMore: () -> Unit = {},
    val onRefresh: () -> Unit = {},
)

@Composable
fun LibraryScreen(
    viewModel: LibraryViewModel,
    platforms: List<PlatformInfo>,
    folders: CollectionsViewModel,
    onOpen: (String) -> Unit,
    onFolders: () -> Unit,
    onCleanup: () -> Unit,
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val folderState by folders.state.collectAsStateWithLifecycle()
    var moving by remember { mutableStateOf<List<String>?>(null) }
    FailureToast(folderState)
    LaunchedEffect(state.message) {
        val message = state.message ?: return@LaunchedEffect
        when (message) {
            is LibraryMessage.Transcribed -> Snackbars.show(SnackbarKind.Success, R.string.library_transcribed, message.queued.toString(), message.skipped.toString())
            is LibraryMessage.Deleted -> Snackbars.show(SnackbarKind.Success, R.string.library_deleted, message.count.toString())
            LibraryMessage.Failed -> Snackbars.show(SnackbarKind.Error, R.string.library_failed)
        }
        viewModel.messageShown()
    }
    val actions = remember(viewModel, folders, onOpen, onFolders, onCleanup) {
        LibraryActions(
            onOpen = onOpen,
            onToggleSelected = viewModel::toggleSelected,
            onToggleRevealed = viewModel::toggleRevealed,
            onClearSelection = viewModel::clearSelection,
            onTranscribe = viewModel::transcribeSelected,
            onDelete = viewModel::deleteSelected,
            onMove = { ids -> folders.load(); moving = ids },
            onFolders = onFolders,
            onCleanup = onCleanup,
            onFilters = viewModel::setFilters,
            onLoadMore = viewModel::loadMore,
            onRefresh = viewModel::refresh,
        )
    }
    LibraryContent(state, platforms, actions)
    moving?.let { ids ->
        val file = { folderId: String -> moving = null; folders.addItems(folderId, ids); viewModel.clearSelection() }
        AddToCollectionSheet(
            state = folderState,
            onPick = file,
            onCreate = { name -> folders.create(name) { made -> file(made.id) } },
            onDismiss = { moving = null },
        )
    }
}

@Composable
private fun LibraryContent(state: LibraryState, platforms: List<PlatformInfo>, actions: LibraryActions) {
    val colors = SnippleTheme.colors
    var sheet by rememberSaveable { mutableStateOf(false) }
    var confirmDelete by rememberSaveable { mutableStateOf(false) }
    val selecting = state.selected.isNotEmpty()
    BackHandler(enabled = selecting, onBack = actions.onClearSelection)
    Column(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        if (selecting) {
            SelectionBar(state, actions, onDelete = { confirmDelete = true })
        } else {
            Row(Modifier.fillMaxWidth().padding(start = 24.dp, end = 16.dp, top = 16.dp, bottom = 8.dp), verticalAlignment = Alignment.CenterVertically) {
                Text(stringResource(R.string.library_title), style = SnippleTypography.title, color = colors.textPrimary, modifier = Modifier.weight(1f))
                TextButton(onClick = actions.onFolders) { Text(stringResource(R.string.folders_title), color = colors.textPrimary) }
                var menu by remember { mutableStateOf(false) }
                Box {
                    IconButton(onClick = { menu = true }) {
                        Icon(painterResource(R.drawable.ic_more), contentDescription = stringResource(R.string.cleanup_more), tint = colors.textPrimary)
                    }
                    DropdownMenu(expanded = menu, onDismissRequest = { menu = false }, containerColor = colors.surfaceRaised) {
                        DropdownMenuItem(
                            text = { Text(stringResource(R.string.cleanup_menu), style = SnippleTypography.body, color = colors.textPrimary) },
                            onClick = { menu = false; actions.onCleanup() },
                        )
                    }
                }
            }
            FilterRow(state.filters, platforms, onOpenSheet = { sheet = true }, onChange = actions.onFilters)
        }
        Box(Modifier.weight(1f).fillMaxWidth()) {
            when {
                state.items.isEmpty() && state.loading -> LoadingDots(Modifier.align(Alignment.Center))
                state.items.isEmpty() && state.loadFailed ->
                    LoadFailed(stringResource(R.string.library_load_failed), actions.onRefresh, Modifier.align(Alignment.Center), retrying = state.loading)
                state.items.isEmpty() -> EmptyLibrary(state.filters, actions.onFilters, Modifier.align(Alignment.Center))
                else -> CardList(state, platforms, actions)
            }
        }
    }
    if (sheet) {
        FilterSheet(
            filters = state.filters,
            platforms = platforms,
            showStatuses = true,
            onApply = { actions.onFilters(it); sheet = false },
            onDismiss = { sheet = false },
        )
    }
    if (confirmDelete) {
        AlertDialog(
            onDismissRequest = { confirmDelete = false },
            containerColor = colors.surfaceRaised,
            title = { Text(stringResource(R.string.library_delete_title, state.selected.size), style = SnippleTypography.heading, color = colors.textPrimary) },
            text = { Text(stringResource(R.string.library_delete_body), style = SnippleTypography.body, color = colors.textSecondary) },
            confirmButton = {
                TextButton(onClick = { confirmDelete = false; actions.onDelete() }) {
                    Text(stringResource(R.string.library_delete), color = colors.danger)
                }
            },
            dismissButton = {
                TextButton(onClick = { confirmDelete = false }) { Text(stringResource(R.string.cancel), color = colors.textPrimary) }
            },
        )
    }
}

@Composable
private fun CardList(state: LibraryState, platforms: List<PlatformInfo>, actions: LibraryActions) {
    val listState = rememberLazyListState()
    val nearEnd by remember(state.items.size) {
        derivedStateOf { (listState.layoutInfo.visibleItemsInfo.lastOrNull()?.index ?: 0) >= state.items.size - LOAD_AHEAD }
    }
    LaunchedEffect(nearEnd, state.items.size, state.nextCursor) { if (nearEnd) actions.onLoadMore() }
    val selecting = state.selected.isNotEmpty()
    LazyColumn(state = listState, modifier = Modifier.fillMaxSize(), contentPadding = androidx.compose.foundation.layout.PaddingValues(horizontal = 14.dp)) {
        items(state.items, key = { it.id }) { card ->
            val revealed = card.id in state.revealed
            val hidden = card.sensitive && !revealed
            ItemCardView(
                card = card,
                platform = platforms.firstOrNull { it.slug == card.platform } ?: PlatformInfo(card.platform, card.platform, ""),
                thumb = Thumb.of(card, revealed, Build.VERSION.SDK_INT),
                selected = card.id in state.selected,
                sensitiveHidden = hidden,
                onClick = {
                    when {
                        selecting -> actions.onToggleSelected(card.id)
                        hidden -> actions.onToggleRevealed(card.id)
                        else -> actions.onOpen(card.id)
                    }
                },
                onLongClick = { actions.onToggleSelected(card.id) },
            )
        }
        if (state.loading) {
            item { Box(Modifier.fillMaxWidth().padding(16.dp), contentAlignment = Alignment.Center) { LoadingDots() } }
        }
    }
}

@Composable
private fun SelectionBar(state: LibraryState, actions: LibraryActions, onDelete: () -> Unit) {
    val colors = SnippleTheme.colors
    Column {
        Row(Modifier.padding(horizontal = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            IconButton(onClick = actions.onClearSelection) {
                Icon(painterResource(R.drawable.ic_close), contentDescription = stringResource(R.string.library_clear_selection), tint = colors.textPrimary)
            }
            Text(stringResource(R.string.library_selected, state.selected.size), style = SnippleTypography.heading, color = colors.textPrimary)
        }
        Row(Modifier.padding(horizontal = 16.dp), horizontalArrangement = Arrangement.spacedBy(4.dp)) {
            TextButton(onClick = actions.onTranscribe, enabled = state.canTranscribe) {
                Text(stringResource(R.string.library_transcribe), color = colors.textPrimary.disabledIf(!state.canTranscribe))
            }
            TextButton(onClick = { actions.onMove?.invoke(state.selected.toList()) }, enabled = actions.onMove != null) {
                Text(stringResource(R.string.library_move), color = colors.textPrimary.disabledIf(actions.onMove == null))
            }
            TextButton(onClick = onDelete, enabled = state.canDelete) {
                Text(stringResource(R.string.library_delete), color = colors.danger.disabledIf(!state.canDelete))
            }
        }
    }
}

private fun androidx.compose.ui.graphics.Color.disabledIf(disabled: Boolean) = if (disabled) copy(alpha = 0.38f) else this

@Composable
fun FilterRow(
    filters: Filters,
    platforms: List<PlatformInfo>,
    onOpenSheet: () -> Unit,
    onChange: (Filters) -> Unit,
    leading: @Composable () -> Unit = {},
) {
    val waiting = stringResource(R.string.filters_waiting)
    val blocked = stringResource(R.string.filters_blocked)
    LazyRow(
        contentPadding = androidx.compose.foundation.layout.PaddingValues(horizontal = 24.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        modifier = Modifier.padding(bottom = 8.dp),
    ) {
        item { leading() }
        item { Chip(stringResource(R.string.filters), selected = false, onClick = onOpenSheet) }
        items(filters.platforms.toList(), key = { "p-$it" }) { slug ->
            Chip(platforms.firstOrNull { it.slug == slug }?.name ?: slug, selected = true) { onChange(filters.copy(platforms = filters.platforms - slug)) }
        }
        dateRangeLabel(filters)?.let { label ->
            item(key = "date") { Chip(label, selected = true) { onChange(filters.copy(from = null, to = null)) } }
        }
        filters.author?.let { author ->
            item(key = "author") { Chip(author, selected = true) { onChange(filters.copy(author = null)) } }
        }
        items(filters.statuses.toList(), key = { "s-$it" }) { status ->
            Chip(if (status == ItemStatus.OVER_QUOTA) waiting else blocked, selected = true) { onChange(filters.copy(statuses = filters.statuses - status)) }
        }
    }
}

@Composable
private fun EmptyLibrary(filters: Filters, onChange: (Filters) -> Unit, modifier: Modifier = Modifier) {
    val colors = SnippleTheme.colors
    Column(modifier.padding(32.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(8.dp)) {
        if (filters.isEmpty) {
            Text(stringResource(R.string.library_empty_title), style = SnippleTypography.heading, color = colors.textPrimary)
            Text(stringResource(R.string.library_empty_body), style = SnippleTypography.body, color = colors.textSecondary, textAlign = TextAlign.Center)
        } else {
            Text(stringResource(R.string.library_no_match_title), style = SnippleTypography.heading, color = colors.textPrimary)
            Text(stringResource(R.string.library_no_match_body), style = SnippleTypography.body, color = colors.textSecondary, textAlign = TextAlign.Center)
            TextButton(onClick = { onChange(Filters()) }) { Text(stringResource(R.string.filters_clear), color = colors.textPrimary) }
        }
    }
}

private const val LOAD_AHEAD = 5

private val PreviewPlatforms = listOf(
    PlatformInfo("instagram", "Instagram", ""),
    PlatformInfo("tiktok", "TikTok", ""),
    PlatformInfo("youtube", "YouTube", ""),
    PlatformInfo("web", "Web", ""),
)

private fun previewCard(status: ItemStatus, index: Int, platform: String, title: String, author: Author? = Author(name = "Ana Rao"), gone: Boolean = false, sensitive: Boolean = false) =
    ItemCard(
        id = "itm_$index",
        url = "https://example.com/$index",
        platform = platform,
        title = title,
        author = author,
        savedAt = Instant.parse("2026-12-01T10:00:00Z"),
        openedAt = null,
        sourceGoneAt = if (gone) Instant.parse("2026-12-05T10:00:00Z") else null,
        sensitive = sensitive,
        status = status,
        depth = Depth.TEXT,
    )

private val PreviewCards = listOf(
    previewCard(ItemStatus.QUEUED, 1, "instagram", "Queued: pasta in one pan"),
    previewCard(ItemStatus.FETCHING, 2, "tiktok", "Fetching: the Goa cafe list", Author(handle = "goa.eats")),
    previewCard(ItemStatus.PROCESSING, 3, "youtube", "Processing: compound interest in 60 seconds"),
    previewCard(ItemStatus.READY, 4, "web", "Ready: a long article title that needs to wrap onto a second line", Author(name = "Example Site")),
    previewCard(ItemStatus.FAILED, 5, "instagram", "Failed: old recipe reel", gone = true),
    previewCard(ItemStatus.NEEDS_RETRY, 6, "tiktok", "Needs retry: standing desk setup"),
    previewCard(ItemStatus.OVER_QUOTA, 7, "my-forum", "Over quota: a save from a forum", null),
    previewCard(ItemStatus.BLOCKED, 8, "youtube", "Blocked: members-only video", sensitive = true),
)

@Preview(name = "Library, all statuses", showBackground = true, heightDp = 900)
@Composable
private fun LibraryPreview() {
    SnippleTheme(dark = false) {
        LibraryContent(LibraryState(items = PreviewCards, revealed = emptySet()), PreviewPlatforms, LibraryActions())
    }
}

@Preview(name = "Library, selecting, dark", showBackground = true, heightDp = 900, uiMode = Configuration.UI_MODE_NIGHT_YES)
@Composable
private fun LibrarySelectingPreview() {
    SnippleTheme(dark = true) {
        LibraryContent(
            LibraryState(
                items = PreviewCards,
                selected = setOf("itm_2", "itm_5"),
                filters = Filters(platforms = setOf("instagram"), statuses = setOf(ItemStatus.OVER_QUOTA)),
            ),
            PreviewPlatforms,
            LibraryActions(onMove = {}),
        )
    }
}

@Preview(name = "Library, filtered", showBackground = true, heightDp = 900)
@Composable
private fun LibraryFilteredPreview() {
    SnippleTheme(dark = false) {
        LibraryContent(
            LibraryState(items = PreviewCards.take(3), filters = Filters(platforms = setOf("tiktok", "youtube"), author = "ana", statuses = setOf(ItemStatus.BLOCKED))),
            PreviewPlatforms,
            LibraryActions(),
        )
    }
}

@Preview(name = "Library, empty", showBackground = true)
@Composable
private fun LibraryEmptyPreview() {
    SnippleTheme(dark = false) { LibraryContent(LibraryState(), PreviewPlatforms, LibraryActions()) }
}
