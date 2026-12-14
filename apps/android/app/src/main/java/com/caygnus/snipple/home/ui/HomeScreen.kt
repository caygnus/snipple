package com.caygnus.snipple.home.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.R
import com.caygnus.snipple.ask.AskViewModel
import com.caygnus.snipple.cleanup.CleanupOfferViewModel
import com.caygnus.snipple.collection.CollectionsViewModel
import com.caygnus.snipple.find.FindViewModel
import com.caygnus.snipple.find.ui.FindScreen
import com.caygnus.snipple.home.HomeTab
import com.caygnus.snipple.item.LibraryViewModel
import com.caygnus.snipple.item.ui.LibraryScreen
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.StateFlow

@Composable
fun HomeScreen(
    tab: HomeTab,
    find: FindViewModel,
    ask: AskViewModel,
    library: LibraryViewModel,
    folders: CollectionsViewModel,
    cleanupOffer: CleanupOfferViewModel,
    platforms: StateFlow<List<PlatformInfo>>,
    importWaiting: Flow<Boolean>,
    onOpen: (String) -> Unit,
    onFolders: () -> Unit,
    onCleanup: () -> Unit,
    onImport: () -> Unit,
    onUpgrade: () -> Unit,
    you: @Composable () -> Unit,
) {
    var selected by rememberSaveable(tab) { mutableStateOf(tab) }
    val platformList by platforms.collectAsStateWithLifecycle()
    val waitingForImport by importWaiting.collectAsStateWithLifecycle(false)
    val offerCleanup by cleanupOffer.show.collectAsStateWithLifecycle()
    Column(Modifier.fillMaxSize()) {
        Box(Modifier.weight(1f).fillMaxWidth().consumeWindowInsets(WindowInsets.navigationBars)) {
            when (selected) {
                HomeTab.FIND -> FindScreen(find, ask, platformList, onOpen, onUpgrade, offerCleanup, onCleanup, cleanupOffer::dismiss, waitingForImport, onImport)
                HomeTab.LIBRARY -> LibraryScreen(library, platformList, folders, onOpen, onFolders, onCleanup)
                HomeTab.YOU -> you()
            }
        }
        TabBar(selected) { selected = it }
    }
}

@Composable
private fun TabBar(selected: HomeTab, onSelect: (HomeTab) -> Unit) {
    val colors = SnippleTheme.colors
    Column(Modifier.fillMaxWidth().background(colors.surfacePage).navigationBarsPadding()) {
        HorizontalDivider(color = colors.line)
        Row(Modifier.fillMaxWidth().height(72.dp), horizontalArrangement = Arrangement.SpaceEvenly) {
            HomeTab.entries.forEach { tab ->
                val active = tab == selected
                Column(
                    Modifier.weight(1f).fillMaxSize().selectable(active, role = Role.Tab, onClick = { onSelect(tab) }),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.Center,
                ) {
                    Box(
                        Modifier.width(56.dp).height(30.dp).clip(RoundedCornerShape(15.dp)).background(if (active) colors.textPrimary.copy(alpha = SELECTED_ALPHA) else colors.surfacePage),
                        contentAlignment = Alignment.Center,
                    ) {
                        Icon(painterResource(tab.icon(active)), contentDescription = null, tint = colors.textPrimary, modifier = Modifier.size(24.dp))
                    }
                    Text(
                        stringResource(tab.label()),
                        style = SnippleTypography.caption,
                        color = if (active) colors.textPrimary else colors.textSecondary,
                        modifier = Modifier.padding(top = 4.dp),
                    )
                }
            }
        }
    }
}

private fun HomeTab.icon(active: Boolean): Int = when (this) {
    HomeTab.FIND -> if (active) R.drawable.ic_tab_find_filled else R.drawable.ic_tab_find
    HomeTab.LIBRARY -> if (active) R.drawable.ic_tab_library_filled else R.drawable.ic_tab_library
    HomeTab.YOU -> if (active) R.drawable.ic_tab_you_filled else R.drawable.ic_tab_you
}

private fun HomeTab.label(): Int = when (this) {
    HomeTab.FIND -> R.string.tab_find
    HomeTab.LIBRARY -> R.string.tab_library
    HomeTab.YOU -> R.string.tab_you
}

private const val SELECTED_ALPHA = 0.08f
