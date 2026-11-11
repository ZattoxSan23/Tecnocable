package com.tecnocable.go.presentation.screens.player.components

import androidx.compose.foundation.border
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.presentation.theme.TecnocableColors

@Composable
internal fun PlayerSkipMarkerButton(
    label: String,
    tag: String,
    autoFocus: Boolean,
    onFocused: (Boolean) -> Unit,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val focusRequester = remember { FocusRequester() }
    var focused by remember { mutableStateOf(false) }
    LaunchedEffect(autoFocus) {
        if (autoFocus) focusRequester.requestFocus()
    }
    Button(
        onClick = onClick,
        modifier = modifier
            .focusRequester(focusRequester)
            .onFocusChanged {
                focused = it.isFocused
                onFocused(it.isFocused)
            }
            .then(if (focused) Modifier.border(2.dp, TecnocableColors.Cyan400, MaterialTheme.shapes.small) else Modifier)
            .testTag(tag),
        colors = ButtonDefaults.colors(
            focusedContainerColor = TecnocableColors.Cyan400,
            focusedContentColor = TecnocableColors.Night900,
        ),
    ) { Text(label) }
}
