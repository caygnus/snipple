package com.caygnus.snipple.ui

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.ui.theme.SnippleTheme

private val ButtonShape = RoundedCornerShape(12.dp)

@Composable
fun PrimaryButton(text: String, onClick: () -> Unit, modifier: Modifier = Modifier, enabled: Boolean = true, working: Boolean = false) {
    Button(
        onClick = onClick,
        enabled = enabled && !working,
        shape = ButtonShape,
        colors = ButtonDefaults.buttonColors(
            containerColor = SnippleTheme.colors.actionPrimaryBg,
            contentColor = SnippleTheme.colors.actionPrimaryText,
            disabledContainerColor = SnippleTheme.colors.actionPrimaryBg.copy(alpha = 0.38f),
            disabledContentColor = SnippleTheme.colors.actionPrimaryText,
        ),
        modifier = modifier.fillMaxWidth().heightIn(min = 48.dp),
    ) {
        if (working) Spinner(Modifier.size(18.dp), color = SnippleTheme.colors.actionPrimaryText) else Text(text)
    }
}

@Composable
fun SecondaryButton(text: String, onClick: () -> Unit, modifier: Modifier = Modifier, enabled: Boolean = true, working: Boolean = false) {
    OutlinedButton(
        onClick = onClick,
        enabled = enabled && !working,
        shape = ButtonShape,
        border = BorderStroke(1.dp, SnippleTheme.colors.line),
        colors = ButtonDefaults.outlinedButtonColors(contentColor = SnippleTheme.colors.textPrimary),
        modifier = modifier.fillMaxWidth().heightIn(min = 48.dp),
    ) {
        if (working) Spinner(Modifier.size(18.dp), color = SnippleTheme.colors.textPrimary) else Text(text)
    }
}
