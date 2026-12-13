package com.caygnus.snipple.auth.ui

import androidx.compose.foundation.layout.Arrangement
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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.BuildConfig
import com.caygnus.snipple.R
import com.caygnus.snipple.auth.AuthViewModel
import com.caygnus.snipple.ui.LoadFailed
import com.caygnus.snipple.ui.LoadingDots
import com.caygnus.snipple.ui.PrimaryButton
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
fun SignInScreen(viewModel: AuthViewModel, onOwnServer: () -> Unit) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val connected = viewModel.config.collectAsStateWithLifecycle().value != null
    val context = LocalContext.current
    var email by rememberSaveable { mutableStateOf("") }
    Column(
        Modifier
            .fillMaxSize()
            .windowInsetsPadding(WindowInsets.safeDrawing)
            .imePadding()
            .verticalScroll(rememberScrollState())
            .padding(24.dp),
        verticalArrangement = Arrangement.Center,
    ) {
        Text(stringResource(R.string.sign_in_title), style = SnippleTypography.title, color = SnippleTheme.colors.textPrimary)
        Spacer(Modifier.height(24.dp))
        when {
            !connected && state.serverFailed -> LoadFailed(stringResource(R.string.sign_in_server_down), onRetry = viewModel::connectToSaved, modifier = Modifier.fillMaxWidth())
            !connected -> LoadingDots(Modifier.align(Alignment.CenterHorizontally))
            state.linkSentTo != null -> {
                Text(stringResource(R.string.sign_in_link_sent, state.linkSentTo.orEmpty()), style = SnippleTypography.body, color = SnippleTheme.colors.textPrimary)
                Problem(state.problem)
                Spacer(Modifier.height(16.dp))
                SecondaryButton(stringResource(R.string.sign_in_other_email), viewModel::useAnotherEmail)
            }
            else -> {
                if (BuildConfig.GOOGLE_WEB_CLIENT_ID.isNotBlank()) {
                    PrimaryButton(stringResource(R.string.sign_in_google), { viewModel.signInWithGoogle(context) }, working = state.working)
                    Spacer(Modifier.height(24.dp))
                }
                OutlinedTextField(
                    value = email,
                    onValueChange = { email = it },
                    label = { Text(stringResource(R.string.sign_in_email_label)) },
                    singleLine = true,
                    shape = RoundedCornerShape(12.dp),
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email, imeAction = ImeAction.Send),
                    keyboardActions = KeyboardActions(onSend = { viewModel.sendMagicLink(email) }),
                    modifier = Modifier.fillMaxWidth(),
                )
                Spacer(Modifier.height(12.dp))
                SecondaryButton(stringResource(R.string.sign_in_email_send), { viewModel.sendMagicLink(email) }, enabled = email.isNotBlank(), working = state.working)
                Problem(state.problem)
            }
        }
        Spacer(Modifier.height(32.dp))
        TextButton(onClick = onOwnServer, modifier = Modifier.align(Alignment.CenterHorizontally)) {
            Text(
                stringResource(R.string.sign_in_own_server),
                style = SnippleTypography.caption,
                color = SnippleTheme.colors.textSecondary,
                textDecoration = TextDecoration.Underline,
            )
        }
    }
}

@Composable
private fun Problem(message: Int?) {
    if (message == null) return
    Spacer(Modifier.height(12.dp))
    Text(stringResource(message), style = SnippleTypography.caption, color = SnippleTheme.colors.danger)
}
