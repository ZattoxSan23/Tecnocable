package com.tecnocable.go.presentation.advertising

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.AdContext
import com.tecnocable.go.domain.model.AdPlacement
import com.tecnocable.go.domain.model.BannerAd
import com.tecnocable.go.domain.repository.AdvertisingRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

@HiltViewModel
class AdvertisingViewModel @Inject constructor(private val ads: AdvertisingRepository, private val profiles: ProfileRepository) : ViewModel() {
    private val _banner = MutableStateFlow<BannerAd?>(null)
    val banner = _banner.asStateFlow()
    private var request: Job? = null
    private var generation = 0L
    private var selection: Triple<String, AdPlacement, AdContext>? = null

    fun load(placement: AdPlacement, context: AdContext) {
        request?.cancel()
        val currentGeneration = ++generation
        request = viewModelScope.launch {
            val profile = (profiles.getActiveProfile() as? AppResult.Success)?.value ?: run { _banner.value = null; return@launch }
            if (currentGeneration != generation) return@launch
            val currentSelection = Triple(profile.id, placement, context)
            if (selection != currentSelection) {
                selection = currentSelection
                _banner.value = null
            }
            val result = ads.active(profile.id, placement, context)
            if (currentGeneration == generation) _banner.value = (result as? AppResult.Success)?.value
        }
    }
    fun clear() {
        request?.cancel()
        generation++
        selection = null
        _banner.value = null
    }
}
