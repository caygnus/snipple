package com.caygnus.snipple.settings.ui

import android.net.Uri
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.analytics.Analytics
import com.caygnus.snipple.analytics.AnalyticsEvent
import com.caygnus.snipple.R
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.settings.ExportFormat
import com.caygnus.snipple.settings.MeApi
import com.caygnus.snipple.snackbar.SnackbarKind
import com.caygnus.snipple.snackbar.Snackbars
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.IOException

@Composable
fun ExportRow(label: String, format: ExportFormat, me: MeApi, modifier: Modifier = Modifier) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val mime = if (format == ExportFormat.JSON) "application/json" else "text/csv"
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.CreateDocument(mime)) { target: Uri? ->
        if (target == null) return@rememberLauncherForActivityResult
        scope.launch {
            try {
                withContext(Dispatchers.IO) {
                    val sink = context.contentResolver.openOutputStream(target, "wt") ?: throw IOException("no output stream")
                    sink.use { me.export(format, it) }
                }
                Analytics.track(AnalyticsEvent.EXPORT_DOWNLOADED)
                Snackbars.show(SnackbarKind.Success, R.string.you_export_saved)
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                Logger.w(error, tag = "Export") { "export failed" }
                Snackbars.show(SnackbarKind.Error, R.string.you_export_failed)
            }
        }
    }
    Row(modifier.fillMaxWidth().heightIn(min = 48.dp).clickable { picker.launch("snipple-export.${format.query}") }, verticalAlignment = Alignment.CenterVertically) {
        Text(label, style = SnippleTypography.label, color = SnippleTheme.colors.textPrimary)
    }
}
