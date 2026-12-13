package com.caygnus.snipple.ui

import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.LocalContentColor
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawWithCache
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.ui.theme.SnippleTheme
import kotlin.math.PI
import kotlin.math.sin

@Composable
fun LoadingDots(modifier: Modifier = Modifier, color: Color = SnippleTheme.colors.textSecondary) {
    val phase = rememberInfiniteTransition(label = "dots").animateFloat(
        initialValue = 0f,
        targetValue = 1f,
        animationSpec = infiniteRepeatable(tween(DOTS_CYCLE_MS, easing = LinearEasing), RepeatMode.Restart),
        label = "dots-phase",
    )
    Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically, modifier = modifier.height(16.dp)) {
        repeat(3) { index ->
            Box(
                Modifier
                    .size(7.dp)
                    .graphicsLayer {
                        val wave = sin(((phase.value - index * 0.18f) * 2 * PI).toFloat()).coerceAtLeast(0f)
                        translationY = -wave * 5.dp.toPx()
                        alpha = 0.35f + wave * 0.65f
                    }
                    .clip(CircleShape)
                    .drawWithCache { onDrawBehind { drawRect(color) } },
            )
        }
    }
}

@Composable
fun Spinner(modifier: Modifier = Modifier, color: Color = LocalContentColor.current) {
    CircularProgressIndicator(strokeWidth = 2.dp, color = color, modifier = modifier.size(20.dp))
}

private const val DOTS_CYCLE_MS = 1_100
