package com.tecnocable.go.data.mock

import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.repository.CreateProfileCommand
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class MockProfileStore @Inject constructor() {
    private val profiles = MockData.profiles.toMutableList()

    @Synchronized fun list(): List<Profile> = profiles.toList()

    @Synchronized fun find(profileId: String): Profile? = profiles.firstOrNull { it.id == profileId }

    @Synchronized fun create(userId: String, command: CreateProfileCommand): Profile {
        val profile = Profile(
            id = "mock-profile-${profiles.size + 1}",
            userId = userId,
            name = command.name.trim(),
            type = command.type,
            avatarKey = command.avatarKey,
            maturityLevel = command.maturityLevel,
        )
        profiles += profile
        return profile
    }

    @Synchronized fun update(profileId: String, command: CreateProfileCommand): Profile? {
        val index = profiles.indexOfFirst { it.id == profileId }
        if (index < 0) return null
        return profiles[index].copy(
            name = command.name.trim(),
            avatarKey = command.avatarKey,
            maturityLevel = command.maturityLevel,
        ).also { profiles[index] = it }
    }
}
