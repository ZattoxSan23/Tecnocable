package com.tecnocable.go.presentation.screens.profiles

import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.widthIn
import com.tecnocable.go.presentation.theme.LocalClientLayout

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.Border
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing

@Composable
fun ProfileManagementRoute(
    onBack: () -> Unit,
    viewModel: ProfileManagementViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    BackHandler {
        val editing = uiState as? ProfileManagementUiState.Editing
        when {
            editing == null -> onBack()
            editing.pinMode == PinMode.NONE -> viewModel.cancelEditing()
            else -> viewModel.cancelPinEntry()
        }
    }
    ProfileManagementScreen(
        uiState = uiState,
        onBack = onBack,
        onRetry = viewModel::retry,
        onCreate = viewModel::startCreate,
        onEdit = viewModel::startEdit,
        onChangePin = viewModel::startPinChange,
        onGenerateAdultPin = viewModel::generateAdultPin,
        onSetupProfilePin = viewModel::startProfilePinSetup,
        onChangeProfilePin = viewModel::startProfilePinChange,
        onRemoveProfilePin = viewModel::startProfilePinRemove,
        onRecoverProfilePin = viewModel::startProfilePinRecovery,
        onGenerateAdultPinForDraft = viewModel::generateAdultPinForDraft,
        onChangeAdultPinForDraft = viewModel::startAdultPinChangeForDraft,
        onRegenerateAdultPinForDraft = viewModel::regenerateAdultPinForDraft,
        onCancelEditing = viewModel::cancelEditing,
        onUpdateName = viewModel::updateName,
        onSelectType = viewModel::selectType,
        onSelectAvatar = viewModel::selectAvatar,
        onSaveDraft = viewModel::submitDraft,
        onAppendPin = viewModel::appendPinDigit,
        onDeletePin = viewModel::deletePinDigit,
        onSubmitPin = viewModel::submitPin,
        onCancelPin = viewModel::cancelPinEntry,
        onFocusTargetHandled = viewModel::focusTargetHandled,
        onAuthenticateManagement = viewModel::authenticateManagement,
    )
}

@Composable
fun ProfileManagementScreen(
    uiState: ProfileManagementUiState,
    onBack: () -> Unit,
    onRetry: () -> Unit,
    onCreate: () -> Unit,
    onEdit: (String) -> Unit,
    onChangePin: () -> Unit,
    onCancelEditing: () -> Unit,
    onUpdateName: (String) -> Unit,
    onSelectType: (ProfileType) -> Unit,
    onSelectAvatar: (String) -> Unit,
    onSaveDraft: () -> Unit,
    onAppendPin: (Int) -> Unit,
    onDeletePin: () -> Unit,
    onSubmitPin: () -> Unit,
    onCancelPin: () -> Unit,
    onFocusTargetHandled: () -> Unit = {},
    onGenerateAdultPin: () -> Unit = {},
    onSetupProfilePin: () -> Unit = {},
    onChangeProfilePin: () -> Unit = {},
    onRemoveProfilePin: () -> Unit = {},
    onRecoverProfilePin: () -> Unit = {},
    onGenerateAdultPinForDraft: () -> Unit = {},
    onChangeAdultPinForDraft: () -> Unit = {},
    onRegenerateAdultPinForDraft: (String, String) -> Unit = { _, _ -> },
    onAuthenticateManagement: (String, String) -> Unit = { _, _ -> },
) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .padding(horizontal = LocalClientLayout.current.horizontalPadding, vertical = LocalClientLayout.current.verticalPadding),
        contentAlignment = Alignment.TopCenter,
    ) {
        when (uiState) {
            ProfileManagementUiState.Loading -> ManagementStatus(stringResource(R.string.profile_management_loading))
            is ProfileManagementUiState.AuthRequired -> ManagementAuthScreen(uiState, onAuthenticateManagement, onBack)
            is ProfileManagementUiState.Error -> ManagementFailure(uiState.message, onRetry, onBack)
            is ProfileManagementUiState.List -> ManagementList(
                state = uiState,
                onBack = onBack,
                onCreate = onCreate,
                onEdit = onEdit,
                onChangePin = onChangePin,
                onGenerateAdultPin = onGenerateAdultPin,
                onFocusTargetHandled = onFocusTargetHandled,
            )
            is ProfileManagementUiState.Editing -> {
                if (uiState.pinMode == PinMode.NONE) {
                    ProfileEditor(
                        state = uiState,
                        onBack = onCancelEditing,
                        onUpdateName = onUpdateName,
                        onSelectType = onSelectType,
                        onSelectAvatar = onSelectAvatar,
                        onSave = onSaveDraft,
                        onSetupProfilePin = onSetupProfilePin,
                        onChangeProfilePin = onChangeProfilePin,
                        onRemoveProfilePin = onRemoveProfilePin,
                        onRecoverProfilePin = onRecoverProfilePin,
                        onGenerateAdultPin = onGenerateAdultPinForDraft,
                        onChangeAdultPin = onChangeAdultPinForDraft,
                        onRegenerateAdultPin = onRegenerateAdultPinForDraft,
                    )
                } else {
                    ManagementPinPad(
                        state = uiState,
                        onAppend = onAppendPin,
                        onDelete = onDeletePin,
                        onSubmit = onSubmitPin,
                        onCancel = onCancelPin,
                    )
                }
            }
        }
    }
}

@Composable
private fun ManagementAuthScreen(
    state: ProfileManagementUiState.AuthRequired,
    onAuthenticate: (String, String) -> Unit,
    onBack: () -> Unit,
) {
    var dni by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    val requester = remember { FocusRequester() }
    LaunchedEffect(Unit) { requester.requestFocus() }
    Column(
        Modifier.fillMaxSize().verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.Center,
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Column(
            modifier = Modifier.widthIn(max = 620.dp).fillMaxWidth()
                .background(MaterialTheme.colorScheme.surface, MaterialTheme.shapes.medium)
                .border(1.dp, MaterialTheme.colorScheme.surfaceVariant, MaterialTheme.shapes.medium)
                .padding(if (LocalClientLayout.current.compact) 20.dp else 32.dp),
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
        ) {
            Text("Administrar perfiles", color = MaterialTheme.colorScheme.onSurface,
                style = MaterialTheme.typography.headlineMedium)
            Text("Confirma tu identidad para administrar perfiles y el control parental.",
                color = MaterialTheme.colorScheme.onSurfaceVariant, style = MaterialTheme.typography.bodyLarge)
            ManagementInput(
                value = dni, onValueChange = { dni = it.take(12).filter(Char::isDigit) },
                label = "DNI", tag = "profile-management-reauth-dni", focusRequester = requester,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number, imeAction = ImeAction.Next),
            )
            ManagementInput(
                value = password, onValueChange = { password = it.take(128) },
                label = "Clave de la cuenta", tag = "profile-management-reauth-password", secure = true,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
            )
            state.error?.let { error ->
                Text(when (error) {
                    ProfileManagementAuthError.InvalidCredentials -> "El DNI o la clave no coinciden con esta cuenta. Usa los mismos datos del inicio de sesión."
                    ProfileManagementAuthError.ServiceUnavailable -> "No se pudo verificar la cuenta: el servicio de perfiles no está disponible. Intenta de nuevo más tarde."
                    ProfileManagementAuthError.SessionExpired -> "La sesión venció. Vuelve al inicio de sesión."
                }, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodyMedium,
                    modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
            }
            FlowRow(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
                verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm)) {
                Button(onClick = { onAuthenticate(dni, password); password = "" },
                    enabled = !state.submitting && dni.isNotBlank() && password.isNotBlank(),
                    modifier = Modifier.testTag("profile-management-reauth-submit")) {
                    Text(if (state.submitting) "Verificando…" else "Continuar")
                }
                Button(onClick = onBack, modifier = Modifier.testTag("profile-management-reauth-cancel"),
                    colors = ButtonDefaults.colors(containerColor = MaterialTheme.colorScheme.surfaceVariant,
                        contentColor = MaterialTheme.colorScheme.onSurface,
                        focusedContainerColor = MaterialTheme.colorScheme.primary,
                        focusedContentColor = MaterialTheme.colorScheme.onPrimary)) { Text("Cancelar") }
            }
        }
    }
}

@Composable
private fun ManagementInput(
    value: String,
    onValueChange: (String) -> Unit,
    label: String,
    tag: String,
    keyboardOptions: KeyboardOptions = KeyboardOptions.Default,
    secure: Boolean = false,
    focusRequester: FocusRequester? = null,
    modifier: Modifier = Modifier,
) {
    var focused by remember { mutableStateOf(false) }
    Column(modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(label, color = MaterialTheme.colorScheme.onSurface, style = MaterialTheme.typography.labelLarge)
        BasicTextField(
            value = value,
            onValueChange = onValueChange,
            modifier = Modifier.fillMaxWidth().heightIn(min = TecnocableSpacing.controlHeight)
                .then(if (focusRequester != null) Modifier.focusRequester(focusRequester) else Modifier)
                .onFocusChanged { focused = it.isFocused }
                .background(MaterialTheme.colorScheme.surfaceVariant, MaterialTheme.shapes.small)
                .border(if (focused) 2.dp else 1.dp,
                    if (focused) TecnocableColors.Cyan300 else MaterialTheme.colorScheme.surfaceVariant,
                    MaterialTheme.shapes.small)
                .padding(horizontal = 16.dp, vertical = 12.dp)
                .semantics { contentDescription = label }
                .testTag(tag),
            textStyle = MaterialTheme.typography.bodyLarge.copy(color = MaterialTheme.colorScheme.onSurface),
            cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
            visualTransformation = if (secure) PasswordVisualTransformation() else androidx.compose.ui.text.input.VisualTransformation.None,
            keyboardOptions = keyboardOptions,
            singleLine = true,
            decorationBox = { content ->
                Box(contentAlignment = Alignment.CenterStart) {
                    if (value.isEmpty()) Text("Escribe ${label.lowercase()}",
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        style = MaterialTheme.typography.bodyLarge)
                    content()
                }
            },
        )
    }
}

@Composable
private fun ManagementList(
    state: ProfileManagementUiState.List,
    onBack: () -> Unit,
    onCreate: () -> Unit,
    onEdit: (String) -> Unit,
    onChangePin: () -> Unit,
    onGenerateAdultPin: () -> Unit,
    onFocusTargetHandled: () -> Unit,
) {
    val createRequester = remember { FocusRequester() }
    Column(
        modifier = Modifier.widthIn(max = 1080.dp).fillMaxWidth().fillMaxHeight()
            .verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
    ) {
        Text(
            text = stringResource(R.string.profile_management_title),
            color = MaterialTheme.colorScheme.onBackground,
            style = MaterialTheme.typography.displayLarge,
        )
        Text(
            text = stringResource(R.string.profile_management_supporting),
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            style = MaterialTheme.typography.bodyLarge,
        )
        state.message?.let { ManagementMessage(it) }
        state.adultPinNotice?.let { notice ->
            val message = when (notice.delivery) {
                "DEV_ONLY_NOT_SENT" -> stringResource(R.string.profile_management_dev_only_pin, notice.devOnlyPin.orEmpty())
                "DELIVERY_ACCEPTED" -> stringResource(R.string.profile_management_pin_delivery_accepted)
                else -> stringResource(R.string.profile_management_pin_delivery_unknown)
            }
            Text(message, color = TecnocableColors.Cyan300, style = MaterialTheme.typography.bodyLarge,
                modifier = Modifier.testTag("profile-management-adult-pin-status"))
        }
        LazyRow(
            horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
            modifier = Modifier.fillMaxWidth(),
        ) {
            items(state.profiles, key = Profile::id) { profile ->
                ManagementProfileCard(
                    profile = profile,
                    requestFocus = profile.id == state.focusProfileId ||
                        (state.focusProfileId == null && profile == state.profiles.firstOrNull()),
                    onFocused = onFocusTargetHandled,
                    onClick = { onEdit(profile.id) },
                )
            }
        }
        FlowRow(
            horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
        ) {
            if (state.canCreate) {
                Button(
                    onClick = onCreate,
                    modifier = Modifier.focusRequester(createRequester).testTag("profile-management-create"),
                ) {
                    Text(stringResource(R.string.profile_management_add))
                }
            }
            if (state.canGenerateAdultPin) {
                Button(
                    onClick = onGenerateAdultPin,
                    enabled = !state.generatingAdultPin,
                    modifier = Modifier.testTag("profile-management-generate-adult-pin"),
                ) {
                    Text(stringResource(if (state.generatingAdultPin) R.string.profile_management_generating_adult_pin else R.string.profile_management_generate_adult_pin))
                }
            }
            Button(
                onClick = onChangePin,
                modifier = Modifier.testTag("profile-management-pin"),
                colors = ButtonDefaults.colors(
                    containerColor = MaterialTheme.colorScheme.surfaceVariant,
                    contentColor = MaterialTheme.colorScheme.onSurface,
                    focusedContainerColor = MaterialTheme.colorScheme.primary,
                    focusedContentColor = MaterialTheme.colorScheme.onPrimary,
                ),
            ) {
                Text(stringResource(R.string.profile_management_change_pin))
            }
            Button(
                onClick = onBack,
                modifier = Modifier.testTag("profile-management-back"),
                colors = ButtonDefaults.colors(
                    containerColor = MaterialTheme.colorScheme.surfaceVariant,
                    contentColor = MaterialTheme.colorScheme.onSurface,
                    focusedContainerColor = MaterialTheme.colorScheme.surface,
                    focusedContentColor = MaterialTheme.colorScheme.onSurface,
                ),
            ) {
                Text(stringResource(R.string.profile_management_back))
            }
        }
    }
}

@Composable
private fun ManagementProfileCard(
    profile: Profile,
    requestFocus: Boolean,
    onFocused: () -> Unit,
    onClick: () -> Unit,
) {
    val requester = remember(profile.id) { FocusRequester() }
    var focused by remember(profile.id) { mutableStateOf(false) }
    LaunchedEffect(requestFocus) {
        if (requestFocus) runCatching { requester.requestFocus() }
    }
    Card(
        onClick = onClick,
        modifier = Modifier
            .width(208.dp)
            .height(248.dp)
            .focusRequester(requester)
            .onFocusChanged {
                focused = it.isFocused
                if (it.isFocused && requestFocus) onFocused()
            }
            .testTag("profile-management-edit-${profile.id}"),
        colors = CardDefaults.colors(
            containerColor = MaterialTheme.colorScheme.surfaceVariant,
            focusedContainerColor = MaterialTheme.colorScheme.surface,
        ),
        border = CardDefaults.border(
            focusedBorder = Border(androidx.compose.foundation.BorderStroke(TecnocableSpacing.focusBorder, TecnocableColors.Cyan300)),
        ),
    ) {
        Column(
            modifier = Modifier.fillMaxSize().padding(TecnocableSpacing.sm),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
        ) {
            ProfileAvatar(profile, Modifier.size(136.dp))
            Text(profile.name, color = MaterialTheme.colorScheme.onSurface,
                style = MaterialTheme.typography.titleMedium, maxLines = 1)
            Text(
                text = profileTypeLabel(profile.type),
                color = if (focused) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant,
                style = MaterialTheme.typography.bodyMedium,
            )
        }
    }
}

@Composable
private fun ProfileEditor(
    state: ProfileManagementUiState.Editing,
    onBack: () -> Unit,
    onUpdateName: (String) -> Unit,
    onSelectType: (ProfileType) -> Unit,
    onSelectAvatar: (String) -> Unit,
    onSave: () -> Unit,
    onSetupProfilePin: () -> Unit,
    onChangeProfilePin: () -> Unit,
    onRemoveProfilePin: () -> Unit,
    onRecoverProfilePin: () -> Unit,
    onGenerateAdultPin: () -> Unit,
    onChangeAdultPin: () -> Unit,
    onRegenerateAdultPin: (String, String) -> Unit,
) {
    val nameRequester = remember { FocusRequester() }
    var recoveryOpen by remember(state.draft.id) { mutableStateOf(false) }
    var recoveryDni by remember(state.draft.id) { mutableStateOf("") }
    var recoveryPassword by remember(state.draft.id) { mutableStateOf("") }
    val recoveryRequester = remember { FocusRequester() }
    LaunchedEffect(state.draft.id) { runCatching { nameRequester.requestFocus() } }
    LaunchedEffect(recoveryOpen) { if (recoveryOpen) runCatching { recoveryRequester.requestFocus() } }
    Column(
        modifier = Modifier.widthIn(max = 1080.dp).fillMaxWidth().fillMaxHeight()
            .verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
    ) {
        Text(
            text = if (state.draft.id == null) stringResource(R.string.profile_management_create_title) else stringResource(R.string.profile_management_edit_title),
            color = MaterialTheme.colorScheme.onBackground,
            style = MaterialTheme.typography.displayLarge,
        )
        state.message?.let { ManagementMessage(it) }
        ManagementInput(
            value = state.draft.name,
            onValueChange = { onUpdateName(it.take(40)) },
            label = "Nombre del perfil", tag = "profile-management-name", focusRequester = nameRequester,
            keyboardOptions = KeyboardOptions(imeAction = ImeAction.Next),
        )
        if (state.draft.id == null) {
            EditorLabel(R.string.profile_management_type)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                ProfileType.entries.forEach { type ->
                    ChoiceButton(
                        label = profileTypeLabel(type),
                        selected = state.draft.type == type,
                        tag = "profile-management-type-${type.name.lowercase()}",
                        onClick = { onSelectType(type) },
                    )
                }
            }
        }
        EditorLabel(R.string.profile_management_avatar)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            avatarKeys.forEach { key ->
                ChoiceButton(
                    label = avatarLabel(key),
                    selected = state.draft.avatarKey == key,
                    tag = "profile-management-avatar-$key",
                    onClick = { onSelectAvatar(key) },
                )
            }
        }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.md), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Button(
                onClick = onSave,
                enabled = !state.isSubmitting,
                modifier = Modifier.testTag("profile-management-save"),
            ) {
                Text(if (state.isSubmitting) stringResource(R.string.profile_management_saving) else stringResource(R.string.profile_management_save))
            }
            Button(
                onClick = onBack,
                enabled = !state.isSubmitting,
                modifier = Modifier.testTag("profile-management-cancel"),
                colors = ButtonDefaults.colors(
                    containerColor = MaterialTheme.colorScheme.surfaceVariant,
                    contentColor = MaterialTheme.colorScheme.onSurface,
                    focusedContainerColor = MaterialTheme.colorScheme.surface,
                    focusedContentColor = MaterialTheme.colorScheme.onSurface,
                ),
            ) { Text(stringResource(R.string.profile_management_cancel)) }
        }
        if (state.draft.id != null) {
            Text("Bloqueo de entrada del perfil", color = MaterialTheme.colorScheme.onSurface,
                style = MaterialTheme.typography.titleMedium)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.md), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                if (state.draft.hasProfilePin) {
                    Button(onClick = onChangeProfilePin, modifier = Modifier.testTag("profile-entry-pin-change")) { Text("Cambiar PIN de entrada") }
                    Button(onClick = onRemoveProfilePin, modifier = Modifier.testTag("profile-entry-pin-remove")) { Text("Quitar bloqueo") }
                    Button(onClick = onRecoverProfilePin, modifier = Modifier.testTag("profile-entry-pin-recover")) { Text("Olvidé PIN de entrada") }
                } else {
                    Button(onClick = onSetupProfilePin, modifier = Modifier.testTag("profile-entry-pin-setup")) { Text("Activar PIN de entrada") }
                }
            }
            if (state.draft.type == ProfileType.ADULT) {
                Text("PIN de canales 18+: " + if (state.draft.adultPinConfigured) "Configurado" else "Sin configurar",
                    color = MaterialTheme.colorScheme.onSurfaceVariant, style = MaterialTheme.typography.bodyMedium)
                if (state.draft.adultPinConfigured) {
                    Button(onClick = onChangeAdultPin, modifier = Modifier.testTag("profile-adult-pin-change")) { Text("Cambiar PIN 18+") }
                    Button(onClick = { recoveryOpen = !recoveryOpen; recoveryPassword = "" },
                        modifier = Modifier.testTag("profile-adult-pin-recover")) { Text("Olvidé el PIN 18+") }
                } else {
                    Button(onClick = onGenerateAdultPin, enabled = !state.generatingAdultPin,
                        modifier = Modifier.testTag("profile-adult-pin-generate")) { Text("Generar PIN 18+") }
                }
                state.adultPinNotice?.let { notice ->
                    val message = if (notice.delivery == "DEV_ONLY_NOT_SENT")
                        stringResource(R.string.profile_management_dev_only_pin, notice.devOnlyPin.orEmpty())
                    else stringResource(R.string.profile_management_pin_delivery_accepted)
                    Text(message, color = MaterialTheme.colorScheme.primary, style = MaterialTheme.typography.bodyMedium)
                }
                if (recoveryOpen && state.draft.adultPinConfigured) {
                    Text("Regenerar PIN 18+", color = MaterialTheme.colorScheme.onSurface,
                        style = MaterialTheme.typography.titleMedium)
                    ManagementInput(
                        value = recoveryDni, onValueChange = { recoveryDni = it.take(12).filter(Char::isDigit) },
                        label = "DNI", tag = "profile-adult-pin-recover-dni", focusRequester = recoveryRequester,
                        modifier = Modifier.widthIn(max = 420.dp),
                        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number, imeAction = ImeAction.Next),
                    )
                    ManagementInput(
                        value = recoveryPassword, onValueChange = { recoveryPassword = it.take(128) },
                        label = "Clave de la cuenta", tag = "profile-adult-pin-recover-password",
                        modifier = Modifier.widthIn(max = 420.dp), secure = true,
                        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
                    )
                    Button(onClick = {
                        onRegenerateAdultPin(recoveryDni, recoveryPassword)
                        recoveryPassword = ""
                    }, enabled = !state.generatingAdultPin && recoveryDni.isNotBlank() && recoveryPassword.isNotBlank(),
                        modifier = Modifier.testTag("profile-adult-pin-recover-submit")) { Text("Regenerar") }
                }
            }
        }
    }
}

@Composable
private fun ManagementPinPad(
    state: ProfileManagementUiState.Editing,
    onAppend: (Int) -> Unit,
    onDelete: () -> Unit,
    onSubmit: () -> Unit,
    onCancel: () -> Unit,
) {
    val firstDigitRequester = remember { FocusRequester() }
    LaunchedEffect(state.pinMode, state.pinStep) { runCatching { firstDigitRequester.requestFocus() } }
    val prompt = pinPrompt(state.pinMode, state.pinStep)
    val countDescription = stringResource(R.string.profile_management_pin_count, state.pinDigitCount)
    val digitWidth = ((LocalClientLayout.current.width -
        LocalClientLayout.current.horizontalPadding * 2 - TecnocableSpacing.sm * 2) / 3)
        .coerceAtMost(92.dp)
    Column(
        modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState()),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Text(prompt, color = MaterialTheme.colorScheme.onBackground, style = MaterialTheme.typography.displayLarge)
        Spacer(Modifier.height(TecnocableSpacing.xs))
        Text(
            text = countDescription,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            style = MaterialTheme.typography.titleMedium,
            modifier = Modifier.semantics { contentDescription = countDescription },
        )
        state.message?.let { ManagementMessage(it) }
        Spacer(Modifier.height(TecnocableSpacing.md))
        listOf(listOf(1, 2, 3), listOf(4, 5, 6), listOf(7, 8, 9)).forEachIndexed { rowIndex, row ->
            Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm)) {
                row.forEach { digit ->
                    Button(
                        onClick = { onAppend(digit) },
                        enabled = !state.isSubmitting,
                        modifier = Modifier
                            .width(digitWidth)
                            .heightIn(min = 56.dp)
                            .then(if (rowIndex == 0 && digit == 1) Modifier.focusRequester(firstDigitRequester) else Modifier)
                            .testTag("profile-management-pin-$digit"),
                    ) { Text(digit.toString()) }
                }
            }
            Spacer(Modifier.height(TecnocableSpacing.xs))
        }
        Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm)) {
            Button(
                onClick = onDelete,
                enabled = state.pinDigitCount > 0 && !state.isSubmitting,
                modifier = Modifier.width(digitWidth).heightIn(min = 56.dp).testTag("profile-management-pin-delete"),
                colors = ButtonDefaults.colors(
                    containerColor = MaterialTheme.colorScheme.surfaceVariant,
                    contentColor = MaterialTheme.colorScheme.onSurface,
                    focusedContainerColor = MaterialTheme.colorScheme.surface,
                    focusedContentColor = MaterialTheme.colorScheme.onSurface,
                ),
            ) { Text(stringResource(R.string.profile_management_pin_delete)) }
            Button(
                onClick = { onAppend(0) },
                enabled = !state.isSubmitting,
                modifier = Modifier.width(digitWidth).heightIn(min = 56.dp).testTag("profile-management-pin-0"),
            ) { Text("0") }
            Button(
                onClick = onSubmit,
                enabled = (state.pinDigitCount == state.pinRequiredDigits || state.acceptsLegacyAdultPin && state.pinDigitCount == 4) && !state.isSubmitting,
                modifier = Modifier.width(digitWidth).heightIn(min = 56.dp).testTag("profile-management-pin-submit"),
            ) { Text(if (LocalClientLayout.current.compact) "OK" else stringResource(R.string.profile_management_pin_continue)) }
        }
        Spacer(Modifier.height(TecnocableSpacing.md))
        Button(
            onClick = onCancel,
            enabled = !state.isSubmitting,
            modifier = Modifier.testTag("profile-management-pin-cancel"),
            colors = ButtonDefaults.colors(
                containerColor = MaterialTheme.colorScheme.surfaceVariant,
                contentColor = MaterialTheme.colorScheme.onSurface,
                focusedContainerColor = MaterialTheme.colorScheme.surface,
                focusedContentColor = MaterialTheme.colorScheme.onSurface,
            ),
        ) { Text(stringResource(R.string.profile_management_cancel)) }
    }
}

@Composable
private fun ChoiceButton(label: String, selected: Boolean, tag: String, onClick: () -> Unit) {
    Button(
        onClick = onClick,
        modifier = Modifier.testTag(tag),
        colors = ButtonDefaults.colors(
            containerColor = if (selected) TecnocableColors.Blue700 else MaterialTheme.colorScheme.surfaceVariant,
            contentColor = MaterialTheme.colorScheme.onSurface,
            focusedContainerColor = TecnocableColors.Cyan500,
            focusedContentColor = MaterialTheme.colorScheme.onPrimary,
        ),
    ) { Text(label) }
}

@Composable
private fun EditorLabel(resource: Int) {
    Text(stringResource(resource), color = MaterialTheme.colorScheme.onSurfaceVariant, style = MaterialTheme.typography.labelLarge)
}

@Composable
private fun ManagementStatus(message: String) {
    Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
        Text(message, color = MaterialTheme.colorScheme.onBackground, style = MaterialTheme.typography.bodyLarge)
    }
}

@Composable
private fun ManagementFailure(message: ProfileManagementMessage, onRetry: () -> Unit, onBack: () -> Unit) {
    val retryRequester = remember { FocusRequester() }
    LaunchedEffect(Unit) { runCatching { retryRequester.requestFocus() } }
    Column(
        modifier = Modifier.fillMaxSize(),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        ManagementMessage(message)
        Spacer(Modifier.height(TecnocableSpacing.md))
        Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.md)) {
            Button(onClick = onRetry, modifier = Modifier.focusRequester(retryRequester)) { Text(stringResource(R.string.home_retry)) }
            Button(onClick = onBack) { Text(stringResource(R.string.profile_management_back)) }
        }
    }
}

@Composable
private fun ManagementMessage(message: ProfileManagementMessage) {
    Text(
        text = stringResource(profileMessageResource(message)),
        color = MaterialTheme.colorScheme.error,
        style = MaterialTheme.typography.bodyLarge,
        modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite },
    )
}

private fun profileMessageResource(message: ProfileManagementMessage): Int = when (message) {
    ProfileManagementMessage.LoadFailed -> R.string.profile_management_load_failed
    ProfileManagementMessage.InvalidProfile -> R.string.profile_management_invalid_profile
    ProfileManagementMessage.ProfileLimitReached -> R.string.profile_management_limit
    ProfileManagementMessage.InvalidPin -> R.string.profile_management_invalid_pin
    ProfileManagementMessage.PinConfirmationMismatch -> R.string.profile_management_pin_mismatch
    ProfileManagementMessage.PinUpdateFailed -> R.string.profile_management_pin_update_failed
    ProfileManagementMessage.SaveFailed -> R.string.profile_management_save_failed
    ProfileManagementMessage.InvalidCredentials -> R.string.profile_management_save_failed
}

@Composable
private fun profileTypeLabel(type: ProfileType): String = stringResource(
    when (type) {
        ProfileType.ADULT -> R.string.profiles_adult
        ProfileType.TEEN -> R.string.profiles_teen
        ProfileType.KIDS -> R.string.profiles_kids
    },
)

private fun avatarLabel(key: String): String = when (key) {
    "cyan" -> "Cian"
    "blue" -> "Azul"
    "violet" -> "Violeta"
    "orange" -> "Naranja"
    else -> "Verde"
}

private fun pinPrompt(mode: PinMode, step: PinStep): String = when (mode) {
    PinMode.UNLOCK -> "Ingresa el PIN parental"
    PinMode.SETUP -> when (step) {
        PinStep.CONFIRMATION -> "Confirma el nuevo PIN"
        else -> "Configura un PIN parental"
    }
    PinMode.CHANGE -> when (step) {
        PinStep.CURRENT -> "Ingresa el PIN actual"
        PinStep.CONFIRMATION -> "Confirma el nuevo PIN"
        else -> "Ingresa el nuevo PIN"
    }
    PinMode.ENTRY_SETUP -> if (step == PinStep.CONFIRMATION) "Confirma PIN de entrada" else "Crea PIN de entrada del perfil"
    PinMode.ENTRY_CHANGE -> when (step) {
        PinStep.CURRENT -> "PIN de entrada actual"
        PinStep.CONFIRMATION -> "Confirma nuevo PIN de entrada"
        else -> "Nuevo PIN de entrada"
    }
    PinMode.ENTRY_REMOVE -> "PIN de entrada actual para quitar bloqueo"
    PinMode.ENTRY_RECOVER -> if (step == PinStep.CONFIRMATION) "Confirma el nuevo PIN de entrada" else "Nuevo PIN de entrada (recuperación)"
    PinMode.NONE -> ""
}

private val avatarKeys = listOf("cyan", "blue", "violet", "orange", "green")
