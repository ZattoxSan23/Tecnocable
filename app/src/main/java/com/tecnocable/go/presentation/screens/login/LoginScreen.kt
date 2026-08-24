package com.tecnocable.go.presentation.screens.login

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.focusable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.scale
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.error
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.platform.testTag
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.presentation.theme.TecnocableSpacing

@Composable
fun LoginRoute(
    onLoginSuccess: () -> Unit,
    viewModel: LoginViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val pendingNavigation by viewModel.pendingNavigation.collectAsStateWithLifecycle()
    LoginScreen(
        uiState = uiState,
        clearSensitiveFields = pendingNavigation,
        onSensitiveFieldsCleared = {
            viewModel.navigationHandled()
            onLoginSuccess()
        },
        onSubmit = viewModel::submit,
    )
}

@Composable
fun LoginScreen(
    uiState: LoginUiState,
    clearSensitiveFields: Boolean = false,
    onSensitiveFieldsCleared: () -> Unit = {},
    onSubmit: (dni: String, password: String) -> Unit,
) {
    var dni by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    val dniFocusRequester = remember { FocusRequester() }
    val passwordFocusRequester = remember { FocusRequester() }
    val submitFocusRequester = remember { FocusRequester() }
    val softwareKeyboardController = LocalSoftwareKeyboardController.current
    val isLoading = uiState == LoginUiState.Loading
    val credentialsAreValid = dni.length == 8 && password.isNotBlank()
    val submitCredentials: () -> Unit = {
        if (credentialsAreValid && !isLoading) {
            softwareKeyboardController?.hide()
            submitFocusRequester.requestFocus()
            onSubmit(dni, password)
        }
    }

    LaunchedEffect(Unit) { dniFocusRequester.requestFocus() }
    LaunchedEffect(clearSensitiveFields) {
        if (clearSensitiveFields) {
            dni = ""
            password = ""
            onSensitiveFieldsCleared()
        }
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .padding(horizontal = TecnocableSpacing.xxl, vertical = TecnocableSpacing.xl),
        contentAlignment = Alignment.Center,
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .widthIn(max = TecnocableSpacing.loginContentMaxWidth),
            horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xxl),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(modifier = Modifier.weight(0.8f)) {
                Text(
                    text = stringResource(R.string.login_wordmark),
                    color = MaterialTheme.colorScheme.primary,
                    style = MaterialTheme.typography.titleLarge,
                )
                Spacer(Modifier.height(TecnocableSpacing.md))
                Text(
                    text = stringResource(R.string.login_title),
                    color = MaterialTheme.colorScheme.onBackground,
                    style = MaterialTheme.typography.headlineLarge,
                )
                Spacer(Modifier.height(TecnocableSpacing.sm))
                Text(
                    text = stringResource(R.string.login_supporting),
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    style = MaterialTheme.typography.bodyMedium,
                )
            }
            Column(
                modifier = Modifier.weight(1.2f),
                verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
            ) {
                TvTextField(
                    value = dni,
                    onValueChange = { dni = it.filter(Char::isDigit).take(8) },
                    label = stringResource(R.string.login_dni_label),
                    placeholder = stringResource(R.string.login_dni_placeholder),
                    keyboardType = KeyboardType.Number,
                    imeAction = ImeAction.Next,
                    focusRequester = dniFocusRequester,
                    downFocusRequester = passwordFocusRequester,
                    onImeAction = { passwordFocusRequester.requestFocus() },
                )
                TvTextField(
                    value = password,
                    onValueChange = { password = it },
                    label = stringResource(R.string.login_password_label),
                    placeholder = stringResource(R.string.login_password_placeholder),
                    keyboardType = KeyboardType.Password,
                    imeAction = ImeAction.Done,
                    visualTransformation = PasswordVisualTransformation(),
                    focusRequester = passwordFocusRequester,
                    upFocusRequester = dniFocusRequester,
                    downFocusRequester = submitFocusRequester,
                    onImeAction = submitCredentials,
                )
                LoginSubmitButton(
                    isLoading = isLoading,
                    focusRequester = submitFocusRequester,
                    upFocusRequester = passwordFocusRequester,
                    onClick = submitCredentials,
                )
                LoginError(uiState)
            }
        }
    }
}

@Composable
private fun TvTextField(
    value: String,
    onValueChange: (String) -> Unit,
    label: String,
    placeholder: String,
    keyboardType: KeyboardType,
    imeAction: ImeAction,
    focusRequester: FocusRequester,
    onImeAction: () -> Unit,
    upFocusRequester: FocusRequester? = null,
    downFocusRequester: FocusRequester? = null,
    visualTransformation: VisualTransformation = VisualTransformation.None,
) {
    var isFocused by remember { mutableStateOf(false) }
    val borderColor = if (isFocused) MaterialTheme.colorScheme.border else MaterialTheme.colorScheme.borderVariant
    val borderWidth = if (isFocused) TecnocableSpacing.focusBorder else TecnocableSpacing.restingBorder
    val fieldShape = MaterialTheme.shapes.small

    Column(verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs)) {
        Text(
            text = label,
            color = if (isFocused) MaterialTheme.colorScheme.secondary else MaterialTheme.colorScheme.onSurfaceVariant,
            style = MaterialTheme.typography.labelLarge,
        )
        BasicTextField(
            value = value,
            onValueChange = onValueChange,
            modifier = Modifier
                .fillMaxWidth()
                .height(TecnocableSpacing.controlHeight)
                .focusRequester(focusRequester)
                .focusProperties {
                    upFocusRequester?.let { up = it }
                    downFocusRequester?.let { down = it }
                }
                .onFocusChanged { isFocused = it.isFocused }
                .background(MaterialTheme.colorScheme.surfaceVariant, fieldShape)
                .border(borderWidth, borderColor, fieldShape)
                .padding(horizontal = TecnocableSpacing.sm)
                .semantics {
                    contentDescription = label
                    stateDescription = if (isFocused) label else ""
                },
            textStyle = MaterialTheme.typography.bodyLarge.copy(color = MaterialTheme.colorScheme.onSurface),
            keyboardOptions = KeyboardOptions(keyboardType = keyboardType, imeAction = imeAction),
            keyboardActions = KeyboardActions(
                onNext = { onImeAction() },
                onDone = { onImeAction() },
            ),
            visualTransformation = visualTransformation,
            cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
            singleLine = true,
            decorationBox = { innerTextField ->
                Box(contentAlignment = Alignment.CenterStart) {
                    if (value.isEmpty()) {
                        Text(
                            text = placeholder,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            style = MaterialTheme.typography.bodyMedium,
                        )
                    }
                    innerTextField()
                }
            },
        )
    }
}

@Composable
private fun LoginSubmitButton(
    isLoading: Boolean,
    focusRequester: FocusRequester,
    upFocusRequester: FocusRequester,
    onClick: () -> Unit,
) {
    var isFocused by remember { mutableStateOf(false) }
    val scale by animateFloatAsState(
        targetValue = if (isFocused) 1.04f else 1f,
        animationSpec = tween(durationMillis = 150),
        label = "login-submit-focus",
    )
    val shape = MaterialTheme.shapes.small
    val buttonLabel = stringResource(R.string.login_submit)
    val loadingLabel = stringResource(R.string.login_submit_loading)
    val buttonDescription = stringResource(R.string.login_button_description)
    val buttonContentColor = MaterialTheme.colorScheme.onPrimary

    Box(
        modifier = Modifier
            .fillMaxWidth()
            .height(TecnocableSpacing.controlHeight)
            .scale(scale)
            .focusRequester(focusRequester)
            .focusProperties { up = upFocusRequester }
            .onFocusChanged { isFocused = it.isFocused }
            .background(MaterialTheme.colorScheme.primary, shape)
            .border(
                width = if (isFocused) TecnocableSpacing.focusBorder else TecnocableSpacing.restingBorder,
                color = if (isFocused) MaterialTheme.colorScheme.border else MaterialTheme.colorScheme.primary,
                shape = shape,
            )
            .focusable()
            .clickable(enabled = !isLoading, onClick = onClick)
            .semantics {
                contentDescription = buttonDescription
                stateDescription = if (isLoading) loadingLabel else buttonLabel
            }
            .testTag("login-submit"),
        contentAlignment = Alignment.Center,
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                text = buttonLabel,
                color = buttonContentColor,
                style = MaterialTheme.typography.labelLarge,
            )
            Spacer(Modifier.width(TecnocableSpacing.xs))
            Canvas(modifier = Modifier.size(TecnocableSpacing.sm)) {
                if (isLoading) {
                    drawArc(
                        color = buttonContentColor,
                        startAngle = -90f,
                        sweepAngle = 250f,
                        useCenter = false,
                        style = Stroke(width = TecnocableSpacing.focusBorder.toPx()),
                    )
                }
            }
        }
    }
}

@Composable
private fun LoginError(uiState: LoginUiState) {
    val error = when (uiState) {
        LoginUiState.InvalidCredentials -> stringResource(R.string.login_invalid_credentials)
        LoginUiState.NetworkError -> stringResource(R.string.login_network_error)
        else -> null
    } ?: return

    Text(
        text = error,
        color = MaterialTheme.colorScheme.error,
        style = MaterialTheme.typography.bodyMedium,
        modifier = Modifier.semantics {
            liveRegion = LiveRegionMode.Polite
            this.error(error)
        },
    )
}
