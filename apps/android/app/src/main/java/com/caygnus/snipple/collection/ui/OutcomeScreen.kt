package com.caygnus.snipple.collection.ui

import android.os.Build
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Checkbox
import androidx.compose.material3.CheckboxDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.R
import com.caygnus.snipple.collection.FolderOutcome
import com.caygnus.snipple.collection.OutcomeItem
import com.caygnus.snipple.collection.OutcomeKind
import com.caygnus.snipple.collection.OutcomeSources
import com.caygnus.snipple.collection.OutcomeState
import com.caygnus.snipple.collection.OutcomeText
import com.caygnus.snipple.collection.OutcomeViewModel
import com.caygnus.snipple.collection.Paywall
import com.caygnus.snipple.item.Thumb
import com.caygnus.snipple.item.ui.ItemCardView
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.ui.Links
import com.caygnus.snipple.ui.LoadFailed
import com.caygnus.snipple.ui.LoadingDots
import com.caygnus.snipple.ui.PrimaryButton
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
fun OutcomeScreen(
    viewModel: OutcomeViewModel,
    kind: OutcomeKind,
    platforms: List<PlatformInfo>,
    onBack: () -> Unit,
    onOpen: (String) -> Unit,
    onUpgrade: () -> Unit,
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val actions = remember(viewModel, onBack, onOpen, onUpgrade, context) {
        OutcomeActions(
            onBack = onBack,
            onRetry = viewModel::load,
            onUpgrade = onUpgrade,
            onToggle = viewModel::toggle,
            onOpenSources = { ids -> if (ids.size == 1) onOpen(ids.first()) else if (ids.isNotEmpty()) viewModel.showSources(ids) },
            onCloseSources = viewModel::hideSources,
            onOpenItem = onOpen,
            onUrl = { Links.open(context, it) },
            onCopy = { Links.copy(context, it) },
            onShare = { Links.share(context, it) },
        )
    }
    OutcomeContent(kind, state, platforms, actions)
}

internal class OutcomeActions(
    val onBack: () -> Unit = {},
    val onRetry: () -> Unit = {},
    val onUpgrade: () -> Unit = {},
    val onToggle: (String) -> Unit = {},
    val onOpenSources: (List<String>) -> Unit = {},
    val onCloseSources: () -> Unit = {},
    val onOpenItem: (String) -> Unit = {},
    val onUrl: (String) -> Unit = {},
    val onCopy: (String) -> Unit = {},
    val onShare: (String) -> Unit = {},
)

@Composable
internal fun OutcomeContent(kind: OutcomeKind, state: OutcomeState, platforms: List<PlatformInfo>, actions: OutcomeActions) {
    val colors = SnippleTheme.colors
    val outcome = state.outcome
    Column(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        IconButton(onClick = actions.onBack, modifier = Modifier.padding(start = 8.dp, top = 4.dp)) {
            Icon(painterResource(R.drawable.ic_back), contentDescription = stringResource(R.string.item_back), tint = colors.textPrimary)
        }
        Text(
            stringResource(if (kind == OutcomeKind.SHOPPING_LIST) R.string.outcome_shopping_list else R.string.outcome_map_title),
            style = SnippleTypography.title,
            color = colors.textPrimary,
            modifier = Modifier.padding(horizontal = 24.dp).padding(bottom = 8.dp),
        )
        Box(Modifier.weight(1f).fillMaxWidth()) {
            when {
                state.loading -> LoadingDots(Modifier.align(Alignment.Center))
                state.paywall != null -> Column(
                    Modifier.align(Alignment.Center).padding(32.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.spacedBy(16.dp),
                ) {
                    Text(stringResource(R.string.outcome_paywall), style = SnippleTypography.body, color = colors.textPrimary, textAlign = TextAlign.Center)
                    if (state.paywall == Paywall.UPGRADE) {
                        PrimaryButton(stringResource(R.string.outcome_upgrade), onClick = actions.onUpgrade)
                    } else {
                        SecondaryButton(stringResource(R.string.outcome_coming_soon), onClick = {}, enabled = false)
                    }
                }
                state.failed -> LoadFailed(stringResource(R.string.outcome_failed), actions.onRetry, Modifier.align(Alignment.Center))
                state.empty -> Text(
                    stringResource(if (kind == OutcomeKind.SHOPPING_LIST) R.string.outcome_empty_recipes else R.string.outcome_empty_places),
                    style = SnippleTypography.body,
                    color = colors.textSecondary,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.align(Alignment.Center).padding(32.dp),
                )
                outcome != null -> OutcomeList(outcome, state.checked, actions)
            }
        }
    }
    state.sources?.let { SourcesSheet(it, platforms, actions) }
}

@Composable
private fun OutcomeList(outcome: FolderOutcome, checked: Set<String>, actions: OutcomeActions) {
    val shopping = outcome.kind == OutcomeKind.SHOPPING_LIST
    Column(Modifier.fillMaxSize()) {
        LazyColumn(Modifier.weight(1f).fillMaxWidth()) {
            itemsIndexed(outcome.items, key = { index, item -> "$index/${item.name}" }) { _, item ->
                if (shopping) {
                    ShoppingRow(item, item.name in checked, actions)
                } else {
                    PlaceRow(item)
                }
            }
        }
        Column(Modifier.navigationBarsPadding().padding(horizontal = 24.dp, vertical = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            if (shopping) {
                val text = OutcomeText.shoppingList(outcome)
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    SecondaryButton(stringResource(R.string.outcome_copy), onClick = { actions.onCopy(text) }, modifier = Modifier.weight(1f))
                    SecondaryButton(stringResource(R.string.outcome_share), onClick = { actions.onShare(text) }, modifier = Modifier.weight(1f))
                }
            } else {
                outcome.mapsUrls.forEachIndexed { index, url ->
                    val label = if (outcome.mapsUrls.size == 1) {
                        stringResource(R.string.outcome_open_maps)
                    } else {
                        stringResource(R.string.outcome_open_maps_n, index + 1, outcome.mapsUrls.size)
                    }
                    PrimaryButton(label, onClick = { actions.onUrl(url) })
                }
                SecondaryButton(stringResource(R.string.outcome_copy_list), onClick = { actions.onCopy(OutcomeText.places(outcome)) })
            }
        }
    }
}

@Composable
private fun ShoppingRow(item: OutcomeItem, checked: Boolean, actions: OutcomeActions) {
    val colors = SnippleTheme.colors
    Row(Modifier.fillMaxWidth().padding(start = 12.dp, end = 24.dp), verticalAlignment = Alignment.CenterVertically) {
        Checkbox(
            checked = checked,
            onCheckedChange = { actions.onToggle(item.name) },
            colors = CheckboxDefaults.colors(
                checkedColor = colors.actionPrimaryBg,
                checkmarkColor = colors.actionPrimaryText,
                uncheckedColor = colors.textSecondary,
            ),
        )
        Text(
            OutcomeText.row(item),
            style = SnippleTypography.body,
            color = if (checked) colors.textSecondary else colors.textPrimary,
            textDecoration = if (checked) TextDecoration.LineThrough else null,
            modifier = Modifier.weight(1f).heightIn(min = 48.dp).clickable(role = Role.Button) { actions.onOpenSources(item.itemIds) }.padding(vertical = 12.dp),
        )
    }
}

@Composable
private fun PlaceRow(item: OutcomeItem) {
    val colors = SnippleTheme.colors
    Column(Modifier.fillMaxWidth().heightIn(min = 56.dp).padding(horizontal = 24.dp, vertical = 8.dp)) {
        Text(item.name, style = SnippleTypography.label, color = colors.textPrimary)
        item.address?.let { Text(it, style = SnippleTypography.body, color = colors.textSecondary) }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun SourcesSheet(sources: OutcomeSources, platforms: List<PlatformInfo>, actions: OutcomeActions) {
    val colors = SnippleTheme.colors
    ModalBottomSheet(onDismissRequest = actions.onCloseSources, containerColor = colors.surfaceRaised) {
        Column(Modifier.navigationBarsPadding().padding(horizontal = 14.dp).padding(bottom = 16.dp).verticalScroll(rememberScrollState())) {
            Text(
                stringResource(R.string.outcome_sources_title),
                style = SnippleTypography.heading,
                color = colors.textPrimary,
                modifier = Modifier.padding(start = 10.dp, bottom = 8.dp),
            )
            when {
                sources.failed -> Text(stringResource(R.string.outcome_sources_failed), style = SnippleTypography.body, color = colors.textSecondary, modifier = Modifier.padding(10.dp))
                sources.cards == null -> LoadingDots(Modifier.fillMaxWidth().padding(24.dp))
                else -> sources.cards.forEach { card ->
                    ItemCardView(
                        card = card,
                        platform = platforms.firstOrNull { it.slug == card.platform } ?: PlatformInfo(card.platform, card.platform, ""),
                        thumb = Thumb.of(card, false, Build.VERSION.SDK_INT),
                        selected = false,
                        sensitiveHidden = card.sensitive,
                        onClick = { actions.onOpenItem(card.id) },
                        onLongClick = {},
                    )
                }
            }
        }
    }
}

private val PreviewShopping = FolderOutcome(
    OutcomeKind.SHOPPING_LIST,
    listOf(
        OutcomeItem("onion", listOf("2", "1 cup"), listOf("itm_1", "itm_2")),
        OutcomeItem("paneer", listOf("200 g"), listOf("itm_1")),
        OutcomeItem("salt", emptyList(), listOf("itm_1")),
    ),
)

private val PreviewMap = FolderOutcome(
    OutcomeKind.MAP,
    listOf(
        OutcomeItem("Café Lila", address = "Anjuna, Goa", itemId = "itm_1"),
        OutcomeItem("Pune Station", itemId = "itm_2"),
        OutcomeItem("Blue Tokai", address = "Koregaon Park, Pune", itemId = "itm_3"),
    ),
    listOf("https://www.google.com/maps/dir/a/b", "https://www.google.com/maps/dir/c/d"),
)

@Preview(name = "Shopping list", showBackground = true, heightDp = 700)
@Composable
private fun ShoppingPreview() {
    SnippleTheme(dark = false) {
        OutcomeContent(OutcomeKind.SHOPPING_LIST, OutcomeState(loading = false, outcome = PreviewShopping, checked = setOf("paneer")), emptyList(), OutcomeActions())
    }
}

@Preview(name = "Shopping list, dark", showBackground = true, heightDp = 700)
@Composable
private fun ShoppingDarkPreview() {
    SnippleTheme(dark = true) {
        OutcomeContent(OutcomeKind.SHOPPING_LIST, OutcomeState(loading = false, outcome = PreviewShopping, checked = setOf("paneer")), emptyList(), OutcomeActions())
    }
}

@Preview(name = "Map", showBackground = true, heightDp = 700)
@Composable
private fun MapPreview() {
    SnippleTheme(dark = false) { OutcomeContent(OutcomeKind.MAP, OutcomeState(loading = false, outcome = PreviewMap), emptyList(), OutcomeActions()) }
}

@Preview(name = "Paywall", showBackground = true, heightDp = 400)
@Composable
private fun PaywallPreview() {
    SnippleTheme(dark = false) { OutcomeContent(OutcomeKind.MAP, OutcomeState(loading = false, paywall = Paywall.UPGRADE), emptyList(), OutcomeActions()) }
}

@Preview(name = "Empty", showBackground = true, heightDp = 400)
@Composable
private fun EmptyPreview() {
    SnippleTheme(dark = false) {
        OutcomeContent(OutcomeKind.SHOPPING_LIST, OutcomeState(loading = false, outcome = FolderOutcome(OutcomeKind.SHOPPING_LIST), empty = true), emptyList(), OutcomeActions())
    }
}
