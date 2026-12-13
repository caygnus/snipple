package com.caygnus.snipple.link

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.MutablePreferences
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import com.caygnus.snipple.log.Logger
import java.io.IOException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

class PendingLinks(private val preferences: DataStore<Preferences>, private val scope: CoroutineScope) {
    private val inOrder = Dispatchers.IO.limitedParallelism(1)
    private val pending = MutableStateFlow<LinkIntent?>(null)

    val next: Flow<LinkIntent> = pending.filterNotNull()

    fun open(link: LinkIntent) {
        pending.value = link
        val saved = link.target.toLink()
        if (link.fromPush || saved == null) return
        save { it[SAVED] = saved }
    }

    fun taken(link: LinkIntent) {
        pending.compareAndSet(link, null)
        save { if (it[SAVED] == link.target.toLink()) it.remove(SAVED) }
    }

    fun restore() {
        scope.launch(inOrder) {
            try {
                val saved = preferences.data.first()[SAVED] ?: return@launch
                pending.compareAndSet(null, LinkIntent(LinkTarget.parse(saved), fromPush = false, notificationId = null))
            } catch (unread: IOException) {
                Logger.w(unread, tag = TAG) { "pending link not restored" }
            }
        }
    }

    private fun save(change: (MutablePreferences) -> Unit) {
        scope.launch(inOrder) {
            try {
                preferences.edit(change)
            } catch (unsaved: IOException) {
                Logger.w(unsaved, tag = TAG) { "pending link not saved" }
            }
        }
    }

    private companion object {
        const val TAG = "Links"
        val SAVED = stringPreferencesKey("pending_link")
    }
}
