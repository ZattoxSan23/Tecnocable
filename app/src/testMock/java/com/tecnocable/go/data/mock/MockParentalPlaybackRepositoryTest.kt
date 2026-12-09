package com.tecnocable.go.data.mock

import com.tecnocable.go.BuildConfig
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.PlayableContent
import com.tecnocable.go.domain.model.StreamType
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class MockParentalPlaybackRepositoryTest {
    private val parental = MockParentalRepository()
    private val playback = MockPlaybackRepository(parental)

    @Test
    fun onlyMockPinCreatesTemporaryParentalGrant() = runBlocking {
        assertEquals(
            AppResult.Failure(AppError.ParentalPinInvalid),
            parental.validatePin(MockData.ADULT_PROFILE_ID, "0000"),
        )
        assertTrue(parental.validatePin(MockData.ADULT_PROFILE_ID, MockData.MOCK_PIN) is AppResult.Success)
    }

    @Test
    fun knownLivePlaybackUsesFlavorHlsUrlOnlyAfterAdultAuthorization() = runBlocking {
        val adultChannel = MockData.channels.first { it.isAdult }

        assertEquals(
            AppResult.Failure(AppError.ParentalAuthorizationRequired),
            playback.requestPlayback(PlayableContent.LiveChannel(adultChannel.id), MockData.ADULT_PROFILE_ID),
        )
        parental.validatePin(MockData.ADULT_PROFILE_ID, MockData.MOCK_PIN)

        val result = playback.requestPlayback(PlayableContent.LiveChannel(adultChannel.id), MockData.ADULT_PROFILE_ID)
        val info = (result as AppResult.Success).value
        assertEquals(StreamType.HLS, info.streamType)
        assertEquals(BuildConfig.MOCK_HLS_URL, info.playbackUrl)
    }

    @Test
    fun unknownLiveAndVodPlaybackRemainUnavailable() = runBlocking {
        assertEquals(
            AppResult.Failure(AppError.ContentUnavailable),
            playback.requestPlayback(PlayableContent.LiveChannel("unknown"), MockData.ADULT_PROFILE_ID),
        )
        assertEquals(
            AppResult.Failure(AppError.ContentUnavailable),
            playback.requestPlayback(PlayableContent.Movie("vod-1"), MockData.ADULT_PROFILE_ID),
        )
    }

    @Test
    fun concurrentPinValidationLeavesAValidGrantAvailable() = runBlocking {
        coroutineScope {
            (1..200).map {
                async(Dispatchers.Default) {
                    parental.validatePin(MockData.ADULT_PROFILE_ID, MockData.MOCK_PIN)
                }
            }.awaitAll()
        }

        assertTrue(parental.hasValidGrant(MockData.ADULT_PROFILE_ID))
    }
}
