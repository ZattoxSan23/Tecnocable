package com.tecnocable.go.presentation.screens.home

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Surface
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.theme.TecnocableColors

@Composable
fun AdultPinDialog(
    prompt: AdultChannelPrompt,
    onDismiss: () -> Unit,
    onDigit: (Int) -> Unit,
    onDelete: () -> Unit,
    onSubmit: () -> Unit,
) {
    BackHandler(onBack = onDismiss)
    BoxWithConstraints(Modifier.fillMaxSize().background(Color.Black.copy(alpha = 0.8f)), contentAlignment = Alignment.Center) {
        val firstDigit = remember { FocusRequester() }
        LaunchedEffect(prompt.channelId) { firstDigit.requestFocus() }
        Surface(
            modifier = Modifier.width(470.dp).heightIn(max = maxHeight - 24.dp),
            colors = androidx.tv.material3.SurfaceDefaults.colors(containerColor = TecnocableColors.StreamingRaised),
        ) {
            Column(
                modifier = Modifier.verticalScroll(rememberScrollState()).padding(28.dp),
                verticalArrangement = Arrangement.spacedBy(16.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                Text(stringResource(R.string.adult_pin_title), style = MaterialTheme.typography.headlineMedium)
                Text(stringResource(R.string.adult_pin_description), style = MaterialTheme.typography.bodyLarge)
                Text(stringResource(R.string.profile_management_pin_count, prompt.pinDigitCount), style = MaterialTheme.typography.bodyLarge,
                    modifier = Modifier.testTag("adult-pin-count"))
                prompt.error?.let { error ->
                    val message = when (error) {
                        AdultPinError.INVALID -> R.string.adult_pin_invalid
                        AdultPinError.SETUP_REQUIRED -> R.string.adult_pin_setup_required
                        AdultPinError.NETWORK -> R.string.adult_pin_network_error
                        AdultPinError.UNAVAILABLE -> R.string.adult_pin_unavailable
                    }
                    Text(stringResource(message), color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodyLarge)
                }
                (0..2).forEach { row ->
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        (1..3).forEach { column ->
                            val digit = row * 3 + column
                            Button(
                                onClick = { onDigit(digit) },
                                enabled = !prompt.submitting,
                                modifier = Modifier.width(96.dp)
                                    .then(if (digit == 1) Modifier.focusRequester(firstDigit) else Modifier)
                                    .testTag("adult-pin-digit-$digit"),
                                colors = ButtonDefaults.colors(focusedContainerColor = TecnocableColors.Cyan500),
                            ) { Text(digit.toString()) }
                        }
                    }
                }
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    Button(onClick = onDelete, enabled = prompt.pinDigitCount > 0 && !prompt.submitting,
                        modifier = Modifier.width(96.dp).testTag("adult-pin-delete")) { Text(stringResource(R.string.profile_management_pin_delete)) }
                    Button(onClick = { onDigit(0) }, enabled = !prompt.submitting,
                        modifier = Modifier.width(96.dp).testTag("adult-pin-digit-0")) { Text("0") }
                    Button(onClick = onSubmit, enabled = (prompt.pinDigitCount == 4 || prompt.pinDigitCount == 6) && !prompt.submitting,
                        modifier = Modifier.width(96.dp).testTag("adult-pin-submit")) { Text(stringResource(R.string.profile_management_pin_continue)) }
                }
                Button(onClick = onDismiss, enabled = !prompt.submitting, modifier = Modifier.fillMaxWidth().testTag("adult-pin-cancel")) {
                    Text(stringResource(R.string.profile_management_cancel))
                }
            }
        }
    }
}
