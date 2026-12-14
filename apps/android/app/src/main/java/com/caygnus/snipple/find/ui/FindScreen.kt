package com.caygnus.snipple.find.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.clickable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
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
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.R
import com.caygnus.snipple.ask.AskOffer
import com.caygnus.snipple.ask.AskState
import com.caygnus.snipple.ask.AskViewModel
import com.caygnus.snipple.ask.ui.AskAnswer
import com.caygnus.snipple.find.FindState
import com.caygnus.snipple.find.FindViewModel
import com.caygnus.snipple.item.Filters
import com.caygnus.snipple.item.ui.Chip
import com.caygnus.snipple.item.ui.FilterRow
import com.caygnus.snipple.item.ui.FilterSheet
import com.caygnus.snipple.item.ui.RevealableCard
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.search.SearchMode
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.LoadFailed
import com.caygnus.snipple.ui.LoadingDots
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
fun FindScreen(
    viewModel: FindViewModel,
    ask: AskViewModel,
    platforms: List<PlatformInfo>,
    onOpen: (String) -> Unit,
    onUpgrade: () -> Unit,
    cleanupOffer: Boolean,
    onCleanup: () -> Unit,
    onDismissCleanup: () -> Unit,
    importWaiting: Boolean,
    onImport: () -> Unit,
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val askState by ask.state.collectAsStateWithLifecycle()
    LaunchedEffect(state.query, state.filters) { ask.clear() }
    FindContent(
        state, askState, platforms, cleanupOffer, importWaiting, onOpen, onUpgrade,
        viewModel::setQuery, viewModel::setMode, viewModel::setFilters, viewModel::retry,
        onAsk = { ask.ask(state.query, state.filters) },
        onCleanup = onCleanup,
        onDismissCleanup = onDismissCleanup,
        onImport = onImport,
    )
}

@Composable
private fun FindContent(
    state: FindState,
    askState: AskState,
    platforms: List<PlatformInfo>,
    cleanupOffer: Boolean,
    importWaiting: Boolean,
    onOpen: (String) -> Unit,
    onUpgrade: () -> Unit,
    onQuery: (String) -> Unit,
    onMode: (SearchMode?) -> Unit,
    onFilters: (Filters) -> Unit,
    onRetry: () -> Unit,
    onAsk: () -> Unit,
    onCleanup: () -> Unit,
    onDismissCleanup: () -> Unit,
    onImport: () -> Unit,
) {
    var sheet by rememberSaveable { mutableStateOf(false) }
    val searching = state.query.isNotBlank()
    Column(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        Text(
            stringResource(R.string.find_title),
            style = SnippleTypography.title,
            color = SnippleTheme.colors.textPrimary,
            modifier = Modifier.padding(start = 24.dp, end = 24.dp, top = 16.dp, bottom = 12.dp),
        )
        SearchField(state.query, onQuery)
        FilterRow(
            filters = state.filters,
            platforms = platforms,
            onOpenSheet = { sheet = true },
            onChange = onFilters,
            leading = { ModeChip(state.mode, onMode) },
        )
        Box(Modifier.weight(1f).fillMaxWidth()) {
            when {
                !searching && state.noSaves -> Message(R.string.find_empty_title, R.string.find_empty_body, Modifier.align(Alignment.Center))
                !searching -> FindHome(state.recent, cleanupOffer, importWaiting, onQuery, onCleanup, onDismissCleanup, onImport)
                state.results.isEmpty() && state.loading -> LoadingDots(Modifier.align(Alignment.Center))
                state.failed -> LoadFailed(stringResource(R.string.find_failed), onRetry, Modifier.align(Alignment.Center), retrying = state.loading)
                state.noResults -> Message(R.string.find_no_results_title, R.string.find_no_results_body, Modifier.align(Alignment.Center))
                else -> Results(state, askState, platforms, onOpen, onUpgrade, onAsk)
            }
        }
    }
    if (sheet) {
        FilterSheet(
            filters = state.filters,
            platforms = platforms,
            showStatuses = false,
            onApply = { onFilters(it); sheet = false },
            onDismiss = { sheet = false },
        )
    }
}

@Composable
private fun SearchField(query: String, onQuery: (String) -> Unit) {
    val colors = SnippleTheme.colors
    val focus = LocalFocusManager.current
    OutlinedTextField(
        value = query,
        onValueChange = onQuery,
        placeholder = { Text(stringResource(R.string.find_placeholder), style = SnippleTypography.body) },
        leadingIcon = { Icon(painterResource(R.drawable.ic_tab_find), contentDescription = null, modifier = Modifier.size(24.dp)) },
        trailingIcon = {
            if (query.isNotEmpty()) {
                IconButton(onClick = { onQuery("") }) {
                    Icon(painterResource(R.drawable.ic_close), contentDescription = stringResource(R.string.find_clear))
                }
            }
        },
        singleLine = true,
        textStyle = SnippleTypography.body,
        shape = RoundedCornerShape(28.dp),
        keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
        keyboardActions = KeyboardActions(onSearch = { focus.clearFocus() }),
        colors = OutlinedTextFieldDefaults.colors(
            focusedContainerColor = colors.surfaceRaised,
            unfocusedContainerColor = colors.surfaceRaised,
            focusedBorderColor = colors.textPrimary,
            unfocusedBorderColor = colors.line,
            focusedTextColor = colors.textPrimary,
            unfocusedTextColor = colors.textPrimary,
            cursorColor = colors.textPrimary,
            focusedPlaceholderColor = colors.textSecondary,
            unfocusedPlaceholderColor = colors.textSecondary,
            focusedLeadingIconColor = colors.textSecondary,
            unfocusedLeadingIconColor = colors.textSecondary,
            focusedTrailingIconColor = colors.textSecondary,
            unfocusedTrailingIconColor = colors.textSecondary,
        ),
        modifier = Modifier.fillMaxWidth().heightIn(min = 56.dp).padding(horizontal = 18.dp).padding(bottom = 12.dp),
    )
}

@Composable
private fun ModeChip(mode: SearchMode?, onMode: (SearchMode?) -> Unit) {
    var open by remember { mutableStateOf(false) }
    Box {
        Chip(stringResource(modeLabel(mode)), selected = false, onClick = { open = true })
        DropdownMenu(expanded = open, onDismissRequest = { open = false }, containerColor = SnippleTheme.colors.surfaceRaised) {
            (listOf(null) + SearchMode.entries).forEach { option ->
                DropdownMenuItem(
                    text = { Text(stringResource(modeLabel(option)), style = SnippleTypography.body, color = SnippleTheme.colors.textPrimary) },
                    onClick = { open = false; onMode(option) },
                )
            }
        }
    }
}

private fun modeLabel(mode: SearchMode?): Int = when (mode) {
    null -> R.string.find_mode_auto
    SearchMode.KEYWORD -> R.string.find_mode_keyword
    SearchMode.EMBEDDING -> R.string.find_mode_embedding
    SearchMode.HYBRID -> R.string.find_mode_hybrid
    SearchMode.RERANK -> R.string.find_mode_rerank
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun FindHome(
    recent: List<String>,
    cleanupOffer: Boolean,
    importWaiting: Boolean,
    onQuery: (String) -> Unit,
    onCleanup: () -> Unit,
    onDismissCleanup: () -> Unit,
    onImport: () -> Unit,
) {
    val colors = SnippleTheme.colors
    val examples = listOf(R.string.find_example_pasta, R.string.find_example_cafe, R.string.find_example_recipe).map { stringResource(it) }
    LazyColumn(contentPadding = PaddingValues(horizontal = 24.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        if (importWaiting) item(key = "import-waiting") { ImportWaitingCard(onImport) }
        if (cleanupOffer) item(key = "cleanup-offer") { CleanupOfferCard(onCleanup, onDismissCleanup) }
        item {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                examples.forEach { example -> HistoryChip(example) { onQuery(example) } }
            }
        }
        if (recent.isNotEmpty()) {
            item {
                Text(
                    stringResource(R.string.find_recent),
                    style = SnippleTypography.caption,
                    color = colors.textSecondary,
                    modifier = Modifier.padding(top = 16.dp),
                )
            }
            items(recent, key = { it }) { query ->
                Row(
                    Modifier.fillMaxWidth().heightIn(min = 48.dp).clickable { onQuery(query) },
                    horizontalArrangement = Arrangement.spacedBy(12.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Icon(painterResource(R.drawable.ic_history), contentDescription = null, tint = colors.textSecondary, modifier = Modifier.size(20.dp))
                    Text(query, style = SnippleTypography.body, color = colors.textPrimary)
                }
            }
        }
    }
}

@Composable
private fun ImportWaitingCard(onImport: () -> Unit) {
    val colors = SnippleTheme.colors
    val shape = RoundedCornerShape(16.dp)
    Column(
        Modifier.fillMaxWidth().background(colors.surfaceRaised, shape).border(1.dp, colors.line, shape).clickable(onClick = onImport).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        Text(stringResource(R.string.import_waiting_card), style = SnippleTypography.heading, color = colors.textPrimary)
        Text(stringResource(R.string.import_waiting_body), style = SnippleTypography.body, color = colors.textSecondary)
    }
}

@Composable
private fun CleanupOfferCard(onCleanup: () -> Unit, onDismiss: () -> Unit) {
    val colors = SnippleTheme.colors
    val shape = RoundedCornerShape(16.dp)
    Column(
        Modifier.fillMaxWidth().background(colors.surfaceRaised, shape).border(1.dp, colors.line, shape).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        Text(stringResource(R.string.cleanup_offer_title), style = SnippleTypography.heading, color = colors.textPrimary)
        Text(stringResource(R.string.cleanup_offer_body), style = SnippleTypography.body, color = colors.textSecondary)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            TextButton(onClick = onCleanup) { Text(stringResource(R.string.cleanup_offer_start), color = colors.textPrimary) }
            TextButton(onClick = onDismiss) { Text(stringResource(R.string.cleanup_offer_later), color = colors.textSecondary) }
        }
    }
}

@Composable
private fun HistoryChip(label: String, onClick: () -> Unit) {
    Chip(label, selected = false, icon = R.drawable.ic_history, onClick = onClick)
}

@Composable
private fun Results(
    state: FindState,
    askState: AskState,
    platforms: List<PlatformInfo>,
    onOpen: (String) -> Unit,
    onUpgrade: () -> Unit,
    onAsk: () -> Unit,
) {
    var revealed by remember { mutableStateOf(emptySet<String>()) }
    val offer = AskOffer.isQuestion(state.query) && askState.answer == null && askState.fallback.isEmpty() && askState.overQuota == null
    LazyColumn(Modifier.fillMaxSize(), contentPadding = PaddingValues(horizontal = 14.dp)) {
        if (offer) {
            item(key = "ask-offer") {
                SecondaryButton(
                    stringResource(R.string.ask_offer),
                    onClick = onAsk,
                    working = askState.loading,
                    modifier = Modifier.padding(horizontal = 10.dp, vertical = 8.dp),
                )
            }
        }
        if (askState.showing && !askState.loading) {
            item(key = "ask-answer") {
                AskAnswer(askState, platforms, revealed, onReveal = { revealed = revealed + it }, onOpen = onOpen, onUpgrade = onUpgrade)
            }
        }
        if (state.fellBack) {
            item(key = "fell-back") {
                Text(
                    stringResource(R.string.find_fell_back),
                    style = SnippleTypography.caption,
                    color = SnippleTheme.colors.textSecondary,
                    modifier = Modifier.padding(horizontal = 10.dp, vertical = 8.dp),
                )
            }
        }
        items(state.results, key = { it.item.id }) { result ->
            RevealableCard(result.item, platforms, revealed, onReveal = { revealed = revealed + it }, onOpen = onOpen)
        }
    }
}

@Composable
private fun Message(title: Int, body: Int, modifier: Modifier = Modifier) {
    val colors = SnippleTheme.colors
    Column(modifier.padding(32.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(stringResource(title), style = SnippleTypography.heading, color = colors.textPrimary)
        Text(stringResource(body), style = SnippleTypography.body, color = colors.textSecondary, textAlign = TextAlign.Center)
    }
}
