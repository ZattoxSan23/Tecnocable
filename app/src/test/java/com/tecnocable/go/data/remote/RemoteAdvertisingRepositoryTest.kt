package com.tecnocable.go.data.remote

import com.tecnocable.go.BuildConfig
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.tv.ActiveBannerAdResponseDto
import com.tecnocable.go.data.remote.tv.BannerAdDto
import com.tecnocable.go.data.remote.tv.CreatePlaybackDto
import com.tecnocable.go.data.remote.tv.RemoteAdvertisingRepository
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.domain.model.AdContext
import com.tecnocable.go.domain.model.AdPlacement
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class RemoteAdvertisingRepositoryTest {
    @Test fun resolvesBackendAssetPathForCoil() = runTest {
        val banner = active("/assets/ad.png")
        assertEquals(BuildConfig.API_BASE_URL.trimEnd('/') + "/assets/ad.png", banner.imageUrl)
    }

    @Test fun keepsAbsoluteAssetUrl() = runTest {
        assertEquals("https://cdn.example/ad.png", active("https://cdn.example/ad.png").imageUrl)
    }

    @Test fun rejectsInvalidAssetUrl() = runTest {
        val result = repository("javascript:alert(1)").active("profile-1", AdPlacement.PLAYBACK, AdContext(channelId = "channel-1"))
        assertTrue(result is AppResult.Failure)
    }

    @Test fun emptyCampaignDoesNotCreateBanner() = runTest {
        val result = RemoteAdvertisingRepository(object : FakeRemote() {
            override suspend fun activeBannerAd(profileId: String, placement: String, section: String?, channelId: String?, movieId: String?, seriesId: String?, seasonId: String?, episodeId: String?) = ActiveBannerAdResponseDto()
        }).active("profile-1", AdPlacement.PLAYBACK, AdContext(channelId = "channel-1"))
        assertEquals(null, (result as AppResult.Success).value)
    }

    private suspend fun active(url: String) = (repository(url).active("profile-1", AdPlacement.PLAYBACK, AdContext(channelId = "channel-1")) as AppResult.Success).value!!
    private fun repository(url: String) = RemoteAdvertisingRepository(object : FakeRemote() {
        override suspend fun activeBannerAd(profileId: String, placement: String, section: String?, channelId: String?, movieId: String?, seriesId: String?, seasonId: String?, episodeId: String?) = ActiveBannerAdResponseDto(BannerAdDto("ad-1", url, "Anuncio", 10, 60))
    })

    private open class FakeRemote : TvRemoteDataSource {
        override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
        override suspend fun heartbeat(playbackId: String) = Unit
        override suspend fun release(playbackId: String) = Unit
    }
}
