package com.caygnus.snipple.share

import com.caygnus.snipple.analytics.Analytics
import com.caygnus.snipple.analytics.AnalyticsEvent
import com.caygnus.snipple.api.ApiError
import com.caygnus.snipple.item.CreateItemRequest
import com.caygnus.snipple.item.ItemsApi
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.resurface.ResurfaceApi
import kotlinx.coroutines.CancellationException
import java.io.IOException
import java.time.Instant

class ShareSaver(
    private val items: ItemsApi,
    private val resurface: ResurfaceApi,
    private val token: suspend () -> String?,
    private val pending: PendingShare,
    private val queue: ShareQueue,
    private val onSaved: suspend () -> Unit = {},
) {
    suspend fun save(share: SharedText): ShareState {
        if (share.url.length > SharedText.MAX_URL) return ShareState.TooLong
        if (token() == null) return signedOut(share)
        return try {
            val created = items.create(CreateItemRequest(share.url, share.text, SOURCE_APP))
            onSaved()
            Analytics.track(AnalyticsEvent.SHARE_SAVED)
            ShareState.Saved(created.duplicate, created.requeued, created.restored, created.item.status, created.item.id, created.item.savedAt)
        } catch (failed: ApiError) {
            when (failed.status) {
                401 -> signedOut(share)
                429 -> ShareState.RateLimited
                400, 422 -> ShareState.Failed(retrying = false)
                in 500..599 -> queued(share)
                else -> failed(failed)
            }
        } catch (failed: IOException) {
            queued(share)
        } catch (cancelled: CancellationException) {
            throw cancelled
        } catch (failed: Exception) {
            failed(failed)
        }
    }

    suspend fun addWhy(state: ShareState, chip: WhyChip, remindAt: Instant?) {
        when (state) {
            is ShareState.Saved -> {
                items.updateNote(state.itemId, chip.words)
                remindAt?.let { resurface.createReminder(state.itemId, dueAt = it) }
            }
            is ShareState.Queued -> queue.annotate(state.entryId, chip.words, remindAt)
            else -> Unit
        }
    }

    suspend fun savePending(): ShareState? {
        val share = pending.take() ?: return null
        val state = save(share)
        if (state is ShareState.RateLimited || (state is ShareState.Failed && state.retrying)) pending.hold(share)
        return state
    }

    private suspend fun signedOut(share: SharedText): ShareState {
        pending.hold(share)
        return ShareState.SignedOut
    }

    private suspend fun queued(share: SharedText): ShareState = ShareState.Queued(queue.add(share))

    private fun failed(cause: Exception): ShareState {
        Logger.w(cause, tag = TAG) { "share not saved" }
        return ShareState.Failed(retrying = true)
    }

    private companion object {
        const val TAG = "Share"
        const val SOURCE_APP = "app"
    }
}
