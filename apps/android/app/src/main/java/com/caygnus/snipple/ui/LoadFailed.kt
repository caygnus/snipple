package com.caygnus.snipple.ui

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.R
import com.caygnus.snipple.ui.theme.SnippleTheme

@Composable
fun LoadFailed(message: String, onRetry: (() -> Unit)?, modifier: Modifier = Modifier, retrying: Boolean = false) {
    Column(horizontalAlignment = Alignment.CenterHorizontally, modifier = modifier.padding(24.dp)) {
        Text(message, color = SnippleTheme.colors.textSecondary, textAlign = TextAlign.Center)
        if (onRetry != null) {
            TextButton(onClick = onRetry, enabled = !retrying) {
                Box(contentAlignment = Alignment.Center) {
                    Text(stringResource(R.string.retry), modifier = Modifier.alpha(if (retrying) 0f else 1f))
                    if (retrying) Spinner(Modifier.size(16.dp), color = SnippleTheme.colors.textSecondary)
                }
            }
        }
    }
}
