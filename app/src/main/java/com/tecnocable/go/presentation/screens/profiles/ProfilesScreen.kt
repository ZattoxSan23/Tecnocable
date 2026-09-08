package com.tecnocable.go.presentation.screens.profiles

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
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
    ProfilesScreen(uiState, viewModel::selectProfile, viewModel::retry)
}

@Composable
fun ProfilesScreen(
    uiState: ProfilesUiState,
    onSelectProfile: (String) -> Unit,
    onRetry: () -> Unit,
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
            is ProfilesUiState.Success -> ProfilesContent(uiState, onSelectProfile)
        }
    }
}

@Composable
private fun ProfilesContent(state: ProfilesUiState.Success, onSelectProfile: (String) -> Unit) {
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
                    requestInitialFocus = profile.id == state.selectedProfileId,
                    onClick = { onSelectProfile(profile.id) },
                )
            }
        }
    }
}

@Composable
private fun ProfileCard(
    profile: Profile,
    selected: Boolean,
    loading: Boolean,
    requestInitialFocus: Boolean,
    onClick: () -> Unit,
) {
    val requester = remember(profile.id) { FocusRequester() }
    var focused by remember(profile.id) { mutableStateOf(false) }
    LaunchedEffect(requestInitialFocus) {
        if (requestInitialFocus) requester.requestFocus()
    }
    Card(
        onClick = onClick,
        modifier = Modifier
            .size(TvDimensions.profileCardWidth, TvDimensions.profileCardHeight)
            .focusRequester(requester)
            .onFocusChanged { focused = it.isFocused }
            .semantics { this.selected = selected }
            .testTag("profile-${profile.id}"),
        colors = CardDefaults.colors(
            containerColor = MaterialTheme.colorScheme.surfaceVariant,
            contentColor = MaterialTheme.colorScheme.onSurface,
            focusedContainerColor = MaterialTheme.colorScheme.surface,
            focusedContentColor = MaterialTheme.colorScheme.onSurface,
            pressedContainerColor = MaterialTheme.colorScheme.primaryContainer,
        ),
        scale = CardDefaults.scale(focusedScale = 1.05f, pressedScale = 0.98f),
        border = CardDefaults.border(
            border = Border(
                BorderStroke(
                    TecnocableSpacing.restingBorder,
                    if (selected) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.borderVariant,
                ),
            ),
            focusedBorder = Border(BorderStroke(TecnocableSpacing.focusBorder, MaterialTheme.colorScheme.border)),
        ),
    ) {
        Column(
            modifier = Modifier.fillMaxSize().padding(TecnocableSpacing.sm),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
        ) {
            ProfileAvatar(profile, Modifier.size(TvDimensions.profileAvatarSize))
            Text(
                text = if (loading) stringResource(R.string.profiles_entering) else profile.name,
                color = if (focused) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurface,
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
