package com.caygnus.snipple.ui.theme

import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color

@Immutable
data class SnippleColors(
    val surfacePage: Color,
    val surfaceRaised: Color,
    val textPrimary: Color,
    val textSecondary: Color,
    val line: Color,
    val actionPrimaryBg: Color,
    val actionPrimaryText: Color,
    val mark: Color,
    val highlightBg: Color,
    val highlightText: Color,
    val accentText: Color,
    val focusRing: Color,
    val danger: Color,
)

val MarkerLight = SnippleColors(
    surfacePage = Color(0xFFFAF9F6),
    surfaceRaised = Color(0xFFFFFFFF),
    textPrimary = Color(0xFF1C1B18),
    textSecondary = Color(0xFF6B6862),
    line = Color(0xFFE8E6E1),
    actionPrimaryBg = Color(0xFF1C1B18),
    actionPrimaryText = Color(0xFFFFFFFF),
    mark = Color(0xFFFFE14D),
    highlightBg = Color(0xFFFFF1A6),
    highlightText = Color(0xFF1C1B18),
    accentText = Color(0xFF8A5A00),
    focusRing = Color(0xFF1C1B18),
    danger = Color(0xFFB3261E),
)

val MarkerDark = SnippleColors(
    surfacePage = Color(0xFF151412),
    surfaceRaised = Color(0xFF1F1E1B),
    textPrimary = Color(0xFFF2F0EA),
    textSecondary = Color(0xFFA8A49C),
    line = Color(0xFF34322E),
    actionPrimaryBg = Color(0xFFF2F0EA),
    actionPrimaryText = Color(0xFF151412),
    mark = Color(0xFFFFE14D),
    highlightBg = Color(0xFF5A4B0E),
    highlightText = Color(0xFFF2F0EA),
    accentText = Color(0xFFFFE14D),
    focusRing = Color(0xFFF2F0EA),
    danger = Color(0xFFF2B8B5),
)

val LocalSnippleColors = staticCompositionLocalOf { MarkerLight }
