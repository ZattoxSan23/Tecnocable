package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.BuildConfig
import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.AdContext
import com.tecnocable.go.domain.model.AdPlacement
import com.tecnocable.go.domain.model.BannerAd
import com.tecnocable.go.domain.repository.AdvertisingRepository
import javax.inject.Inject
import kotlinx.coroutines.CancellationException
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull

class RemoteAdvertisingRepository @Inject constructor(private val remote: TvRemoteDataSource) : AdvertisingRepository {
    override suspend fun active(profileId: String, placement: AdPlacement, context: AdContext): AppResult<BannerAd?> = try {
        AppResult.Success(remote.activeBannerAd(profileId, placement.name, context.section, context.channelId, context.movieId, context.seriesId, context.seasonId, context.episodeId).item?.let {
            val url = if (it.assetUrl.startsWith("/assets/")) {
                BuildConfig.API_BASE_URL.toHttpUrl().resolve(it.assetUrl)
            } else {
                it.assetUrl.toHttpUrlOrNull()
            } ?: throw IllegalArgumentException("Invalid banner asset URL")
            BannerAd(it.id, url.toString(), it.altText, it.displaySeconds, it.repeatAfterSeconds, it.heightFraction)
        })
    } catch (error: CancellationException) { throw error
    } catch (error: Throwable) { AppResult.Failure(AppError.Unknown(error)) }
}
