package com.tecnocable.go

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Test

class BuildConfigurationTest {
    @Test
    fun mockVariantUsesTecnocableApplicationId() {
        assertEquals("com.tecnocable.go", BuildConfig.APPLICATION_ID)
    }

    @Test
    fun lanVariantDoesNotUseTheUnresolvableSafetyHost() {
        if (BuildConfig.FLAVOR == "lan") {
            assertNotEquals("http://go.invalid/", BuildConfig.API_BASE_URL)
        }
    }
}
