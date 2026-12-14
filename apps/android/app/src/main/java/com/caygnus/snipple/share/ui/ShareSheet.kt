package com.caygnus.snipple.share.ui

import androidx.activity.compose.BackHandler
import androidx.annotation.StringRes
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.pointer.PointerEventPass
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.R
import com.caygnus.snipple.item.ItemStatus
import com.caygnus.snipple.item.ui.Chip
import com.caygnus.snipple.share.ShareState
import com.caygnus.snipple.share.WhyChip
import com.caygnus.snipple.share.savedOn
import com.caygnus.snipple.ui.Spinner
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import kotlinx.coroutines.delay

private const val CLOSE_AFTER_MS = 2_500L

private class Line(@StringRes val message: Int, val arg: String? = null, @StringRes val action: Int? = null, val run: () -> Unit = {})

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun ShareSheet(
    state: ShareState,
    billingEnabled: Boolean,
    onOpen: (itemId: String) -> Unit,
    onUpgrade: () -> Unit,
    onRetry: () -> Unit,
    onSignIn: () -> Unit,
    onChip: (WhyChip) -> Unit,
    onClose: () -> Unit,
) {
    var touched by remember { mutableStateOf(false) }
    var choosing by remember { mutableStateOf(false) }
    var chosen by remember { mutableStateOf<WhyChip?>(null) }
    LaunchedEffect(state, touched) {
        if ((state is ShareState.Saved || state is ShareState.Queued) && !touched) {
            delay(CLOSE_AFTER_MS)
            onClose()
        }
    }
    val saving = state is ShareState.Saving
    BackHandler(enabled = saving) {}
    val line = lineFor(state, billingEnabled, onOpen, onUpgrade, onRetry, onSignIn) { choosing = true }
    Box(
        Modifier
            .fillMaxSize()
            .clickable(interactionSource = remember { MutableInteractionSource() }, indication = null, enabled = !saving, onClick = onClose),
        contentAlignment = Alignment.BottomCenter,
    ) {
        Column(
            Modifier
                .windowInsetsPadding(WindowInsets.safeDrawing)
                .padding(16.dp)
                .fillMaxWidth()
                .heightIn(min = 56.dp)
                .background(SnippleTheme.colors.surfaceRaised, RoundedCornerShape(16.dp))
                .pointerInput(Unit) {
                    awaitPointerEventScope {
                        while (true) if (awaitPointerEvent(PointerEventPass.Initial).changes.any { it.pressed }) touched = true
                    }
                }
                .padding(start = 16.dp, end = 8.dp, top = 8.dp, bottom = 8.dp),
        ) {
            Row(
                Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(12.dp),
            ) {
                if (saving) Spinner(Modifier.size(18.dp), color = SnippleTheme.colors.textSecondary)
                Text(
                    stringResource(line.message, *listOfNotNull(line.arg).toTypedArray()),
                    style = SnippleTypography.label,
                    color = SnippleTheme.colors.textPrimary,
                    modifier = Modifier.weight(1f).semantics { liveRegion = LiveRegionMode.Polite },
                )
                if (!choosing) line.action?.let { TextButton(onClick = line.run) { Text(stringResource(it), color = SnippleTheme.colors.textPrimary) } }
            }
            if (choosing) {
                FlowRow(
                    Modifier.padding(end = 8.dp, bottom = 8.dp),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    WhyChip.entries.forEach { chip ->
                        Chip(chip.words, selected = chosen == chip) {
                            if (chosen == null) {
                                chosen = chip
                                onChip(chip)
                            }
                        }
                    }
                }
            }
        }
    }
}

private fun lineFor(
    state: ShareState,
    billingEnabled: Boolean,
    onOpen: (String) -> Unit,
    onUpgrade: () -> Unit,
    onRetry: () -> Unit,
    onSignIn: () -> Unit,
    onAddNote: () -> Unit,
): Line = when (state) {
    ShareState.Saving -> Line(R.string.share_saving)
    ShareState.NoLink -> Line(R.string.share_no_link)
    ShareState.TooLong -> Line(R.string.share_bad_link)
    ShareState.SignedOut -> Line(R.string.share_sign_in_message, action = R.string.share_sign_in_action, run = onSignIn)
    ShareState.RateLimited -> Line(R.string.share_failed, action = R.string.share_retry, run = onRetry)
    is ShareState.Queued -> Line(R.string.share_queued, action = R.string.share_add_note, run = onAddNote)
    is ShareState.Failed ->
        if (state.retrying) Line(R.string.share_failed, action = R.string.share_retry, run = onRetry) else Line(R.string.share_bad_link)
    is ShareState.Saved -> when {
        state.duplicate -> Line(R.string.share_saved_on, state.savedAt.savedOn(), R.string.share_open) { onOpen(state.itemId) }
        state.status == ItemStatus.OVER_QUOTA ->
            if (billingEnabled) Line(R.string.share_over_quota_upgrade, action = R.string.share_upgrade, run = onUpgrade) else Line(R.string.share_over_quota)
        else -> Line(R.string.share_saved, action = R.string.share_add_note, run = onAddNote)
    }
}
