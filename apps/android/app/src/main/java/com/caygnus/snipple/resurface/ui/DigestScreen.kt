package com.caygnus.snipple.resurface.ui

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
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.R
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.resurface.DigestViewModel
import com.caygnus.snipple.snackbar.SnackbarKind
import com.caygnus.snipple.snackbar.Snackbars
import com.caygnus.snipple.ui.LoadFailed
import com.caygnus.snipple.ui.LoadingDots
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
fun DigestScreen(viewModel: DigestViewModel, platforms: List<PlatformInfo>, onBack: () -> Unit, onOpen: (String) -> Unit) {
    val colors = SnippleTheme.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    LaunchedEffect(viewModel) { viewModel.load() }
    LaunchedEffect(state.reminded) { if (state.reminded.isNotEmpty()) Snackbars.show(SnackbarKind.Success, R.string.digest_reminded) }
    LaunchedEffect(state.remindFailed) {
        if (state.remindFailed) {
            Snackbars.show(SnackbarKind.Error, R.string.library_failed)
            viewModel.remindFailureShown()
        }
    }
    Column(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        IconButton(onClick = onBack, modifier = Modifier.padding(start = 8.dp, top = 4.dp)) {
            Icon(painterResource(R.drawable.ic_back), contentDescription = stringResource(R.string.item_back), tint = colors.textPrimary)
        }
        val digest = state.digest
        if (digest != null) {
            Column(Modifier.padding(horizontal = 24.dp).padding(bottom = 8.dp)) {
                Text(stringResource(R.string.digest_title), style = SnippleTypography.title, color = colors.textPrimary)
                Text(dayMonth(digest.sentAt), style = SnippleTypography.caption, color = colors.textSecondary)
            }
        }
        Box(Modifier.weight(1f).fillMaxWidth()) {
            when {
                state.empty -> Text(
                    stringResource(R.string.digest_empty),
                    style = SnippleTypography.body,
                    color = colors.textSecondary,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.align(Alignment.Center).padding(32.dp),
                )
                digest == null && state.failed -> LoadFailed(stringResource(R.string.digest_load_failed), viewModel::load, Modifier.align(Alignment.Center), retrying = state.loading)
                digest == null -> LoadingDots(Modifier.align(Alignment.Center))
                else -> LazyColumn(Modifier.fillMaxSize(), contentPadding = PaddingValues(horizontal = 14.dp)) {
                    items(state.items, key = { it.id }) { card ->
                        ResurfaceCard(
                            card = card,
                            platforms = platforms,
                            caption = null,
                            action = stringResource(R.string.item_remind),
                            actionEnabled = card.id !in state.reminded,
                            onAction = { viewModel.remind(card.id) },
                            onOpen = onOpen,
                        )
                    }
                }
            }
        }
    }
}
