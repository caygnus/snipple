package com.caygnus.snipple.settings.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.BuildConfig
import com.caygnus.snipple.R
import com.caygnus.snipple.settings.DigestDay
import com.caygnus.snipple.settings.ExportFormat
import com.caygnus.snipple.settings.Me
import com.caygnus.snipple.settings.MeApi
import com.caygnus.snipple.settings.PlanAction
import com.caygnus.snipple.settings.Plan
import com.caygnus.snipple.settings.SettingsState
import com.caygnus.snipple.settings.TelegramState
import com.caygnus.snipple.settings.UsageView
import com.caygnus.snipple.snackbar.SnackbarKind
import com.caygnus.snipple.snackbar.Snackbars
import com.caygnus.snipple.ui.LoadFailed
import com.caygnus.snipple.ui.LoadingDots
import com.caygnus.snipple.ui.PrimaryButton
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import java.time.DayOfWeek
import java.time.LocalTime
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.time.format.TextStyle
import java.util.Locale

class SettingsActions(
    val retry: () -> Unit,
    val setDigestEnabled: (Boolean) -> Unit,
    val setDigestDay: (DayOfWeek) -> Unit,
    val setDigestHour: (Int) -> Unit,
    val useDeviceZone: () -> Unit,
    val openDigest: () -> Unit,
    val openReminders: () -> Unit,
    val openNotificationSettings: () -> Unit,
    val turnOnNotifications: () -> Unit,
    val copyPushToken: () -> Unit,
    val openImport: () -> Unit,
    val setAutoFile: (Boolean) -> Unit,
    val setShareUsage: (Boolean) -> Unit,
    val openAppearance: () -> Unit,
    val changeServer: () -> Unit,
    val signOut: () -> Unit,
    val pageRefusedShown: () -> Unit,
    val upgrade: () -> Unit,
    val managePlan: () -> Unit,
    val linkTelegram: () -> Unit,
    val unlinkTelegram: () -> Unit,
    val deleteAccount: () -> Unit,
)

@Composable
fun SettingsScreen(state: SettingsState, notificationsOn: Boolean, serverUrl: String, me: MeApi, actions: SettingsActions) {
    val user = state.me
    LaunchedEffect(state.failed) { if (state.failed && user != null) Snackbars.show(SnackbarKind.Error, R.string.library_failed) }
    LaunchedEffect(state.pageRefused) {
        if (state.pageRefused) {
            Snackbars.show(SnackbarKind.Error, R.string.page_refused)
            actions.pageRefusedShown()
        }
    }
    Box(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing)) {
        when {
            user != null -> Content(user, state, notificationsOn, serverUrl, me, actions)
            state.failed -> LoadFailed(stringResource(R.string.you_load_failed), actions.retry, Modifier.align(Alignment.Center))
            else -> LoadingDots(Modifier.align(Alignment.Center))
        }
    }
}

@Composable
private fun Content(me: Me, state: SettingsState, notificationsOn: Boolean, serverUrl: String, meApi: MeApi, actions: SettingsActions) {
    val colors = SnippleTheme.colors
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 16.dp)) {
        Text(me.email.orEmpty(), style = SnippleTypography.title, color = colors.textPrimary)
        Text(
            stringResource(if (me.plan == Plan.PAID) R.string.you_plan_plus else R.string.you_plan_free),
            style = SnippleTypography.body,
            color = colors.textSecondary,
        )
        state.usage?.let { Usage(it, state.plan, actions) }
        state.telegram?.let { Telegram(it, actions) }
        Group(R.string.you_notifications) {
            SwitchRow(R.string.you_digest_switch, me.digest.enabled, actions.setDigestEnabled)
            if (me.digest.enabled) {
                Picker(R.string.you_digest_day, DayOfWeek.entries.map(::dayName), dayName(DigestDay.fromApi(me.digest.day))) { actions.setDigestDay(DayOfWeek.entries[it]) }
                Picker(R.string.you_digest_hour, (0 until HOURS).map(::hourName), hourName(me.digest.hour)) { actions.setDigestHour(it) }
            }
            Text(stringResource(R.string.you_timezone, me.timezone), style = SnippleTypography.caption, color = colors.textSecondary, modifier = Modifier.padding(vertical = 8.dp))
            state.otherZone?.let { TextButton(onClick = actions.useDeviceZone) { Text(stringResource(R.string.you_timezone_use, it), color = colors.textPrimary) } }
            LinkRow(stringResource(R.string.you_this_week), actions.openDigest)
            LinkRow(stringResource(R.string.reminders_title), actions.openReminders)
            if (state.pushRows) {
                ValueRow(stringResource(R.string.you_notifications), stringResource(if (notificationsOn) R.string.you_on else R.string.you_off))
                LinkRow(stringResource(R.string.you_notification_settings), actions.openNotificationSettings)
                if (!notificationsOn) LinkRow(stringResource(R.string.you_turn_on), actions.turnOnNotifications)
                if (BuildConfig.DEBUG) LinkRow(stringResource(R.string.you_copy_token), actions.copyPushToken)
            } else {
                Text(stringResource(R.string.you_telegram_note), style = SnippleTypography.caption, color = colors.textSecondary, modifier = Modifier.padding(vertical = 8.dp))
            }
        }
        Group(R.string.you_data) {
            LinkRow(stringResource(R.string.you_import), actions.openImport)
            SwitchRow(R.string.you_auto_file, me.autoFile, actions.setAutoFile)
            ExportRow(stringResource(R.string.you_export_json), ExportFormat.JSON, meApi)
            ExportRow(stringResource(R.string.you_export_csv), ExportFormat.CSV, meApi)
            SwitchRow(R.string.you_share_usage, me.shareUsageData, actions.setShareUsage, R.string.you_share_usage_detail)
            LinkRow(stringResource(R.string.you_delete_account), actions.deleteAccount)
        }
        Group(R.string.you_appearance) {
            LinkRow(stringResource(R.string.you_appearance), actions.openAppearance)
        }
        Group(R.string.you_about) {
            Row(Modifier.fillMaxWidth().heightIn(min = 48.dp), verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text(stringResource(R.string.you_server), style = SnippleTypography.label, color = colors.textPrimary)
                    Text(serverUrl, style = SnippleTypography.caption, color = colors.textSecondary)
                }
                TextButton(onClick = actions.changeServer) { Text(stringResource(R.string.you_server_change), color = colors.textPrimary) }
            }
            ValueRow(stringResource(R.string.you_version, BuildConfig.VERSION_NAME), "")
            LinkRow(stringResource(R.string.you_sign_out), actions.signOut)
        }
    }
}

@Composable
private fun Usage(usage: UsageView, plan: PlanAction?, actions: SettingsActions) {
    Group(R.string.you_usage) {
        ValueRow(stringResource(R.string.you_usage_saves), usage.saves)
        ValueRow(stringResource(R.string.you_usage_audio), usage.audioMinutes)
        ValueRow(stringResource(R.string.you_usage_asks), usage.asks)
        when (plan) {
            PlanAction.Upgrade -> PrimaryButton(stringResource(R.string.you_plan_upgrade), actions.upgrade, Modifier.padding(top = 12.dp))
            PlanAction.Manage -> SecondaryButton(stringResource(R.string.you_plan_manage), actions.managePlan, Modifier.padding(top = 12.dp))
            PlanAction.ComingSoon -> PrimaryButton(stringResource(R.string.you_plan_soon), {}, Modifier.padding(top = 12.dp), enabled = false)
            null -> Unit
        }
    }
}

@Composable
private fun Telegram(telegram: TelegramState, actions: SettingsActions) {
    var asking by remember { mutableStateOf(false) }
    Group(R.string.you_connect) {
        if (telegram.linked) {
            ValueRow(stringResource(R.string.you_telegram), stringResource(R.string.you_telegram_linked))
            LinkRow(stringResource(R.string.you_telegram_unlink)) { asking = true }
        } else {
            LinkRow(stringResource(R.string.you_telegram_link), actions.linkTelegram)
            telegram.code?.let {
                Text(stringResource(R.string.you_telegram_code, it), style = SnippleTypography.caption, color = SnippleTheme.colors.textSecondary, modifier = Modifier.padding(vertical = 8.dp))
            }
        }
    }
    if (asking) {
        val colors = SnippleTheme.colors
        AlertDialog(
            onDismissRequest = { asking = false },
            containerColor = colors.surfaceRaised,
            title = { Text(stringResource(R.string.you_telegram_unlink_title), style = SnippleTypography.heading, color = colors.textPrimary) },
            confirmButton = { TextButton(onClick = { asking = false; actions.unlinkTelegram() }) { Text(stringResource(R.string.you_telegram_unlink), color = colors.textPrimary) } },
            dismissButton = { TextButton(onClick = { asking = false }) { Text(stringResource(R.string.cancel), color = colors.textPrimary) } },
        )
    }
}

@Composable
private fun Group(title: Int, content: @Composable () -> Unit) {
    Column(Modifier.padding(top = 28.dp)) {
        Text(stringResource(title), style = SnippleTypography.heading, color = SnippleTheme.colors.textPrimary, modifier = Modifier.padding(bottom = 4.dp))
        HorizontalDivider(color = SnippleTheme.colors.line)
        content()
    }
}

@Composable
private fun ValueRow(label: String, value: String) {
    Row(Modifier.fillMaxWidth().heightIn(min = 48.dp), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
        Text(label, style = SnippleTypography.label, color = SnippleTheme.colors.textPrimary)
        Text(value, style = SnippleTypography.body, color = SnippleTheme.colors.textSecondary)
    }
}

@Composable
private fun LinkRow(label: String, onClick: () -> Unit) {
    Row(Modifier.fillMaxWidth().heightIn(min = 48.dp).clickable(onClick = onClick), verticalAlignment = Alignment.CenterVertically) {
        Text(label, style = SnippleTypography.label, color = SnippleTheme.colors.textPrimary)
    }
}

@Composable
private fun SwitchRow(label: Int, checked: Boolean, onChange: (Boolean) -> Unit, detail: Int? = null) {
    Row(Modifier.fillMaxWidth().heightIn(min = 48.dp), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
        Column(Modifier.weight(1f)) {
            Text(stringResource(label), style = SnippleTypography.label, color = SnippleTheme.colors.textPrimary)
            detail?.let { Text(stringResource(it), style = SnippleTypography.caption, color = SnippleTheme.colors.textSecondary) }
        }
        Switch(checked, onChange)
    }
}

@Composable
private fun Picker(label: Int, options: List<String>, selected: String, onPick: (Int) -> Unit) {
    var open by remember { mutableStateOf(false) }
    Box {
        Row(Modifier.fillMaxWidth().heightIn(min = 48.dp).clickable { open = true }, horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
            Text(stringResource(label), style = SnippleTypography.label, color = SnippleTheme.colors.textPrimary)
            Text(selected, style = SnippleTypography.body, color = SnippleTheme.colors.textSecondary)
        }
        DropdownMenu(expanded = open, onDismissRequest = { open = false }, containerColor = SnippleTheme.colors.surfaceRaised) {
            options.forEachIndexed { index, option ->
                DropdownMenuItem(text = { Text(option, color = SnippleTheme.colors.textPrimary) }, onClick = { open = false; onPick(index) })
            }
        }
    }
}

private fun dayName(day: DayOfWeek) = day.getDisplayName(TextStyle.FULL, Locale.getDefault())

private fun hourName(hour: Int) = LocalTime.of(hour, 0).format(DateTimeFormatter.ofLocalizedTime(FormatStyle.SHORT))

private const val HOURS = 24
