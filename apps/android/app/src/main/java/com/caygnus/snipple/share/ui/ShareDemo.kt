package com.caygnus.snipple.share.ui

import androidx.annotation.StringRes
import androidx.compose.animation.animateColorAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import kotlinx.coroutines.delay

private const val STEP_MS = 3_300L

@Composable
fun ShareDemo(@StringRes steps: List<Int>, modifier: Modifier = Modifier) {
    var active by remember { mutableIntStateOf(0) }
    LaunchedEffect(steps) {
        while (steps.size > 1) {
            delay(STEP_MS)
            active = (active + 1) % steps.size
        }
    }
    Column(modifier, verticalArrangement = Arrangement.spacedBy(12.dp)) {
        steps.forEachIndexed { index, step ->
            val background by animateColorAsState(if (index == active) SnippleTheme.colors.highlightBg else SnippleTheme.colors.surfaceRaised)
            Row(
                Modifier
                    .fillMaxWidth()
                    .background(background, RoundedCornerShape(12.dp))
                    .padding(16.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(16.dp),
            ) {
                Row(Modifier.size(28.dp).background(SnippleTheme.colors.mark, CircleShape), horizontalArrangement = Arrangement.Center, verticalAlignment = Alignment.CenterVertically) {
                    Text((index + 1).toString(), style = SnippleTypography.label, color = SnippleTheme.colors.highlightText)
                }
                Text(stringResource(step), style = SnippleTypography.body, color = SnippleTheme.colors.textPrimary)
            }
        }
    }
}
