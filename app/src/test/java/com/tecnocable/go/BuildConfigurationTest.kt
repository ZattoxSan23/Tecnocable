package com.tecnocable.go

import org.junit.Assert.assertEquals
import org.junit.Test

class BuildConfigurationTest {
    @Test
    fun mockVariantUsesTecnocableApplicationId() {
        assertEquals("com.tecnocable.go", BuildConfig.APPLICATION_ID)
    }
}

