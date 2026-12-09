package com.tecnocable.go.data.remote

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.FavoritesStore
import com.tecnocable.go.data.remote.tv.CategoryDto
import com.tecnocable.go.data.remote.tv.ChannelDto
import com.tecnocable.go.data.remote.tv.CreatePlaybackDto
import com.tecnocable.go.data.remote.tv.RemoteChannelRepository
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class RemoteChannelRepositoryAdultTest {
    @Test fun mapsLockedArtworkAndProtectionWithoutUsingOriginalLogo() = runTest {
        val remote = object : TvRemoteDataSource {
            override suspend fun channels(profileId: String) = listOf(
                ChannelDto("adult", "Contenido protegido 18+", "adult", CategoryDto("c", "Adultos", true),
                    null, "/assets/thumbnails/channels/locked/adult.jpg", "18+", true, false,
                    isLocked = true, requiresAdultPin = true),
            )
            override suspend fun createPlayback(request: CreatePlaybackDto) = error("unused")
            override suspend fun heartbeat(playbackId: String) = Unit
            override suspend fun release(playbackId: String) = Unit
        }
        val favorites = object : FavoritesStore {
            override fun observeFavoriteIds(profileId: String) = flowOf(emptySet<String>())
            override suspend fun setFavorite(profileId: String, contentId: String, favorite: Boolean) = Unit
        }

        val result = RemoteChannelRepository(remote, favorites).getChannels("adult-profile") as AppResult.Success
        val channel = result.value.single()
        assertTrue(channel.isLocked)
        assertTrue(channel.requiresAdultPin)
        assertEquals("/assets/thumbnails/channels/locked/adult.jpg", channel.artKey)
        assertEquals("", channel.logoKey)
    }
}
