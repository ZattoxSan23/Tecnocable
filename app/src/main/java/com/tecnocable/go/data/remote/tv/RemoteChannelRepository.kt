package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.FavoritesStore
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.domain.model.Category
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.repository.ChannelRepository
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.first

class RemoteChannelRepository @Inject constructor(private val remote: TvRemoteDataSource, private val favorites: FavoritesStore) : ChannelRepository {
    override suspend fun getChannels(profileId: String): AppResult<List<Channel>> = result {
        val favoriteIds = favorites.observeFavoriteIds(profileId).first()
        remote.channels(profileId).map { it.toDomain(it.id in favoriteIds) }
    }
    override suspend fun getCategories(profileId: String): AppResult<List<Category>> = result {
        remote.categories(profileId).map { Category(it.id, it.name, it.adult, it.adult) }
    }
    override suspend fun getChannel(profileId: String, channelId: String): AppResult<Channel> = when (val channels = getChannels(profileId)) {
        is AppResult.Failure -> channels
        is AppResult.Success -> channels.value.firstOrNull { it.id == channelId }?.let { AppResult.Success(it) } ?: AppResult.Failure(AppError.ContentUnavailable)
    }
    private fun ChannelDto.toDomain(favorite: Boolean) = Channel(id, name, logoUrl.orEmpty(), category.id, favorite, adult, ageRating, null, null, artworkUrl ?: logoUrl, featured, isLocked, requiresAdultPin)
    private suspend fun <T> result(block: suspend () -> T): AppResult<T> = try { AppResult.Success(block()) }
    catch (error: CancellationException) { throw error }
    catch (_: IOException) { AppResult.Failure(AppError.NetworkUnavailable) }
    catch (error: RemoteApiException) { AppResult.Failure(if (error.statusCode == 401) AppError.Unauthorized else AppError.Unknown(error)) }
    catch (error: Throwable) { AppResult.Failure(AppError.Unknown(error)) }
}
