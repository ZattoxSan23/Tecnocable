package com.tecnocable.go.presentation.advertising

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.AdContext
import com.tecnocable.go.domain.model.AdPlacement
import com.tecnocable.go.domain.model.BannerAd
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.repository.AdvertisingRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.testing.MainDispatcherRule
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.withContext
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class AdvertisingViewModelTest {
    @get:Rule val dispatcherRule = MainDispatcherRule()

    @Test fun lateResponseFromOldContentCannotReplaceNewBanner() = runTest {
        val oldResponse = CompletableDeferred<AppResult<BannerAd?>>()
        val ads = object : AdvertisingRepository {
            override suspend fun active(profileId: String, placement: AdPlacement, context: AdContext): AppResult<BannerAd?> =
                if (context.channelId == "old") withContext(NonCancellable) { oldResponse.await() }
                else AppResult.Success(banner("new"))
        }
        val vm = AdvertisingViewModel(ads, profiles())
        vm.load(AdPlacement.PLAYBACK, AdContext(channelId = "old"))
        runCurrent()
        vm.load(AdPlacement.PLAYBACK, AdContext(channelId = "new"))
        runCurrent()
        oldResponse.complete(AppResult.Success(banner("old")))
        runCurrent()
        assertEquals("new", vm.banner.value?.id)
    }

    @Test fun clearPreventsLateResponseRestoringBanner() = runTest {
        val response = CompletableDeferred<AppResult<BannerAd?>>()
        val vm = AdvertisingViewModel(object : AdvertisingRepository {
            override suspend fun active(profileId: String, placement: AdPlacement, context: AdContext) = withContext(NonCancellable) { response.await() }
        }, profiles())
        vm.load(AdPlacement.PLAYBACK, AdContext(channelId = "old"))
        runCurrent()
        vm.clear()
        response.complete(AppResult.Success(banner("old")))
        runCurrent()
        assertEquals(null, vm.banner.value)
    }

    private fun banner(id: String) = BannerAd(id, "https://example.test/$id.png", id, 10, 60)
    private fun profiles() = object : ProfileRepository {
        override suspend fun getProfiles() = AppResult.Success(emptyList<Profile>())
        override suspend fun getActiveProfile() = AppResult.Success(Profile("profile-1", "user-1", "Adulto", ProfileType.ADULT, "avatar"))
        override suspend fun setActiveProfile(profileId: String) = AppResult.Success(Unit)
    }
}
