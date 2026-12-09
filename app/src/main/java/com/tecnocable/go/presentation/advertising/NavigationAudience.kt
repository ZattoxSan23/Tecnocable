package com.tecnocable.go.presentation.advertising

import android.os.SystemClock
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.DisposableEffect
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.repository.PlaybackSignalsRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import java.util.UUID
import javax.inject.Inject
import kotlinx.coroutines.delay
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

@HiltViewModel
class NavigationAudienceViewModel @Inject constructor(
    private val profiles: ProfileRepository,
    private val signals: PlaybackSignalsRepository,
) : ViewModel() {
    private var session = AudienceSession("", UUID.randomUUID().toString())
    private var profileId: String? = null
    private val serial = Mutex()

    suspend fun report(section: String, foreground: Boolean) = serial.withLock {
        val profile = (profiles.getActiveProfile() as? AppResult.Success)?.value ?: return@withLock
        if (!foreground && currentSection != section) return@withLock
        if (profile.id != profileId) {
            profileId = profile.id
            session = AudienceSession(profile.id, UUID.randomUUID().toString(), section)
        }
        // Reuse the session across sections: the backend closes and credits the prior
        // section on the transition instead of leaving a second presence alive.
        currentSection = section
        try {
            signals.audience(session.next(if (foreground) "BROWSING" else "BACKGROUND", foreground, SystemClock.elapsedRealtime(), section))
            signals.flush(profile)
        } catch (error: CancellationException) { throw error } catch (_: Exception) { }
    }

    private var currentSection: String? = null
    fun background(section: String) { viewModelScope.launch { report(section, false) } }
}

@Composable
fun NavigationAudience(section: String, viewModel: NavigationAudienceViewModel = hiltViewModel()) {
    val owner = LocalLifecycleOwner.current
    LaunchedEffect(section, owner) {
        while (true) {
            viewModel.report(section, owner.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED))
            delay(30_000L)
        }
    }
    DisposableEffect(owner, section) {
        val observer = LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_STOP) viewModel.background(section)
        }
        owner.lifecycle.addObserver(observer)
        onDispose {
            owner.lifecycle.removeObserver(observer)
            viewModel.background(section)
        }
    }
}
