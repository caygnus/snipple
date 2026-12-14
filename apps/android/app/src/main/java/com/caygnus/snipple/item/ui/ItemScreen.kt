package com.caygnus.snipple.item.ui

import android.content.res.Configuration
import android.os.Build
import androidx.annotation.StringRes
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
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
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.R
import com.caygnus.snipple.collection.CollectionsState
import com.caygnus.snipple.collection.CollectionsViewModel
import com.caygnus.snipple.collection.ui.AddToCollectionSheet
import com.caygnus.snipple.collection.ui.FailureToast
import com.caygnus.snipple.item.Author
import com.caygnus.snipple.item.Depth
import com.caygnus.snipple.item.FolderRef
import com.caygnus.snipple.item.ItemBanner
import com.caygnus.snipple.item.ItemCard
import com.caygnus.snipple.item.ItemDetail
import com.caygnus.snipple.item.ItemMessage
import com.caygnus.snipple.item.ItemState
import com.caygnus.snipple.item.ItemStatus
import com.caygnus.snipple.item.ItemViewModel
import com.caygnus.snipple.item.LinkCard
import com.caygnus.snipple.item.PostRef
import com.caygnus.snipple.item.SourceBlocks
import com.caygnus.snipple.item.Structured
import com.caygnus.snipple.item.StructuredPlace
import com.caygnus.snipple.item.StructuredRecipe
import com.caygnus.snipple.item.Thumb
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.platform.ui.PlatformIcons
import com.caygnus.snipple.snackbar.SnackbarKind
import com.caygnus.snipple.snackbar.Snackbars
import com.caygnus.snipple.ui.Links
import com.caygnus.snipple.ui.LoadFailed
import com.caygnus.snipple.ui.LoadingDots
import com.caygnus.snipple.ui.PrimaryButton
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.Spinner
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

class ItemActions(
    val onBack: () -> Unit = {},
    val onOpen: (String) -> Unit = {},
    val onMove: ((itemId: String, folderId: String) -> Unit)? = null,
    val onUpgrade: (() -> Unit)? = null,
    val onSaveNote: (String) -> Unit = {},
    val onRemind: (Int) -> Unit = {},
    val onDelete: () -> Unit = {},
    val onRefresh: () -> Unit = {},
    val onOpenFolders: () -> Unit = {},
    val onCreateFolder: (itemId: String, name: String) -> Unit = { _, _ -> },
    val onRemoveFrom: (itemId: String, folderId: String) -> Unit = { _, _ -> },
)

@Composable
fun ItemScreen(
    viewModel: ItemViewModel,
    folders: CollectionsViewModel,
    platforms: List<PlatformInfo>,
    onBack: () -> Unit,
    onOpen: (String) -> Unit,
    onUpgrade: (() -> Unit)? = null,
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val folderState by folders.state.collectAsStateWithLifecycle()
    FailureToast(folderState)
    LaunchedEffect(state.message) {
        val message = state.message ?: return@LaunchedEffect
        when (message) {
            ItemMessage.Reminded -> Snackbars.show(SnackbarKind.Success, R.string.item_reminded)
            ItemMessage.NoteSaved -> Snackbars.show(SnackbarKind.Success, R.string.item_note_saved)
            ItemMessage.Failed -> Snackbars.show(SnackbarKind.Error, R.string.library_failed)
        }
        viewModel.messageShown()
    }
    LaunchedEffect(state.deleted) {
        if (!state.deleted) return@LaunchedEffect
        Snackbars.show(SnackbarKind.Success, R.string.item_deleted)
        onBack()
    }
    val actions = remember(viewModel, folders, onBack, onOpen, onUpgrade) {
        ItemActions(
            onBack = onBack,
            onOpen = onOpen,
            onMove = { itemId, folderId -> folders.addItems(folderId, listOf(itemId), onDone = viewModel::refresh) },
            onUpgrade = onUpgrade,
            onSaveNote = viewModel::saveNote,
            onRemind = viewModel::remind,
            onDelete = viewModel::delete,
            onRefresh = viewModel::refresh,
            onOpenFolders = folders::load,
            onCreateFolder = { itemId, name -> folders.create(name) { made -> folders.addItems(made.id, listOf(itemId), onDone = viewModel::refresh) } },
            onRemoveFrom = { itemId, folderId -> folders.removeItem(folderId, itemId, onDone = viewModel::refresh) },
        )
    }
    ItemContent(state, platforms, actions, folderState)
}

@Composable
private fun ItemContent(state: ItemState, platforms: List<PlatformInfo>, actions: ItemActions, folders: CollectionsState = CollectionsState()) {
    val item = state.item
    Column(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        IconButton(onClick = actions.onBack, modifier = Modifier.padding(start = 8.dp, top = 4.dp)) {
            Icon(painterResource(R.drawable.ic_back), contentDescription = stringResource(R.string.item_back), tint = SnippleTheme.colors.textPrimary)
        }
        when {
            item != null -> ItemBody(item, state, platforms, actions, folders)
            state.failed -> LoadFailed(stringResource(R.string.item_load_failed), actions.onRefresh, Modifier.fillMaxSize(), retrying = state.loading)
            else -> Column(Modifier.fillMaxSize(), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Center) { LoadingDots() }
        }
    }
}

@Composable
private fun ItemBody(item: ItemDetail, state: ItemState, platforms: List<PlatformInfo>, actions: ItemActions, folders: CollectionsState) {
    val colors = SnippleTheme.colors
    val context = LocalContext.current
    var reminding by rememberSaveable { mutableStateOf(false) }
    var confirmDelete by rememberSaveable { mutableStateOf(false) }
    var moving by rememberSaveable { mutableStateOf(false) }
    LaunchedEffect(item.collections) { moving = false }
    var revealed by rememberSaveable { mutableStateOf(setOf<String>()) }
    val platform = platforms.firstOrNull { it.slug == item.platform } ?: PlatformInfo(item.platform, item.platform, "")
    LazyColumn(
        Modifier.fillMaxSize(),
        contentPadding = PaddingValues(start = 24.dp, end = 24.dp, top = 8.dp, bottom = 32.dp),
        verticalArrangement = Arrangement.spacedBy(20.dp),
    ) {
        item(key = "header") { Header(item, platform) }
        state.banner?.let { banner -> item(key = "banner") { Banner(banner, platforms, actions.onUpgrade) } }
        if (state.deepening) {
            item(key = "deepening") { Text(stringResource(R.string.item_deepening), style = SnippleTypography.caption, color = colors.textSecondary) }
        }
        item(key = "open") { PrimaryButton(stringResource(R.string.item_open_original), onClick = { Links.open(context, item.url) }) }
        item.summary?.let { summary -> item(key = "summary") { ItemSection(R.string.item_summary) { ExpandableText(summary) } } }
        item.summaryOriginal?.let { original ->
            item(key = "summary_original") {
                ItemSection(stringResource(R.string.item_summary_original, item.language.orEmpty())) { ExpandableText(original) }
            }
        }
        if (item.keyPoints.isNotEmpty()) {
            item(key = "key_points") { ItemSection(R.string.item_key_points) { Lines(item.keyPoints.map { "• $it" }) } }
        }
        item.structured?.let { structured -> item(key = "structured") { StructuredView(structured) } }
        item.caption?.let { caption -> item(key = "caption") { ItemSection(R.string.item_caption) { ExpandableText(caption) } } }
        item(key = "source_blocks") { SourceBlocksView(item) }
        item.sourceSummary?.let { text -> item(key = "source_summary") { ItemSection(R.string.item_from_page) { ExpandableText(text) } } }
        item.transcript?.let { text -> item(key = "transcript") { ItemSection(R.string.item_transcript) { ExpandableText(text, collapsedLines = 8) } } }
        item.ocrText?.let { text -> item(key = "ocr") { ItemSection(R.string.item_ocr) { ExpandableText(text) } } }
        item.pageText?.let { text -> item(key = "page_text") { ItemSection(R.string.item_page_text) { ExpandableText(text, collapsedLines = 8) } } }
        if (state.showRelated) {
            item(key = "related") {
                ItemSection(R.string.item_related) {
                    Column {
                        item.related.forEach { card ->
                            val hidden = card.sensitive && card.id !in revealed
                            ItemCardView(
                                card = card,
                                platform = platforms.firstOrNull { it.slug == card.platform } ?: PlatformInfo(card.platform, card.platform, ""),
                                thumb = Thumb.of(card, card.id in revealed, Build.VERSION.SDK_INT),
                                selected = false,
                                sensitiveHidden = hidden,
                                onClick = { if (hidden) revealed = revealed + card.id else actions.onOpen(card.id) },
                                onLongClick = {},
                            )
                        }
                    }
                }
            }
        }
        item(key = "note") {
            ItemSection(R.string.item_note) { NoteEditor(item.note, state.noteTooLong, state.working, actions.onSaveNote) }
        }
        if (item.collections.isNotEmpty()) {
            item(key = "folders") {
                ItemSection(R.string.item_folders) {
                    Column {
                        item.collections.forEach { folder ->
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Text(folder.name, style = SnippleTypography.body, color = colors.textPrimary, modifier = Modifier.weight(1f))
                                TextButton(onClick = { actions.onRemoveFrom(item.id, folder.id) }, enabled = !folders.loading) {
                                    Text(stringResource(R.string.folders_remove), color = colors.textPrimary)
                                }
                            }
                        }
                    }
                }
            }
        }
        item(key = "actions") {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                SecondaryButton(stringResource(R.string.item_remind), onClick = { reminding = true }, enabled = !state.working)
                if (actions.onMove != null) {
                    SecondaryButton(stringResource(R.string.library_move), onClick = { actions.onOpenFolders(); moving = true })
                }
            }
        }
        item(key = "delete") {
            TextButton(onClick = { confirmDelete = true }, enabled = !state.working) {
                Icon(painterResource(R.drawable.ic_delete), contentDescription = null, tint = colors.danger, modifier = Modifier.size(20.dp))
                Text(stringResource(R.string.item_delete), color = colors.danger, modifier = Modifier.padding(start = 8.dp))
            }
        }
    }
    if (moving) {
        AddToCollectionSheet(
            state = folders,
            onPick = { moving = false; actions.onMove?.invoke(item.id, it) },
            onCreate = { actions.onCreateFolder(item.id, it) },
            onDismiss = { moving = false },
        )
    }
    if (reminding) RemindSheet(onPick = { reminding = false; actions.onRemind(it) }, onDismiss = { reminding = false })
    if (confirmDelete) {
        AlertDialog(
            onDismissRequest = { confirmDelete = false },
            containerColor = colors.surfaceRaised,
            title = { Text(stringResource(R.string.item_delete_title), style = SnippleTypography.heading, color = colors.textPrimary) },
            text = { Text(stringResource(R.string.library_delete_body), style = SnippleTypography.body, color = colors.textSecondary) },
            confirmButton = {
                TextButton(onClick = { confirmDelete = false; actions.onDelete() }) { Text(stringResource(R.string.item_delete), color = colors.danger) }
            },
            dismissButton = {
                TextButton(onClick = { confirmDelete = false }) { Text(stringResource(R.string.cancel), color = colors.textPrimary) }
            },
        )
    }
}

@Composable
private fun Header(item: ItemDetail, platform: PlatformInfo) {
    val colors = SnippleTheme.colors
    val published = item.publishedAt?.let { remember(it) { dateFormat.format(it) } }
    val byline = item.author?.let { author ->
        listOfNotNull(author.name, author.handle?.let { "@$it" }).joinToString(" · ").ifEmpty { null }
    }
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Text(item.title ?: item.url, style = SnippleTypography.title, color = colors.textPrimary)
        Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(painterResource(PlatformIcons.of(item.platform)), contentDescription = null, tint = colors.textSecondary, modifier = Modifier.size(16.dp))
            Text(platform.name, style = SnippleTypography.caption, color = colors.textSecondary)
        }
        SourceBlocks.meta(item)?.let { Text(it, style = SnippleTypography.caption, color = colors.textSecondary) }
        if (item.sensitive) Text(stringResource(R.string.save_sensitive), style = SnippleTypography.caption, color = colors.textSecondary)
        byline?.let { Text(it, style = SnippleTypography.caption, color = colors.textSecondary) }
        published?.let { Text(stringResource(R.string.item_published, it), style = SnippleTypography.caption, color = colors.textSecondary) }
    }
}

@Composable
private fun Banner(banner: ItemBanner, platforms: List<PlatformInfo>, onUpgrade: (() -> Unit)?) {
    val colors = SnippleTheme.colors
    val shape = RoundedCornerShape(12.dp)
    val text = when (banner) {
        ItemBanner.Working -> stringResource(R.string.item_banner_working)
        is ItemBanner.OverQuota -> stringResource(R.string.item_banner_over_quota)
        is ItemBanner.Blocked -> stringResource(R.string.item_banner_blocked, platforms.firstOrNull { it.slug == banner.platform }?.name ?: banner.platform)
        ItemBanner.Failed, ItemBanner.NeedsRetry -> stringResource(R.string.item_banner_failed)
    }
    Column(
        Modifier.fillMaxWidth().background(colors.surfaceRaised, shape).border(1.dp, colors.line, shape).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
            if (banner == ItemBanner.Working) Spinner(Modifier.size(20.dp))
            Text(text, style = SnippleTypography.body, color = colors.textPrimary)
        }
        if (banner is ItemBanner.Blocked) banner.reason?.let { Text(it, style = SnippleTypography.caption, color = colors.textSecondary) }
        if (banner is ItemBanner.OverQuota && banner.upgrade && onUpgrade != null) {
            SecondaryButton(stringResource(R.string.item_upgrade), onClick = onUpgrade)
        }
    }
}

@Composable
internal fun ItemSection(@StringRes title: Int, content: @Composable () -> Unit) = ItemSection(stringResource(title), content)

@Composable
internal fun ItemSection(title: String, content: @Composable () -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(title, style = SnippleTypography.label, color = SnippleTheme.colors.textSecondary)
        content()
    }
}

private val dateFormat = DateTimeFormatter.ofLocalizedDate(FormatStyle.MEDIUM).withZone(ZoneId.systemDefault())

private val PreviewPlatforms = listOf(PlatformInfo("instagram", "Instagram", ""), PlatformInfo("youtube", "YouTube", ""), PlatformInfo("web", "Web", ""))

private fun previewItem(
    status: ItemStatus = ItemStatus.READY,
    platform: String = "instagram",
    title: String = "One-pan paneer pasta",
    sensitive: Boolean = false,
    error: String? = null,
    structured: Structured? = null,
    card: LinkCard? = null,
    quote: PostRef? = null,
    gone: Boolean = false,
) = ItemDetail(
    id = "itm_01",
    url = "https://example.com/p/1",
    canonicalUrl = "https://example.com/p/1",
    platform = platform,
    subtype = "reel",
    source = "app",
    title = title,
    summary = "A quick pasta cooked in one pan with paneer, tomatoes and basil. She says to salt the water late so the sauce doesn’t turn sharp.",
    note = "Try on Saturday",
    author = Author(name = "Ana Rao", handle = "ana.cooks"),
    keyPoints = listOf("Salt the water late", "Use the pasta water to loosen the sauce"),
    structured = structured,
    transcript = "So today it’s a one-pan pasta. You’ll need paneer, a couple of tomatoes, some basil and about two hundred grams of pasta. " +
        "Start by crushing the tomatoes straight into the pan, add the pasta and just enough water to cover it. ".repeat(4),
    textPartial = false,
    card = card,
    quote = quote,
    collections = listOf(FolderRef("col_1", "Dinner ideas", "manual")),
    related = listOf(
        ItemCard("itm_02", "https://example.com/p/2", "youtube", title = "Cacio e pepe, properly", savedAt = Instant.parse("2026-11-20T10:00:00Z"), openedAt = null, sensitive = false, status = ItemStatus.READY, depth = Depth.TEXT),
    ),
    error = error,
    publishedAt = Instant.parse("2026-11-02T10:00:00Z"),
    createdAt = Instant.parse("2026-12-01T10:00:00Z"),
    savedAt = Instant.parse("2026-12-01T10:00:00Z"),
    openedAt = null,
    sourceGoneAt = if (gone) Instant.parse("2026-12-05T10:00:00Z") else null,
    sensitive = sensitive,
    status = status,
    depth = Depth.FULL,
)

private fun previewState(item: ItemDetail, billing: Boolean = false) = ItemState(item = item, banner = ItemBanner.of(item, billing), loading = false)

@Preview(name = "Item, ready with recipe", showBackground = true, heightDp = 1400)
@Composable
private fun ItemRecipePreview() {
    val recipe = Structured(kind = "recipe", recipe = StructuredRecipe(listOf("200 g pasta", "150 g paneer", "2 tomatoes"), listOf("Crush the tomatoes into the pan", "Add pasta and water", "Cook until the water is gone")))
    SnippleTheme(dark = false) { ItemContent(previewState(previewItem(structured = recipe)), PreviewPlatforms, ItemActions(onMove = { _, _ -> })) }
}

@Preview(name = "Item, link card and quote", showBackground = true, heightDp = 1200)
@Composable
private fun ItemSourceBlocksPreview() {
    val item = previewItem(
        platform = "web",
        title = "Why the pasta water matters",
        card = LinkCard("https://example.com/pasta-water", "Why the pasta water matters", "A short note on starch, salt and timing.", "https://cdn.example.com/i.jpg"),
        quote = PostRef("https://example.com/p/9", text = "Salt the water late, trust me.", author = Author(handle = "chef.k")),
        gone = true,
    )
    SnippleTheme(dark = false) { ItemContent(previewState(item), PreviewPlatforms, ItemActions()) }
}

@Preview(name = "Item, sensitive, dark", showBackground = true, heightDp = 900, uiMode = Configuration.UI_MODE_NIGHT_YES)
@Composable
private fun ItemSensitivePreview() {
    val place = Structured("place", places = listOf(StructuredPlace("Cafe Swing", city = "Goa", country = "India")))
    SnippleTheme(dark = true) { ItemContent(previewState(previewItem(sensitive = true, structured = place)), PreviewPlatforms, ItemActions()) }
}

@Preview(name = "Item, blocked", showBackground = true, heightDp = 700)
@Composable
private fun ItemBlockedPreview() {
    SnippleTheme(dark = false) { ItemContent(previewState(previewItem(status = ItemStatus.BLOCKED, error = "login required")), PreviewPlatforms, ItemActions()) }
}

@Preview(name = "Item, over quota", showBackground = true, heightDp = 700)
@Composable
private fun ItemOverQuotaPreview() {
    SnippleTheme(dark = false) { ItemContent(previewState(previewItem(status = ItemStatus.OVER_QUOTA), billing = true), PreviewPlatforms, ItemActions(onUpgrade = {})) }
}
