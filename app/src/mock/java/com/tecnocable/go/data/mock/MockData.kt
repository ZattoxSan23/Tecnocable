package com.tecnocable.go.data.mock

import com.tecnocable.go.domain.model.Category
import com.tecnocable.go.domain.model.Channel
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.model.Program
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.User
import java.time.Instant

object MockData {
    const val MOCK_DNI = "12345678"
    const val MOCK_PASSWORD = "123456"
    // NO APTO PARA PRODUCCIÓN: PIN fijo sólo para el flavor mock.
    const val MOCK_PIN = "1234"

    const val ADULT_PROFILE_ID = "mock-profile-adult"
    const val KIDS_PROFILE_ID = "mock-profile-kids"

    val defaultSession = Session(
        user = User(
            id = "mock-user",
            displayName = "Cliente Mock",
            plan = Plan("mock-plan", "Plan Familiar", 2),
        ),
        activeProfileId = ADULT_PROFILE_ID,
    )

    val profiles = listOf(
        Profile(ADULT_PROFILE_ID, defaultSession.user.id, "Principal", ProfileType.ADULT, "avatar_adult"),
        Profile(KIDS_PROFILE_ID, defaultSession.user.id, "Peques", ProfileType.KIDS, "avatar_kids"),
    )

    val categories = listOf(
        Category("general", "General", false, false),
        Category("nacionales", "Nacionales", false, false),
        Category("deportes", "Deportes", false, false),
        Category("noticias", "Noticias", false, false),
        Category("peliculas", "Películas", false, false),
        Category("series", "Series", false, false),
        Category("infantil", "Infantil", false, false),
        Category("documentales", "Documentales", false, false),
        Category("musica", "Música", false, false),
        Category("adultos", "Adultos", true, true),
    )

    val channels: List<Channel> = listOf(
        "general", "nacionales", "deportes", "noticias", "peliculas",
        "series", "infantil", "documentales", "musica", "adultos",
        "general", "nacionales", "deportes", "noticias", "peliculas",
        "series", "infantil", "documentales", "musica", "adultos",
        "general", "nacionales", "deportes", "adultos", "infantil",
    ).mapIndexed { index, categoryId ->
        val id = "channel-%02d".format(index + 1)
        Channel(
            id = id,
            name = "Canal ${index + 1}",
            logoKey = "channel_logo_placeholder",
            categoryId = categoryId,
            isFavorite = false,
            isAdult = categoryId == "adultos",
            currentProgram = currentProgram(id, index + 1),
        )
    }

    fun profileById(profileId: String): Profile? = profiles.firstOrNull { it.id == profileId }

    fun channelById(channelId: String): Channel? = channels.firstOrNull { it.id == channelId }

    private fun currentProgram(channelId: String, ordinal: Int): Program {
        val now = Instant.now()
        return Program(
            id = "program-$channelId",
            channelId = channelId,
            title = "En vivo $ordinal",
            description = "Programa actual de Canal $ordinal",
            startTime = now.minusSeconds(30 * 60),
            endTime = now.plusSeconds(30 * 60),
        )
    }
}
