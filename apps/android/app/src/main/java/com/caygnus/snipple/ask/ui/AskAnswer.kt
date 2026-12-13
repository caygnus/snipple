package com.caygnus.snipple.ask.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.R
import com.caygnus.snipple.ask.AskState
import com.caygnus.snipple.item.ui.RevealableCard
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
fun AskAnswer(
    state: AskState,
    platforms: List<PlatformInfo>,
    revealed: Set<String>,
    onReveal: (String) -> Unit,
    onOpen: (String) -> Unit,
    onUpgrade: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val colors = SnippleTheme.colors
    Column(modifier.fillMaxWidth().padding(horizontal = 10.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        state.answer?.let { answer -> Note { Text(answer, style = SnippleTypography.body, color = colors.textPrimary) } }
        if (state.citations.isNotEmpty()) {
            Text(stringResource(R.string.ask_sources), style = SnippleTypography.label, color = colors.textSecondary)
            state.citations.forEach { citation ->
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(
                        citation.n.toString(),
                        style = SnippleTypography.label,
                        color = colors.textSecondary,
                        textAlign = TextAlign.Center,
                        modifier = Modifier.width(24.dp),
                    )
                    RevealableCard(citation.item, platforms, revealed, onReveal, onOpen, Modifier.weight(1f))
                }
            }
        }
        if (state.fallback.isNotEmpty()) {
            Note { Text(stringResource(R.string.ask_fell_back), style = SnippleTypography.body, color = colors.textPrimary) }
            state.fallback.forEach { RevealableCard(it, platforms, revealed, onReveal, onOpen) }
        }
        state.overQuota?.let { quota ->
            Note {
                Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    Text(stringResource(R.string.ask_over_quota), style = SnippleTypography.body, color = colors.textPrimary)
                    if (quota.upgrade) SecondaryButton(stringResource(R.string.ask_upgrade), onClick = onUpgrade)
                }
            }
        }
        if (state.unavailable) Note { Text(stringResource(R.string.ask_unavailable), style = SnippleTypography.body, color = colors.textPrimary) }
        if (state.failed) Note { Text(stringResource(R.string.ask_failed), style = SnippleTypography.body, color = colors.textPrimary) }
    }
}

@Composable
private fun Note(content: @Composable () -> Unit) {
    val colors = SnippleTheme.colors
    val shape = RoundedCornerShape(12.dp)
    Column(Modifier.fillMaxWidth().background(colors.surfaceRaised, shape).border(1.dp, colors.line, shape).padding(16.dp)) { content() }
}
