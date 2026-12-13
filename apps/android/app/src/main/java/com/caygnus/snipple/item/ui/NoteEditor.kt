package com.caygnus.snipple.item.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.R
import com.caygnus.snipple.ui.SecondaryButton

@Composable
fun NoteEditor(note: String?, tooLong: Boolean, working: Boolean, onSave: (String) -> Unit, modifier: Modifier = Modifier) {
    var text by rememberSaveable(note) { mutableStateOf(note.orEmpty()) }
    Column(modifier, verticalArrangement = Arrangement.spacedBy(8.dp)) {
        OutlinedTextField(
            value = text,
            onValueChange = { text = it },
            placeholder = { Text(stringResource(R.string.item_note_hint)) },
            isError = tooLong,
            supportingText = if (tooLong) ({ Text(stringResource(R.string.item_note_too_long)) }) else null,
            minLines = 3,
            shape = RoundedCornerShape(12.dp),
            modifier = Modifier.fillMaxWidth(),
        )
        SecondaryButton(stringResource(R.string.item_note_save), onClick = { onSave(text) }, enabled = text != note.orEmpty(), working = working)
    }
}
