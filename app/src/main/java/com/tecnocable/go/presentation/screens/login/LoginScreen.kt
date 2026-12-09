package com.tecnocable.go.presentation.screens.login

import androidx.tv.material3.OutlinedButton

import com.tecnocable.go.presentation.theme.LocalClientLayout

import android.graphics.Bitmap
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.Image
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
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
import androidx.compose.runtime.DisposableEffect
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
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.FilterQuality
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.clearAndSetSemantics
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
import com.google.zxing.BarcodeFormat
import com.google.zxing.qrcode.QRCodeWriter

@Composable
fun LoginRoute(
    onLoginSuccess: () -> Unit,
    viewModel: LoginViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val deviceLoginState by viewModel.deviceLoginState.collectAsStateWithLifecycle()
    val pendingNavigation by viewModel.pendingNavigation.collectAsStateWithLifecycle()
    DisposableEffect(viewModel) {
        viewModel.startDeviceLogin()
        onDispose(viewModel::stopDeviceLogin)
    }
    LoginScreen(
        uiState = uiState,
        deviceLoginState = deviceLoginState,
        clearSensitiveFields = pendingNavigation,
        onSensitiveFieldsCleared = {
            viewModel.navigationHandled()
            onLoginSuccess()
        },
        onSubmit = viewModel::submit,
        onRetryDeviceLogin = viewModel::retryDeviceLogin,
    )
}

@Composable
fun LoginScreen(
    uiState: LoginUiState,
    deviceLoginState: DeviceLoginUiState = DeviceLoginUiState.Unavailable,
    clearSensitiveFields: Boolean = false,
    onSensitiveFieldsCleared: () -> Unit = {},
    onSubmit: (dni: String, password: String) -> Unit,
    onRetryDeviceLogin: () -> Unit = {},
) {
    var dni by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var manualLogin by remember { mutableStateOf(false) }
    val dniFocusRequester = remember { FocusRequester() }
    val passwordFocusRequester = remember { FocusRequester() }
    val submitFocusRequester = remember { FocusRequester() }
    val manualModeFocusRequester = remember { FocusRequester() }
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

    BackHandler(enabled = manualLogin) {
        softwareKeyboardController?.hide()
        manualLogin = false
    }
    LaunchedEffect(manualLogin) {
        if (manualLogin) dniFocusRequester.requestFocus() else manualModeFocusRequester.requestFocus()
    }
    LaunchedEffect(clearSensitiveFields) {
        if (clearSensitiveFields) {
            dni = ""
            password = ""
            onSensitiveFieldsCleared()
        }
    }

    BoxWithConstraints(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .padding(horizontal = LocalClientLayout.current.horizontalPadding, vertical = LocalClientLayout.current.verticalPadding),
        contentAlignment = Alignment.Center,
    ) {
        val wideLogin = maxWidth >= 760.dp
        FlowRow(
            modifier = Modifier
                .widthIn(max = TecnocableSpacing.loginContentMaxWidth)
                .fillMaxWidth()
                .verticalScroll(rememberScrollState()),
            maxItemsInEachRow = if (maxWidth < 760.dp) 1 else 2,
            horizontalArrangement = Arrangement.spacedBy(32.dp),
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
        ) {
            if (!manualLogin || wideLogin) DeviceLoginPanel(
                state = deviceLoginState,
                onRetry = onRetryDeviceLogin,
                modifier = Modifier.weight(0.92f),
            )
            Column(
                modifier = Modifier.weight(1.08f),
                verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
            ) {
                if (!manualLogin) {
                    Image(
                        painter = painterResource(R.drawable.logoo),
                        contentDescription = stringResource(R.string.login_wordmark),
                        modifier = Modifier.height(54.dp),
                    )
                }
                Text(
                    text = if (manualLogin) stringResource(R.string.login_manual_title) else stringResource(R.string.login_choose_title),
                    color = MaterialTheme.colorScheme.onBackground,
                    style = MaterialTheme.typography.headlineSmall,
                )
                if (manualLogin) {
                    Text(
                        text = stringResource(R.string.login_supporting),
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        style = MaterialTheme.typography.bodyMedium,
                    )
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
                    OutlinedButton(onClick = { manualLogin = false }) { Text("Volver al código QR") }
                } else {
                    Text(
                        text = stringResource(R.string.login_choose_supporting),
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        style = MaterialTheme.typography.bodyMedium,
                    )
                    LoginModeButton(manualModeFocusRequester) { manualLogin = true }
                }
            }
        }
    }
}

@Composable
private fun LoginModeButton(focusRequester: FocusRequester, onClick: () -> Unit) {
    var focused by remember { mutableStateOf(false) }
    Box(
        modifier = Modifier
            .fillMaxWidth()
            .height(TecnocableSpacing.controlHeight)
            .focusRequester(focusRequester)
            .onFocusChanged { focused = it.isFocused }
            .background(MaterialTheme.colorScheme.surfaceVariant, MaterialTheme.shapes.small)
            .border(
                if (focused) TecnocableSpacing.focusBorder else TecnocableSpacing.restingBorder,
                if (focused) MaterialTheme.colorScheme.border else MaterialTheme.colorScheme.borderVariant,
                MaterialTheme.shapes.small,
            )
            .clickable(onClick = onClick)
            .testTag("login-manual-mode"),
        contentAlignment = Alignment.Center,
    ) {
        Text(stringResource(R.string.login_use_remote), color = MaterialTheme.colorScheme.onBackground, style = MaterialTheme.typography.labelLarge)
    }
}

@Composable
private fun DeviceLoginPanel(
    state: DeviceLoginUiState,
    onRetry: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Column(
        modifier = modifier,
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
    ) {
        Text(
            text = stringResource(R.string.login_qr_title),
            color = MaterialTheme.colorScheme.onBackground,
            style = MaterialTheme.typography.headlineSmall,
        )
        Text(
            text = stringResource(R.string.login_qr_supporting),
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            style = MaterialTheme.typography.bodyMedium,
        )
        Spacer(Modifier.height(TecnocableSpacing.xs))
        when (state) {
            DeviceLoginUiState.Loading -> Text(
                text = stringResource(R.string.login_qr_loading),
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            is DeviceLoginUiState.Awaiting -> {
                QrImage(state.authorization.verificationUriComplete)
                Text(
                    text = state.authorization.userCode,
                    color = MaterialTheme.colorScheme.primary,
                    style = MaterialTheme.typography.titleLarge,
                )
                val minutes = state.secondsRemaining / 60
                val seconds = state.secondsRemaining % 60
                Text(
                    text = stringResource(R.string.login_qr_expires, minutes, seconds),
                    color = if (state.connectionInterrupted) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurfaceVariant,
                    style = MaterialTheme.typography.bodySmall,
                    modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite },
                )
            }
            DeviceLoginUiState.Expired,
            DeviceLoginUiState.Unavailable,
            -> {
                Text(
                    text = if (state == DeviceLoginUiState.Expired) stringResource(R.string.login_qr_expired) else stringResource(R.string.login_qr_unavailable),
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    style = MaterialTheme.typography.bodyMedium,
                )
                RetryDeviceLoginButton(onRetry)
            }
        }
    }
}

@Composable
private fun QrImage(value: String) {
    val bitmap = remember(value) {
        val size = 240
        val matrix = QRCodeWriter().encode(value, BarcodeFormat.QR_CODE, size, size)
        val pixels = IntArray(size * size) { index ->
            if (matrix[index % size, index / size]) android.graphics.Color.BLACK else android.graphics.Color.WHITE
        }
        Bitmap.createBitmap(pixels, size, size, Bitmap.Config.RGB_565).asImageBitmap()
    }
    Box(
        modifier = Modifier
            .size(if (LocalClientLayout.current.short) 160.dp else 210.dp)
            .background(Color.White, MaterialTheme.shapes.small)
            .padding(10.dp),
    ) {
        Image(
            bitmap = bitmap,
            contentDescription = stringResource(R.string.login_qr_description),
            filterQuality = FilterQuality.None,
            modifier = Modifier.fillMaxSize(),
        )
    }
}

@Composable
private fun RetryDeviceLoginButton(onClick: () -> Unit) {
    var focused by remember { mutableStateOf(false) }
    Box(
        modifier = Modifier
            .onFocusChanged { focused = it.isFocused }
            .border(
                if (focused) TecnocableSpacing.focusBorder else TecnocableSpacing.restingBorder,
                if (focused) MaterialTheme.colorScheme.border else MaterialTheme.colorScheme.borderVariant,
                MaterialTheme.shapes.small,
            )
            .clickable(onClick = onClick)
            .padding(horizontal = TecnocableSpacing.md, vertical = TecnocableSpacing.sm),
    ) {
        Text(stringResource(R.string.login_qr_retry), color = MaterialTheme.colorScheme.onBackground)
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
                .onPreviewKeyEvent { event ->
                    if (event.type != KeyEventType.KeyUp) return@onPreviewKeyEvent false
                    when (event.key) {
                        Key.DirectionUp -> upFocusRequester?.let {
                            it.requestFocus()
                            true
                        } ?: false
                        Key.DirectionDown -> downFocusRequester?.let {
                            it.requestFocus()
                            true
                        } ?: false
                        else -> false
                    }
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
                            modifier = Modifier.clearAndSetSemantics {},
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
            .clickable(onClick = { if (!isLoading) onClick() })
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
        LoginUiState.ServiceSuspended -> stringResource(R.string.login_service_suspended)
        LoginUiState.ServiceCancelled -> stringResource(R.string.login_service_cancelled)
        LoginUiState.ServiceExpired -> stringResource(R.string.login_service_expired)
        LoginUiState.ServiceInactive -> stringResource(R.string.login_service_inactive)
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
