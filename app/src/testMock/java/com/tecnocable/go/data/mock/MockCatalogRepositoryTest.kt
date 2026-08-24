package com.tecnocable.go.data.mock

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class MockCatalogRepositoryTest {
    private val repository = MockChannelRepository()

    @Test
    fun adultProfileReceivesExactlyTwentyFiveChannelsAndTenValidCategories() = runSuspend {
        val categories = success(repository.getCategories(MockData.ADULT_PROFILE_ID))
        val channels = success(repository.getChannels(MockData.ADULT_PROFILE_ID))

        assertEquals(10, categories.size)
        assertEquals(25, channels.size)
        assertEquals(
            setOf("General", "Nacionales", "Deportes", "Noticias", "Películas", "Series", "Infantil", "Documentales", "Música", "Adultos"),
            categories.map { it.name }.toSet(),
        )
        assertTrue(channels.all { channel -> categories.any { it.id == channel.categoryId } })
    }

    @Test
    fun kidsProfileNeverReceivesAdultCategoryOrChannelAndCannotLoadOneById() = runSuspend {
        val adultChannels = success(repository.getChannels(MockData.ADULT_PROFILE_ID))
        val adultChannel = adultChannels.first { it.isAdult }
        val kidsCategories = success(repository.getCategories(MockData.KIDS_PROFILE_ID))
        val kidsChannels = success(repository.getChannels(MockData.KIDS_PROFILE_ID))

        assertFalse(kidsCategories.any { it.isAdult })
        assertFalse(kidsChannels.any { it.isAdult })
        assertEquals(
            AppResult.Failure(AppError.ContentUnavailable),
            repository.getChannel(MockData.KIDS_PROFILE_ID, adultChannel.id),
        )
    }

    private fun <T> success(result: AppResult<T>): T = (result as AppResult.Success).value

    private fun <T> runSuspend(block: suspend () -> T): T = kotlinx.coroutines.runBlocking { block() }
}
