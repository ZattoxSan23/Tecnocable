package com.tecnocable.go.presentation.screens.profiles

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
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
) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(
                Brush.verticalGradient(
                    listOf(MaterialTheme.colorScheme.surface, MaterialTheme.colorScheme.background),
                ),
            )
            .padding(horizontal = TecnocableSpacing.xxl, vertical = TecnocableSpacing.xl),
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
) {
    var initialProfileFocusConsumed by remember(state.selectedProfileId) { mutableStateOf(false) }
    Column(
        modifier = Modifier.fillMaxSize(),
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
        Spacer(Modifier.height(TecnocableSpacing.xl))
        LazyRow(
            contentPadding = PaddingValues(TecnocableSpacing.sm),
            horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.lg),
        ) {
            items(state.profiles, key = { it.id }) { profile ->
                ProfileCard(
                    profile = profile,
                    selected = profile.id == state.selectedProfileId,
                    loading = profile.id == state.selectingProfileId,
                    requestInitialFocus = !requestManagementFocus &&
                        !initialProfileFocusConsumed &&
                        profile.id == state.selectedProfileId,
                    onInitialFocusHandled = { initialProfileFocusConsumed = true },
                    onClick = { onSelectProfile(profile.id) },
                )
            }
            item(key = "manage-profiles") {
                ManageProfilesCard(
                    requestInitialFocus = requestManagementFocus,
                    onFocusHandled = onManagementFocusHandled,
                    onClick = onManageProfiles,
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
                text = stringResource(R.string.profiles_manage),
                color = if (focused) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurface,
                style = MaterialTheme.typography.titleMedium,
            )
            Spacer(Modifier.height(TecnocableSpacing.xs))
            Text(
                text = stringResource(R.string.profiles_manage_hint),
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
    val avatarSize = (LocalConfiguration.current.screenWidthDp * .16f).dp.coerceIn(128.dp, 216.dp)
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
                text = if (profile.type == ProfileType.KIDS) stringResource(R.string.profiles_kids) else stringResource(R.string.profiles_adult),
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                style = MaterialTheme.typography.labelMedium,
            )
        }
    }
}

@Composable
fun ProfileAvatar(profile: Profile, modifier: Modifier = Modifier) {
    val colors = if (profile.type == ProfileType.KIDS) {
        listOf(TecnocableColors.Cyan500, TecnocableColors.Blue600)
    } else {
        listOf(TecnocableColors.Blue600, TecnocableColors.Night800)
    }
    Box(
        modifier = modifier.clip(MaterialTheme.shapes.medium).background(Brush.linearGradient(colors)),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            text = profile.name.take(1).uppercase(),
            color = TecnocableColors.TextPrimary,
            style = MaterialTheme.typography.displayLarge,
        )
    }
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
        modifier = Modifier.fillMaxSize(),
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
