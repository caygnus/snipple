package com.caygnus.snipple.auth.ui

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.R
import com.caygnus.snipple.auth.AuthViewModel
import com.caygnus.snipple.ui.PrimaryButton
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
fun ServerScreen(viewModel: AuthViewModel, onBack: () -> Unit, onConnected: () -> Unit) {
    val server by viewModel.server.collectAsStateWithLifecycle()
    var url by rememberSaveable { mutableStateOf("") }
    LaunchedEffect(Unit) { if (url.isEmpty()) url = viewModel.savedUrl() }
    val connect = { viewModel.connectTo(url, onConnected) }
    Column(
        Modifier
            .fillMaxSize()
            .windowInsetsPadding(WindowInsets.safeDrawing)
            .imePadding()
            .padding(24.dp),
    ) {
        TextButton(onClick = onBack) { Text(stringResource(R.string.server_back), color = SnippleTheme.colors.textPrimary) }
        Spacer(Modifier.height(16.dp))
        Text(stringResource(R.string.server_title), style = SnippleTypography.title, color = SnippleTheme.colors.textPrimary)
        Spacer(Modifier.height(8.dp))
        Text(stringResource(R.string.server_hint), style = SnippleTypography.body, color = SnippleTheme.colors.textSecondary)
        Spacer(Modifier.height(24.dp))
        OutlinedTextField(
            value = url,
            onValueChange = { url = it },
            label = { Text(stringResource(R.string.server_label)) },
            singleLine = true,
            isError = server.failed,
            shape = RoundedCornerShape(12.dp),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, imeAction = ImeAction.Go),
            keyboardActions = KeyboardActions(onGo = { connect() }),
            modifier = Modifier.fillMaxWidth(),
        )
        if (server.failed) {
            Spacer(Modifier.height(8.dp))
            Text(stringResource(R.string.server_failed), style = SnippleTypography.caption, color = SnippleTheme.colors.danger)
        }
        Spacer(Modifier.height(24.dp))
        PrimaryButton(stringResource(R.string.server_connect), onClick = connect, enabled = url.isNotBlank(), working = server.working)
    }
}
