package com.caygnus.snipple.item

sealed interface ItemBanner {
    data object Working : ItemBanner
    data class OverQuota(val upgrade: Boolean) : ItemBanner
    data class Blocked(val platform: String, val reason: String?) : ItemBanner
    data object Failed : ItemBanner
    data object NeedsRetry : ItemBanner

    companion object {
        fun of(item: ItemDetail, billingEnabled: Boolean): ItemBanner? = when (item.status) {
            ItemStatus.QUEUED, ItemStatus.FETCHING, ItemStatus.PROCESSING -> Working
            ItemStatus.OVER_QUOTA -> OverQuota(billingEnabled)
            ItemStatus.BLOCKED -> Blocked(item.platform, item.error)
            ItemStatus.FAILED -> Failed
            ItemStatus.NEEDS_RETRY -> NeedsRetry
            ItemStatus.READY -> null
        }
    }
}
