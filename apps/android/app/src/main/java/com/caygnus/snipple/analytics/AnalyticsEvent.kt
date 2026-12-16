package com.caygnus.snipple.analytics

enum class AnalyticsEvent(val named: String) {
    SEARCH_MODE_CHANGED("search_mode_changed"),
    COLLECTION_PUBLISHED("collection_published"),
    EXPORT_DOWNLOADED("export_downloaded"),
    UPGRADE_TAPPED("upgrade_tapped"),
    PUSH_PERMISSION_ANSWERED("push_permission_answered"),
}
