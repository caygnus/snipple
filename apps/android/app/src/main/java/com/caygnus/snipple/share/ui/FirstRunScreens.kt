package com.caygnus.snipple.share.ui

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.R
import com.caygnus.snipple.ui.PrimaryButton
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
private fun FirstRunScaffold(title: String, body: String?, onBack: () -> Unit, content: @Composable () -> Unit) {
    BackHandler(onBack = onBack)
    Column(
        Modifier
            .fillMaxSize()
            .windowInsetsPadding(WindowInsets.safeDrawing)
            .verticalScroll(rememberScrollState())
            .padding(24.dp),
        verticalArrangement = Arrangement.Center,
    ) {
        Text(title, style = SnippleTypography.title, color = SnippleTheme.colors.textPrimary)
        if (body != null) {
            Spacer(Modifier.height(12.dp))
            Text(body, style = SnippleTypography.body, color = SnippleTheme.colors.textSecondary)
        }
        Spacer(Modifier.height(32.dp))
        content()
    }
}

@Composable
fun StartScreen(onImport: () -> Unit, onDemo: () -> Unit, onSkip: () -> Unit) {
    FirstRunScaffold(stringResource(R.string.start_title), stringResource(R.string.start_body), onSkip) {
        PrimaryButton(stringResource(R.string.start_import), onImport)
        Spacer(Modifier.height(12.dp))
        SecondaryButton(stringResource(R.string.start_demo), onDemo)
    }
}

@Composable
fun DemoScreen(onDone: () -> Unit) {
    FirstRunScaffold(stringResource(R.string.demo_title), null, onDone) {
        ShareDemo(listOf(R.string.demo_step_open, R.string.demo_step_share, R.string.demo_step_pick))
        Spacer(Modifier.height(24.dp))
        PrimaryButton(stringResource(R.string.demo_done), onDone)
    }
}

@Composable
fun PinScreen(onDone: () -> Unit) {
    FirstRunScaffold(stringResource(R.string.pin_title), stringResource(R.string.pin_body), onDone) {
        ShareDemo(listOf(R.string.demo_step_share, R.string.pin_step_pin))
        Spacer(Modifier.height(24.dp))
        PrimaryButton(stringResource(R.string.pin_done), onDone)
        Spacer(Modifier.height(12.dp))
        SecondaryButton(stringResource(R.string.pin_later), onDone)
    }
}
