package com.caygnus.snipple.item.ui

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.R
import com.caygnus.snipple.item.ItemCard
import com.caygnus.snipple.item.Thumb
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.platform.ui.PlatformIcons
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@OptIn(ExperimentalFoundationApi::class)
@Composable
fun ItemCardView(
    card: ItemCard,
    platform: PlatformInfo,
    thumb: Thumb,
    selected: Boolean,
    sensitiveHidden: Boolean,
    onClick: () -> Unit,
    onLongClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val colors = SnippleTheme.colors
    val shape = RoundedCornerShape(12.dp)
    val gone = stringResource(R.string.save_original_deleted)
    val sensitive = stringResource(R.string.save_sensitive)
    val meta = listOfNotNull(
        platform.name,
        card.author?.let { it.name ?: it.handle },
        gone.takeIf { card.sourceGoneAt != null },
        sensitive.takeIf { sensitiveHidden },
    ).joinToString(" · ")
    Row(
        modifier
            .fillMaxWidth()
            .clip(shape)
            .then(if (selected) Modifier.border(2.dp, colors.textPrimary, shape) else Modifier)
            .combinedClickable(onClick = onClick, onLongClick = onLongClick)
            .semantics { this.selected = selected }
            .padding(horizontal = 10.dp, vertical = 10.dp),
        horizontalArrangement = Arrangement.spacedBy(12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Thumbnail(thumb, Modifier.size(width = 48.dp, height = 64.dp))
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(
                card.title ?: card.url,
                style = SnippleTypography.label,
                color = colors.textPrimary,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.Top) {
                Icon(
                    painterResource(PlatformIcons.of(card.platform)),
                    contentDescription = null,
                    tint = colors.textSecondary,
                    modifier = Modifier.padding(top = 1.dp).size(16.dp),
                )
                Text(meta, style = SnippleTypography.caption, color = colors.textSecondary, maxLines = 2, overflow = TextOverflow.Ellipsis)
            }
        }
        if (selected) {
            Box(Modifier.size(24.dp).background(colors.actionPrimaryBg, CircleShape), contentAlignment = Alignment.Center) {
                Icon(painterResource(R.drawable.ic_check), contentDescription = null, tint = colors.actionPrimaryText, modifier = Modifier.size(16.dp))
            }
        }
    }
}
