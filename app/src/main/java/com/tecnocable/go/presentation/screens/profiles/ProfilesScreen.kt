package com.tecnocable.go.presentation.screens.profiles

import com.tecnocable.go.presentation.theme.LocalClientLayout

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.Border
import androidx.tv.material3.Button
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import androidx.tv.material3.Surface
import androidx.tv.material3.SurfaceDefaults
import com.tecnocable.go.R
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import com.tecnocable.go.presentation.theme.TvDimensions

@Composable
fun ProfilesRoute(
    onProfileSelected: () -> Unit,
    onManageProfiles: () -> Unit = {},
    requestManagementFocus: Boolean = false,
    onManagementFocusHandled: () -> Unit = {},
    viewModel: ProfilesViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val pendingHome by viewModel.pendingHome.collectAsStateWithLifecycle()
    LaunchedEffect(requestManagementFocus) {
        if (requestManagementFocus) viewModel.retry()
    }
    LaunchedEffect(pendingHome) {
        if (pendingHome) {
            viewModel.navigationHandled()
            onProfileSelected()
        }
    }
    ProfilesScreen(
        uiState = uiState,
        onSelectProfile = viewModel::selectProfile,
        onRetry = viewModel::retry,
        onManageProfiles = onManageProfiles,
        requestManagementFocus = requestManagementFocus,
        onManagementFocusHandled = onManagementFocusHandled,
        onSubmitProfilePin = viewModel::submitProfilePin,
        onCancelProfilePin = viewModel::cancelProfilePin,
    )
}

@Composable
fun ProfilesScreen(
    uiState: ProfilesUiState,
    onSelectProfile: (String) -> Unit,
    onRetry: () -> Unit,
    onManageProfiles: () -> Unit = {},
    requestManagementFocus: Boolean = false,
    onManagementFocusHandled: () -> Unit = {},
    onSubmitProfilePin: (String) -> Unit = {},
    onCancelProfilePin: () -> Unit = {},
) {
    var restoreFocusProfileId by remember { mutableStateOf<String?>(null) }
    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(
                Brush.verticalGradient(
                    listOf(MaterialTheme.colorScheme.surface, MaterialTheme.colorScheme.background),
                ),
            )
            .padding(horizontal = LocalClientLayout.current.horizontalPadding, vertical = LocalClientLayout.current.verticalPadding),
    ) {
        Text(
            text = stringResource(R.string.home_wordmark),
            color = MaterialTheme.colorScheme.primary,
            style = MaterialTheme.typography.titleLarge,
        )
        when (uiState) {
            ProfilesUiState.Loading -> ProfilesStatus(stringResource(R.string.profiles_loading))
            ProfilesUiState.Error -> ProfilesError(onRetry)
            is ProfilesUiState.Success -> ProfilesContent(
                uiState,
                onSelectProfile,
                onManageProfiles,
                requestManagementFocus,
                onManagementFocusHandled,
                restoreFocusProfileId,
                onRestoreFocusHandled = { restoreFocusProfileId = null },
            )
        }
        val success = uiState as? ProfilesUiState.Success
        val pendingId = success?.pendingPinProfileId
        if (pendingId != null) {
            ProfileEntryPinDialog(
                profileId = pendingId,
                profileName = success.profiles.firstOrNull { it.id == pendingId }?.name.orEmpty(),
                error = success.pinError,
                onSubmit = onSubmitProfilePin,
                onDismiss = {
                    restoreFocusProfileId = pendingId
                    onCancelProfilePin()
                },
            )
        }
    }
}

@Composable
private fun ProfilesContent(
    state: ProfilesUiState.Success,
    onSelectProfile: (String) -> Unit,
    onManageProfiles: () -> Unit,
    requestManagementFocus: Boolean,
    onManagementFocusHandled: () -> Unit,
    restoreFocusProfileId: String?,
    onRestoreFocusHandled: () -> Unit,
) {
    var initialProfileFocusConsumed by remember(state.selectedProfileId) { mutableStateOf(false) }
    Column(
        modifier = Modifier.fillMaxSize().padding(top = 40.dp).verticalScroll(rememberScrollState()),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Text(
            text = stringResource(R.string.profiles_title),
            color = MaterialTheme.colorScheme.onBackground,
            style = MaterialTheme.typography.displayLarge,
        )
        Spacer(Modifier.height(TecnocableSpacing.xs))
        Text(
            text = state.accountName,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            style = MaterialTheme.typography.bodyLarge,
        )
        Spacer(Modifier.height(LocalClientLayout.current.sectionSpacing))
        LazyRow(
            contentPadding = PaddingValues(TecnocableSpacing.sm),
            horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.lg),
        ) {
            items(state.profiles, key = { it.id }) { profile ->
                ProfileCard(
                    profile = profile,
                    selected = profile.id == state.selectedProfileId,
                    loading = profile.id == state.selectingProfileId,
                    requestInitialFocus = state.pendingPinProfileId == null && !requestManagementFocus &&
                        !initialProfileFocusConsumed &&
                        profile.id == state.selectedProfileId || profile.id == restoreFocusProfileId,
                    onInitialFocusHandled = {
                        initialProfileFocusConsumed = true
                        onRestoreFocusHandled()
                    },
                    onClick = { onSelectProfile(profile.id) },
                )
            }
            item(key = "manage-profiles") {
                ManageProfilesCard(
                    requestInitialFocus = requestManagementFocus || state.profiles.isEmpty(),
                    onFocusHandled = onManagementFocusHandled,
                    onClick = onManageProfiles,
                    initialSetup = state.profiles.isEmpty(),
                )
            }
        }
    }
}

@Composable
private fun ManageProfilesCard(
    requestInitialFocus: Boolean,
    onFocusHandled: () -> Unit,
    onClick: () -> Unit,
    initialSetup: Boolean = false,
) {
    val requester = remember { FocusRequester() }
    var focused by remember { mutableStateOf(false) }
    LaunchedEffect(requestInitialFocus) {
        if (requestInitialFocus) runCatching { requester.requestFocus() }
    }
    Card(
        onClick = onClick,
        modifier = Modifier
            .size(196.dp, 196.dp)
            .focusRequester(requester)
            .onFocusChanged {
                focused = it.isFocused
                if (it.isFocused && requestInitialFocus) onFocusHandled()
            }
            .testTag("profiles-manage"),
        colors = CardDefaults.colors(
            containerColor = MaterialTheme.colorScheme.surfaceVariant,
            focusedContainerColor = MaterialTheme.colorScheme.surface,
        ),
        border = CardDefaults.border(
            border = Border(BorderStroke(TecnocableSpacing.restingBorder, MaterialTheme.colorScheme.borderVariant)),
            focusedBorder = Border(BorderStroke(TecnocableSpacing.focusBorder, TecnocableColors.Cyan300)),
        ),
    ) {
        Column(
            modifier = Modifier.fillMaxSize().padding(TecnocableSpacing.md),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.Center,
        ) {
            Text(
                text = stringResource(if (initialSetup) R.string.profiles_initial_setup_title else R.string.profiles_manage),
                color = if (focused) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurface,
                style = MaterialTheme.typography.titleMedium,
            )
            Spacer(Modifier.height(TecnocableSpacing.xs))
            Text(
                text = stringResource(if (initialSetup) R.string.profiles_initial_setup_hint else R.string.profiles_manage_hint),
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                style = MaterialTheme.typography.bodyMedium,
            )
        }
    }
}

@Composable
private fun ProfileCard(
    profile: Profile,
    selected: Boolean,
    loading: Boolean,
    requestInitialFocus: Boolean,
    onInitialFocusHandled: () -> Unit,
    onClick: () -> Unit,
) {
    val requester = remember(profile.id) { FocusRequester() }
    var focused by remember(profile.id) { mutableStateOf(false) }
    val avatarSize = LocalClientLayout.current.profileAvatarSize
    LaunchedEffect(requestInitialFocus) {
        if (requestInitialFocus) requester.requestFocus()
    }
    Card(
        onClick = onClick,
        modifier = Modifier
            .size(avatarSize + 32.dp, avatarSize + 104.dp)
            .focusRequester(requester)
            .onFocusChanged {
                focused = it.isFocused
                if (it.isFocused && requestInitialFocus) onInitialFocusHandled()
            }
            .semantics { this.selected = selected }
            .testTag("profile-${profile.id}"),
        colors = CardDefaults.colors(
            containerColor = MaterialTheme.colorScheme.background,
            contentColor = MaterialTheme.colorScheme.onSurface,
            focusedContainerColor = MaterialTheme.colorScheme.background,
            focusedContentColor = MaterialTheme.colorScheme.onSurface,
            pressedContainerColor = MaterialTheme.colorScheme.primaryContainer,
        ),
        scale = CardDefaults.scale(focusedScale = 1.05f, pressedScale = 0.98f),
        border = CardDefaults.border(
            border = Border(
                BorderStroke(
                    0.dp,
                    MaterialTheme.colorScheme.background,
                ),
            ),
            focusedBorder = Border(BorderStroke(0.dp, TecnocableColors.Cyan300)),
        ),
    ) {
        Column(
            modifier = Modifier.fillMaxSize().padding(TecnocableSpacing.sm),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
        ) {
            ProfileAvatar(profile, Modifier.size(avatarSize)
                .border(if (focused) 3.dp else 0.dp, TecnocableColors.Cyan300, MaterialTheme.shapes.medium))
            Text(
                text = if (loading) stringResource(R.string.profiles_entering) else profile.name,
                color = MaterialTheme.colorScheme.onSurface,
                style = MaterialTheme.typography.titleMedium,
                maxLines = 1,
            )
            Text(
                text = stringResource(
                    when (profile.type) {
                        ProfileType.ADULT -> R.string.profiles_adult
                        ProfileType.TEEN -> R.string.profiles_teen
                        ProfileType.KIDS -> R.string.profiles_kids
                    },
                ),
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                style = MaterialTheme.typography.labelMedium,
            )
            if (profile.hasProfilePin) Text("Bloqueado · PIN", color = MaterialTheme.colorScheme.primary, style = MaterialTheme.typography.labelMedium)
        }
    }
}

@Composable
private fun ProfileEntryPinDialog(
    profileId: String,
    profileName: String,
    error: String?,
    onSubmit: (String) -> Unit,
    onDismiss: () -> Unit,
) {
    var pin by remember(profileId) { mutableStateOf("") }
    val firstDigit = remember { FocusRequester() }
    BackHandler(onBack = onDismiss)
    LaunchedEffect(profileId) { firstDigit.requestFocus() }
    BoxWithConstraints(Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background.copy(alpha = 0.9f)).testTag("profile-pin-dialog"), contentAlignment = Alignment.Center) {
        Surface(modifier = Modifier.widthIn(max = 520.dp).fillMaxWidth()
            .heightIn(max = maxHeight - TecnocableSpacing.md)
            .padding(horizontal = LocalClientLayout.current.horizontalPadding),
            colors = SurfaceDefaults.colors(containerColor = MaterialTheme.colorScheme.surface)) {
            Column(Modifier.verticalScroll(rememberScrollState())
                .padding(if (LocalClientLayout.current.compact) TecnocableSpacing.md else TecnocableSpacing.xl), horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md)) {
                Text("Entrar a $profileName", color = MaterialTheme.colorScheme.onSurface,
                    style = MaterialTheme.typography.headlineMedium)
                Text("Ingresa el PIN de este perfil", color = MaterialTheme.colorScheme.onSurfaceVariant,
                    style = MaterialTheme.typography.bodyLarge)
                Text("●".repeat(pin.length) + "○".repeat(4 - pin.length),
                    color = TecnocableColors.Cyan300, style = MaterialTheme.typography.titleLarge,
                    modifier = Modifier.testTag("profile-pin-count"))
                if (error != null) Text(error, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodyMedium)
                (0..2).forEach { row ->
                    Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm)) {
                        (1..3).forEach { column ->
                            val digit = row * 3 + column
                            Button(onClick = { if (pin.length < 4) pin += digit.toString() },
                                modifier = Modifier.then(if (digit == 1) Modifier.focusRequester(firstDigit) else Modifier).testTag("profile-pin-digit-$digit")) {
                                Text(digit.toString())
                            }
                        }
                    }
                }
                Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm)) {
                    Button(onClick = { pin = pin.dropLast(1) }, enabled = pin.isNotEmpty(), modifier = Modifier.testTag("profile-pin-delete")) { Text("Borrar") }
                    Button(onClick = { if (pin.length < 4) pin += "0" }, modifier = Modifier.testTag("profile-pin-digit-0")) { Text("0") }
                    Button(onClick = { onSubmit(pin); pin = "" }, enabled = pin.length == 4, modifier = Modifier.testTag("profile-pin-submit")) { Text("Entrar") }
                }
                Button(onClick = onDismiss, modifier = Modifier.fillMaxWidth().testTag("profile-pin-cancel")) { Text("Cancelar") }
            }
        }
    }
}

@Composable
fun ProfileAvatar(profile: Profile, modifier: Modifier = Modifier) {
    Box(
        modifier = modifier.clip(MaterialTheme.shapes.medium).background(Brush.linearGradient(profileAvatarColors(profile.avatarKey))).testTag("profile-avatar"),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            text = profileInitial(profile.name),
            color = TecnocableColors.TextPrimary,
            style = MaterialTheme.typography.displayLarge,
            modifier = Modifier.testTag("profile-avatar-initial"),
        )
    }
}

internal fun profileInitial(name: String): String =
    name.trimStart().firstOrNull()?.uppercase() ?: "?"

internal fun profileAvatarColors(avatarKey: String): List<Color> = when (avatarKey) {
    "blue" -> listOf(TecnocableColors.Blue600, TecnocableColors.Night800)
    "violet" -> listOf(Color(0xFF8B5CF6), Color(0xFF4C1D95))
    "orange" -> listOf(TecnocableColors.Warning, Color(0xFF9A3412))
    "green" -> listOf(TecnocableColors.Success, Color(0xFF166534))
    else -> listOf(TecnocableColors.Cyan500, TecnocableColors.Blue600)
}

@Composable
private fun ProfilesStatus(message: String) {
    Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
        Text(message, color = MaterialTheme.colorScheme.onBackground, style = MaterialTheme.typography.bodyLarge)
    }
}

@Composable
private fun ProfilesError(onRetry: () -> Unit) {
    val requester = remember { FocusRequester() }
    LaunchedEffect(Unit) { requester.requestFocus() }
    Column(
        modifier = Modifier.fillMaxSize().padding(top = 40.dp).verticalScroll(rememberScrollState()),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Text(stringResource(R.string.profiles_error), color = MaterialTheme.colorScheme.onBackground, style = MaterialTheme.typography.bodyLarge)
        Spacer(Modifier.height(TecnocableSpacing.md))
        Button(onClick = onRetry, modifier = Modifier.focusRequester(requester)) {
            Text(stringResource(R.string.home_retry), style = MaterialTheme.typography.labelLarge)
        }
    }
}
