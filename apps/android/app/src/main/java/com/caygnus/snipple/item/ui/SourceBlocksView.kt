package com.caygnus.snipple.item.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.R
import com.caygnus.snipple.item.ItemDetail
import com.caygnus.snipple.item.LinkRow
import com.caygnus.snipple.item.QuoteBlock
import com.caygnus.snipple.item.QuoteKind
import com.caygnus.snipple.item.SourceBlocks
import com.caygnus.snipple.ui.Links
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
fun SourceBlocksView(item: ItemDetail, modifier: Modifier = Modifier) {
    val card = SourceBlocks.card(item)
    val quotes = SourceBlocks.quotes(item)
    val gone = item.sourceGoneAt != null
    if (card == null && quotes.isEmpty() && !gone) return
    Column(modifier, verticalArrangement = Arrangement.spacedBy(12.dp)) {
        card?.let { LinkRowView(it) }
        quotes.forEach { QuoteBlockView(it) }
        if (gone) Text(stringResource(R.string.item_original_gone), style = SnippleTypography.caption, color = SnippleTheme.colors.textSecondary)
    }
}

@Composable
private fun LinkRowView(row: LinkRow) {
    val colors = SnippleTheme.colors
    val context = LocalContext.current
    val shape = RoundedCornerShape(12.dp)
    Column(
        Modifier
            .fillMaxWidth()
            .clip(shape)
            .background(colors.surfaceRaised)
            .border(1.dp, colors.line, shape)
            .then(row.url?.let { url -> Modifier.clickable(role = Role.Button) { Links.open(context, url) } } ?: Modifier)
            .heightIn(min = 48.dp)
            .padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        row.title?.let { Text(it, style = SnippleTypography.label, color = colors.textPrimary, maxLines = 2, overflow = TextOverflow.Ellipsis) }
        row.description?.let { Text(it, style = SnippleTypography.body, color = colors.textPrimary, maxLines = 3, overflow = TextOverflow.Ellipsis) }
        row.url?.let { Text(it, style = SnippleTypography.caption, color = colors.textSecondary, maxLines = 1, overflow = TextOverflow.Ellipsis) }
    }
}

@Composable
private fun QuoteBlockView(block: QuoteBlock) {
    val colors = SnippleTheme.colors
    val context = LocalContext.current
    val label = stringResource(if (block.kind == QuoteKind.QUOTING) R.string.item_quoting else R.string.item_replying_to)
    Row(
        Modifier
            .fillMaxWidth()
            .height(IntrinsicSize.Min)
            .then(block.url?.let { url -> Modifier.clickable(role = Role.Button) { Links.open(context, url) } } ?: Modifier)
            .heightIn(min = 48.dp),
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Box(Modifier.width(3.dp).fillMaxHeight().background(colors.line))
        Column(Modifier.weight(1f).padding(vertical = 4.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(
                listOfNotNull(label, block.handle?.let { "@$it" }).joinToString(" · "),
                style = SnippleTypography.caption,
                color = colors.textSecondary,
            )
            block.text?.let { ExpandableText(it, collapsedLines = 4) }
        }
    }
}
