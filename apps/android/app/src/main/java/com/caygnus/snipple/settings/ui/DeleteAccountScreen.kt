package com.caygnus.snipple.settings.ui

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.tween
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.R
import com.caygnus.snipple.settings.AccountViewModel
import com.caygnus.snipple.settings.ExportFormat
import com.caygnus.snipple.settings.MeApi
import com.caygnus.snipple.snackbar.SnackbarKind
import com.caygnus.snipple.snackbar.Snackbars
import com.caygnus.snipple.ui.Spinner
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import kotlinx.coroutines.launch

private const val HOLD_MS = 2000
private const val FILL_ALPHA = 0.18f

@Composable
fun DeleteAccountScreen(viewModel: AccountViewModel, me: MeApi, onBack: () -> Unit) {
    val colors = SnippleTheme.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    LaunchedEffect(state.failed) { if (state.failed) Snackbars.show(SnackbarKind.Error, R.string.delete_failed) }
    Column(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        IconButton(onClick = onBack, modifier = Modifier.padding(start = 8.dp, top = 4.dp)) {
            Icon(painterResource(R.drawable.ic_back), contentDescription = stringResource(R.string.item_back), tint = colors.textPrimary)
        }
        Column(Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 8.dp)) {
            Text(stringResource(R.string.delete_title), style = SnippleTypography.title, color = colors.textPrimary)
            Text(stringResource(R.string.delete_intro), style = SnippleTypography.body, color = colors.textSecondary, modifier = Modifier.padding(top = 12.dp))
            listOf(R.string.delete_saves, R.string.delete_folders, R.string.delete_reminders, R.string.delete_telegram, R.string.delete_account).forEach {
                Text(stringResource(it), style = SnippleTypography.label, color = colors.textPrimary, modifier = Modifier.padding(top = 8.dp))
            }
            Text(stringResource(R.string.delete_plan), style = SnippleTypography.body, color = colors.textSecondary, modifier = Modifier.padding(top = 12.dp))
            ExportRow(stringResource(R.string.delete_export_first), ExportFormat.JSON, me, Modifier.padding(top = 16.dp))
        }
        Column(Modifier.padding(horizontal = 24.dp, vertical = 16.dp)) {
            HoldToDelete(stringResource(R.string.delete_confirm), working = state.deleting, onConfirmed = viewModel::delete)
            Text(stringResource(R.string.delete_hold), style = SnippleTypography.caption, color = colors.textSecondary, modifier = Modifier.padding(top = 8.dp))
        }
    }
}

@Composable
private fun HoldToDelete(label: String, working: Boolean, onConfirmed: () -> Unit) {
    val colors = SnippleTheme.colors
    val scope = rememberCoroutineScope()
    val progress = remember { Animatable(0f) }
    val shape = RoundedCornerShape(12.dp)
    val fill = colors.danger.copy(alpha = FILL_ALPHA)
    Box(
        Modifier
            .fillMaxWidth()
            .heightIn(min = 48.dp)
            .clip(shape)
            .drawBehind { drawRect(fill, size = Size(size.width * progress.value, size.height)) }
            .border(1.dp, colors.danger, shape)
            .semantics { role = Role.Button }
            .pointerInput(working) {
                if (working) return@pointerInput
                detectTapGestures(
                    onPress = {
                        val hold = scope.launch {
                            progress.animateTo(1f, tween(HOLD_MS, easing = LinearEasing))
                            onConfirmed()
                        }
                        tryAwaitRelease()
                        hold.cancel()
                        scope.launch { progress.snapTo(0f) }
                    },
                )
            },
        contentAlignment = Alignment.Center,
    ) {
        if (working) Spinner(Modifier.padding(12.dp), color = colors.danger) else Text(label, style = SnippleTypography.label, color = colors.danger)
    }
}
