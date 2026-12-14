package com.caygnus.snipple.resurface.ui

import android.os.Build
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.item.ItemCard
import com.caygnus.snipple.item.Thumb
import com.caygnus.snipple.item.ui.ItemCardView
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale

private val DayMonth: DateTimeFormatter = DateTimeFormatter.ofPattern("d MMMM", Locale.ENGLISH)

internal fun dayMonth(instant: Instant): String = DayMonth.format(instant.atZone(ZoneId.systemDefault()))

@Composable
internal fun ResurfaceCard(
    card: ItemCard,
    platforms: List<PlatformInfo>,
    caption: String?,
    action: String,
    actionEnabled: Boolean,
    onAction: () -> Unit,
    onOpen: (String) -> Unit,
) {
    var revealed by rememberSaveable(card.id) { mutableStateOf(false) }
    val hidden = card.sensitive && !revealed
    Column(Modifier.padding(bottom = 8.dp)) {
        ItemCardView(
            card = card,
            platform = platforms.firstOrNull { it.slug == card.platform } ?: PlatformInfo(card.platform, card.platform, ""),
            thumb = Thumb.of(card, revealed, Build.VERSION.SDK_INT),
            selected = false,
            sensitiveHidden = hidden,
            onClick = { if (hidden) revealed = true else onOpen(card.id) },
            onLongClick = {},
        )
        if (caption != null) {
            Text(caption, style = SnippleTypography.caption, color = SnippleTheme.colors.textSecondary, modifier = Modifier.padding(horizontal = 10.dp, vertical = 2.dp))
        }
        SecondaryButton(action, onClick = onAction, enabled = actionEnabled, modifier = Modifier.padding(horizontal = 10.dp, vertical = 4.dp))
    }
}
