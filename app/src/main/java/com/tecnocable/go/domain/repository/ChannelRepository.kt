package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Category
import com.tecnocable.go.domain.model.Channel

interface ChannelRepository {
    suspend fun getChannels(profileId: String): AppResult<List<Channel>>

    suspend fun getCategories(profileId: String): AppResult<List<Category>>

    suspend fun getChannel(profileId: String, channelId: String): AppResult<Channel>
}
