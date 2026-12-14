package com.caygnus.snipple.collection.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.R
import com.caygnus.snipple.collection.CollectionsState
import com.caygnus.snipple.ui.SecondaryButton
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun AddToCollectionSheet(state: CollectionsState, onPick: (collectionId: String) -> Unit, onCreate: (name: String) -> Unit, onDismiss: () -> Unit) {
    val colors = SnippleTheme.colors
    var name by rememberSaveable { mutableStateOf("") }
    ModalBottomSheet(onDismissRequest = onDismiss, containerColor = colors.surfaceRaised) {
        Column(
            Modifier.navigationBarsPadding().padding(horizontal = 24.dp).padding(bottom = 16.dp).verticalScroll(rememberScrollState()),
            verticalArrangement = Arrangement.spacedBy(4.dp),
        ) {
            Text(stringResource(R.string.folders_pick_title), style = SnippleTypography.heading, color = colors.textPrimary, modifier = Modifier.padding(bottom = 8.dp))
            state.collections.forEach { folder ->
                Column(
                    Modifier.fillMaxWidth().heightIn(min = 52.dp).clickable(role = Role.Button) { onPick(folder.id) },
                    verticalArrangement = Arrangement.Center,
                ) {
                    Text(folder.name, style = SnippleTypography.body, color = colors.textPrimary)
                }
            }
            OutlinedTextField(
                value = name,
                onValueChange = { name = it },
                label = { Text(stringResource(R.string.folders_new)) },
                singleLine = true,
                isError = state.nameTaken,
                supportingText = if (state.nameTaken) ({ Text(stringResource(R.string.folders_name_taken)) }) else null,
                shape = RoundedCornerShape(12.dp),
                modifier = Modifier.fillMaxWidth().padding(top = 8.dp),
            )
            SecondaryButton(stringResource(R.string.folders_create), onClick = { onCreate(name.trim()) }, enabled = name.isNotBlank(), working = state.loading && name.isNotBlank())
        }
    }
}
