package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Category
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.repository.ChannelRepository
import javax.inject.Inject

class MockChannelRepository @Inject constructor() : ChannelRepository {
    override suspend fun getChannels(profileId: String): AppResult<List<Channel>> =
        profile(profileId)?.let { profile ->
            AppResult.Success(MockData.channels.filter { channel -> profile.type != ProfileType.KIDS || !channel.isAdult })
        } ?: AppResult.Failure(AppError.Unauthorized)

    override suspend fun getCategories(profileId: String): AppResult<List<Category>> =
        profile(profileId)?.let { profile ->
            AppResult.Success(MockData.categories.filter { category -> profile.type != ProfileType.KIDS || !category.isAdult })
        } ?: AppResult.Failure(AppError.Unauthorized)

    override suspend fun getChannel(profileId: String, channelId: String): AppResult<Channel> {
        val profile = profile(profileId) ?: return AppResult.Failure(AppError.Unauthorized)
        val channel = MockData.channelById(channelId) ?: return AppResult.Failure(AppError.ContentUnavailable)
        return if (profile.type == ProfileType.KIDS && channel.isAdult) {
            AppResult.Failure(AppError.ContentUnavailable)
        } else {
            AppResult.Success(channel)
        }
    }

    private fun profile(profileId: String) = MockData.profileById(profileId)
}
