package com.caygnus.snipple.ui.theme

import androidx.compose.material3.Typography
import androidx.compose.ui.text.ExperimentalTextApi
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontVariation
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.em
import androidx.compose.ui.unit.sp
import com.caygnus.snipple.R

@OptIn(ExperimentalTextApi::class)
private fun hanken(weight: FontWeight) =
    Font(R.font.hanken_grotesk, weight, variationSettings = FontVariation.Settings(FontVariation.weight(weight.weight)))

val HankenGrotesk = FontFamily(
    hanken(FontWeight.Normal),
    hanken(FontWeight.Medium),
    hanken(FontWeight.SemiBold),
    hanken(FontWeight.Bold),
    hanken(FontWeight.ExtraBold),
)

val FrauncesItalic = FontFamily(Font(R.font.fraunces_italic_500, FontWeight.Medium, FontStyle.Italic))

val TiroDevanagariHindi = FontFamily(Font(R.font.tiro_devanagari_hindi, FontWeight.Normal))

object SnippleTypography {
    val display = TextStyle(fontFamily = HankenGrotesk, fontWeight = FontWeight.ExtraBold, fontSize = 40.sp, lineHeight = 44.sp, letterSpacing = (-0.03).em)
    val title = TextStyle(fontFamily = HankenGrotesk, fontWeight = FontWeight.Bold, fontSize = 28.sp, lineHeight = 32.sp, letterSpacing = (-0.03).em)
    val heading = TextStyle(fontFamily = HankenGrotesk, fontWeight = FontWeight.SemiBold, fontSize = 18.sp, lineHeight = 24.sp, letterSpacing = (-0.01).em)
    val body = TextStyle(fontFamily = HankenGrotesk, fontWeight = FontWeight.Normal, fontSize = 16.sp, lineHeight = 24.sp)
    val label = TextStyle(fontFamily = HankenGrotesk, fontWeight = FontWeight.SemiBold, fontSize = 15.sp, lineHeight = 20.sp)
    val caption = TextStyle(fontFamily = HankenGrotesk, fontWeight = FontWeight.Medium, fontSize = 13.sp, lineHeight = 18.sp)
    val quote = TextStyle(fontFamily = FrauncesItalic, fontWeight = FontWeight.Medium, fontStyle = FontStyle.Italic, fontSize = 20.sp, lineHeight = 26.sp)
    val quoteLarge = quote.copy(fontSize = 23.sp, lineHeight = 30.sp)
}

fun quoteStyleFor(text: String, large: Boolean = false): TextStyle {
    val base = if (large) SnippleTypography.quoteLarge else SnippleTypography.quote
    return if (text.any { it in DEVANAGARI }) base.copy(fontFamily = TiroDevanagariHindi, fontWeight = FontWeight.Normal, fontStyle = FontStyle.Normal) else base
}

private val DEVANAGARI = 'ऀ'..'ॿ'

internal val SnippleMaterialTypography = Typography().let { base ->
    fun TextStyle.hanken() = copy(fontFamily = HankenGrotesk)
    base.copy(
        displayLarge = SnippleTypography.display,
        displayMedium = base.displayMedium.hanken(),
        displaySmall = base.displaySmall.hanken(),
        headlineLarge = base.headlineLarge.hanken(),
        headlineMedium = SnippleTypography.title,
        headlineSmall = base.headlineSmall.hanken(),
        titleLarge = base.titleLarge.hanken(),
        titleMedium = SnippleTypography.heading,
        titleSmall = base.titleSmall.hanken(),
        bodyLarge = SnippleTypography.body,
        bodyMedium = SnippleTypography.body,
        bodySmall = SnippleTypography.caption,
        labelLarge = SnippleTypography.label,
        labelMedium = SnippleTypography.caption,
        labelSmall = base.labelSmall.hanken(),
    )
}
