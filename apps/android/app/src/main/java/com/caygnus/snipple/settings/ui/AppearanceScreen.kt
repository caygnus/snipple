package com.caygnus.snipple.settings.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.border
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.R
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import com.caygnus.snipple.ui.theme.ThemeChoice

@Composable
fun AppearanceScreen(chosen: ThemeChoice, onChoose: (ThemeChoice) -> Unit, onBack: () -> Unit) {
    val colors = SnippleTheme.colors
    val dark = isSystemInDarkTheme()
    Column(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        Row(Modifier.padding(start = 8.dp, end = 16.dp, top = 4.dp), verticalAlignment = Alignment.CenterVertically) {
            IconButton(onClick = onBack) {
                Icon(painterResource(R.drawable.ic_back), contentDescription = stringResource(R.string.item_back), tint = colors.textPrimary)
            }
        }
        Text(stringResource(R.string.appearance_title), style = SnippleTypography.title, color = colors.textPrimary, modifier = Modifier.padding(start = 24.dp, end = 16.dp, bottom = 8.dp))
        Column(Modifier.verticalScroll(rememberScrollState())) {
            ThemeChoice.entries.forEach { choice ->
                val palette = if (dark) choice.dark else choice.light
                Row(
                    Modifier.fillMaxWidth().heightIn(min = 56.dp).clickable { onChoose(choice) }.padding(horizontal = 24.dp),
                    horizontalArrangement = Arrangement.spacedBy(12.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                        Swatch(palette.mark)
                        Swatch(palette.highlightBg)
                    }
                    Text(choice.label, style = SnippleTypography.label, color = colors.textPrimary, modifier = Modifier.weight(1f))
                    if (choice == chosen) {
                        Icon(painterResource(R.drawable.ic_check), contentDescription = stringResource(R.string.appearance_chosen), tint = colors.textPrimary)
                    } else {
                        Spacer(Modifier.size(24.dp))
                    }
                }
                HorizontalDivider(color = colors.line, modifier = Modifier.padding(horizontal = 24.dp))
            }
        }
    }
}

@Composable
private fun Swatch(color: Color) {
    Spacer(Modifier.size(20.dp).background(color, CircleShape).border(1.dp, SnippleTheme.colors.line, CircleShape))
}
