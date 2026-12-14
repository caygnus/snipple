package com.caygnus.snipple.imports.ui

import android.content.ContentResolver
import android.net.Uri
import android.provider.OpenableColumns
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.fromHtml
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caygnus.snipple.R
import com.caygnus.snipple.imports.ContentBody
import com.caygnus.snipple.imports.Import
import com.caygnus.snipple.imports.ImportViewModel
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.platform.ui.PlatformIcons
import com.caygnus.snipple.ui.PrimaryButton
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

private const val SNIPPLE = "snipple"

@Composable
fun ImportScreen(viewModel: ImportViewModel, platforms: List<PlatformInfo>, onBack: () -> Unit) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val resolver = androidx.compose.ui.platform.LocalContext.current.contentResolver
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { uri ->
        if (uri != null) {
            val (name, size) = resolver.describe(uri)
            viewModel.upload(name, size, ContentBody(resolver, uri, size))
        }
    }
    val colors = SnippleTheme.colors
    Column(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        IconButton(onClick = onBack, Modifier.padding(8.dp)) {
            Icon(painterResource(R.drawable.ic_back), contentDescription = stringResource(R.string.item_back), tint = colors.textPrimary)
        }
        LazyColumn(
            contentPadding = androidx.compose.foundation.layout.PaddingValues(horizontal = 24.dp, vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            item { Text(stringResource(R.string.import_title), style = SnippleTypography.title, color = colors.textPrimary) }
            item { Text(stringResource(R.string.import_intro), style = SnippleTypography.body, color = colors.textSecondary) }
            if (state.waiting) {
                item(key = "waiting") {
                    Card {
                        Text(stringResource(R.string.import_waiting_title), style = SnippleTypography.heading, color = colors.textPrimary)
                        Text(stringResource(R.string.import_waiting_body), style = SnippleTypography.body, color = colors.textSecondary)
                    }
                }
            }
            state.current?.let { current -> item(key = "current") { ImportRow(current, platforms) } }
            item {
                PrimaryButton(
                    stringResource(if (state.uploading) R.string.import_uploading else R.string.import_choose),
                    onClick = { picker.launch(arrayOf("*/*")) },
                    working = state.uploading,
                )
            }
            state.error?.let { error -> item(key = "error") { Text(stringResource(error), style = SnippleTypography.body, color = colors.danger) } }
            item { Html(R.string.import_how, colors.textSecondary) }
            item { Steps(R.string.import_label_instagram, R.string.import_instagram) }
            item { Html(R.string.import_instagram_warning, colors.textPrimary) }
            item { Text(stringResource(R.string.import_instagram_pace), style = SnippleTypography.caption, color = colors.textSecondary) }
            item { SecondaryButton(stringResource(R.string.import_requested), onClick = viewModel::requested, enabled = !state.waiting) }
            item { Steps(R.string.import_label_tiktok, R.string.import_tiktok) }
            item { Steps(R.string.import_label_youtube, R.string.import_youtube) }
            item { Steps(R.string.import_label_linkedin, R.string.import_linkedin) }
            item { Steps(R.string.import_label_other, R.string.import_other) }
            if (state.past.isNotEmpty()) {
                item { Text(stringResource(R.string.import_past), style = SnippleTypography.heading, color = colors.textPrimary) }
                items(state.past, key = { it.id }) { ImportRow(it, platforms) }
            }
        }
    }
}

@Composable
private fun Steps(label: Int, steps: Int) {
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(stringResource(label), style = SnippleTypography.heading, color = SnippleTheme.colors.textPrimary)
        Html(steps, SnippleTheme.colors.textSecondary)
    }
}

@Composable
private fun Html(res: Int, color: androidx.compose.ui.graphics.Color) {
    Text(AnnotatedString.fromHtml(stringResource(res)), style = SnippleTypography.body, color = color)
}

@Composable
private fun Card(content: @Composable () -> Unit) {
    val colors = SnippleTheme.colors
    val shape = RoundedCornerShape(16.dp)
    Column(
        Modifier.fillMaxWidth().background(colors.surfaceRaised, shape).border(1.dp, colors.line, shape).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) { content() }
}

@Composable
private fun ImportRow(item: Import, platforms: List<PlatformInfo>) {
    val colors = SnippleTheme.colors
    val name = if (item.platform == SNIPPLE) stringResource(R.string.import_snipple_file) else platforms.firstOrNull { it.slug == item.platform }?.name ?: item.platform
    val line = item.line?.let { stringResource(it, *item.lineArgs) } ?: item.error.orEmpty()
    Card {
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(painterResource(PlatformIcons.of(item.platform)), contentDescription = null, tint = colors.textPrimary, modifier = Modifier.size(24.dp))
            Column {
                Text(name, style = SnippleTypography.label, color = colors.textPrimary)
                Text(item.filename, style = SnippleTypography.caption, color = colors.textSecondary)
            }
        }
        if (!item.finished) {
            LinearProgressIndicator(progress = { item.fraction }, color = colors.actionPrimaryBg, trackColor = colors.line, modifier = Modifier.fillMaxWidth())
        }
        Text(line, style = SnippleTypography.body, color = if (item.status == "failed") colors.danger else colors.textSecondary)
    }
}

private fun ContentResolver.describe(uri: Uri): Pair<String, Long?> =
    query(uri, arrayOf(OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE), null, null, null)?.use { cursor ->
        if (!cursor.moveToFirst()) return@use null
        val name = cursor.getColumnIndex(OpenableColumns.DISPLAY_NAME).takeIf { it >= 0 }?.let(cursor::getString)
        val size = cursor.getColumnIndex(OpenableColumns.SIZE).takeIf { it >= 0 && !cursor.isNull(it) }?.let(cursor::getLong)
        (name ?: "export") to size
    } ?: ("export" to null)
