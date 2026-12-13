package com.caygnus.snipple.auth.ui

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
import com.caygnus.snipple.ui.QuoteCard
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
fun WelcomeScreen(onContinue: () -> Unit) {
    Column(
        Modifier
            .fillMaxSize()
            .windowInsetsPadding(WindowInsets.safeDrawing)
            .verticalScroll(rememberScrollState())
            .padding(24.dp),
        verticalArrangement = Arrangement.Center,
    ) {
        Text(stringResource(R.string.welcome_title), style = SnippleTypography.display, color = SnippleTheme.colors.textPrimary)
        Spacer(Modifier.height(32.dp))
        QuoteCard(
            before = stringResource(R.string.welcome_quote_before),
            match = stringResource(R.string.welcome_quote_match),
            after = stringResource(R.string.welcome_quote_after),
            title = stringResource(R.string.welcome_card_title),
            caption = stringResource(R.string.welcome_card_caption),
            description = stringResource(R.string.welcome_card_description),
        )
        Spacer(Modifier.height(24.dp))
        Text(stringResource(R.string.welcome_trust), style = SnippleTypography.body, color = SnippleTheme.colors.textSecondary)
        Spacer(Modifier.height(24.dp))
        PrimaryButton(stringResource(R.string.welcome_continue), onContinue)
    }
}
