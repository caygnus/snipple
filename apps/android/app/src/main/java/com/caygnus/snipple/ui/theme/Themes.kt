package com.caygnus.snipple.ui.theme

import androidx.compose.ui.graphics.Color

enum class ThemeChoice(val label: String, val light: SnippleColors, val dark: SnippleColors) {
    MARKER("Marker", MarkerLight, MarkerDark),
    CORAL("Coral", CoralLight, CoralDark),
    LAMP("Lamp", LampLight, LampDark),
    NIGHT("Night", NightLight, NightDark),
    PERIWINKLE("Periwinkle", PeriwinkleLight, PeriwinkleDark),
    INK_AND_SAGE("Ink and sage", InkAndSageLight, InkAndSageDark),
    CLAY("Clay", ClayLight, ClayDark),
    ROSE("Rose", RoseLight, RoseDark),
}

private val CoralLight = SnippleColors(
    surfacePage = Color(0xFFFFFFFF),
    surfaceRaised = Color(0xFFF7F7F7),
    textPrimary = Color(0xFF222222),
    textSecondary = Color(0xFF6A6A6A),
    line = Color(0xFFEBEBEB),
    actionPrimaryBg = Color(0xFFCF3440),
    actionPrimaryText = Color(0xFFFFFFFF),
    mark = Color(0xFFF2545B),
    highlightBg = Color(0xFFFFF1A6),
    highlightText = Color(0xFF222222),
    accentText = Color(0xFFC8323D),
    focusRing = Color(0xFF222222),
    danger = Color(0xFFB42318),
)

private val CoralDark = SnippleColors(
    surfacePage = Color(0xFF151313),
    surfaceRaised = Color(0xFF1F1C1C),
    textPrimary = Color(0xFFF5F2F2),
    textSecondary = Color(0xFFA8A2A2),
    line = Color(0xFF332E2E),
    actionPrimaryBg = Color(0xFFFF6B70),
    actionPrimaryText = Color(0xFF151313),
    mark = Color(0xFFF2545B),
    highlightBg = Color(0xFF5A4B0E),
    highlightText = Color(0xFFF5F2F2),
    accentText = Color(0xFFFF8A8F),
    focusRing = Color(0xFFF5F2F2),
    danger = Color(0xFFF2B8B5),
)

private val LampLight = SnippleColors(
    surfacePage = Color(0xFFFAF8F5),
    surfaceRaised = Color(0xFFFFFFFF),
    textPrimary = Color(0xFF221E1A),
    textSecondary = Color(0xFF6E6760),
    line = Color(0xFFEAE5DF),
    actionPrimaryBg = Color(0xFF221E1A),
    actionPrimaryText = Color(0xFFFFFFFF),
    mark = Color(0xFFFFB547),
    highlightBg = Color(0xFFFFE2BD),
    highlightText = Color(0xFF221E1A),
    accentText = Color(0xFF9A4F00),
    focusRing = Color(0xFF221E1A),
    danger = Color(0xFFB3261E),
)

private val LampDark = SnippleColors(
    surfacePage = Color(0xFF171411),
    surfaceRaised = Color(0xFF221E1A),
    textPrimary = Color(0xFFF5EFE8),
    textSecondary = Color(0xFFABA299),
    line = Color(0xFF383029),
    actionPrimaryBg = Color(0xFFF5EFE8),
    actionPrimaryText = Color(0xFF171411),
    mark = Color(0xFFFFB547),
    highlightBg = Color(0xFF5C3A12),
    highlightText = Color(0xFFF5EFE8),
    accentText = Color(0xFFFFB547),
    focusRing = Color(0xFFF5EFE8),
    danger = Color(0xFFF2B8B5),
)

private val NightLight = SnippleColors(
    surfacePage = Color(0xFFF6F5F2),
    surfaceRaised = Color(0xFFFFFFFF),
    textPrimary = Color(0xFF141412),
    textSecondary = Color(0xFF67655F),
    line = Color(0xFFE5E3DE),
    actionPrimaryBg = Color(0xFF141412),
    actionPrimaryText = Color(0xFFFFFFFF),
    mark = Color(0xFFFFE14D),
    highlightBg = Color(0xFFFFF1A6),
    highlightText = Color(0xFF141412),
    accentText = Color(0xFF8A5A00),
    focusRing = Color(0xFF141412),
    danger = Color(0xFFB3261E),
)

private val NightDark = SnippleColors(
    surfacePage = Color(0xFF0E0E0D),
    surfaceRaised = Color(0xFF1A1A18),
    textPrimary = Color(0xFFF4F3EE),
    textSecondary = Color(0xFFA3A19A),
    line = Color(0xFF2C2B28),
    actionPrimaryBg = Color(0xFFFFE14D),
    actionPrimaryText = Color(0xFF0E0E0D),
    mark = Color(0xFFFFE14D),
    highlightBg = Color(0xFFFFE14D),
    highlightText = Color(0xFF0E0E0D),
    accentText = Color(0xFFFFE14D),
    focusRing = Color(0xFFF4F3EE),
    danger = Color(0xFFF2B8B5),
)

private val PeriwinkleLight = SnippleColors(
    surfacePage = Color(0xFFFAFAFB),
    surfaceRaised = Color(0xFFFFFFFF),
    textPrimary = Color(0xFF18181F),
    textSecondary = Color(0xFF64647A),
    line = Color(0xFFE6E6EE),
    actionPrimaryBg = Color(0xFF18181F),
    actionPrimaryText = Color(0xFFFFFFFF),
    mark = Color(0xFF5A5FD8),
    highlightBg = Color(0xFFE4E5FF),
    highlightText = Color(0xFF18181F),
    accentText = Color(0xFF4A4FC4),
    focusRing = Color(0xFF18181F),
    danger = Color(0xFFB3261E),
)

private val PeriwinkleDark = SnippleColors(
    surfacePage = Color(0xFF131419),
    surfaceRaised = Color(0xFF1D1E25),
    textPrimary = Color(0xFFEEEEF5),
    textSecondary = Color(0xFFA2A3B5),
    line = Color(0xFF30313B),
    actionPrimaryBg = Color(0xFFEEEEF5),
    actionPrimaryText = Color(0xFF131419),
    mark = Color(0xFF9DA2FF),
    highlightBg = Color(0xFF2E3170),
    highlightText = Color(0xFFEEEEF5),
    accentText = Color(0xFFB5B9FF),
    focusRing = Color(0xFFEEEEF5),
    danger = Color(0xFFF2B8B5),
)

private val InkAndSageLight = SnippleColors(
    surfacePage = Color(0xFFFFFFFF),
    surfaceRaised = Color(0xFFF7F7F7),
    textPrimary = Color(0xFF111111),
    textSecondary = Color(0xFF6A6A6A),
    line = Color(0xFFEBEBEB),
    actionPrimaryBg = Color(0xFF111111),
    actionPrimaryText = Color(0xFFFFFFFF),
    mark = Color(0xFF111111),
    highlightBg = Color(0xFFE3F0E6),
    highlightText = Color(0xFF111111),
    accentText = Color(0xFF2F5A3F),
    focusRing = Color(0xFF111111),
    danger = Color(0xFFB3261E),
)

private val InkAndSageDark = SnippleColors(
    surfacePage = Color(0xFF121212),
    surfaceRaised = Color(0xFF1C1C1C),
    textPrimary = Color(0xFFF2F2F2),
    textSecondary = Color(0xFFA0A0A0),
    line = Color(0xFF2C2C2C),
    actionPrimaryBg = Color(0xFFF2F2F2),
    actionPrimaryText = Color(0xFF121212),
    mark = Color(0xFFF2F2F2),
    highlightBg = Color(0xFF1F3A2A),
    highlightText = Color(0xFFF2F2F2),
    accentText = Color(0xFF9CCBAA),
    focusRing = Color(0xFFF2F2F2),
    danger = Color(0xFFF2B8B5),
)

private val ClayLight = SnippleColors(
    surfacePage = Color(0xFFFBF8F5),
    surfaceRaised = Color(0xFFFFFFFF),
    textPrimary = Color(0xFF26211E),
    textSecondary = Color(0xFF6F6660),
    line = Color(0xFFECE5DF),
    actionPrimaryBg = Color(0xFF26211E),
    actionPrimaryText = Color(0xFFFFFFFF),
    mark = Color(0xFFC0582F),
    highlightBg = Color(0xFFF7DDD0),
    highlightText = Color(0xFF26211E),
    accentText = Color(0xFFA34A26),
    focusRing = Color(0xFF26211E),
    danger = Color(0xFFB3261E),
)

private val ClayDark = SnippleColors(
    surfacePage = Color(0xFF1A1715),
    surfaceRaised = Color(0xFF25211E),
    textPrimary = Color(0xFFF5EEE8),
    textSecondary = Color(0xFFADA39B),
    line = Color(0xFF3A332E),
    actionPrimaryBg = Color(0xFFF5EEE8),
    actionPrimaryText = Color(0xFF1A1715),
    mark = Color(0xFFE07A55),
    highlightBg = Color(0xFF5A2E1C),
    highlightText = Color(0xFFF5EEE8),
    accentText = Color(0xFFE8957A),
    focusRing = Color(0xFFF5EEE8),
    danger = Color(0xFFF2B8B5),
)

private val RoseLight = SnippleColors(
    surfacePage = Color(0xFFFDFAFA),
    surfaceRaised = Color(0xFFFFFFFF),
    textPrimary = Color(0xFF1F1A1B),
    textSecondary = Color(0xFF6B6264),
    line = Color(0xFFEEE4E6),
    actionPrimaryBg = Color(0xFF1F1A1B),
    actionPrimaryText = Color(0xFFFFFFFF),
    mark = Color(0xFFE8384F),
    highlightBg = Color(0xFFFFE1E5),
    highlightText = Color(0xFF1F1A1B),
    accentText = Color(0xFFB4233A),
    focusRing = Color(0xFF1F1A1B),
    danger = Color(0xFFB3261E),
)

private val RoseDark = SnippleColors(
    surfacePage = Color(0xFF171314),
    surfaceRaised = Color(0xFF201B1C),
    textPrimary = Color(0xFFF5ECEE),
    textSecondary = Color(0xFFA89C9E),
    line = Color(0xFF3A3133),
    actionPrimaryBg = Color(0xFFF5ECEE),
    actionPrimaryText = Color(0xFF171314),
    mark = Color(0xFFE8384F),
    highlightBg = Color(0xFF5A1A24),
    highlightText = Color(0xFFF5ECEE),
    accentText = Color(0xFFFF8A9A),
    focusRing = Color(0xFFF5ECEE),
    danger = Color(0xFFF2B8B5),
)
