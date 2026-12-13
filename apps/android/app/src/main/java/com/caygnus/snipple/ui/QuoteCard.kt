package com.caygnus.snipple.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import com.caygnus.snipple.ui.theme.quoteStyleFor

@Composable
fun QuoteCard(before: String, match: String, after: String, title: String, caption: String, description: String, modifier: Modifier = Modifier) {
    val colors = SnippleTheme.colors
    val shape = RoundedCornerShape(16.dp)
    val quote = before + match + after
    Column(
        modifier
            .fillMaxWidth()
            .background(colors.surfaceRaised, shape)
            .border(1.dp, colors.line, shape)
            .padding(16.dp)
            .semantics(mergeDescendants = true) { contentDescription = description },
    ) {
        Text(
            buildAnnotatedString {
                append("“$before")
                withStyle(SpanStyle(background = colors.highlightBg, color = colors.highlightText)) { append(match) }
                append("$after”")
            },
            style = quoteStyleFor(quote),
            color = colors.textPrimary,
            maxLines = 4,
        )
        Spacer(Modifier.height(14.dp))
        Text(title, style = SnippleTypography.label.copy(fontWeight = FontWeight.SemiBold), color = colors.textPrimary, maxLines = 1)
        Text(caption, style = SnippleTypography.caption, color = colors.textSecondary)
    }
}
