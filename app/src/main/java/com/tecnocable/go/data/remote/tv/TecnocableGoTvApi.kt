package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.data.remote.auth.ApiErrorEnvelope
import com.tecnocable.go.data.remote.auth.TokenStore
import kotlinx.serialization.json.Json
import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.Header
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Path
import retrofit2.http.PATCH
import retrofit2.http.Query

interface TecnocableGoTvApi {
	@GET("v1/ads/active") suspend fun activeBannerAd(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Query("placement") placement: String, @Query("section") section: String?, @Query("channel_id") channelId: String?, @Query("movie_id") movieId: String?, @Query("series_id") seriesId: String?, @Query("season_id") seasonId: String?, @Query("episode_id") episodeId: String?): Response<ActiveBannerAdResponseDto>
    @GET("v1/channels") suspend fun channels(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?): Response<ChannelListDto>
    @GET("v1/categories") suspend fun categories(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?): Response<CategoryListDto>
    @GET("v1/movies") suspend fun movies(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?): Response<MovieListDto>
    @GET("v1/movies") suspend fun searchMovies(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?, @Query("q") query: String, @Query("genre") genre: String?, @Query("limit") limit: Int, @Query("cursor") cursor: String?): Response<MovieListDto>
    @GET("v1/movies/{id}") suspend fun movieDetail(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?, @Path("id") movieId: String): Response<MovieDto>
    @GET("v1/series") suspend fun series(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?): Response<SeriesListDto>
    @GET("v1/series") suspend fun searchSeries(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?, @Query("q") query: String, @Query("genre") genre: String?, @Query("limit") limit: Int, @Query("cursor") cursor: String?): Response<SeriesListDto>
    @GET("v1/series/{id}") suspend fun seriesDetail(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?, @Path("id") seriesId: String): Response<SeriesDto>
    @GET("v1/series/{id}/similar") suspend fun similarSeries(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?, @Path("id") seriesId: String): Response<SeriesListDto>
    @GET("v1/episodes/{id}") suspend fun episode(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?, @Path("id")episodeId:String):Response<EpisodeDto>
    @GET("v1/episodes/{id}/next") suspend fun nextEpisode(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?, @Path("id")episodeId:String):Response<NextEpisodeDto>
    @GET("v1/profiles") suspend fun profiles(@Header("Authorization") authorization: String): Response<ProfileListDto>
    @POST("v1/profiles/management-grants") suspend fun authenticateProfileManagement(@Header("Authorization") authorization: String, @Body request: ProfileManagementLoginDto): Response<ProfileUnlockDto>
    @DELETE("v1/profiles/management-grants") suspend fun revokeProfileManagement(@Header("Authorization") authorization: String): Response<Unit>
    @POST("v1/profiles/{id}/unlock") suspend fun unlockProfile(@Header("Authorization") authorization: String, @Path("id") profileId: String, @Body request: ProfilePinRequestDto): Response<ProfileUnlockDto>
    @DELETE("v1/profiles/{id}/unlock") suspend fun revokeProfileUnlock(@Header("Authorization") authorization: String, @Path("id") profileId: String, @Header("X-Profile-Unlock") token: String?): Response<Unit>
    @PUT("v1/profiles/{id}/pin") suspend fun setProfilePin(@Header("Authorization") authorization: String, @Header("X-Profile-Management") managementGrant: String?, @Header("X-Profile-ID") profileHeader: String, @Path("id") profileId: String, @Body request: SetParentalPinDto): Response<Unit>
    @DELETE("v1/profiles/{id}/pin") suspend fun removeProfilePin(@Header("Authorization") authorization: String, @Header("X-Profile-Management") managementGrant: String?, @Header("X-Profile-ID") profileHeader: String, @Path("id") profileId: String, @Body request: RemoveProfilePinDto): Response<Unit>
    @POST("v1/profiles") suspend fun createProfile(@Header("Authorization") authorization: String, @Header("X-Profile-Management") managementGrant: String?, @Header("X-Parental-Grant") parentalGrant: String?, @Body request: CreateProfileDto): Response<com.tecnocable.go.data.remote.auth.ProfileDto>
    @PATCH("v1/profiles/{id}") suspend fun updateProfile(@Header("Authorization") authorization: String, @Header("X-Profile-Management") managementGrant: String?, @Header("X-Profile-ID") profileHeader: String, @Header("X-Parental-Grant") parentalGrant: String?, @Path("id") profileId: String, @Body request: UpdateProfileDto): Response<com.tecnocable.go.data.remote.auth.ProfileDto>
    @GET("v1/parental/settings") suspend fun parentalSettings(@Header("Authorization") authorization: String): Response<ParentalSettingsDto>
    @PUT("v1/parental/settings") suspend fun updateParentalSettings(@Header("Authorization") authorization: String, @Header("X-Parental-Grant") parentalGrant: String?, @Body request: UpdateParentalSettingsDto): Response<Unit>
    @GET("v1/profile-templates") suspend fun profileTemplates(@Header("Authorization") authorization: String): Response<ProfileTemplateListDto>
    @PUT("v1/parental/pin") suspend fun setParentalPin(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Body request: SetParentalPinDto): Response<Unit>
    @POST("v1/parental/pin/generate") suspend fun generateAdultPin(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Body request: AdultPinGenerationRequestDto): Response<AdultPinGenerationDto>
    @POST("v1/parental/grants") suspend fun createParentalGrant(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String?, @Body request: CreateParentalGrantDto): Response<ParentalGrantDto>
    @retrofit2.http.DELETE("v1/parental/grants/{profile_id}") suspend fun revokeParentalGrant(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileHeader: String, @Header("X-Parental-Grant") token: String, @Path("profile_id") profileId: String): Response<Unit>
    @GET("v1/movies/top") suspend fun topMovies(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?, @Query("limit") limit: Int): Response<RankedMovieListDto>
    @POST("v1/playbacks") suspend fun createPlayback(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Body request: CreatePlaybackDto): Response<PlaybackDto>
    @PUT("v1/playbacks/{id}/heartbeat") suspend fun heartbeat(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String?, @Header("X-Parental-Grant") parentalGrant: String?, @Path("id") playbackId: String): Response<Unit>
    @DELETE("v1/playbacks/{id}") suspend fun release(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String?, @Path("id") playbackId: String): Response<Unit>
    @GET("v1/progress/{profile_id}/{content_type}/{content_id}") suspend fun getProgress(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileHeader: String, @Path("profile_id") profileId: String, @Path("content_type") contentType: String, @Path("content_id") contentId: String): Response<ProgressDto>
    @POST("v1/progress") suspend fun saveProgress(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Header("X-Parental-Grant") parentalGrant: String?, @Body request: SaveProgressDto): Response<Unit>
    @GET("v1/progress/{profile_id}") suspend fun listProgress(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileHeader: String, @Path("profile_id") profileId: String): Response<ProgressListDto>
}

class RetrofitTvRemoteDataSource(
    private val api: TecnocableGoTvApi,
    private val tokens: TokenStore,
    private val json: Json,
    private val grants: InMemoryParentalGrantStore = InMemoryParentalGrantStore(),
    private val entry: InMemoryProfileEntryStore = InMemoryProfileEntryStore(),
    private val management: InMemoryProfileManagementGrantStore = InMemoryProfileManagementGrantStore(),
) : TvRemoteDataSource {
    private val playbackProfiles = java.util.concurrent.ConcurrentHashMap<String, String>()
	override suspend fun activeBannerAd(profileId: String, placement: String, section: String?, channelId: String?, movieId: String?, seriesId: String?, seasonId: String?, episodeId: String?) = requireBody(api.activeBannerAd(bearer(), profileId, placement, section, channelId, movieId, seriesId, seasonId, episodeId))
    override suspend fun channels(profileId: String) = requireBody(api.channels(bearer(), profileId, grantFor(profileId))).items
    override suspend fun categories(profileId: String) = requireBody(api.categories(bearer(), profileId, grantFor(profileId))).items
    override suspend fun movies(profileId: String) = requireBody(api.movies(bearer(), profileId, grantFor(profileId))).items
    override suspend fun searchMovies(profileId: String, query: String, genre: String?, cursor: String?, limit: Int) = requireBody(api.searchMovies(bearer(), profileId, grantFor(profileId), query, genre, limit, cursor))
    override suspend fun movieDetail(profileId: String, movieId: String) = requireBody(api.movieDetail(bearer(), profileId, grantFor(profileId), movieId))
    override suspend fun series(profileId: String) = requireBody(api.series(bearer(), profileId, grantFor(profileId))).items
    override suspend fun searchSeries(profileId: String, query: String, genre: String?, cursor: String?, limit: Int) = requireBody(api.searchSeries(bearer(), profileId, grantFor(profileId), query, genre, limit, cursor))
    override suspend fun seriesDetail(profileId: String, seriesId: String) = requireBody(api.seriesDetail(bearer(), profileId, grantFor(profileId), seriesId))
    override suspend fun similarSeries(profileId: String, seriesId: String) = requireBody(api.similarSeries(bearer(), profileId, grantFor(profileId), seriesId)).items
    override suspend fun episode(profileId: String, episodeId: String) = requireBody(api.episode(bearer(), profileId, grantFor(profileId), episodeId))
    override suspend fun nextEpisode(profileId: String, episodeId: String) = requireBody(api.nextEpisode(bearer(), profileId, grantFor(profileId), episodeId))
    override suspend fun profiles() = requireBody(api.profiles(bearer())).items
    override suspend fun authenticateProfileManagement(dni: String, password: String) = requireBody(api.authenticateProfileManagement(bearer(), ProfileManagementLoginDto(dni, password))).also(management::save)
    override suspend fun revokeProfileManagement() { requireSuccess(api.revokeProfileManagement(bearer())) }
    override suspend fun unlockProfile(profileId: String, pin: String) = requireBody(api.unlockProfile(bearer(), profileId, ProfilePinRequestDto(pin)))
    override suspend fun revokeProfileUnlock(profileId: String) { requireSuccess(api.revokeProfileUnlock(bearer(), profileId, entry.tokenFor(profileId))) }
    override suspend fun setProfilePin(profileId: String, currentPin: String?, newPin: String) { requireSuccess(api.setProfilePin(bearer(), management.token(), profileId, profileId, SetParentalPinDto(currentPin, newPin))) }
    override suspend fun removeProfilePin(profileId: String, currentPin: String) { requireSuccess(api.removeProfilePin(bearer(), management.token(), profileId, profileId, RemoveProfilePinDto(currentPin))) }
    override suspend fun createProfile(parentalGrant: String?, request: CreateProfileDto) = requireBody(api.createProfile(bearer(), management.token(), parentalGrant, request))
    override suspend fun updateProfile(parentalGrant: String?, profileId: String, request: UpdateProfileDto) = requireBody(api.updateProfile(bearer(), management.token(), profileId, parentalGrant, profileId, request))
    override suspend fun parentalSettings() = requireBody(api.parentalSettings(bearer()))
    override suspend fun updateParentalSettings(parentalGrant: String?, request: UpdateParentalSettingsDto) { requireSuccess(api.updateParentalSettings(bearer(), parentalGrant, request)) }
    override suspend fun profileTemplates() = requireBody(api.profileTemplates(bearer())).items
    override suspend fun setParentalPin(request: SetParentalPinDto) { error("profile_id required for adult PIN") }
    override suspend fun setAdultPin(profileId: String, request: SetParentalPinDto) { requireSuccess(api.setParentalPin(bearer(), profileId, request)) }
    override suspend fun generateAdultPin(profileId: String) = requireBody(api.generateAdultPin(bearer(), profileId, AdultPinGenerationRequestDto()))
    override suspend fun regenerateAdultPin(profileId: String, dni: String, password: String) =
        requireBody(api.generateAdultPin(bearer(), profileId, AdultPinGenerationRequestDto(reauthDni = dni, reauthPassword = password)))
    override suspend fun createParentalGrant(pin: String) = requireBody(api.createParentalGrant(bearer(), null, CreateParentalGrantDto(pin)))
    override suspend fun createParentalGrant(profileId: String, pin: String) = requireBody(api.createParentalGrant(bearer(), profileId, CreateParentalGrantDto(pin, profileId)))
    override suspend fun revokeParentalGrant(profileId: String, token: String) { requireSuccess(api.revokeParentalGrant(bearer(), profileId, token, profileId)) }
    override suspend fun topMovies(profileId: String, limit: Int) = requireBody(api.topMovies(bearer(), profileId, grantFor(profileId), limit)).items
    override suspend fun createPlayback(request: CreatePlaybackDto): PlaybackDto = requireBody(api.createPlayback(bearer(), request.profileId, request))
        .also { playbackProfiles[it.playbackId] = request.profileId }
    override suspend fun heartbeat(playbackId: String) { val profileId = playbackProfiles[playbackId]; requireSuccess(api.heartbeat(bearer(), profileId, profileId?.let(::grantFor), playbackId)) }
    override suspend fun release(playbackId: String) {
        try { requireSuccess(api.release(bearer(), playbackProfiles[playbackId], playbackId)) }
        finally { playbackProfiles.remove(playbackId) }
    }
    override suspend fun getProgress(profileId: String, contentType: String, contentId: String) = api.getProgress(bearer(), profileId, profileId, contentType, contentId)
    override suspend fun saveProgress(request: SaveProgressDto) = api.saveProgress(bearer(), request.profile_id, grantFor(request.profile_id), request)
    override suspend fun listProgress(profileId: String) = api.listProgress(bearer(), profileId, profileId)

    private suspend fun bearer(): String = tokens.accessToken()?.let { "Bearer $it" } ?: throw RemoteApiException(401, "UNAUTHORIZED")
    private fun grantFor(profileId: String): String? = grants.currentTokenForPlayback(profileId)
    private fun <T> requireBody(response: Response<T>): T {
        if (response.isSuccessful) response.body()?.let { return it }
        throw apiError(response)
    }
    private fun requireSuccess(response: Response<Unit>) { if (!response.isSuccessful) throw apiError(response) }
    private fun apiError(response: Response<*>): RemoteApiException {
        val code = response.errorBody()?.string()?.let { runCatching { json.decodeFromString<ApiErrorEnvelope>(it).error.code }.getOrNull() }
        return RemoteApiException(response.code(), code)
    }
}
