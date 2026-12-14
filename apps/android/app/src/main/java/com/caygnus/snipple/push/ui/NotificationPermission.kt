package com.caygnus.snipple.push.ui

import android.Manifest
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import com.caygnus.snipple.R
import com.caygnus.snipple.ui.theme.SnippleTheme

@Composable
fun NotificationPermission(onAnswered: (granted: Boolean) -> Unit, onDismiss: () -> Unit) {
    val request = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission(), onAnswered)
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = SnippleTheme.colors.surfaceRaised,
        title = { Text(stringResource(R.string.notifications_ask_title)) },
        text = { Text(stringResource(R.string.notifications_ask_body)) },
        confirmButton = { TextButton(onClick = { request.launch(Manifest.permission.POST_NOTIFICATIONS) }) { Text(stringResource(R.string.notifications_ask_allow)) } },
        dismissButton = { TextButton(onClick = { onAnswered(false) }) { Text(stringResource(R.string.notifications_ask_decline)) } },
    )
}
