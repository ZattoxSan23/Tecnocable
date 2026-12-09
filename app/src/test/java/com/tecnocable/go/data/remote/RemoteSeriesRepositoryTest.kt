package com.tecnocable.go.data.remote

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.remote.tv.CreatePlaybackDto
import com.tecnocable.go.data.remote.tv.EpisodeDto
import com.tecnocable.go.data.remote.tv.NextEpisodeDto
import com.tecnocable.go.data.remote.tv.RemoteSeriesRepository
import com.tecnocable.go.data.remote.tv.SeriesDto
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.data.remote.tv.VideoPresentationDto
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class RemoteSeriesRepositoryTest {
    @Test fun explicitSeriesAndEpisodeFlagsReachDomain() = runTest {
        val remote = FakeRemote(
            series = SeriesDto("series-1", "Serie", adult = true),
            episode = EpisodeDto("episode-1", seriesId = "series-1", seriesTitle = "Serie", seasonNumber = 1, episodeNumber = 1, title = "Piloto", adult = true, ageRating = "+18"),
        )
        val repository = RemoteSeriesRepository(remote)
        assertEquals(true, (repository.getSeries("profile") as AppResult.Success).value.single().isAdult)
        val episode = (repository.getEpisode("profile", "episode-1") as AppResult.Success).value
        assertEquals(true, episode.isAdult)
        assertEquals("+18", episode.ageRating)
    }
    @Test fun mapsFirstEpisodeAndIntroContract() = runTest {
        val repository = RemoteSeriesRepository(FakeRemote())
        val series = (repository.getSeries("profile") as AppResult.Success).value.single()
        val episode = (repository.getEpisode("profile", "episode-1") as AppResult.Success).value
        assertEquals("episode-1", series.firstEpisodeId)
        assertEquals(10L, episode.introStartSeconds)
        assertEquals(80L, episode.introEndSeconds)
        assertEquals(1200L, episode.creditsStartSeconds)
    }
    @Test fun resolvesNextEpisodeFromBackendOrdering() = runTest {
        val repository = RemoteSeriesRepository(FakeRemote())

        val next = (repository.getNextEpisode("profile", "episode-1") as AppResult.Success).value

        assertEquals("episode-2", next.id)
        assertEquals(2, next.episodeNumber)
        assertEquals(true, next.isAdult)
    }
    @Test fun treatsZeroCreditsTimestampAsNotConfigured() = runTest {
        val repository = RemoteSeriesRepository(FakeRemote(creditsStartSeconds = 0))

        val episode = (repository.getEpisode("profile", "episode-1") as AppResult.Success).value

        assertNull(episode.creditsStartSeconds)
    }

    @Test fun preservesMetadataThumbnailWhenGeneratedArtworkAlsoExists() = runTest {
        val repository = RemoteSeriesRepository(
            FakeRemote(episode = EpisodeDto(
                "episode-1", seriesId = "series-1", seriesTitle = "Serie", seasonNumber = 1,
                episodeNumber = 1, title = "Piloto", thumbnailUrl = "https://metadata/cover.jpg",
                artworkUrl = "/assets/generated.jpg",
            )),
        )

        val episode = (repository.getEpisode("profile", "episode-1") as AppResult.Success).value

        assertEquals("https://metadata/cover.jpg", episode.thumbnailUrl)
    }

    @Test fun mapsOptionalPlayerMetadataAndPreservesEpisodeSeriesId() = runTest {
        val presentation = VideoPresentationDto("4K", "Dolby Vision")
        val repository = RemoteSeriesRepository(
            FakeRemote(
                series = SeriesDto(
                    "series-1", "Serie", firstEpisodeId = "episode-1",
                    contentAdvisories = listOf("Violencia", "Lenguaje inapropiado"),
                    videoPresentation = presentation,
                ),
                episode = EpisodeDto(
                    "episode-1", seriesId = "series-1", seriesTitle = "Serie", seasonNumber = 1,
                    episodeNumber = 1, title = "Piloto", contentAdvisories = listOf("Miedo"),
                    videoPresentation = presentation,
                ),
            ),
        )

        val series = (repository.getSeries("profile") as AppResult.Success).value.single()
        val episode = (repository.getEpisode("profile", "episode-1") as AppResult.Success).value

        assertEquals(listOf("Violencia", "Lenguaje inapropiado"), series.advisories.map { it.label })
        assertEquals("Dolby Vision", series.videoPresentation?.dynamicRangeLabel)
        assertEquals("series-1", episode.seriesId)
        assertEquals(listOf("Miedo"), episode.advisories.map { it.label })
        assertEquals("4K", episode.videoPresentation?.resolutionLabel)
    }

    @Test fun defaultsAbsentPlayerMetadataWithoutFabricatingValues() = runTest {
        val repository = RemoteSeriesRepository(FakeRemote())

        val series = (repository.getSeries("profile") as AppResult.Success).value.single()
        val episode = (repository.getEpisode("profile", "episode-1") as AppResult.Success).value

        assertEquals(emptyList<Any>(), series.advisories)
        assertNull(series.videoPresentation)
        assertEquals(emptyList<Any>(), episode.advisories)
        assertNull(episode.videoPresentation)
    }

    @Test fun similarSeriesResponseMapsMetadataAndAllowsEmptyList() = runTest {
        val remote = FakeRemote(similar = listOf(SeriesDto("series-2", "Otra comedia", ageRating = "+13", genres = listOf("Comedia"))))
        val repository = RemoteSeriesRepository(remote)

        val result = repository.getSimilarSeries("profile-1", "series-1") as AppResult.Success

        assertEquals(listOf("series-2"), result.value.map { it.id })
        assertEquals("+13", result.value.single().ageRating)
    }

    private class FakeRemote(
        private val creditsStartSeconds: Long = 1200,
        private val series: SeriesDto = SeriesDto("series-1", "Serie", firstEpisodeId = "episode-1"),
        private val episode: EpisodeDto = EpisodeDto("episode-1", seriesId = "series-1", seriesTitle = "Serie", seasonNumber = 1, episodeNumber = 1, title = "Piloto", introStartSeconds = 10, introEndSeconds = 80, creditsStartSeconds = creditsStartSeconds),
        private val similar: List<SeriesDto> = emptyList(),
    ):TvRemoteDataSource{
        override suspend fun series(profileId:String)=listOf(series)
        override suspend fun seriesDetail(profileId:String,seriesId:String)=series
        override suspend fun episode(profileId:String,episodeId:String)=episode.copy(creditsStartSeconds = creditsStartSeconds)
        override suspend fun nextEpisode(profileId:String,episodeId:String)=NextEpisodeDto("episode-2","Segundo",1,2,adult=true)
        override suspend fun similarSeries(profileId: String, seriesId: String) = similar
        override suspend fun createPlayback(request:CreatePlaybackDto)=error("unused")
        override suspend fun heartbeat(playbackId:String)=Unit
        override suspend fun release(playbackId:String)=Unit
    }
}
