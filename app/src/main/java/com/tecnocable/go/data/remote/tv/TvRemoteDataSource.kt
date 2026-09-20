package com.tecnocable.go.data.remote.tv

import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.Path

interface TvRemoteDataSource {
    suspend fun channels(profileId: String): List<ChannelDto> = error("channels not implemented")
    suspend fun categories(profileId: String): List<CategoryDto> = error("categories not implemented")
    suspend fun movies(profileId: String): List<MovieDto> = error("movies not implemented")
    suspend fun series(profileId: String): List<SeriesDto> = error("series not implemented")
    suspend fun seriesDetail(profileId: String, seriesId: String): SeriesDto = error("series detail not implemented")
    suspend fun similarSeries(profileId: String, seriesId: String): List<SeriesDto> = error("similar series not implemented")
    suspend fun episode(profileId: String, episodeId: String): EpisodeDto = error("episode not implemented")
    suspend fun nextEpisode(profileId: String, episodeId: String): NextEpisodeDto = error("next episode not implemented")
    suspend fun profiles(): List<com.tecnocable.go.data.remote.auth.ProfileDto> = error("profiles not implemented")
    suspend fun createProfile(parentalGrant: String?, request: CreateProfileDto): com.tecnocable.go.data.remote.auth.ProfileDto = error("profiles not implemented")
    suspend fun updateProfile(parentalGrant: String?, profileId: String, request: UpdateProfileDto): com.tecnocable.go.data.remote.auth.ProfileDto = error("profiles not implemented")
    suspend fun setParentalPin(request: SetParentalPinDto): Unit = error("parental PIN not implemented")
    suspend fun createParentalGrant(pin: String): ParentalGrantDto = error("parental grants not implemented")
    suspend fun topMovies(profileId: String, limit: Int): List<RankedMovieDto> = error("top movies not implemented")
    suspend fun createPlayback(request: CreatePlaybackDto): PlaybackDto
    suspend fun heartbeat(playbackId: String)
    suspend fun release(playbackId: String)
    suspend fun getProgress(profileId: String, contentType: String, contentId: String): Response<ProgressDto> = error("progress not implemented")
    suspend fun saveProgress(request: SaveProgressDto): Response<Unit> = error("progress not implemented")
    suspend fun listProgress(profileId: String): Response<ProgressListDto> = error("progress not implemented")
}
