package com.caygnus.snipple.item.ui

import android.os.Build
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import com.caygnus.snipple.item.ItemCard
import com.caygnus.snipple.item.Thumb
import com.caygnus.snipple.platform.PlatformInfo

@Composable
fun RevealableCard(
    card: ItemCard,
    platforms: List<PlatformInfo>,
    revealed: Set<String>,
    onReveal: (String) -> Unit,
    onOpen: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    val isRevealed = card.id in revealed
    val hidden = card.sensitive && !isRevealed
    ItemCardView(
        card = card,
        platform = platforms.firstOrNull { it.slug == card.platform } ?: PlatformInfo(card.platform, card.platform, ""),
        thumb = Thumb.of(card, isRevealed, Build.VERSION.SDK_INT),
        selected = false,
        sensitiveHidden = hidden,
        onClick = { if (hidden) onReveal(card.id) else onOpen(card.id) },
        onLongClick = {},
        modifier = modifier,
    )
}
