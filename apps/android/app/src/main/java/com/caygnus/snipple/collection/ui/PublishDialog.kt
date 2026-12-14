package com.caygnus.snipple.collection.ui

import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import com.caygnus.snipple.R
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
fun PublishDialog(onPublish: () -> Unit, onCancel: () -> Unit) {
    val colors = SnippleTheme.colors
    AlertDialog(
        onDismissRequest = onCancel,
        containerColor = colors.surfaceRaised,
        title = { Text(stringResource(R.string.folders_publish), style = SnippleTypography.heading, color = colors.textPrimary) },
        text = { Text(stringResource(R.string.folders_publish_body), style = SnippleTypography.body, color = colors.textSecondary) },
        confirmButton = { TextButton(onClick = onPublish) { Text(stringResource(R.string.folders_publish), color = colors.textPrimary) } },
        dismissButton = { TextButton(onClick = onCancel) { Text(stringResource(R.string.cancel), color = colors.textPrimary) } },
    )
}
