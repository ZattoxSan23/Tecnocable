package com.tecnocable.go.data.remote.tv

import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.Path

interface TvRemoteDataSource {
	suspend fun activeBannerAd(profileId: String, placement: String, section: String?, channelId: String?, movieId: String?, seriesId: String?, seasonId: String?, episodeId: String?): ActiveBannerAdResponseDto = error("advertising not implemented")
    suspend fun channels(profileId: String): List<ChannelDto> = error("channels not implemented")
    suspend fun categories(profileId: String): List<CategoryDto> = error("categories not implemented")
    suspend fun movies(profileId: String): List<MovieDto> = error("movies not implemented")
    suspend fun searchMovies(profileId: String, query: String, genre: String?, cursor: String?, limit: Int): MovieListDto = error("movie search not implemented")
    suspend fun movieDetail(profileId: String, movieId: String): MovieDto = error("movie detail not implemented")
    suspend fun series(profileId: String): List<SeriesDto> = error("series not implemented")
    suspend fun searchSeries(profileId: String, query: String, genre: String?, cursor: String?, limit: Int): SeriesListDto = error("series search not implemented")
    suspend fun seriesDetail(profileId: String, seriesId: String): SeriesDto = error("series detail not implemented")
    suspend fun similarSeries(profileId: String, seriesId: String): List<SeriesDto> = error("similar series not implemented")
    suspend fun episode(profileId: String, episodeId: String): EpisodeDto = error("episode not implemented")
    suspend fun nextEpisode(profileId: String, episodeId: String): NextEpisodeDto = error("next episode not implemented")
    suspend fun profiles(): List<com.tecnocable.go.data.remote.auth.ProfileDto> = error("profiles not implemented")
    suspend fun authenticateProfileManagement(dni: String, password: String): ProfileUnlockDto = error("profile management grant not implemented")
    suspend fun revokeProfileManagement(): Unit = Unit
    suspend fun unlockProfile(profileId: String, pin: String): ProfileUnlockDto = error("profile unlock not implemented")
    suspend fun revokeProfileUnlock(profileId: String): Unit = Unit
    suspend fun createProfile(parentalGrant: String?, request: CreateProfileDto): com.tecnocable.go.data.remote.auth.ProfileDto = error("profiles not implemented")
    suspend fun updateProfile(parentalGrant: String?, profileId: String, request: UpdateProfileDto): com.tecnocable.go.data.remote.auth.ProfileDto = error("profiles not implemented")
    suspend fun setProfilePin(profileId: String, currentPin: String?, newPin: String): Unit = error("profile PIN not implemented")
    suspend fun removeProfilePin(profileId: String, currentPin: String): Unit = error("profile PIN not implemented")
    suspend fun setParentalPin(request: SetParentalPinDto): Unit = error("parental PIN not implemented")
    suspend fun setAdultPin(profileId: String, request: SetParentalPinDto): Unit = error("adult profile PIN not implemented")
    suspend fun generateAdultPin(profileId: String): AdultPinGenerationDto = error("adult PIN generation not implemented")
    suspend fun regenerateAdultPin(profileId: String, dni: String, password: String): AdultPinGenerationDto = error("adult PIN recovery not implemented")
    suspend fun parentalSettings(): ParentalSettingsDto = error("parental settings not implemented")
    suspend fun updateParentalSettings(parentalGrant: String?, request: UpdateParentalSettingsDto): Unit = error("parental settings not implemented")
    suspend fun profileTemplates(): List<ProfileTemplateDto> = error("profile templates not implemented")
    suspend fun createParentalGrant(pin: String): ParentalGrantDto = error("parental grants not implemented")
    suspend fun createParentalGrant(profileId: String, pin: String): ParentalGrantDto = createParentalGrant(pin)
    suspend fun revokeParentalGrant(profileId: String, token: String): Unit = error("parental revocation not implemented")
    suspend fun topMovies(profileId: String, limit: Int): List<RankedMovieDto> = error("top movies not implemented")
    suspend fun createPlayback(request: CreatePlaybackDto): PlaybackDto
    suspend fun heartbeat(playbackId: String)
    suspend fun release(playbackId: String)
    suspend fun getProgress(profileId: String, contentType: String, contentId: String): Response<ProgressDto> = error("progress not implemented")
    suspend fun saveProgress(request: SaveProgressDto): Response<Unit> = error("progress not implemented")
    suspend fun listProgress(profileId: String): Response<ProgressListDto> = error("progress not implemented")
}
