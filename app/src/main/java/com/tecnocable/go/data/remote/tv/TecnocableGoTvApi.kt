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
    @GET("v1/channels") suspend fun channels(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String): Response<ChannelListDto>
    @GET("v1/categories") suspend fun categories(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String): Response<CategoryListDto>
    @GET("v1/movies") suspend fun movies(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String): Response<MovieListDto>
    @GET("v1/series") suspend fun series(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String): Response<SeriesListDto>
    @GET("v1/series/{id}") suspend fun seriesDetail(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Path("id") seriesId: String): Response<SeriesDto>
    @GET("v1/series/{id}/similar") suspend fun similarSeries(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Path("id") seriesId: String): Response<SeriesListDto>
    @GET("v1/episodes/{id}") suspend fun episode(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String,@Path("id")episodeId:String):Response<EpisodeDto>
    @GET("v1/episodes/{id}/next") suspend fun nextEpisode(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String,@Path("id")episodeId:String):Response<NextEpisodeDto>
    @GET("v1/profiles") suspend fun profiles(@Header("Authorization") authorization: String): Response<ProfileListDto>
    @POST("v1/profiles") suspend fun createProfile(@Header("Authorization") authorization: String, @Header("X-Parental-Grant") parentalGrant: String?, @Body request: CreateProfileDto): Response<com.tecnocable.go.data.remote.auth.ProfileDto>
    @PATCH("v1/profiles/{id}") suspend fun updateProfile(@Header("Authorization") authorization: String, @Header("X-Parental-Grant") parentalGrant: String?, @Path("id") profileId: String, @Body request: UpdateProfileDto): Response<com.tecnocable.go.data.remote.auth.ProfileDto>
    @PUT("v1/parental/pin") suspend fun setParentalPin(@Header("Authorization") authorization: String, @Body request: SetParentalPinDto): Response<Unit>
    @POST("v1/parental/grants") suspend fun createParentalGrant(@Header("Authorization") authorization: String, @Body request: CreateParentalGrantDto): Response<ParentalGrantDto>
    @GET("v1/movies/top") suspend fun topMovies(@Header("Authorization") authorization: String, @Header("X-Profile-ID") profileId: String, @Query("limit") limit: Int): Response<RankedMovieListDto>
    @POST("v1/playbacks") suspend fun createPlayback(@Header("Authorization") authorization: String, @Body request: CreatePlaybackDto): Response<PlaybackDto>
    @PUT("v1/playbacks/{id}/heartbeat") suspend fun heartbeat(@Header("Authorization") authorization: String, @Path("id") playbackId: String): Response<Unit>
    @DELETE("v1/playbacks/{id}") suspend fun release(@Header("Authorization") authorization: String, @Path("id") playbackId: String): Response<Unit>
    @GET("v1/progress/{profile_id}/{content_type}/{content_id}") suspend fun getProgress(@Header("Authorization") authorization: String, @Path("profile_id") profileId: String, @Path("content_type") contentType: String, @Path("content_id") contentId: String): Response<ProgressDto>
    @POST("v1/progress") suspend fun saveProgress(@Header("Authorization") authorization: String, @Body request: SaveProgressDto): Response<Unit>
    @GET("v1/progress/{profile_id}") suspend fun listProgress(@Header("Authorization") authorization: String, @Path("profile_id") profileId: String): Response<ProgressListDto>
}

class RetrofitTvRemoteDataSource(
    private val api: TecnocableGoTvApi,
    private val tokens: TokenStore,
    private val json: Json,
) : TvRemoteDataSource {
    override suspend fun channels(profileId: String) = requireBody(api.channels(bearer(), profileId)).items
    override suspend fun categories(profileId: String) = requireBody(api.categories(bearer(), profileId)).items
    override suspend fun movies(profileId: String) = requireBody(api.movies(bearer(), profileId)).items
    override suspend fun series(profileId: String) = requireBody(api.series(bearer(), profileId)).items
    override suspend fun seriesDetail(profileId: String, seriesId: String) = requireBody(api.seriesDetail(bearer(), profileId, seriesId))
    override suspend fun similarSeries(profileId: String, seriesId: String) = requireBody(api.similarSeries(bearer(), profileId, seriesId)).items
    override suspend fun episode(profileId: String, episodeId: String) = requireBody(api.episode(bearer(), profileId, episodeId))
    override suspend fun nextEpisode(profileId: String, episodeId: String) = requireBody(api.nextEpisode(bearer(), profileId, episodeId))
    override suspend fun profiles() = requireBody(api.profiles(bearer())).items
    override suspend fun createProfile(parentalGrant: String?, request: CreateProfileDto) = requireBody(api.createProfile(bearer(), parentalGrant, request))
    override suspend fun updateProfile(parentalGrant: String?, profileId: String, request: UpdateProfileDto) = requireBody(api.updateProfile(bearer(), parentalGrant, profileId, request))
    override suspend fun setParentalPin(request: SetParentalPinDto) { requireSuccess(api.setParentalPin(bearer(), request)) }
    override suspend fun createParentalGrant(pin: String) = requireBody(api.createParentalGrant(bearer(), CreateParentalGrantDto(pin)))
    override suspend fun topMovies(profileId: String, limit: Int) = requireBody(api.topMovies(bearer(), profileId, limit)).items
    override suspend fun createPlayback(request: CreatePlaybackDto) = requireBody(api.createPlayback(bearer(), request))
    override suspend fun heartbeat(playbackId: String) { requireSuccess(api.heartbeat(bearer(), playbackId)) }
    override suspend fun release(playbackId: String) { requireSuccess(api.release(bearer(), playbackId)) }
    override suspend fun getProgress(profileId: String, contentType: String, contentId: String) = api.getProgress(bearer(), profileId, contentType, contentId)
    override suspend fun saveProgress(request: SaveProgressDto) = api.saveProgress(bearer(), request)
    override suspend fun listProgress(profileId: String) = api.listProgress(bearer(), profileId)

    private suspend fun bearer(): String = tokens.accessToken()?.let { "Bearer $it" } ?: throw RemoteApiException(401, "UNAUTHORIZED")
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
