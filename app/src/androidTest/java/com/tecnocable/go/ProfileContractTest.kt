package com.tecnocable.go

import com.tecnocable.go.data.remote.auth.ProfileDto
import org.junit.Assert.assertTrue
import org.junit.Test

class ProfileContractTest {
    @Test
    fun profileDtoExposesThePersistedAvatarKey() {
        assertTrue(
            "ProfileDto must decode avatar_key returned by the profiles API",
            ProfileDto::class.java.declaredFields.any { it.name == "avatarKey" },
        )
    }
}
