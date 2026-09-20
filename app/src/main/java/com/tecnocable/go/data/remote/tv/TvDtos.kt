package com.tecnocable.go.data.remote.tv

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable data class ContentReferenceDto(val type: String, val id: String)
@Serializable data class CreatePlaybackDto(
    @SerialName("profile_id") val profileId: String,
    val content: ContentReferenceDto,
    @SerialName("parental_grant") val parentalGrant: String? = null,
)
@Serializable data class PlaybackDto(
    @SerialName("playback_id") val playbackId: String,
    val url: String,
    val protocol: String,
    @SerialName("expires_at") val expiresAt: String,
    @SerialName("heartbeat_interval_seconds") val heartbeatIntervalSeconds: Long,
    @SerialName("preview_thumbnails") val previewThumbnails: PreviewThumbnailsDto? = null,
    @SerialName("video_presentation") val videoPresentation: VideoPresentationDto? = null,
    @SerialName("subtitle_tracks") val subtitleTracks: List<SubtitleTrackDto> = emptyList(),
)
@Serializable data class SubtitleTrackDto(
    val id: String,
    val label: String,
    val language: String? = null,
    val url: String,
    @SerialName("mime_type") val mimeType: String,
    @SerialName("default") val isDefault: Boolean = false,
    val forced: Boolean = false,
)
@Serializable data class VideoPresentationDto(
    val resolution: String? = null,
    @SerialName("dynamic_range") val dynamicRange: String? = null,
)
@Serializable data class PreviewThumbnailsDto(
    @SerialName("vtt_url") val vttUrl: String,
    @SerialName("interval_seconds") val intervalSeconds: Int,
    @SerialName("tile_width") val tileWidth: Int,
    @SerialName("tile_height") val tileHeight: Int,
)

@Serializable data class CategoryDto(val id: String, val name: String, val adult: Boolean = false)
@Serializable data class CategoryListDto(val items: List<CategoryDto>)
@Serializable data class ChannelDto(
    val id: String,
    val name: String,
    val slug: String,
    val category: CategoryDto,
    @SerialName("logo_url") val logoUrl: String?,
    @SerialName("artwork_url") val artworkUrl: String? = null,
    @SerialName("age_rating") val ageRating: String,
    val adult: Boolean,
    val featured: Boolean,
)
@Serializable data class ChannelListDto(val items: List<ChannelDto>)
@Serializable data class MovieDto(
    val id: String,
    val title: String,
    val description: String? = null,
    val year: Int? = null,
    @SerialName("runtime_minutes") val runtimeMinutes: Int? = null,
    @SerialName("age_rating") val ageRating: String = "ATP",
    val genres: List<String> = emptyList(),
    val cast: List<String> = emptyList(),
    val director: String? = null,
    @SerialName("poster_url") val posterUrl: String? = null,
    @SerialName("backdrop_url") val backdropUrl: String? = null,
    @SerialName("artwork_url") val artworkUrl: String? = null,
    @SerialName("trailer_url") val trailerUrl: String? = null,
    @SerialName("imdb_rating") val imdbRating: Double? = null,
    val featured: Boolean = false,
    @SerialName("content_advisories") val contentAdvisories: List<String> = emptyList(),
    @SerialName("video_presentation") val videoPresentation: VideoPresentationDto? = null,
)
@Serializable data class MovieListDto(val items: List<MovieDto>)
@Serializable data class RankedMovieDto(
    val rank: Int,
    @SerialName("view_count") val viewCount: Long,
    val id: String,
    val title: String,
    val description: String? = null,
    val year: Int? = null,
    @SerialName("runtime_minutes") val runtimeMinutes: Int? = null,
    @SerialName("age_rating") val ageRating: String = "ATP",
    val genres: List<String> = emptyList(),
    val cast: List<String> = emptyList(),
    val director: String? = null,
    @SerialName("poster_url") val posterUrl: String? = null,
    @SerialName("backdrop_url") val backdropUrl: String? = null,
    @SerialName("artwork_url") val artworkUrl: String? = null,
    @SerialName("trailer_url") val trailerUrl: String? = null,
    @SerialName("imdb_rating") val imdbRating: Double? = null,
    val featured: Boolean = false,
    @SerialName("content_advisories") val contentAdvisories: List<String> = emptyList(),
    @SerialName("video_presentation") val videoPresentation: VideoPresentationDto? = null,
)
@Serializable data class RankedMovieListDto(val items: List<RankedMovieDto>)
@Serializable data class SeriesDto(
    val id: String,
    val title: String,
    val description: String? = null,
    val year: Int? = null,
    @SerialName("age_rating") val ageRating: String = "ATP",
    val genres: List<String> = emptyList(),
    val cast: List<String> = emptyList(),
    @SerialName("poster_url") val posterUrl: String? = null,
    @SerialName("backdrop_url") val backdropUrl: String? = null,
    @SerialName("trailer_url") val trailerUrl: String? = null,
    val featured: Boolean = false,
    @SerialName("first_episode_id") val firstEpisodeId: String? = null,
    val seasons: List<SeasonDto> = emptyList(),
    @SerialName("content_advisories") val contentAdvisories: List<String> = emptyList(),
    @SerialName("video_presentation") val videoPresentation: VideoPresentationDto? = null,
)
@Serializable data class SeriesListDto(val items: List<SeriesDto>)
@Serializable data class SeasonDto(
    val id: String,
    @SerialName("season_number") val seasonNumber: Int,
    val title: String? = null,
    val episodes: List<EpisodeDto> = emptyList(),
)
@Serializable data class EpisodeDto(
    val id: String,
    @SerialName("season_id") val seasonId: String? = null,
    @SerialName("series_id") val seriesId: String,
    @SerialName("series_title") val seriesTitle: String,
    @SerialName("season_number") val seasonNumber: Int,
    @SerialName("episode_number") val episodeNumber: Int,
    val title: String,
    val description: String? = null,
    @SerialName("runtime_minutes") val runtimeMinutes: Int? = null,
    @SerialName("thumbnail_url") val thumbnailUrl: String? = null,
    @SerialName("artwork_url") val artworkUrl: String? = null,
    @SerialName("intro_start_seconds") val introStartSeconds: Long = 0,
    @SerialName("intro_end_seconds") val introEndSeconds: Long = 0,
    @SerialName("credits_start_seconds") val creditsStartSeconds: Long? = null,
    val playable: Boolean = true,
    @SerialName("content_advisories") val contentAdvisories: List<String> = emptyList(),
    @SerialName("video_presentation") val videoPresentation: VideoPresentationDto? = null,
)
@Serializable data class NextEpisodeDto(val id:String,val title:String,@SerialName("season_number")val seasonNumber:Int,@SerialName("episode_number")val episodeNumber:Int)
@Serializable data class ProfileListDto(val items: List<com.tecnocable.go.data.remote.auth.ProfileDto>)
@Serializable data class CreateProfileDto(
    val name: String,
    val type: String,
    @SerialName("avatar_key") val avatarKey: String,
    @SerialName("maturity_level") val maturityLevel: Int,
)
@Serializable data class UpdateProfileDto(
    val name: String,
    @SerialName("avatar_key") val avatarKey: String,
    @SerialName("maturity_level") val maturityLevel: Int,
)
@Serializable data class SetParentalPinDto(
    @SerialName("current_pin") val currentPin: String? = null,
    @SerialName("new_pin") val newPin: String,
)
@Serializable data class CreateParentalGrantDto(val pin: String)
@Serializable data class ParentalGrantDto(
    val token: String,
    @SerialName("expires_at") val expiresAt: String,
)
