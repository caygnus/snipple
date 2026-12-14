package com.caygnus.snipple.analytics

enum class AnalyticsEvent(val named: String) {
    SHARE_SAVED("share_saved"),
    SEARCH_MODE_CHANGED("search_mode_changed"),
    ASK_SENT("ask_sent"),
    COLLECTION_PUBLISHED("collection_published"),
    IMPORT_STARTED("import_started"),
    EXPORT_DOWNLOADED("export_downloaded"),
    UPGRADE_TAPPED("upgrade_tapped"),
    PUSH_PERMISSION_ANSWERED("push_permission_answered"),
}
