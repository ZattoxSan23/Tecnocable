package com.tecnocable.go.presentation.screens.profiles

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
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
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.text.input.ImeAction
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
import com.tecnocable.go.domain.model.MaturityLevel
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
        onCancelEditing = viewModel::cancelEditing,
        onUpdateName = viewModel::updateName,
        onSelectType = viewModel::selectType,
        onSelectAvatar = viewModel::selectAvatar,
        onSelectMaturity = viewModel::selectMaturity,
        onSaveDraft = viewModel::submitDraft,
        onAppendPin = viewModel::appendPinDigit,
        onDeletePin = viewModel::deletePinDigit,
        onSubmitPin = viewModel::submitPin,
        onCancelPin = viewModel::cancelPinEntry,
        onFocusTargetHandled = viewModel::focusTargetHandled,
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
    onSelectMaturity: (MaturityLevel) -> Unit,
    onSaveDraft: () -> Unit,
    onAppendPin: (Int) -> Unit,
    onDeletePin: () -> Unit,
    onSubmitPin: () -> Unit,
    onCancelPin: () -> Unit,
    onFocusTargetHandled: () -> Unit = {},
) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .padding(horizontal = TecnocableSpacing.xxl, vertical = TecnocableSpacing.xl),
    ) {
        when (uiState) {
            ProfileManagementUiState.Loading -> ManagementStatus(stringResource(R.string.profile_management_loading))
            is ProfileManagementUiState.Error -> ManagementFailure(uiState.message, onRetry, onBack)
            is ProfileManagementUiState.List -> ManagementList(
                state = uiState,
                onBack = onBack,
                onCreate = onCreate,
                onEdit = onEdit,
                onChangePin = onChangePin,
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
                        onSelectMaturity = onSelectMaturity,
                        onSave = onSaveDraft,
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
private fun ManagementList(
    state: ProfileManagementUiState.List,
    onBack: () -> Unit,
    onCreate: () -> Unit,
    onEdit: (String) -> Unit,
    onChangePin: () -> Unit,
    onFocusTargetHandled: () -> Unit,
) {
    val createRequester = remember { FocusRequester() }
    Column(
        modifier = Modifier.fillMaxSize(),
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
        Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.md)) {
            if (state.canCreate) {
                Button(
                    onClick = onCreate,
                    modifier = Modifier.focusRequester(createRequester).testTag("profile-management-create"),
                ) {
                    Text(stringResource(R.string.profile_management_add))
                }
            }
            Button(
                onClick = onChangePin,
                modifier = Modifier.testTag("profile-management-pin"),
                colors = ButtonDefaults.colors(
                    containerColor = MaterialTheme.colorScheme.surfaceVariant,
                    focusedContainerColor = MaterialTheme.colorScheme.primary,
                ),
            ) {
                Text(stringResource(R.string.profile_management_change_pin))
            }
            Button(
                onClick = onBack,
                modifier = Modifier.testTag("profile-management-back"),
                colors = ButtonDefaults.colors(
                    containerColor = MaterialTheme.colorScheme.surfaceVariant,
                    focusedContainerColor = MaterialTheme.colorScheme.surface,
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
            ProfileAvatar(profile, Modifier.height(136.dp).fillMaxWidth())
            Text(profile.name, style = MaterialTheme.typography.titleMedium, maxLines = 1)
            Text(
                text = profileTypeLabel(profile.type),
                color = if (focused) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant,
                style = MaterialTheme.typography.bodyMedium,
            )
            Text(
                text = stringResource(R.string.profile_management_maturity_value, profile.maturityLevel.apiValue),
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                style = MaterialTheme.typography.labelMedium,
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
    onSelectMaturity: (MaturityLevel) -> Unit,
    onSave: () -> Unit,
) {
    val nameRequester = remember { FocusRequester() }
    LaunchedEffect(state.draft.id) { runCatching { nameRequester.requestFocus() } }
    Column(
        modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
    ) {
        Text(
            text = if (state.draft.id == null) stringResource(R.string.profile_management_create_title) else stringResource(R.string.profile_management_edit_title),
            color = MaterialTheme.colorScheme.onBackground,
            style = MaterialTheme.typography.displayLarge,
        )
        state.message?.let { ManagementMessage(it) }
        EditorLabel(R.string.profile_management_name)
        BasicTextField(
            value = state.draft.name,
            onValueChange = { onUpdateName(it.take(40)) },
            modifier = Modifier
                .fillMaxWidth()
                .height(TecnocableSpacing.controlHeight)
                .focusRequester(nameRequester)
                .background(MaterialTheme.colorScheme.surfaceVariant, MaterialTheme.shapes.small)
                .padding(horizontal = TecnocableSpacing.sm)
                .semantics { contentDescription = "Nombre del perfil" }
                .testTag("profile-management-name"),
            textStyle = MaterialTheme.typography.bodyLarge.copy(color = MaterialTheme.colorScheme.onSurface),
            keyboardOptions = KeyboardOptions(imeAction = ImeAction.Next),
            singleLine = true,
            decorationBox = { textField ->
                if (state.draft.name.isEmpty()) {
                    Text(
                        stringResource(R.string.profile_management_name_placeholder),
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        style = MaterialTheme.typography.bodyLarge,
                    )
                }
                textField()
            },
        )
        if (state.draft.id == null) {
            EditorLabel(R.string.profile_management_type)
            Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm)) {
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
        Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs)) {
            avatarKeys.forEach { key ->
                ChoiceButton(
                    label = avatarLabel(key),
                    selected = state.draft.avatarKey == key,
                    tag = "profile-management-avatar-$key",
                    onClick = { onSelectAvatar(key) },
                )
            }
        }
        EditorLabel(R.string.profile_management_maturity)
        Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xs)) {
            allowedMaturity(state.draft.type).forEach { level ->
                ChoiceButton(
                    label = level.apiValue.toString(),
                    selected = state.draft.maturityLevel == level,
                    tag = "profile-management-maturity-${level.apiValue}",
                    onClick = { onSelectMaturity(level) },
                )
            }
        }
        Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.md)) {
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
                    focusedContainerColor = MaterialTheme.colorScheme.surface,
                ),
            ) { Text(stringResource(R.string.profile_management_cancel)) }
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
    Column(
        modifier = Modifier.fillMaxSize(),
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
                            .width(92.dp)
                            .height(56.dp)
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
                modifier = Modifier.width(92.dp).height(56.dp).testTag("profile-management-pin-delete"),
                colors = ButtonDefaults.colors(
                    containerColor = MaterialTheme.colorScheme.surfaceVariant,
                    focusedContainerColor = MaterialTheme.colorScheme.surface,
                ),
            ) { Text(stringResource(R.string.profile_management_pin_delete)) }
            Button(
                onClick = { onAppend(0) },
                enabled = !state.isSubmitting,
                modifier = Modifier.width(92.dp).height(56.dp).testTag("profile-management-pin-0"),
            ) { Text("0") }
            Button(
                onClick = onSubmit,
                enabled = state.pinDigitCount == 4 && !state.isSubmitting,
                modifier = Modifier.width(92.dp).height(56.dp).testTag("profile-management-pin-submit"),
            ) { Text(stringResource(R.string.profile_management_pin_continue)) }
        }
        Spacer(Modifier.height(TecnocableSpacing.md))
        Button(
            onClick = onCancel,
            enabled = !state.isSubmitting,
            modifier = Modifier.testTag("profile-management-pin-cancel"),
            colors = ButtonDefaults.colors(
                containerColor = MaterialTheme.colorScheme.surfaceVariant,
                focusedContainerColor = MaterialTheme.colorScheme.surface,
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
            focusedContainerColor = TecnocableColors.Cyan500,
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
}

@Composable
private fun profileTypeLabel(type: ProfileType): String = stringResource(
    if (type == ProfileType.KIDS) R.string.profiles_kids else R.string.profiles_adult,
)

private fun allowedMaturity(type: ProfileType): List<MaturityLevel> = MaturityLevel.entries.filter {
    type == ProfileType.ADULT || it != MaturityLevel.ADULT
}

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
    PinMode.NONE -> ""
}

private val avatarKeys = listOf("cyan", "blue", "violet", "orange", "green")
