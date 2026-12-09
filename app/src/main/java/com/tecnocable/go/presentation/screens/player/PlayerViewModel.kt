package com.tecnocable.go.presentation.screens.player

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.ContentAdvisory
import com.tecnocable.go.domain.model.ContentType
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.domain.model.NextEpisode
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.model.PlaybackProgress
import com.tecnocable.go.domain.model.Program
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.model.VideoPresentation
import com.tecnocable.go.domain.repository.ChannelRepository
import com.tecnocable.go.domain.repository.MovieRepository
import com.tecnocable.go.domain.repository.PlaybackProgressRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.repository.CatalogUpdatesRepository
import com.tecnocable.go.domain.repository.PreviewThumbnailRepository
import com.tecnocable.go.domain.repository.SeriesRepository
import com.tecnocable.go.domain.usecase.RequestPlaybackUseCase
import com.tecnocable.go.domain.usecase.ValidateParentalPinUseCase
import com.tecnocable.go.presentation.navigation.AppRoute
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.Deferred
import kotlinx.coroutines.async
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.conflate
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull
import java.time.Instant
import kotlin.math.abs

data class PlayerContent(
    val id: String,
    val title: String,
    val description: String?,
    val ageRating: String?,
    val rating: Double?,
    val artworkUrl: String?,
    val logoUrl: String?,
    val currentProgram: Program?,
    val isLive: Boolean,
    val introStartSeconds: Long = 0,
    val introEndSeconds: Long = 0,
    val creditsStartSeconds: Long? = null,
    val nextEpisode: NextEpisode? = null,
    val seriesId: String? = null,
    val seriesTitle: String? = null,
    val seasonId: String? = null,
    val seasonNumber: Int? = null,
    val episodeNumber: Int? = null,
    val year: Int? = null,
    val genres: List<String> = emptyList(),
    val advisories: List<ContentAdvisory> = emptyList(),
    val videoPresentation: VideoPresentation? = null,
    val durationSeconds: Long? = null,
)

enum class PlayerUiMessage { ConcurrentStreamLimit, SessionExpired, ServiceUnauthorized, ParentalAuthorizationRequired, ContentUnavailable, PlaybackFailed }

sealed interface PlayerUiState {
    data object Authorizing : PlayerUiState
    data class Ready(val content: PlayerContent, val playbackInfo: PlaybackInfo) : PlayerUiState {
        val channel get() = content
    }
    data class ParentalUnlock(val content: PlayerContent, val invalidPin: Boolean = false, val isSubmitting: Boolean = false, val profileEntry: Boolean = false) : PlayerUiState {
        val channel get() = content
    }
    data class ParentalSetup(val content: PlayerContent) : PlayerUiState
    data class Denied(val message: PlayerUiMessage) : PlayerUiState
    data class Error(val message: PlayerUiMessage = PlayerUiMessage.PlaybackFailed) : PlayerUiState
}

@HiltViewModel
class PlayerViewModel @Inject constructor(
    savedStateHandle: SavedStateHandle,
    private val profileRepository: ProfileRepository,
    private val channelRepository: ChannelRepository,
    private val movieRepository: MovieRepository,
    private val seriesRepository: SeriesRepository,
    private val progressRepository: PlaybackProgressRepository,
    private val requestPlayback: RequestPlaybackUseCase,
    private val validateParentalPin: ValidateParentalPinUseCase,
    private val previewThumbnailRepository: PreviewThumbnailRepository,
    private val catalogUpdatesRepository: CatalogUpdatesRepository,
) : ViewModel() {
    private val contentType = savedStateHandle.get<String>(AppRoute.Player.CONTENT_TYPE)
    private val contentId = savedStateHandle.get<String>(AppRoute.Player.CONTENT_ID)
    private val _uiState = MutableStateFlow<PlayerUiState>(PlayerUiState.Authorizing)
    val uiState = _uiState.asStateFlow()
    private val _exitDetails = MutableStateFlow<PlayerExitDetailsState?>(null)
    val exitDetails = _exitDetails.asStateFlow()
    private var authorizationJob: Job? = null
    private var authorizationGeneration = 0L
    private var exitDetailsJob: Job? = null
    private var pendingProfileId: String? = null
    private var currentContentType: ContentType? = null
    private var currentContentId: String? = null
    private var currentProfileId: String? = null
    private var entryResumePosition: Pair<String, Long>? = null
    private var currentPositionSec = 0L
    private var lastPersistedPositionSec = 0L
    private var currentDurationSec = 0L
    private var currentPlaybackId: String? = null
    private val playbackReleases = mutableMapOf<String, Deferred<AppResult<Unit>>>()
    private var exitRequested = false
    private var progressSaveJob: Job? = null
    private var pendingProgressSave: PendingProgressSave? = null

    private data class PendingProgressSave(
        val progress: PlaybackProgress,
        val completions: MutableList<() -> Unit>,
    )

    init {
        authorize()
        viewModelScope.launch {
            catalogUpdatesRepository.observeChanges().conflate().collectLatest {
                val ready = _uiState.value as? PlayerUiState.Ready ?: return@collectLatest
                loadPreviewFrames(ready.content.id, ready.playbackInfo, retries = 6)
            }
        }
    }

    fun retry() {
        if (_uiState.value == PlayerUiState.Authorizing || authorizationJob?.isActive == true) return
        authorize()
    }

    fun heartbeat() {
        val playbackId = (_uiState.value as? PlayerUiState.Ready)?.playbackInfo?.playbackId ?: return
        viewModelScope.launch {
            val result = requestPlayback.heartbeat(playbackId)
            val ready = _uiState.value as? PlayerUiState.Ready ?: return@launch
            if (ready.playbackInfo.playbackId != playbackId) return@launch
            if (result is AppResult.Failure) {
                stopOnPolicyFailure(ready, result.error, saveCurrentProgress = true)
            }
        }
    }

    private suspend fun stopOnPolicyFailure(ready: PlayerUiState.Ready, error: AppError, saveCurrentProgress: Boolean) {
        when (error) {
            AppError.ParentalAuthorizationRequired, AppError.ProfileUnlockRequired -> {
                val profile = (profileRepository.getActiveProfile() as? AppResult.Success)?.value
                if (profile == null) {
                    _uiState.value = PlayerUiState.Denied(PlayerUiMessage.ServiceUnauthorized)
                    return
                }
                pendingProfileId = profile.id
                if (!ready.content.isLive) entryResumePosition = profile.id to currentPositionSec
                if (saveCurrentProgress) saveProgressNow()
                _uiState.value = PlayerUiState.ParentalUnlock(ready.content, profileEntry = error == AppError.ProfileUnlockRequired)
            }
            AppError.ParentalSetupRequired -> {
                if (saveCurrentProgress) saveProgressNow()
                _uiState.value = PlayerUiState.ParentalSetup(ready.content)
            }
            AppError.ContentUnavailable -> {
                if (saveCurrentProgress) saveProgressNow()
                _uiState.value = PlayerUiState.Denied(PlayerUiMessage.ContentUnavailable)
            }
            AppError.PlaybackNotFound -> {
                if (saveCurrentProgress) saveProgressNow()
                _uiState.value = PlayerUiState.Error(PlayerUiMessage.PlaybackFailed)
            }
            AppError.Unauthorized -> {
                if (saveCurrentProgress) saveProgressNow()
                _uiState.value = PlayerUiState.Denied(PlayerUiMessage.SessionExpired)
            }
            else -> Unit
        }
    }

    fun releasePlayback(playbackId: String? = currentPlaybackId) {
        playbackId?.let(::releaseLease)
    }

    private fun releaseLease(playbackId: String): Deferred<AppResult<Unit>> =
        playbackReleases.getOrPut(playbackId) {
            viewModelScope.async { requestPlayback.release(playbackId) }
        }

    private suspend fun releasePreviousPlayback(): Boolean {
        val playbackId = currentPlaybackId ?: return true
        return when (releaseLease(playbackId).await()) {
            is AppResult.Success -> true
            is AppResult.Failure -> {
                playbackReleases.remove(playbackId)
                _uiState.value = PlayerUiState.Error()
                false
            }
        }
    }

    fun onPlaybackTick(positionMs: Long, durationMs: Long, isPlaying: Boolean) {
        if (exitRequested) return
        currentPositionSec = (positionMs / 1_000L).coerceAtLeast(0L)
        currentDurationSec = (durationMs / 1_000L).coerceAtLeast(0L)
        if (isPlaying && abs(currentPositionSec - lastPersistedPositionSec) >= PROGRESS_SAVE_INTERVAL_SECONDS) {
            saveProgressNow()
        }
    }

    fun onPlaybackPaused() {
        if (exitRequested) return
        saveProgressNow()
    }

    fun onPlaybackStopped() {
        if (exitRequested) return
        saveProgressNow()
    }

    fun onExit(onComplete: () -> Unit) {
        if (exitRequested) return
        exitRequested = true
        val playbackId = currentPlaybackId
        saveProgressNow(onComplete = {
            if (playbackId == null) {
                onComplete()
            } else {
                viewModelScope.launch {
                    withTimeoutOrNull(PLAYBACK_RELEASE_TIMEOUT_MS) {
                        releaseLease(playbackId).await()
                    }
                    onComplete()
                }
            }
        })
    }

    fun loadExitDetails() {
        val ready = _uiState.value as? PlayerUiState.Ready ?: return
        val profileId = currentProfileId ?: return
        val content = ready.content
        if (!content.chromeCapabilities().showExitDetails) return
        exitDetailsJob?.cancel()
        exitDetailsJob = null
        val currentProgress = currentContentType
            ?.takeIf { currentDurationSec > 0 }
            ?.let { type ->
                PlaybackProgress(
                    profileId = profileId,
                    contentType = type,
                    contentId = content.id,
                    positionSeconds = currentPositionSec.coerceIn(0L, currentDurationSec),
                    durationSeconds = currentDurationSec,
                    updatedAt = Instant.now(),
                    completed = currentPositionSec * 10 >= currentDurationSec * 9,
                )
            }
        _exitDetails.value = buildPlayerExitDetails(
            content = content,
            detail = null,
            progress = currentProgress,
            similar = emptyList(),
        )
        val seriesId = content.seriesId?.takeIf(String::isNotBlank) ?: return
        exitDetailsJob = viewModelScope.launch {
            val detail = (seriesRepository.getSeriesDetail(profileId, seriesId) as? AppResult.Success)?.value
            val storedProgress = currentProgress ?: currentContentType?.let { type ->
                (progressRepository.getProgress(profileId, type, content.id) as? AppResult.Success)?.value
            }
            val currentState = _exitDetails.value ?: return@launch
            _exitDetails.value = buildPlayerExitDetails(
                content = content,
                detail = detail,
                progress = currentState.progress ?: storedProgress,
                similar = currentState.similar,
            )
            val similar = (seriesRepository.getSimilarSeries(profileId, seriesId) as? AppResult.Success)?.value.orEmpty()
            _exitDetails.value = _exitDetails.value?.copy(similar = similar)
        }
    }

    fun clearExitDetails() {
        exitDetailsJob?.cancel()
        exitDetailsJob = null
        _exitDetails.value = null
    }

    fun onPlaybackCompleted() {
        if (exitRequested) return
        if (currentDurationSec > 0) {
            currentPositionSec = currentDurationSec
            saveProgressNow(forceCompleted = true)
        }
    }

    fun submitParentalPin(pin: String) {
        val state = _uiState.value as? PlayerUiState.ParentalUnlock ?: return
        val profileId = pendingProfileId ?: return
        if (state.isSubmitting) return
        _uiState.value = state.copy(invalidPin = false, isSubmitting = true)
        viewModelScope.launch {
            when (val result = if (state.profileEntry) profileRepository.unlockProfile(profileId, pin) else validateParentalPin(profileId, pin)) {
                is AppResult.Success -> authorize()
                is AppResult.Failure -> if (result.error == AppError.ParentalPinInvalid || (state.profileEntry && result.error == AppError.ParentalAuthorizationRequired)) {
                    val current = _uiState.value as? PlayerUiState.ParentalUnlock ?: return@launch
                    _uiState.value = current.copy(invalidPin = true, isSubmitting = false)
                } else {
                    pendingProfileId = null
                    _uiState.value = PlayerUiState.Error()
                }
            }
        }
    }

    private fun authorize() {
        val requestedId = contentId?.takeIf(String::isNotBlank) ?: return publishInvalidContent()
        authorizationGeneration++
        _uiState.value = PlayerUiState.Authorizing
        authorizationJob = viewModelScope.launch {
            if (!releasePreviousPlayback()) return@launch
            val profile = when (val result = profileRepository.getActiveProfile()) {
                is AppResult.Success -> result.value
                is AppResult.Failure -> return@launch publishFailure(result.error)
            }
            val resolved = when (contentType) {
                "channel" -> when (val result = channelRepository.getChannel(profile.id, requestedId)) {
                    is AppResult.Success -> result.value.toPlayerContent() to PlayableContent.LiveChannel(requestedId)
                    is AppResult.Failure -> return@launch publishFailure(result.error)
                }
                "movie" -> when (val result = movieRepository.getMovie(profile.id, requestedId)) {
                    is AppResult.Success -> result.value.toPlayerContent() to PlayableContent.Movie(requestedId)
                    is AppResult.Failure -> return@launch publishFailure(result.error)
                }
                "episode" -> when (val result = seriesRepository.getEpisode(profile.id, requestedId)) {
                    is AppResult.Success -> result.value.let { episode ->
                        val nextEpisode = (seriesRepository.getNextEpisode(profile.id, requestedId) as? AppResult.Success)?.value
                        PlayerContent(
                            id = episode.id,
                            title = episode.title,
                            description = episode.description,
                            ageRating = episode.ageRating,
                            rating = null,
                            artworkUrl = episode.thumbnailUrl,
                            logoUrl = null,
                            currentProgram = null,
                            isLive = false,
                            introStartSeconds = episode.introStartSeconds,
                            introEndSeconds = episode.introEndSeconds,
                            creditsStartSeconds = episode.creditsStartSeconds,
                            nextEpisode = nextEpisode,
                            seriesId = episode.seriesId,
                            seriesTitle = episode.seriesTitle.takeIf(String::isNotBlank),
                            seasonId = episode.seasonId,
                            seasonNumber = episode.seasonNumber.takeIf { it > 0 },
                            episodeNumber = episode.number.takeIf { it > 0 },
                            year = episode.year,
                            genres = episode.genres,
                            advisories = episode.advisories,
                            videoPresentation = episode.videoPresentation,
                            durationSeconds = episode.durationSeconds,
                        ) to PlayableContent.Episode(requestedId)
                    }
                    is AppResult.Failure -> return@launch publishFailure(result.error)
                }
                else -> return@launch publishInvalidContent()
            }
            val (content, playable) = resolved
            when (val result = requestPlayback(playable, profile.id)) {
                is AppResult.Success -> {
                    pendingProfileId = null
                    currentPlaybackId = result.value.playbackId
                    if (content.isLive) {
                        _uiState.value = PlayerUiState.Ready(content, result.value)
                        return@launch
                    }

					val progressType = when (contentType) {
						"movie" -> ContentType.MOVIE
						"episode" -> ContentType.EPISODE
						else -> null
					}
					currentProfileId = profile.id
					currentContentType = progressType
					currentContentId = requestedId
					val saved = progressType?.let { type ->
						(progressRepository.getProgress(profile.id, type, requestedId) as? AppResult.Success)?.value
					}
					val resumeSeconds = entryResumePosition?.takeIf { it.first == profile.id }?.second ?: saved?.takeIf {
						!it.completed && it.positionSeconds > RESUME_THRESHOLD_SECONDS &&
						it.durationSeconds > 0 && it.positionSeconds * 10 < it.durationSeconds * 9
					}?.positionSeconds ?: 0L
					entryResumePosition = null
                    currentPositionSec = resumeSeconds
					lastPersistedPositionSec = saved?.positionSeconds ?: 0L
					currentDurationSec = saved?.durationSeconds ?: 0L
					val readyInfo = result.value.copy(initialPositionMs = resumeSeconds * 1_000L)
					_uiState.value = PlayerUiState.Ready(
						content,
						readyInfo,
					)
                    loadPreviewFrames(content.id, readyInfo, retries = 6)
                }
                is AppResult.Failure -> when (result.error) {
                    AppError.ParentalAuthorizationRequired -> {
                        pendingProfileId = profile.id
                        _uiState.value = PlayerUiState.ParentalUnlock(content)
                    }
                    AppError.ProfileUnlockRequired -> {
                        pendingProfileId = profile.id
                        _uiState.value = PlayerUiState.ParentalUnlock(content, profileEntry = true)
                    }
                    AppError.ParentalSetupRequired -> {
                        pendingProfileId = null
                        _uiState.value = PlayerUiState.ParentalSetup(content)
                    }
                    else -> {
                        pendingProfileId = null
                        publishFailure(result.error)
                    }
                }
            }
        }
    }

    private fun loadPreviewFrames(contentId: String, playbackInfo: PlaybackInfo, retries: Int = 1) {
        val manifestUrl = playbackInfo.previewManifestUrl ?: return
        val generation = authorizationGeneration
        viewModelScope.launch {
            repeat(retries.coerceAtLeast(1)) { attempt ->
                val frames = (previewThumbnailRepository.load(manifestUrl) as? AppResult.Success)?.value.orEmpty()
                val current = _uiState.value as? PlayerUiState.Ready ?: return@launch
                if (generation != authorizationGeneration || current.content.id != contentId ||
                    current.playbackInfo.playbackId != playbackInfo.playbackId ||
                    current.playbackInfo.previewManifestUrl != manifestUrl) return@launch
                if (frames.isNotEmpty()) {
                    _uiState.value = current.copy(
                        playbackInfo = current.playbackInfo.copy(previewThumbnails = frames),
                    )
                    return@launch
                }
                if (attempt < retries - 1) delay(2_000)
            }
        }
    }

    private fun saveProgressNow(forceCompleted: Boolean = false, onComplete: (() -> Unit)? = null) {
        val profileId = currentProfileId
        val contentType = currentContentType
        val contentId = currentContentId
        if (profileId == null || contentType == null || contentId == null) {
            onComplete?.invoke()
            return
        }
        val positionSec = currentPositionSec
        val durationSec = currentDurationSec
		if (positionSec <= 0 || durationSec <= 0 || (!forceCompleted && positionSec == lastPersistedPositionSec && progressSaveJob?.isActive != true)) {
			onComplete?.invoke()
			return
		}
        val progress = PlaybackProgress(
                profileId = profileId,
                contentType = contentType,
                contentId = contentId,
                positionSeconds = positionSec,
                durationSeconds = durationSec,
                updatedAt = Instant.now(),
				completed = forceCompleted || positionSec * 10 >= durationSec * 9,
            )
        if (progressSaveJob?.isActive == true) {
            val completions = pendingProgressSave?.completions ?: mutableListOf()
            onComplete?.let(completions::add)
            pendingProgressSave = PendingProgressSave(progress, completions)
            return
        }
        progressSaveJob = viewModelScope.launch {
            var current = PendingProgressSave(progress, mutableListOf<() -> Unit>().apply {
                onComplete?.let(::add)
            })
            while (true) {
                val result = withTimeoutOrNull(PROGRESS_REQUEST_TIMEOUT_MS) {
                    progressRepository.saveProgress(current.progress)
                }
                if (result is AppResult.Success) {
                    lastPersistedPositionSec = current.progress.positionSeconds
                } else if (result is AppResult.Failure) {
                    val ready = _uiState.value as? PlayerUiState.Ready
                    if (ready != null && ready.content.id == current.progress.contentId) {
                        stopOnPolicyFailure(ready, result.error, saveCurrentProgress = false)
                    }
                }
                val next = pendingProgressSave
                pendingProgressSave = null
                if (next == null) {
                    current.completions.forEach { it() }
                    break
                }
                next.completions.addAll(0, current.completions)
                current = next
            }
        }
    }

    private fun publishInvalidContent() { _uiState.value = PlayerUiState.Error(PlayerUiMessage.ContentUnavailable) }

    private fun publishFailure(error: AppError) {
        _uiState.value = when (error) {
            AppError.ConcurrentStreamLimit -> PlayerUiState.Denied(PlayerUiMessage.ConcurrentStreamLimit)
            AppError.Unauthorized -> PlayerUiState.Denied(PlayerUiMessage.SessionExpired)
            AppError.CustomerInactive -> PlayerUiState.Denied(PlayerUiMessage.ServiceUnauthorized)
            AppError.ContentUnavailable -> PlayerUiState.Denied(PlayerUiMessage.ContentUnavailable)
            else -> PlayerUiState.Error()
        }
    }

    private fun Channel.toPlayerContent() = PlayerContent(id, name, currentProgram?.description, ageRating, rating, artKey, logoKey, currentProgram, true)
    private fun Movie.toPlayerContent() = PlayerContent(
        id = id,
        title = title,
        description = description,
        ageRating = ageRating,
        rating = rating,
        artworkUrl = backdropUrl ?: posterUrl,
        logoUrl = posterUrl,
        currentProgram = null,
        isLive = false,
        year = year,
        genres = genres,
        advisories = advisories,
        videoPresentation = videoPresentation,
        durationSeconds = durationSeconds,
    )

	private companion object {
		const val RESUME_THRESHOLD_SECONDS = 30L
		const val PROGRESS_SAVE_INTERVAL_SECONDS = 10L
		const val PROGRESS_REQUEST_TIMEOUT_MS = 3_000L
		const val PLAYBACK_RELEASE_TIMEOUT_MS = 3_000L
	}
}
