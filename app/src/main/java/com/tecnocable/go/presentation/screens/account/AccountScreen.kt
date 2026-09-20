package com.tecnocable.go.presentation.screens.account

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
            .padding(horizontal = TecnocableSpacing.xxl, vertical = TecnocableSpacing.xl),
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
        modifier = Modifier.fillMaxSize().padding(top = TecnocableSpacing.lg).verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md),
    ) {
        Text(stringResource(R.string.account_title), color = MaterialTheme.colorScheme.onBackground, style = MaterialTheme.typography.displayLarge)
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.xl),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(
                modifier = Modifier
                    .width((LocalConfiguration.current.screenWidthDp * .28f).dp.coerceIn(180.dp, TvDimensions.accountProfileWidth))
                    .clip(MaterialTheme.shapes.medium)
                    .background(MaterialTheme.colorScheme.surface)
                    .padding(TecnocableSpacing.md),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.sm),
            ) {
                ProfileAvatar(state.profile, Modifier.height(TvDimensions.accountAvatarSize).fillMaxWidth())
                Text(state.profile.name, color = MaterialTheme.colorScheme.onSurface, style = MaterialTheme.typography.headlineMedium)
                Text(
                    if (state.profile.type == ProfileType.KIDS) stringResource(R.string.profiles_kids) else stringResource(R.string.profiles_adult),
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    style = MaterialTheme.typography.bodyMedium,
                )
            }
            Column(modifier = Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(TecnocableSpacing.md)) {
                AccountFact(stringResource(R.string.account_holder), state.accountName)
                AccountFact(stringResource(R.string.account_plan), state.planName)
                AccountFact(stringResource(R.string.account_streams), stringResource(R.string.account_streams_value, state.maxConcurrentStreams))
                AccountFact(stringResource(R.string.account_service), stringResource(R.string.account_active), emphasized = true)
                AccountFact(stringResource(R.string.account_parental), stringResource(R.string.account_parental_value))
            }
        }
        Row(horizontalArrangement = Arrangement.spacedBy(TecnocableSpacing.md)) {
            Button(
                onClick = onOpenProfiles,
                modifier = Modifier
                    .focusRequester(profilesRequester)
                    .focusProperties { right = managementRequester }
                    .testTag("account-change-profile"),
            ) {
                Text(stringResource(R.string.account_change_profile), style = MaterialTheme.typography.labelLarge)
            }
            Button(
                onClick = onOpenProfileManagement,
                modifier = Modifier
                    .focusRequester(managementRequester)
                    .focusProperties {
                        left = profilesRequester
                        right = logoutRequester
                    }
                    .testTag("account-manage-profiles"),
            ) {
                Text(stringResource(R.string.account_manage_profiles), style = MaterialTheme.typography.labelLarge)
            }
            Button(
                onClick = onLogout,
                modifier = Modifier
                    .focusRequester(logoutRequester)
                    .focusProperties { left = managementRequester }
                    .testTag("account-logout"),
                colors = ButtonDefaults.colors(
                    containerColor = MaterialTheme.colorScheme.surfaceVariant,
                    contentColor = MaterialTheme.colorScheme.onSurfaceVariant,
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
    Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
        Text(label, color = MaterialTheme.colorScheme.onSurfaceVariant, style = MaterialTheme.typography.bodyMedium)
        Text(
            value,
            color = if (emphasized) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurface,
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
