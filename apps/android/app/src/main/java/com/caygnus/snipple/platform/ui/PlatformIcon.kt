package com.caygnus.snipple.platform.ui

import androidx.annotation.DrawableRes
import com.caygnus.snipple.R

object PlatformIcons {
    @DrawableRes
    fun of(slug: String): Int = when (slug) {
        "instagram" -> R.drawable.ic_platform_instagram
        "tiktok" -> R.drawable.ic_platform_tiktok
        "youtube" -> R.drawable.ic_platform_youtube
        "linkedin" -> R.drawable.ic_platform_linkedin
        "x" -> R.drawable.ic_platform_x
        "reddit" -> R.drawable.ic_platform_reddit
        "web" -> R.drawable.ic_platform_web
        else -> R.drawable.ic_platform_generic
    }
}
