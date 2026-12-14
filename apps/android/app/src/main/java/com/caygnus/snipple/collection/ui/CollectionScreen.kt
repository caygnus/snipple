package com.caygnus.snipple.collection.ui

import android.os.Build
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.R
import com.caygnus.snipple.collection.Collection
import com.caygnus.snipple.collection.CollectionsViewModel
import com.caygnus.snipple.collection.OutcomeKind
import com.caygnus.snipple.item.LibraryViewModel
import com.caygnus.snipple.item.Thumb
import com.caygnus.snipple.item.ui.ItemCardView
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.ui.Links
import com.caygnus.snipple.ui.LoadFailed
import com.caygnus.snipple.ui.LoadingDots
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
fun CollectionScreen(
    id: String,
    folders: CollectionsViewModel,
    items: LibraryViewModel,
    platforms: List<PlatformInfo>,
    onBack: () -> Unit,
    onOpen: (String) -> Unit,
    onOutcome: (OutcomeKind) -> Unit,
) {
    val colors = SnippleTheme.colors
    val context = LocalContext.current
    val foldersState by folders.state.collectAsStateWithLifecycle()
    val list by items.state.collectAsStateWithLifecycle()
    LaunchedEffect(folders) { folders.load() }
    FailureToast(foldersState)
    val folder: Collection? = foldersState.collections.firstOrNull { it.id == id }
    val listState = rememberLazyListState()
    val nearEnd by remember(list.items.size) {
        derivedStateOf { (listState.layoutInfo.visibleItemsInfo.lastOrNull()?.index ?: 0) >= list.items.size - LOAD_AHEAD }
    }
    LaunchedEffect(nearEnd, list.items.size, list.nextCursor) { if (nearEnd) items.loadMore() }
    Column(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        IconButton(onClick = onBack, modifier = Modifier.padding(start = 8.dp, top = 4.dp)) {
            Icon(painterResource(R.drawable.ic_back), contentDescription = stringResource(R.string.item_back), tint = colors.textPrimary)
        }
        Column(Modifier.padding(horizontal = 24.dp).padding(bottom = 8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(folder?.name.orEmpty(), style = SnippleTypography.title, color = colors.textPrimary)
            if (folder != null) {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    SecondaryButton(stringResource(R.string.outcome_shopping_list), onClick = { onOutcome(OutcomeKind.SHOPPING_LIST) }, modifier = Modifier.weight(1f))
                    SecondaryButton(stringResource(R.string.outcome_map), onClick = { onOutcome(OutcomeKind.MAP) }, modifier = Modifier.weight(1f))
                }
                val link = folder.publicUrl
                if (link == null) {
                    SecondaryButton(stringResource(R.string.folders_publish), onClick = { folders.publish(folder.id) }, enabled = !foldersState.loading)
                } else {
                    Text(link, style = SnippleTypography.body, color = colors.textPrimary)
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        SecondaryButton(stringResource(R.string.folders_link_copy), onClick = { Links.copy(context, link) }, modifier = Modifier.weight(1f))
                        SecondaryButton(stringResource(R.string.folders_link_share), onClick = { Links.share(context, link) }, modifier = Modifier.weight(1f))
                    }
                    SecondaryButton(stringResource(R.string.folders_unpublish), onClick = { folders.unpublish(folder.id) }, enabled = !foldersState.loading)
                }
            }
        }
        Box(Modifier.weight(1f).fillMaxWidth()) {
            when {
                list.items.isEmpty() && list.loading -> LoadingDots(Modifier.align(Alignment.Center))
                list.items.isEmpty() && list.loadFailed -> LoadFailed(stringResource(R.string.library_load_failed), items::refresh, Modifier.align(Alignment.Center), retrying = list.loading)
                list.items.isEmpty() -> Text(
                    stringResource(R.string.folders_empty_items),
                    style = SnippleTypography.body,
                    color = colors.textSecondary,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.align(Alignment.Center).padding(32.dp),
                )
                else -> LazyColumn(state = listState, modifier = Modifier.fillMaxSize(), contentPadding = PaddingValues(horizontal = 14.dp)) {
                    items(list.items, key = { it.id }) { card ->
                        val revealed = card.id in list.revealed
                        val hidden = card.sensitive && !revealed
                        ItemCardView(
                            card = card,
                            platform = platforms.firstOrNull { it.slug == card.platform } ?: PlatformInfo(card.platform, card.platform, ""),
                            thumb = Thumb.of(card, revealed, Build.VERSION.SDK_INT),
                            selected = false,
                            sensitiveHidden = hidden,
                            onClick = { if (hidden) items.toggleRevealed(card.id) else onOpen(card.id) },
                            onLongClick = {},
                        )
                    }
                }
            }
        }
    }
    if (foldersState.confirmPublish != null) PublishDialog(onPublish = folders::confirmPublish, onCancel = folders::cancelPublish)
}

private const val LOAD_AHEAD = 5
