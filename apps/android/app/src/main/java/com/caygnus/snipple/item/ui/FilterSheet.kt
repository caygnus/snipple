package com.caygnus.snipple.item.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.DateRangePicker
import androidx.compose.material3.rememberDateRangePickerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.R
import com.caygnus.snipple.item.Filters
import com.caygnus.snipple.item.ItemStatus
import com.caygnus.snipple.platform.PlatformInfo
import com.caygnus.snipple.ui.PrimaryButton
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

private val ChipShape = RoundedCornerShape(8.dp)

@OptIn(ExperimentalMaterial3Api::class, ExperimentalLayoutApi::class)
@Composable
fun FilterSheet(
    filters: Filters,
    platforms: List<PlatformInfo>,
    showStatuses: Boolean,
    onApply: (Filters) -> Unit,
    onDismiss: () -> Unit,
) {
    var draft by remember { mutableStateOf(filters) }
    var picking by remember { mutableStateOf(false) }
    ModalBottomSheet(onDismissRequest = onDismiss, containerColor = SnippleTheme.colors.surfaceRaised) {
        Column(
            Modifier.verticalScroll(rememberScrollState()).navigationBarsPadding().padding(horizontal = 24.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(stringResource(R.string.filters), style = SnippleTypography.heading, color = SnippleTheme.colors.textPrimary)
                Text(stringResource(R.string.filters_hint), style = SnippleTypography.body, color = SnippleTheme.colors.textSecondary)
            }
            if (platforms.isNotEmpty()) {
                Section(R.string.filters_app) {
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        platforms.forEach { platform ->
                            Chip(platform.name, platform.slug in draft.platforms) {
                                draft = draft.copy(platforms = draft.platforms.toggled(platform.slug))
                            }
                        }
                    }
                }
            }
            Section(R.string.filters_date) {
                SecondaryButton(dateLabel(draft), onClick = { picking = true })
            }
            Section(R.string.filters_creator) {
                OutlinedTextField(
                    value = draft.author.orEmpty(),
                    onValueChange = { draft = draft.copy(author = it.ifBlank { null }) },
                    placeholder = { Text(stringResource(R.string.filters_creator_hint)) },
                    singleLine = true,
                    shape = RoundedCornerShape(12.dp),
                    modifier = Modifier.fillMaxWidth(),
                )
            }
            if (showStatuses) {
                Section(R.string.filters_status) {
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        StatusChip(R.string.filters_waiting, ItemStatus.OVER_QUOTA, draft) { draft = it }
                        StatusChip(R.string.filters_blocked, ItemStatus.BLOCKED, draft) { draft = it }
                    }
                }
            }
            PrimaryButton(stringResource(R.string.filters_apply), onClick = { onApply(draft) })
            TextButton(onClick = { onApply(Filters(collectionId = filters.collectionId)) }, modifier = Modifier.fillMaxWidth()) {
                Text(stringResource(R.string.filters_clear), color = SnippleTheme.colors.textPrimary)
            }
            Spacer(Modifier.height(8.dp))
        }
    }
    if (picking) {
        DateRange(draft, onPicked = { draft = it; picking = false }, onDismiss = { picking = false })
    }
}

@Composable
private fun Section(title: Int, content: @Composable () -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(stringResource(title), style = SnippleTypography.caption, color = SnippleTheme.colors.textPrimary)
        content()
    }
}

@Composable
private fun StatusChip(label: Int, status: ItemStatus, draft: Filters, onChange: (Filters) -> Unit) {
    Chip(stringResource(label), status in draft.statuses) { onChange(draft.copy(statuses = draft.statuses.toggled(status))) }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun Chip(label: String, selected: Boolean, icon: Int? = null, onClick: () -> Unit) {
    val colors = SnippleTheme.colors
    FilterChip(
        selected = selected,
        onClick = onClick,
        label = { Text(label, style = SnippleTypography.caption) },
        leadingIcon = icon?.let { { Icon(painterResource(it), contentDescription = null, modifier = Modifier.size(FilterChipDefaults.IconSize)) } },
        shape = ChipShape,
        colors = FilterChipDefaults.filterChipColors(
            containerColor = colors.surfacePage,
            labelColor = colors.textPrimary,
            selectedContainerColor = colors.actionPrimaryBg,
            selectedLabelColor = colors.actionPrimaryText,
        ),
        border = FilterChipDefaults.filterChipBorder(
            enabled = true,
            selected = selected,
            borderColor = colors.line,
            selectedBorderColor = colors.actionPrimaryBg,
        ),
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun DateRange(draft: Filters, onPicked: (Filters) -> Unit, onDismiss: () -> Unit) {
    val zone = ZoneId.systemDefault()
    val state = rememberDateRangePickerState(
        initialSelectedStartDateMillis = draft.from?.let(::utcMillisOfLocalDay),
        initialSelectedEndDateMillis = draft.to?.let(::utcMillisOfLocalDay),
    )
    DatePickerDialog(
        onDismissRequest = onDismiss,
        confirmButton = {
            TextButton(onClick = {
                onPicked(draft.withDates(state.selectedStartDateMillis?.let(::utcDay), (state.selectedEndDateMillis ?: state.selectedStartDateMillis)?.let(::utcDay), zone))
            }) { Text(stringResource(R.string.filters_date_done), color = SnippleTheme.colors.textPrimary) }
        },
        dismissButton = { TextButton(onClick = onDismiss) { Text(stringResource(R.string.cancel), color = SnippleTheme.colors.textPrimary) } },
    ) {
        DateRangePicker(state = state, modifier = Modifier.weight(1f, fill = false))
    }
}

private fun utcDay(millis: Long): LocalDate = Instant.ofEpochMilli(millis).atZone(ZoneOffset.UTC).toLocalDate()

private fun utcMillisOfLocalDay(instant: Instant): Long =
    instant.atZone(ZoneId.systemDefault()).toLocalDate().atStartOfDay(ZoneOffset.UTC).toInstant().toEpochMilli()

@Composable
private fun dateLabel(filters: Filters): String = dateRangeLabel(filters) ?: stringResource(R.string.filters_date_any)

fun dateRangeLabel(filters: Filters): String? {
    val from = filters.from ?: return filters.to?.let { localDate(it) }
    val to = filters.to ?: return localDate(from)
    val start = localDate(from)
    val end = localDate(to)
    return if (start == end) start else "$start – $end"
}

private fun localDate(instant: Instant): String =
    DateTimeFormatter.ofLocalizedDate(FormatStyle.MEDIUM).format(instant.atZone(ZoneId.systemDefault()))

private fun <T> Set<T>.toggled(value: T): Set<T> = if (value in this) this - value else this + value
