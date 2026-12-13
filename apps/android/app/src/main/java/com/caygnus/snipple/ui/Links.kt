package com.caygnus.snipple.ui

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import androidx.browser.customtabs.CustomTabsIntent
import androidx.core.net.toUri
import com.caygnus.snipple.R
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.snackbar.SnackbarKind
import com.caygnus.snipple.snackbar.Snackbars

val Uri.isWeb: Boolean get() = scheme == "http" || scheme == "https"

object Links {
    fun open(context: Context, url: String) {
        val uri = url.toUri()
        if (!uri.isWeb) {
            Logger.w(tag = "Links") { "refused a link that is not http or https" }
            return
        }
        if (openInApp(context, uri) || browse(context, url)) return
        Snackbars.show(SnackbarKind.Error, R.string.link_no_app)
    }

    private fun openInApp(context: Context, uri: Uri): Boolean {
        val app = Intent(Intent.ACTION_VIEW, uri).addCategory(Intent.CATEGORY_BROWSABLE)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            app.addFlags(Intent.FLAG_ACTIVITY_REQUIRE_NON_BROWSER)
        } else {
            val packages = context.packageManager
            val handler = packages.resolveActivity(app, PackageManager.MATCH_DEFAULT_ONLY)?.activityInfo?.packageName ?: return false
            val browsing = Intent(Intent.ACTION_VIEW, "https://example.com".toUri()).addCategory(Intent.CATEGORY_BROWSABLE)
            val browsers = packages.queryIntentActivities(browsing, PackageManager.MATCH_ALL).map { it.activityInfo.packageName }.toSet()
            val chooser = handler == "android"
            if (chooser || handler in browsers) return false
        }
        return try {
            context.startActivity(app)
            true
        } catch (none: ActivityNotFoundException) {
            false
        }
    }

    fun browse(context: Context, url: String): Boolean =
        try {
            CustomTabsIntent.Builder().setShowTitle(true).build().launchUrl(context, url.toUri())
            true
        } catch (missing: ActivityNotFoundException) {
            Logger.w(missing, tag = "Links") { "no browser opens a link" }
            false
        }

    fun copy(context: Context, url: String) {
        if (!Clipboard.copy(context, context.getString(R.string.link_clip_label), url)) return
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) Snackbars.show(SnackbarKind.Success, R.string.copied)
    }

    fun share(context: Context, url: String) {
        val send = Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, url)
        try {
            context.startActivity(Intent.createChooser(send, null))
        } catch (missing: ActivityNotFoundException) {
            Logger.w(missing, tag = "Links") { "no app shares a link" }
        }
    }
}
