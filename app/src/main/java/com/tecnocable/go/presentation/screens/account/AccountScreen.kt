package com.tecnocable.go.presentation.screens.account

import androidx.compose.foundation.layout.FlowRow

import com.tecnocable.go.presentation.theme.LocalClientLayout

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.ui.res.stringResource
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.Border
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.R
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.presentation.screens.profiles.ProfileAvatar
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TvDimensions

@Composable
fun AccountRoute(
    onDestination: (AccountDestination) -> Unit,
    viewModel: AccountViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val destination by viewModel.pendingDestination.collectAsStateWithLifecycle()
    LaunchedEffect(destination) {
        destination?.let {
            viewModel.navigationHandled()
            onDestination(it)
        }
    }
    AccountScreen(
        uiState = uiState,
        onOpenProfiles = viewModel::openProfiles,
        onLogout = viewModel::logout,
        onRetry = viewModel::retry,
        onOpenProfileManagement = viewModel::openProfileManagement,
    )
}

@Composable
fun AccountScreen(
    uiState: AccountUiState,
    onOpenProfiles: () -> Unit,
    onLogout: () -> Unit,
    onRetry: () -> Unit,
    onOpenProfileManagement: () -> Unit = {},
) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .padding(horizontal = LocalClientLayout.current.horizontalPadding, vertical = LocalClientLayout.current.verticalPadding),
    ) {
        Text(
            text = stringResource(R.string.home_wordmark),
            color = MaterialTheme.colorScheme.primary,
            style = MaterialTheme.typography.titleLarge,
        )
        when (uiState) {
            AccountUiState.Loading -> AccountStatus(stringResource(R.string.account_loading))
            AccountUiState.Error -> AccountError(onRetry)
            is AccountUiState.Success -> AccountContent(uiState, onOpenProfiles, onOpenProfileManagement, onLogout)
        }
    }
}

@Composable
private fun AccountContent(
    state: AccountUiState.Success,
    onOpenProfiles: () -> Unit,
    onOpenProfileManagement: () -> Unit,
    onLogout: () -> Unit,
) {
    val profilesRequester = remember { FocusRequester() }
    val managementRequester = remember { FocusRequester() }
    val logoutRequester = remember { FocusRequester() }
    LaunchedEffect(Unit) { profilesRequester.requestFocus() }
    Column(
        modifier = Modifier.fillMaxSize()
            .padding(top = if (LocalClientLayout.current.short) 40.dp else 56.dp)
            .verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
    ) {
        Text(stringResource(R.string.account_title), color = MaterialTheme.colorScheme.onBackground, style = MaterialTheme.typography.displayLarge)
        Text("Consulta tu servicio y administra quién puede usarlo.",
            color = MaterialTheme.colorScheme.onSurfaceVariant, style = MaterialTheme.typography.bodyLarge)
        FlowRow(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(LocalClientLayout.current.sectionSpacing),
            verticalArrangement = Arrangement.spacedBy(24.dp),
            maxItemsInEachRow = if (LocalClientLayout.current.compact) 1 else 2,
        ) {
            Column(
                modifier = Modifier
                    .width(if (LocalClientLayout.current.compact) LocalClientLayout.current.width - 32.dp else 240.dp)
                    .clip(MaterialTheme.shapes.medium)
                    .background(MaterialTheme.colorScheme.surface)
                    .padding(TecnocableSpacing.md),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
            ) {
                ProfileAvatar(state.profile, Modifier.size(TvDimensions.accountAvatarSize))
                Text(state.profile.name, color = MaterialTheme.colorScheme.onSurface, style = MaterialTheme.typography.headlineMedium)
                Text(
                    stringResource(when (state.profile.type) {
                        ProfileType.ADULT -> R.string.profiles_adult
                        ProfileType.TEEN -> R.string.profiles_teen
                        ProfileType.KIDS -> R.string.profiles_kids
                    }),
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    style = MaterialTheme.typography.bodyMedium,
                )
            }
            Column(
                modifier = Modifier.weight(1f)
                    .clip(MaterialTheme.shapes.medium)
                    .background(MaterialTheme.colorScheme.surface)
                    .padding(TecnocableSpacing.md),
                verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
            ) {
                Text("Tu servicio", color = MaterialTheme.colorScheme.onSurface,
                    style = MaterialTheme.typography.titleLarge)
                AccountFact(stringResource(R.string.account_holder), state.accountName)
                AccountFact(stringResource(R.string.account_plan), state.planName)
                AccountFact(stringResource(R.string.account_streams), stringResource(R.string.account_streams_value, state.maxConcurrentStreams))
                AccountFact(stringResource(R.string.account_service), stringResource(R.string.account_active), emphasized = true)
                AccountFact(stringResource(R.string.account_parental), stringResource(R.string.account_parental_value))
            }
        }
        Text("Perfiles y seguridad", color = MaterialTheme.colorScheme.onBackground,
            style = MaterialTheme.typography.titleLarge)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Button(
                onClick = onOpenProfiles,
                modifier = Modifier.focusRequester(profilesRequester).testTag("account-change-profile"),
            ) {
                Text(stringResource(R.string.account_change_profile), style = MaterialTheme.typography.labelLarge)
            }
            Button(
                onClick = onOpenProfileManagement,
                modifier = Modifier.focusRequester(managementRequester).testTag("account-manage-profiles"),
            ) {
                Text(stringResource(R.string.account_manage_profiles), style = MaterialTheme.typography.labelLarge)
            }
            Button(
                onClick = onLogout,
                modifier = Modifier.focusRequester(logoutRequester).testTag("account-logout"),
                colors = ButtonDefaults.colors(
                    containerColor = MaterialTheme.colorScheme.surfaceVariant,
                    contentColor = MaterialTheme.colorScheme.onSurface,
                    focusedContainerColor = MaterialTheme.colorScheme.error,
                    focusedContentColor = MaterialTheme.colorScheme.onError,
                ),
                border = ButtonDefaults.border(
                    focusedBorder = Border(BorderStroke(TecnocableSpacing.focusBorder, MaterialTheme.colorScheme.border)),
                ),
            ) {
                Text(stringResource(R.string.account_logout), style = MaterialTheme.typography.labelLarge)
            }
        }
    }
}

@Composable
private fun AccountFact(label: String, value: String, emphasized: Boolean = false) {
    Column(modifier = Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(label, color = MaterialTheme.colorScheme.onSurfaceVariant, style = MaterialTheme.typography.bodyMedium)
        Text(
            value,
            color = if (emphasized) TecnocableColors.Success else MaterialTheme.colorScheme.onSurface,
            style = MaterialTheme.typography.bodyLarge,
        )
    }
}

@Composable
private fun AccountStatus(message: String) {
    Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
        Text(message, color = MaterialTheme.colorScheme.onBackground, style = MaterialTheme.typography.bodyLarge)
    }
}

@Composable
private fun AccountError(onRetry: () -> Unit) {
    val requester = remember { FocusRequester() }
    LaunchedEffect(Unit) { requester.requestFocus() }
    Column(Modifier.fillMaxSize(), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Center) {
        Text(stringResource(R.string.account_error), color = MaterialTheme.colorScheme.onBackground, style = MaterialTheme.typography.bodyLarge)
        Spacer(Modifier.height(TecnocableSpacing.md))
        Button(onClick = onRetry, modifier = Modifier.focusRequester(requester)) {
            Text(stringResource(R.string.home_retry), style = MaterialTheme.typography.labelLarge)
        }
    }
}
