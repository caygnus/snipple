package com.caygnus.snipple.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.ColorScheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.ui.graphics.Color

object SnippleTheme {
    val colors: SnippleColors
        @Composable @ReadOnlyComposable get() = LocalSnippleColors.current
}

@Composable
fun SnippleTheme(choice: ThemeChoice = ThemeChoice.MARKER, dark: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit) {
    val colors = if (dark) choice.dark else choice.light
    CompositionLocalProvider(LocalSnippleColors provides colors) {
        MaterialTheme(colorScheme = colors.toColorScheme(dark), typography = SnippleMaterialTypography, content = content)
    }
}

private fun SnippleColors.toColorScheme(dark: Boolean): ColorScheme {
    val scheme = if (dark) darkColorScheme() else lightColorScheme()
    return scheme.copy(
        primary = actionPrimaryBg,
        onPrimary = actionPrimaryText,
        secondary = textSecondary,
        onSecondary = surfacePage,
        tertiary = accentText,
        onTertiary = surfacePage,
        background = surfacePage,
        onBackground = textPrimary,
        surface = surfacePage,
        onSurface = textPrimary,
        surfaceVariant = surfaceRaised,
        onSurfaceVariant = textSecondary,
        surfaceTint = Color.Transparent,
        inverseSurface = textPrimary,
        inverseOnSurface = surfacePage,
        error = danger,
        outline = line,
        outlineVariant = line,
        surfaceBright = surfaceRaised,
        surfaceContainerLowest = surfaceRaised,
        surfaceContainerLow = surfaceRaised,
        surfaceContainer = surfaceRaised,
        surfaceContainerHigh = surfaceRaised,
        surfaceContainerHighest = surfaceRaised,
    )
}
