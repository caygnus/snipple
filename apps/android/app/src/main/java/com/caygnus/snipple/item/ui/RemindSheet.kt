package com.caygnus.snipple.item.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.R
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

private val RemindDays = listOf(1, 3, 7, 30)

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun RemindSheet(onPick: (Int) -> Unit, onDismiss: () -> Unit) {
    val colors = SnippleTheme.colors
    ModalBottomSheet(onDismissRequest = onDismiss, containerColor = colors.surfaceRaised) {
        Column(Modifier.navigationBarsPadding().padding(horizontal = 24.dp).padding(bottom = 16.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(stringResource(R.string.item_remind), style = SnippleTypography.heading, color = colors.textPrimary)
            Text(stringResource(R.string.item_remind_hint), style = SnippleTypography.body, color = colors.textSecondary, modifier = Modifier.padding(bottom = 8.dp))
            RemindDays.forEach { days ->
                Column(
                    Modifier.fillMaxWidth().heightIn(min = 52.dp).clickable(role = Role.Button) { onPick(days) },
                    verticalArrangement = Arrangement.Center,
                ) {
                    Text(pluralStringResource(R.plurals.item_remind_in, days, days), style = SnippleTypography.body, color = colors.textPrimary)
                }
            }
        }
    }
}
